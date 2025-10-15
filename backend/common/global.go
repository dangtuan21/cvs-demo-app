package common

// Role represents user roles in the system
type Role string

const (
	// RolePatient represents a patient user
	RolePatient Role = "patient"
	// RolePhysician represents a physician/doctor user
	RolePhysician Role = "physician"
	// RoleAdmin represents an administrative user
	RoleAdmin Role = "admin"
)

// String converts Role to string
func (r Role) String() string {
	return string(r)
}

// IsValid checks if the role is valid
func (r Role) IsValid() bool {
	switch r {
	case RolePatient, RolePhysician, RoleAdmin:
		return true
	default:
		return false
	}
}
