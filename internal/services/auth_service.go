package services

import (
	"errors"

	"notes_api/internal/auth"
	"notes_api/internal/models"
	"notes_api/internal/repositories"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var ErrInvalidCredentials = errors.New("email atau password salah")

// dummyHash dipakai agar waktu respons login tetap mirip
// baik email-nya ada maupun tidak (mencegah user enumeration lewat timing).
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password"), bcrypt.DefaultCost)

// RegisterInput adalah data yang dikirim calon user saat mendaftar.
type RegisterInput struct {
	Name            string `json:"name" binding:"required,max=100"`
	Email           string `json:"email" binding:"required,email,max=150"`
	Password        string `json:"password" binding:"required,min=8,max=72"`
	ConfirmPassword string `json:"confirm_password" binding:"required,eqfield=Password"`
	Phone           string `json:"phone" binding:"max=20"`
	Address         string `json:"address"`
}

type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type LoginResult struct {
	AccessToken string       `json:"access_token"`
	TokenType   string       `json:"token_type"`
	ExpiresIn   int64        `json:"expires_in"` // dalam detik
	User        *models.User `json:"user"`
}

type AuthService interface {
	Register(input RegisterInput) (*models.User, error)
	Login(input LoginInput) (*LoginResult, error)
}

type authService struct {
	userRepo    repositories.UserRepository
	userService UserService
	tokens      *auth.TokenManager
}

func NewAuthService(
	userRepo repositories.UserRepository,
	userService UserService,
	tokens *auth.TokenManager,
) AuthService {
	return &authService{userRepo: userRepo, userService: userService, tokens: tokens}
}

// Register memakai ulang UserService.Create (cek email unik + hash bcrypt).
func (s *authService) Register(input RegisterInput) (*models.User, error) {
	return s.userService.Create(CreateUserInput{
		Name:     input.Name,
		Email:    input.Email,
		Password: input.Password,
		Phone:    input.Phone,
		Address:  input.Address,
	})
}

func (s *authService) Login(input LoginInput) (*LoginResult, error) {
	email := normalizeEmail(input.Email)

	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(input.Password))
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	token, err := s.tokens.Generate(user.ID, user.Role)
	if err != nil {
		return nil, err
	}

	return &LoginResult{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   int64(s.tokens.Expiry().Seconds()),
		User:        user,
	}, nil
}