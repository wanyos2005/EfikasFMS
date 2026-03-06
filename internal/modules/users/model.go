package users

import "time"

// ─── Role constants ───────────────────────────────────────────────────────────

type Role string

const (
	RoleSuperAdmin     Role = "super_admin"
	RoleOrgAdmin       Role = "org_admin"
	RoleBranchManager  Role = "branch_manager"
	RoleStationManager Role = "station_manager"
	RoleCashier        Role = "cashier"
	RoleAuditor        Role = "auditor"
)

// IsManagerRole returns true for roles that use password-based login.
// Cashiers use PIN-based login instead.
func IsManagerRole(r Role) bool {
	switch r {
	case RoleSuperAdmin, RoleOrgAdmin, RoleBranchManager, RoleStationManager, RoleAuditor:
		return true
	}
	return false
}

// IsValid returns true if r is one of the defined system roles.
func (r Role) IsValid() bool {
	switch r {
	case RoleSuperAdmin, RoleOrgAdmin, RoleBranchManager, RoleStationManager, RoleCashier, RoleAuditor:
		return true
	}
	return false
}

// ─── Domain model ─────────────────────────────────────────────────────────────

// User is returned in API responses. Credential hashes are never included.
type User struct {
	ID                   string     `json:"id"`
	EmployeeID           *string    `json:"employee_id,omitempty"`
	Name                 string     `json:"name"`
	Email                *string    `json:"email,omitempty"`
	Phone                *string    `json:"phone,omitempty"`
	Role                 Role       `json:"role"`
	ScopeID              *string    `json:"scope_id,omitempty"`
	MustChangeCredential bool       `json:"must_change_credential"`
	IsActive             bool       `json:"is_active"`
	LockedAt             *time.Time `json:"locked_at,omitempty"`
	LastLoginAt          *time.Time `json:"last_login_at,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
	Stations             []string   `json:"stations,omitempty"` // assigned station IDs
}

// ─── Request bodies ───────────────────────────────────────────────────────────

type CreateUserReq struct {
	EmployeeID *string  `json:"employee_id"`
	Name       string   `json:"name"`
	Email      *string  `json:"email"`
	Phone      *string  `json:"phone"`
	Role       Role     `json:"role"`
	ScopeID    *string  `json:"scope_id"`  // required for branch_manager/station_manager
	Password   *string  `json:"password"`  // required for manager roles
	PIN        *string  `json:"pin"`       // required for cashier role
	Stations   []string `json:"stations"`  // required for cashier role
}

type UpdateUserReq struct {
	Name     *string  `json:"name"`
	Email    *string  `json:"email"`
	Phone    *string  `json:"phone"`
	ScopeID  *string  `json:"scope_id"`
	IsActive *bool    `json:"is_active"`
	Stations []string `json:"stations"` // replaces all assignments when provided
}

type ChangePasswordReq struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

type ChangePINReq struct {
	OldPIN string `json:"old_pin"`
	NewPIN string `json:"new_pin"`
}

// ─── Auth request / response bodies ──────────────────────────────────────────

type LoginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type PINLoginReq struct {
	EmployeeID string `json:"employee_id"`
	PIN        string `json:"pin"`
	StationID  string `json:"station_id"` // cashier declares which station they're opening
}

type LoginResponse struct {
	Token     string `json:"token"`
	ExpiresIn int    `json:"expires_in"` // seconds
	User      User   `json:"user"`
}
