package httpserver

import (
	"net/http"
	"strconv"
	"time"

	"appointmenthub.local/app/internal/apperr"
	"appointmenthub.local/app/internal/scheduling"
)

func (s *Server) registerPublicRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/public/{slug}", s.handlePublicOrg)
	mux.HandleFunc("GET /api/v1/public/{slug}/services", s.handlePublicServices)
	mux.HandleFunc("GET /api/v1/public/{slug}/providers", s.handlePublicProviders)
	mux.HandleFunc("GET /api/v1/public/{slug}/availability", s.handlePublicAvailability)
	mux.HandleFunc("POST /api/v1/public/{slug}/bookings", s.handlePublicCreate)
	mux.HandleFunc("GET /api/v1/public/{slug}/manage/{token}", s.handleManageGet)
	mux.HandleFunc("GET /api/v1/public/{slug}/manage/{token}/history", s.handleManageHistory)
	mux.HandleFunc("GET /api/v1/public/{slug}/manage/{token}/booking.ics", s.handleManageICS)
	mux.HandleFunc("POST /api/v1/public/{slug}/manage/{token}/cancel", s.handleManageCancel)
	mux.HandleFunc("POST /api/v1/public/{slug}/manage/{token}/reschedule", s.handleManageReschedule)
}

func (s *Server) publicOrg(w http.ResponseWriter, r *http.Request) (*scheduling.PublicOrganization, bool) {
	if s.sched == nil {
		s.fail(w, r, apperr.Unavailable("scheduling unavailable"))
		return nil, false
	}
	org, err := s.sched.PublicOrganizationBySlug(r.Context(), r.PathValue("slug"))
	if err != nil {
		s.fail(w, r, err)
		return nil, false
	}
	return org, true
}

func (s *Server) handlePublicOrg(w http.ResponseWriter, r *http.Request) {
	org, ok := s.publicOrg(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, org)
}

