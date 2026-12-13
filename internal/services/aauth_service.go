package services

import "notes_api/internal/models"

// RegisterInput adalah data yang dikirim calon user saat mendaftar.
type RegisterInput struct {
	Name            string `json:"name" binding:"required,max=100"`
	Email           string `json:"email" binding:"required,email,max=150"`
	Password        string `json:"password" binding:"required,min=8,max=72"`
	ConfirmPassword string `json:"confirm_password" binding:"required,eqfield=Password"`
	Phone           string `json:"phone" binding:"max=20"`
	Address         string `json:"address"`
}

type AuthService interface {
	Register(input RegisterInput) (*models.User, error)
	// Login akan ditambahkan di langkah berikutnya (JWT).
}

type authService struct {
	userService UserService
}

func NewAuthService(userService UserService) AuthService {
	return &authService{userService: userService}
}

// Register memakai ulang UserService.Create, jadi pengecekan email unik
// dan hashing password (bcrypt) otomatis ikut berjalan.
func (s *authService) Register(input RegisterInput) (*models.User, error) {
	return s.userService.Create(CreateUserInput{
		Name:     input.Name,
		Email:    input.Email,
		Password: input.Password,
		Phone:    input.Phone,
		Address:  input.Address,
	})
}