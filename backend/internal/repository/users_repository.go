package repository

import (
	"errors"
	"family-accounting/internal/config"
	"family-accounting/internal/models"
	"family-accounting/internal/utils"
)

type UsersRepository struct {
	conf  *config.Config
	users map[string]*models.User
}

type UsersRepositoryProvider interface {
	GetUserByEmail(email string) (*models.User, error)
}

func NewUsersRepository(conf *config.Config) (*UsersRepository, error) {
	users := make(map[string]*models.User)
	repo := &UsersRepository{
		conf:  conf,
		users: users,
	}
	adminUser, err := repo.getRootAdminUser()
	if err != nil {
		return nil, err
	}
	repo.users[adminUser.Email] = adminUser
	return repo, nil
}

func (r *UsersRepository) getRootAdminUser() (*models.User, error) {
	passwordHash, err := utils.HashPassword(r.conf.Auth.RootAdminPassword)
	if err != nil {
		return nil, err
	}
	adminUser := models.NewUser("Root Admin", r.conf.Auth.RootAdminEmail, passwordHash, nil)
	return adminUser, nil
}

func (r *UsersRepository) GetUserByEmail(email string) (*models.User, error) {
	if user, ok := r.users[email]; ok {
		return user, nil
	}
	return nil, errors.New("user not found")
}
