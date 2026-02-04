package domain

import "time"

// Role reptresent user roles in the system
type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

type User struct {
	ID           int       `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	FullName     string    `json:"full_name"`
	Role         Role      `json:"role"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// IsAdmin checks if the user has admin role
func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

// CanAccessTodo checks if user can access a specific todo or not
func (u *User) CanAccessTodo(todoUserID int) bool {
	// Admin can access all the todo
	if u.IsAdmin() {
		return true
	}
	// Regular user only access their own todo
	return u.ID == todoUserID
}