package models

const (
	RoleUser  = "role:user"
	RoleAdmin = "role:admin"
)

type UserRole struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func NewUserRole(id int, name string, description string) *UserRole {
	return &UserRole{
		ID:          id,
		Name:        name,
		Description: description,
	}
}
