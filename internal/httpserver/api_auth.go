package httpserver

import (
	"net/http"

	"appointmenthub.local/app/internal/apperr"
	"appointmenthub.local/app/internal/authz"
)

func (s *Server) registerAuthRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/auth/login", s.handleLogin)
	mux.HandleFunc("POST /api/v1/auth/mfa/verify", s.handleMFAVerify)
	mux.Handle("GET /api/v1/auth/mfa", s.requireSession(http.HandlerFunc(s.handleMFAStatus)))
	mux.Handle("POST /api/v1/auth/mfa/enroll", s.requireSession(s.csrf(http.HandlerFunc(s.handleMFAEnroll))))
	mux.Handle("POST /api/v1/auth/mfa/activate", s.requireSession(s.csrf(http.HandlerFunc(s.handleMFAActivate))))
	mux.Handle("POST /api/v1/auth/mfa/disable", s.requireSession(s.csrf(http.HandlerFunc(s.handleMFADisable))))
	mux.Handle("POST /api/v1/auth/mfa/recovery-codes", s.requireSession(s.csrf(http.HandlerFunc(s.handleMFARecoveryCodes))))
	mux.Handle("POST /api/v1/auth/logout", s.requireSession(s.csrf(http.HandlerFunc(s.handleLogout))))
	mux.Handle("GET /api/v1/auth/me", s.requireSession(http.HandlerFunc(s.handleMe)))
	mux.Handle("POST /api/v1/auth/password/change", s.requireSession(s.csrf(http.HandlerFunc(s.handleChangePassword))))
	mux.HandleFunc("POST /api/v1/auth/password/reset/request", s.handleResetRequest)
	mux.HandleFunc("POST /api/v1/auth/password/reset/confirm", s.handleResetConfirm)

	mux.Handle("POST /api/v1/admin/users",
		s.requireSession(s.csrf(s.requirePermission(authz.ActionTeamManage, http.HandlerFunc(s.handleCreateUser)))))
	mux.Handle("PATCH /api/v1/admin/users/{id}/role",
		s.requireSession(s.csrf(s.requirePermission(authz.ActionTeamManage, http.HandlerFunc(s.handleUpdateRole)))))
	mux.Handle("PATCH /api/v1/admin/users/{id}/status",
		s.requireSession(s.csrf(s.requirePermission(authz.ActionTeamManage, http.HandlerFunc(s.handleUpdateStatus)))))
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeJSON[struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}](w, r, s.log)
	if !ok {
		return
	}
	res, err := s.auth.Login(r.Context(), in.Email, in.Password, s.clientIP(r), r.UserAgent())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if res.MFARequired {
		writeJSON(w, http.StatusOK, map[string]any{
			"mfa_required": true,
			"challenge":    res.MFAChallenge,
		})
		return
	}
	s.setAuthCookies(w, res)
	writeJSON(w, http.StatusOK, map[string]any{
		"user_id":         res.Session.UserID,
		"organization_id": res.Session.OrganizationID,
		"role":            res.Session.Role,
	})
}

func (s *Server) handleMFAVerify(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeJSON[struct {
		Challenge string `json:"challenge"`
		Code      string `json:"code"`
	}](w, r, s.log)
	if !ok {
		return
	}
	res, err := s.auth.VerifyMFA(r.Context(), in.Challenge, in.Code, s.clientIP(r), r.UserAgent())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.setAuthCookies(w, res)
	writeJSON(w, http.StatusOK, map[string]any{
		"user_id":         res.Session.UserID,
		"organization_id": res.Session.OrganizationID,
		"role":            res.Session.Role,
	})
}

func (s *Server) handleMFAStatus(w http.ResponseWriter, r *http.Request) {
	enabled, remaining, err := s.auth.MFAStatus(r.Context(), sessionFrom(r.Context()))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"enabled":                  enabled,
		"recovery_codes_remaining": remaining,
	})
}

func (s *Server) handleMFAEnroll(w http.ResponseWriter, r *http.Request) {
	secret, uri, err := s.auth.EnrollMFA(r.Context(), sessionFrom(r.Context()))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"secret": secret, "otpauth_url": uri})
}

func (s *Server) handleMFAActivate(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeJSON[struct {
		Code string `json:"code"`
	}](w, r, s.log)
	if !ok {
		return
	}
	codes, err := s.auth.ActivateMFA(r.Context(), sessionFrom(r.Context()), in.Code)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"recovery_codes": codes})
}

func (s *Server) handleMFADisable(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeJSON[struct {
		Password string `json:"password"`
		Code     string `json:"code"`
	}](w, r, s.log)
	if !ok {
		return
	}
	if err := s.auth.DisableMFA(r.Context(), sessionFrom(r.Context()), in.Password, in.Code); err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeNoContent(w)
}

func (s *Server) handleMFARecoveryCodes(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeJSON[struct {
		Password string `json:"password"`
		Code     string `json:"code"`
	}](w, r, s.log)
	if !ok {
		return
	}
	codes, err := s.auth.RegenerateRecoveryCodes(r.Context(), sessionFrom(r.Context()), in.Password, in.Code)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"recovery_codes": codes})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(sessionCookie)
	if err == nil {
		_ = s.auth.Logout(r.Context(), cookie.Value)
	}
	s.clearAuthCookies(w)
	s.writeNoContent(w)
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{
		"user_id":         sess.UserID,
		"organization_id": sess.OrganizationID,
		"role":            sess.Role,
		"email":           sess.Email,
		"provider_id":     sess.ProviderID,
	})
}

func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeJSON[struct {
		Current string `json:"current_password"`
		Next    string `json:"new_password"`
	}](w, r, s.log)
	if !ok {
		return
	}
	if err := s.auth.ChangePassword(r.Context(), sessionFrom(r.Context()), in.Current, in.Next); err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeNoContent(w)
}

func (s *Server) handleResetRequest(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeJSON[struct {
		Email string `json:"email"`
	}](w, r, s.log)
	if !ok {
		return
	}
	if err := s.auth.RequestPasswordReset(r.Context(), in.Email, s.clientIP(r)); err != nil {
		s.fail(w, r, err)
		return
	}
	// Always the same response: no account enumeration.
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "if the account exists, a reset link was issued"})
}

func (s *Server) handleResetConfirm(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeJSON[struct {
		Token string `json:"token"`
		Next  string `json:"new_password"`
	}](w, r, s.log)
	if !ok {
		return
	}
	if err := s.auth.ConfirmPasswordReset(r.Context(), in.Token, in.Next); err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeNoContent(w)
}

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeJSON[struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}](w, r, s.log)
	if !ok {
		return
	}
	id, err := s.auth.CreateUser(r.Context(), sessionFrom(r.Context()), in.Email, in.Password, in.Role)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (s *Server) handleUpdateRole(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		s.fail(w, r, apperr.Invalid("invalid id"))
		return
	}
	in, ok := decodeJSON[struct {
		Role string `json:"role"`
	}](w, r, s.log)
	if !ok {
		return
	}
	if err := s.auth.UpdateRole(r.Context(), sessionFrom(r.Context()), id, in.Role); err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeNoContent(w)
}

func (s *Server) handleUpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		s.fail(w, r, apperr.Invalid("invalid id"))
		return
	}
	in, ok := decodeJSON[struct {
		Status string `json:"status"`
	}](w, r, s.log)
	if !ok {
		return
	}
	if err := s.auth.SetStatus(r.Context(), sessionFrom(r.Context()), id, in.Status); err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeNoContent(w)
}
