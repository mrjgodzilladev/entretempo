// Package authz defines roles, principals and the permission matrix.
package authz

// Role is a fixed MVP role.
type Role string

const (
	RoleAdmin        Role = "admin"
	RoleProfessional Role = "professional"
	RoleReception    Role = "reception"
)

// Principal is the authenticated actor of a request.
type Principal struct {
	UserID         int64
	OrganizationID int64
	Role           Role
	ProviderID     *int64
	SessionID      int64
}

// Action is a protected operation.
type Action string

const (
	ActionBookingRead        Action = "booking:read"
	ActionBookingCreate      Action = "booking:create"
	ActionBookingReschedule  Action = "booking:reschedule"
	ActionBookingCancel      Action = "booking:cancel"
	ActionBookingComplete    Action = "booking:complete"
	ActionBlockCreate        Action = "block:create"
	ActionAvailabilityManage Action = "availability:manage"
	ActionServiceManage      Action = "service:manage"
	ActionProviderManage     Action = "provider:manage"
	ActionTeamManage         Action = "team:manage"
	ActionSettingsManage     Action = "settings:manage"
	ActionCustomerRead       Action = "customer:read"
	ActionAuditRead          Action = "audit:read"
	ActionExport             Action = "export"
)

var matrix = map[Role]map[Action]bool{
	RoleAdmin: {
		ActionBookingRead: true, ActionBookingCreate: true, ActionBookingReschedule: true,
		ActionBookingCancel: true, ActionBookingComplete: true, ActionBlockCreate: true,
		ActionAvailabilityManage: true, ActionServiceManage: true, ActionProviderManage: true, ActionTeamManage: true,
		ActionSettingsManage: true, ActionCustomerRead: true, ActionAuditRead: true, ActionExport: true,
	},
	RoleProfessional: {
		ActionBookingRead: true, ActionBookingCreate: true, ActionBookingReschedule: true,
		ActionBookingCancel: true, ActionBookingComplete: true, ActionBlockCreate: true,
		ActionAvailabilityManage: true, ActionCustomerRead: true,
	},
	RoleReception: {
		ActionBookingRead: true, ActionBookingCreate: true, ActionBookingReschedule: true,
		ActionBookingCancel: true, ActionCustomerRead: true,
	},
}

// Can reports whether the principal's role allows the action.
func (p Principal) Can(a Action) bool {
	allowed, ok := matrix[p.Role][a]
	return ok && allowed
}

// CanAccessProvider reports whether the principal may act on a provider's agenda.
func (p Principal) CanAccessProvider(providerID int64) bool {
	switch p.Role {
	case RoleAdmin, RoleReception:
		return true
	case RoleProfessional:
		return p.ProviderID != nil && *p.ProviderID == providerID
	default:
		return false
	}
}