func (s *Server) handlePublicServices(w http.ResponseWriter, r *http.Request) {
	org, ok := s.publicOrg(w, r)
	if !ok {
		return
	}
	list, err := s.sched.PublicServices(r.Context(), org.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handlePublicProviders(w http.ResponseWriter, r *http.Request) {
	org, ok := s.publicOrg(w, r)
	if !ok {
		return
	}
	serviceID, valid := queryInt(r, "service_id")
	if !valid {
		s.fail(w, r, apperr.Invalid("service_id required"))
		return
	}
	list, err := s.sched.PublicProviders(r.Context(), org.ID, serviceID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

type slotDTO struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

func (s *Server) handlePublicAvailability(w http.ResponseWriter, r *http.Request) {
	org, ok := s.publicOrg(w, r)
	if !ok {
		return
	}
	if s.availLimit != nil && !s.availLimit.Allow(r.Context(), "avail:"+s.clientIP(r)) {
		s.fail(w, r, apperr.RateLimited("too many requests"))
		return
	}
	serviceID, ok1 := queryInt(r, "service_id")
	providerID, ok2 := queryInt(r, "provider_id")
	from, err1 := parseDate(r.URL.Query().Get("from"))
	to, err2 := parseDate(r.URL.Query().Get("to"))
	if !ok1 || !ok2 || err1 != nil || err2 != nil {
		s.fail(w, r, apperr.Invalid("service_id, provider_id, from and to (YYYY-MM-DD) are required"))
		return
	}
	slots, providerTZ, err := s.sched.Availability(r.Context(), org.ID, providerID, serviceID, from, to)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := make([]slotDTO, 0, len(slots))
	for _, sl := range slots {
		out = append(out, slotDTO{Start: sl.Start.UTC(), End: sl.End.UTC()})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"timezone":              providerTZ,
		"organization_timezone": org.Timezone,
		"slots":                 out,
	})
}

type publicCreateRequest struct {
	ServiceID     int64  `json:"service_id"`
	ProviderID    int64  `json:"provider_id"`
	Start         string `json:"start"`
	CustomerName  string `json:"customer_name"`
	CustomerEmail string `json:"customer_email"`
	CustomerPhone string `json:"customer_phone"`
	Notes         string `json:"notes"`
}

func (s *Server) handlePublicCreate(w http.ResponseWriter, r *http.Request) {
	org, ok := s.publicOrg(w, r)
	if !ok {
		return
	}
	if s.publicLimit != nil && !s.publicLimit.Allow(r.Context(), "book:"+s.clientIP(r)) {
		s.fail(w, r, apperr.RateLimited("too many requests"))
		return
	}
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		s.fail(w, r, apperr.Invalid("Idempotency-Key header required"))
		return
	}
	in, ok := decodeJSON[publicCreateRequest](w, r, s.log)
	if !ok {
		return
	}
	start, err := parseInstant(in.Start)
	if err != nil {
		s.fail(w, r, apperr.Invalid("start must be RFC3339"))
		return
	}
	res, err := s.sched.Create(r.Context(), scheduling.CreateInput{
		OrgID: org.ID, ProviderID: in.ProviderID, ServiceID: in.ServiceID, Start: start,
		CustomerName: in.CustomerName, CustomerEmail: in.CustomerEmail, CustomerPhone: in.CustomerPhone,
		Notes: in.Notes, Source: "public", Role: "public", IdempotencyKey: key,
		RequestHash: requestHash("public", in.CustomerEmail, in.CustomerName, in.Notes,
			strconv.FormatInt(in.ProviderID, 10), strconv.FormatInt(in.ServiceID, 10), start.UTC().Format(time.RFC3339Nano)),
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	status := http.StatusCreated
	if res.Replayed {
		status = http.StatusOK
	}
	if s.metrics != nil && !res.Replayed {
		s.metrics.IncBookingCreated()
	}
	writeJSON(w, status, res)
}

func (s *Server) handleManageGet(w http.ResponseWriter, r *http.Request) {
	org, ok := s.publicOrg(w, r)
	if !ok {
		return
	}
	if s.availLimit != nil && !s.availLimit.Allow(r.Context(), "manage:"+s.clientIP(r)) {
		s.fail(w, r, apperr.RateLimited("too many requests"))
		return
	}
	b, err := s.sched.GetByToken(r.Context(), org.ID, r.PathValue("token"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) handleManageHistory(w http.ResponseWriter, r *http.Request) {
	org, ok := s.publicOrg(w, r)
	if !ok {
		return
	}
	if s.availLimit != nil && !s.availLimit.Allow(r.Context(), "manage:"+s.clientIP(r)) {
		s.fail(w, r, apperr.RateLimited("too many requests"))
		return
	}
	events, err := s.sched.HistoryByToken(r.Context(), org.ID, r.PathValue("token"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, events)
}

func (s *Server) handleManageICS(w http.ResponseWriter, r *http.Request) {
	org, ok := s.publicOrg(w, r)
	if !ok {
		return
	}
	if s.availLimit != nil && !s.availLimit.Allow(r.Context(), "manage:"+s.clientIP(r)) {
		s.fail(w, r, apperr.RateLimited("too many requests"))
		return
	}
	ics, err := s.sched.BookingICS(r.Context(), org.ID, r.PathValue("token"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="booking.ics"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(ics))
}

func (s *Server) handleManageCancel(w http.ResponseWriter, r *http.Request) {
	org, ok := s.publicOrg(w, r)
	if !ok {
		return
	}
	if s.availLimit != nil && !s.availLimit.Allow(r.Context(), "manage:"+s.clientIP(r)) {
		s.fail(w, r, apperr.RateLimited("too many requests"))
		return
	}
	reason, ok := s.optionalReason(w, r)
	if !ok {
		return
	}
	token := r.PathValue("token")
	bookingID, err := s.sched.BookingIDByToken(r.Context(), org.ID, token)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	b, err := s.sched.Cancel(r.Context(), scheduling.Actor{
		TokenRaw: token, OrgID: org.ID, RequestID: requestIDFrom(r.Context()), IP: s.clientIP(r),
	}, bookingID, reason)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) handleManageReschedule(w http.ResponseWriter, r *http.Request) {
	org, ok := s.publicOrg(w, r)
	if !ok {
		return
	}
	if s.availLimit != nil && !s.availLimit.Allow(r.Context(), "manage:"+s.clientIP(r)) {
		s.fail(w, r, apperr.RateLimited("too many requests"))
		return
	}
	key := r.Header.Get("Idempotency-Key")
	if key == "" || len(key) > 200 {
		s.fail(w, r, apperr.Invalid("Idempotency-Key header required"))
		return
	}
	in, ok := decodeJSON[struct {
		Start  string `json:"start"`
		Reason string `json:"reason"`
	}](w, r, s.log)
	if !ok {
		return
	}
	start, err := parseInstant(in.Start)
	if err != nil {
		s.fail(w, r, apperr.Invalid("start must be RFC3339"))
		return
	}
	token := r.PathValue("token")
	bookingID, err := s.sched.BookingIDByToken(r.Context(), org.ID, token)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	res, err := s.sched.Reschedule(r.Context(), scheduling.Actor{
		TokenRaw: token, OrgID: org.ID, RequestID: requestIDFrom(r.Context()), IP: s.clientIP(r),
		IdempotencyKey: key,
	}, bookingID, start, in.Reason)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
