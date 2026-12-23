package httpserver

import (
	"net/http"
	"strconv"
	"time"

	"appointmenthub.local/app/internal/apperr"
	"appointmenthub.local/app/internal/authz"
	"appointmenthub.local/app/internal/scheduling"
)

func (s *Server) registerAdminRoutes(mux *http.ServeMux) {
	route := func(pattern string, action authz.Action, unsafe bool, fn http.HandlerFunc) {
		var h http.Handler = fn
		h = s.requirePermission(action, h)
		if unsafe {
			h = s.csrf(h)
		}
		h = s.requireSession(h)
		mux.Handle(pattern, h)
	}

	route("GET /api/v1/admin/professionals", authz.ActionBookingRead, false, s.handleListProfessionals)
	route("POST /api/v1/admin/professionals", authz.ActionProviderManage, true, s.handleCreateProfessional)
	route("PATCH /api/v1/admin/professionals/{id}", authz.ActionProviderManage, true, s.handleUpdateProfessional)
	route("GET /api/v1/admin/services", authz.ActionBookingRead, false, s.handleListServices)
	route("POST /api/v1/admin/services", authz.ActionServiceManage, true, s.handleCreateService)
	route("PATCH /api/v1/admin/services/{id}", authz.ActionServiceManage, true, s.handleUpdateService)
	route("POST /api/v1/admin/service-providers", authz.ActionServiceManage, true, s.handleAssignService)
	route("GET /api/v1/admin/resources", authz.ActionBookingRead, false, s.handleListResources)
	route("POST /api/v1/admin/resources", authz.ActionServiceManage, true, s.handleCreateResource)
	route("PATCH /api/v1/admin/resources/{id}", authz.ActionServiceManage, true, s.handleUpdateResource)
	route("POST /api/v1/admin/service-resources", authz.ActionServiceManage, true, s.handleAssignServiceResource)
	route("GET /api/v1/admin/availability-rules", authz.ActionAvailabilityManage, false, s.handleListRules)
	route("POST /api/v1/admin/availability-rules", authz.ActionAvailabilityManage, true, s.handleCreateRule)
	route("POST /api/v1/admin/availability-exceptions", authz.ActionAvailabilityManage, true, s.handleCreateException)
	route("POST /api/v1/admin/blocks", authz.ActionBlockCreate, true, s.handleCreateBlock)
	route("GET /api/v1/admin/bookings", authz.ActionBookingRead, false, s.handleListBookings)
	route("POST /api/v1/admin/bookings", authz.ActionBookingCreate, true, s.handleCreateBookingAdmin)
	route("GET /api/v1/admin/bookings/{id}", authz.ActionBookingRead, false, s.handleGetBooking)
	route("GET /api/v1/admin/bookings/{id}/history", authz.ActionBookingRead, false, s.handleBookingHistory)
	route("POST /api/v1/admin/bookings/{id}/cancel", authz.ActionBookingCancel, true, s.handleCancelBooking)
	route("POST /api/v1/admin/bookings/{id}/reschedule", authz.ActionBookingReschedule, true, s.handleRescheduleBooking)
	route("POST /api/v1/admin/bookings/{id}/transfer", authz.ActionBookingReschedule, true, s.handleTransferBooking)
	route("POST /api/v1/admin/bookings/{id}/complete", authz.ActionBookingComplete, true, s.handleCompleteBooking)
	route("POST /api/v1/admin/bookings/{id}/no-show", authz.ActionBookingComplete, true, s.handleNoShowBooking)
	route("GET /api/v1/admin/customers", authz.ActionCustomerRead, false, s.handleSearchCustomers)
	route("GET /api/v1/admin/diagnostics", authz.ActionSettingsManage, false, s.handleDiagnostics)
	route("GET /api/v1/admin/settings", authz.ActionSettingsManage, false, s.handleGetSettings)
	route("PATCH /api/v1/admin/settings", authz.ActionSettingsManage, true, s.handleUpdateSettings)
	route("GET /api/v1/admin/availability", authz.ActionBookingRead, false, s.handleAdminAvailability)
	route("POST /api/v1/admin/recurrence/preview", authz.ActionBookingRead, true, s.handleRecurrencePreview)
}

func (s *Server) principal(r *http.Request) *authz.Principal {
	return principalFrom(sessionFrom(r.Context()))
}

func (s *Server) actor(r *http.Request) scheduling.Actor {
	p := s.principal(r)
	return scheduling.Actor{
		Principal: p, OrgID: p.OrganizationID,
		RequestID: requestIDFrom(r.Context()), IP: s.clientIP(r),
	}
}

