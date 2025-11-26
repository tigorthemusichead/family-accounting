package models

type User struct {
	Name  string    `json:"name"`
	Email string    `json:"email"`
	Pass  string    `json:"pass"`
	Role  *UserRole `json:"role"`
}

func NewUser(name, email, pass string, role *UserRole) *User {
	return &User{
		Name:  name,
		Email: email,
		Pass:  pass,
		Role:  role,
	}
}
