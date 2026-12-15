package services

import (
	"errors"
	"strings"

	"notes_api/internal/models"
	"notes_api/internal/repositories"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrUserNotFound     = errors.New("user tidak ditemukan")
	ErrEmailAlreadyUsed = errors.New("email sudah terdaftar")
)

// CreateUserInput dipakai untuk membuat user baru.
type CreateUserInput struct {
	Name     string `json:"name" binding:"required,max=100"`
	Email    string `json:"email" binding:"required,email,max=150"`
	Password string `json:"password" binding:"required,min=8,max=72"` // bcrypt maksimal 72 byte
	Phone    string `json:"phone" binding:"max=20"`
	Address  string `json:"address"`
}

// UpdateUserInput dipakai untuk mengubah user.
// Password opsional: kalau kosong, password lama tidak diubah.
type UpdateUserInput struct {
	Name     string `json:"name" binding:"required,max=100"`
	Email    string `json:"email" binding:"required,email,max=150"`
	Password string `json:"password" binding:"omitempty,min=8,max=72"`
	Phone    string `json:"phone" binding:"max=20"`
	Address  string `json:"address"`
}

type UserService interface {
	Create(input CreateUserInput) (*models.User, error)
	GetAll() ([]models.User, error)
	GetByID(id uint) (*models.User, error)
	Update(id uint, input UpdateUserInput) (*models.User, error)
	Delete(id uint) error
}

type userService struct {
	repo repositories.UserRepository
}

func NewUserService(repo repositories.UserRepository) UserService {
	return &userService{repo: repo}
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ensureEmailAvailable memastikan email belum dipakai user lain.
// excludeID diisi saat update, supaya user tidak dianggap bentrok dengan dirinya sendiri.
func (s *userService) ensureEmailAvailable(email string, excludeID uint) error {
	existing, err := s.repo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	if existing.ID != excludeID {
		return ErrEmailAlreadyUsed
	}
	return nil
}

func hashPassword(plain string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

func (s *userService) Create(input CreateUserInput) (*models.User, error) {
	email := normalizeEmail(input.Email)
	if err := s.ensureEmailAvailable(email, 0); err != nil {
		return nil, err
	}

	hashed, err := hashPassword(input.Password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Name:     strings.TrimSpace(input.Name),
		Email:    email,
		Password: hashed,
		Phone:    input.Phone,
		Address:  input.Address,
		Role:     models.RoleCustomer, // user baru selalu customer, role tidak boleh dari input
	}
	if err := s.repo.Create(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *userService) GetAll() ([]models.User, error) {
	return s.repo.FindAll()
}

func (s *userService) GetByID(id uint) (*models.User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}

func (s *userService) Update(id uint, input UpdateUserInput) (*models.User, error) {
	user, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	email := normalizeEmail(input.Email)
	if err := s.ensureEmailAvailable(email, id); err != nil {
		return nil, err
	}

	user.Name = strings.TrimSpace(input.Name)
	user.Email = email
	user.Phone = input.Phone
	user.Address = input.Address

	if input.Password != "" {
		hashed, err := hashPassword(input.Password)
		if err != nil {
			return nil, err
		}
		user.Password = hashed
	}

	if err := s.repo.Update(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *userService) Delete(id uint) error {
	if _, err := s.GetByID(id); err != nil {
		return err
	}
	return s.repo.Delete(id)
}