func (s *Server) handleListProfessionals(w http.ResponseWriter, r *http.Request) {
	list, err := s.sched.ListProfessionals(r.Context(), s.principal(r))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleCreateProfessional(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeJSON[struct {
		DisplayName string `json:"display_name"`
		Timezone    string `json:"timezone"`
		UserID      *int64 `json:"user_id"`
	}](w, r, s.log)
	if !ok {
		return
	}
	v, err := s.sched.CreateProfessional(r.Context(), s.principal(r), in.DisplayName, in.Timezone, in.UserID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

func (s *Server) handleUpdateProfessional(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		s.fail(w, r, apperr.Invalid("invalid id"))
		return
	}
	in, ok := decodeJSON[scheduling.ProfessionalPatch](w, r, s.log)
	if !ok {
		return
	}
	v, err := s.sched.UpdateProfessional(r.Context(), s.principal(r), id, in)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) handleListServices(w http.ResponseWriter, r *http.Request) {
	list, err := s.sched.ListServices(r.Context(), s.principal(r))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleCreateService(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeJSON[struct {
		Name         string `json:"name"`
		Duration     int    `json:"duration_minutes"`
		BufferBefore int    `json:"buffer_before_minutes"`
		BufferAfter  int    `json:"buffer_after_minutes"`
	}](w, r, s.log)
	if !ok {
		return
	}
	v, err := s.sched.CreateService(r.Context(), s.principal(r), in.Name, in.Duration, in.BufferBefore, in.BufferAfter)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

func (s *Server) handleUpdateService(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		s.fail(w, r, apperr.Invalid("invalid id"))
		return
	}
	in, ok := decodeJSON[scheduling.ServicePatch](w, r, s.log)
	if !ok {
		return
	}
	v, err := s.sched.UpdateService(r.Context(), s.principal(r), id, in)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) handleAssignService(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeJSON[struct {
		ServiceID  int64 `json:"service_id"`
		ProviderID int64 `json:"provider_id"`
	}](w, r, s.log)
	if !ok {
		return
	}
	if err := s.sched.AssignServiceProvider(r.Context(), s.principal(r), in.ServiceID, in.ProviderID); err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeNoContent(w)
}

func (s *Server) handleListResources(w http.ResponseWriter, r *http.Request) {
	list, err := s.sched.ListResources(r.Context(), s.principal(r))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleCreateResource(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeJSON[struct {
		Name string `json:"name"`
		Kind string `json:"kind"`
	}](w, r, s.log)
	if !ok {
		return
	}
	v, err := s.sched.CreateResource(r.Context(), s.principal(r), in.Name, in.Kind)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

func (s *Server) handleUpdateResource(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		s.fail(w, r, apperr.Invalid("invalid id"))
		return
	}
	in, ok := decodeJSON[scheduling.ResourcePatch](w, r, s.log)
	if !ok {
		return
	}
	v, err := s.sched.UpdateResource(r.Context(), s.principal(r), id, in)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) handleAssignServiceResource(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeJSON[struct {
		ServiceID  int64 `json:"service_id"`
		ResourceID int64 `json:"resource_id"`
	}](w, r, s.log)
	if !ok {
		return
	}
	if err := s.sched.AssignServiceResource(r.Context(), s.principal(r), in.ServiceID, in.ResourceID); err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeNoContent(w)
}

func (s *Server) handleListRules(w http.ResponseWriter, r *http.Request) {
	providerID, ok := queryInt(r, "provider_id")
	if !ok {
		s.fail(w, r, apperr.Invalid("provider_id required"))
		return
	}
	list, err := s.sched.ListRules(r.Context(), s.principal(r), providerID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleCreateRule(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeJSON[struct {
		ProviderID int64  `json:"provider_id"`
		Weekday    int    `json:"weekday"`
		StartLocal string `json:"start_local"`
		EndLocal   string `json:"end_local"`
	}](w, r, s.log)
	if !ok {
		return
	}
	v, err := s.sched.CreateRule(r.Context(), s.principal(r), in.ProviderID, in.Weekday, in.StartLocal, in.EndLocal)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

func (s *Server) handleCreateException(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeJSON[struct {
		ProviderID int64   `json:"provider_id"`
		Date       string  `json:"date"`
		Kind       string  `json:"kind"`
		StartLocal *string `json:"start_local"`
		EndLocal   *string `json:"end_local"`
		Reason     string  `json:"reason"`
	}](w, r, s.log)
	if !ok {
		return
	}
	date, err := parseDate(in.Date)
	if err != nil {
		s.fail(w, r, apperr.Invalid("date must be YYYY-MM-DD"))
		return
	}
	if err := s.sched.CreateException(r.Context(), s.principal(r), in.ProviderID, date, in.Kind, in.StartLocal, in.EndLocal, in.Reason); err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeNoContent(w)
}

func (s *Server) handleCreateBlock(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeJSON[struct {
		ProviderID *int64 `json:"provider_id"`
		Start      string `json:"start"`
		End        string `json:"end"`
		Reason     string `json:"reason"`
	}](w, r, s.log)
	if !ok {
		return
	}
	start, err1 := parseInstant(in.Start)
	end, err2 := parseInstant(in.End)
	if err1 != nil || err2 != nil || !end.After(start) {
		s.fail(w, r, apperr.Invalid("start and end must be RFC3339 and end > start"))
		return
	}
	p := s.principal(r)
	if in.ProviderID == nil {
		n, err := s.sched.CreateGlobalBlock(r.Context(), p, start, end, in.Reason)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"blocked_providers": n})
		return
	}
	if !p.CanAccessProvider(*in.ProviderID) {
		s.fail(w, r, scheduling.ErrForbidden)
		return
	}
	b, err := s.sched.CreateBlock(r.Context(), p, *in.ProviderID, start, end, in.Reason)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, b)
}

func (s *Server) handleListBookings(w http.ResponseWriter, r *http.Request) {
	from := time.Now().Add(-time.Hour)
	to := from.Add(7 * 24 * time.Hour)
	if raw := r.URL.Query().Get("from"); raw != "" {
		v, err := parseInstant(raw)
		if err != nil {
			s.fail(w, r, apperr.Invalid("from must be RFC3339"))
			return
		}
		from = v
	}
	if raw := r.URL.Query().Get("to"); raw != "" {
		v, err := parseInstant(raw)
		if err != nil {
			s.fail(w, r, apperr.Invalid("to must be RFC3339"))
			return
		}
		to = v
	}
	var providerFilter *int64
	if id, ok := queryInt(r, "provider_id"); ok {
		providerFilter = &id
	}
	limit, offset := 0, 0
	if raw := r.URL.Query().Get("limit"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			s.fail(w, r, apperr.Invalid("limit must be an integer"))
			return
		}
		limit = v
	}
	if raw := r.URL.Query().Get("offset"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			s.fail(w, r, apperr.Invalid("offset must be an integer"))
			return
		}
		offset = v
	}
	list, err := s.sched.ListBookings(r.Context(), s.principal(r), scheduling.BookingListOptions{
		From: from, To: to, ProviderID: providerFilter,
		Status: r.URL.Query().Get("status"), Limit: limit, Offset: offset,
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleGetBooking(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		s.fail(w, r, apperr.Invalid("invalid id"))
		return
	}
	v, err := s.sched.GetBooking(r.Context(), s.principal(r), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) handleBookingHistory(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		s.fail(w, r, apperr.Invalid("invalid id"))
		return
	}
	events, err := s.sched.History(r.Context(), s.principal(r), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, events)
}

func (s *Server) handleCompleteBooking(w http.ResponseWriter, r *http.Request) {
	s.closeBooking(w, r, false)
}

func (s *Server) handleNoShowBooking(w http.ResponseWriter, r *http.Request) {
	s.closeBooking(w, r, true)
}

func (s *Server) closeBooking(w http.ResponseWriter, r *http.Request, noShow bool) {
	id, ok := pathID(r, "id")
	if !ok {
		s.fail(w, r, apperr.Invalid("invalid id"))
		return
	}
	reason, ok := s.optionalReason(w, r)
	if !ok {
		return
	}
	var (
		b   *scheduling.Booking
		err error
	)
	if noShow {
		b, err = s.sched.NoShow(r.Context(), s.principal(r), id, reason)
	} else {
		b, err = s.sched.Complete(r.Context(), s.principal(r), id, reason)
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) handleCreateBookingAdmin(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		s.fail(w, r, apperr.Invalid("Idempotency-Key header required"))
		return
	}
	in, ok := decodeJSON[struct {
		ProviderID    int64  `json:"provider_id"`
		ServiceID     int64  `json:"service_id"`
		Start         string `json:"start"`
		CustomerName  string `json:"customer_name"`
		CustomerEmail string `json:"customer_email"`
		CustomerPhone string `json:"customer_phone"`
		Notes         string `json:"notes"`
	}](w, r, s.log)
	if !ok {
		return
	}
	p := s.principal(r)
	if !p.CanAccessProvider(in.ProviderID) {
		s.fail(w, r, scheduling.ErrForbidden)
		return
	}
	start, err := parseInstant(in.Start)
	if err != nil {
		s.fail(w, r, apperr.Invalid("start must be RFC3339"))
		return
	}
	source := "admin"
	if p.Role == authz.RoleReception {
		source = "reception"
	}
	res, err := s.sched.Create(r.Context(), scheduling.CreateInput{
		OrgID: p.OrganizationID, ProviderID: in.ProviderID, ServiceID: in.ServiceID, Start: start,
		CustomerName: in.CustomerName, CustomerEmail: in.CustomerEmail, CustomerPhone: in.CustomerPhone,
		Notes: in.Notes, Source: source, CreatedBy: &p.UserID,
		Role: string(p.Role), ProviderScope: p.ProviderID, IdempotencyKey: key,
		RequestHash: requestHash("admin", in.CustomerEmail, in.CustomerName, in.Notes,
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

func (s *Server) handleCancelBooking(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		s.fail(w, r, apperr.Invalid("invalid id"))
		return
	}
	reason, ok := s.optionalReason(w, r)
	if !ok {
		return
	}
	b, err := s.sched.Cancel(r.Context(), s.actor(r), id, reason)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) handleRescheduleBooking(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		s.fail(w, r, apperr.Invalid("invalid id"))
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
	actor := s.actor(r)
	actor.IdempotencyKey = r.Header.Get("Idempotency-Key")
	res, err := s.sched.Reschedule(r.Context(), actor, id, start, in.Reason)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleTransferBooking(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		s.fail(w, r, apperr.Invalid("invalid id"))
		return
	}
	in, ok := decodeJSON[struct {
		ProviderID int64  `json:"provider_id"`
		Reason     string `json:"reason"`
	}](w, r, s.log)
	if !ok {
		return
	}
	b, err := s.sched.Transfer(r.Context(), s.principal(r), id, in.ProviderID, in.Reason)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) handleSearchCustomers(w http.ResponseWriter, r *http.Request) {
	limit, offset := 0, 0
	if raw := r.URL.Query().Get("limit"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			s.fail(w, r, apperr.Invalid("limit must be an integer"))
			return
		}
		limit = v
	}
	if raw := r.URL.Query().Get("offset"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			s.fail(w, r, apperr.Invalid("offset must be an integer"))
			return
		}
		offset = v
	}
	list, err := s.sched.SearchCustomers(r.Context(), s.principal(r), r.URL.Query().Get("q"), limit, offset)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleDiagnostics(w http.ResponseWriter, r *http.Request) {
	d, err := s.sched.Diagnostics(r.Context(), s.principal(r))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	v, err := s.sched.Settings(r.Context(), s.principal(r))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) handleUpdateSettings(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeJSON[scheduling.SettingsPatch](w, r, s.log)
	if !ok {
		return
	}
	v, err := s.sched.UpdateSettings(r.Context(), s.principal(r), in)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) handleRecurrencePreview(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeJSON[struct {
		RRule      string `json:"rrule"`
		StartLocal string `json:"start_local"`
		Timezone   string `json:"timezone"`
	}](w, r, s.log)
	if !ok {
		return
	}
	out, err := s.sched.RecurrencePreview(r.Context(), s.principal(r), in.RRule, in.StartLocal, in.Timezone)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleAdminAvailability(w http.ResponseWriter, r *http.Request) {
	providerID, ok1 := queryInt(r, "provider_id")
	serviceID, ok2 := queryInt(r, "service_id")
	from, err1 := parseDate(r.URL.Query().Get("from"))
	to, err2 := parseDate(r.URL.Query().Get("to"))
	if !ok1 || !ok2 || err1 != nil || err2 != nil {
		s.fail(w, r, apperr.Invalid("provider_id, service_id, from and to (YYYY-MM-DD) are required"))
		return
	}
	slots, err := s.sched.AdminAvailability(r.Context(), s.principal(r), providerID, serviceID, from, to)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := make([]slotDTO, 0, len(slots))
	for _, sl := range slots {
		out = append(out, slotDTO{Start: sl.Start.UTC(), End: sl.End.UTC()})
	}
	writeJSON(w, http.StatusOK, map[string]any{"slots": out})
}
