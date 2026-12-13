package repositories

import (
	"notes_api/internal/models"

	"gorm.io/gorm"
)


// buat interface
type UserRepository interface {
	Create(user *models.User) error
	FindAll() ([]models.User, error)
	FindByID(id uint) (*models.User, error)
	FindByEmail(email string) (*models.User, error) // <-- TAMBAHKAN
	Update(user *models.User) error
	Delete(id uint) error
}


type userRepository struct{

	db *gorm.DB

}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}


//create
func (r *userRepository) Create(user *models.User) error {
	return r.db.Create(user).Error
}


// Get all
func (r *userRepository) FindAll() ([]models.User, error) {
	var user []models.User
	err := r.db.Order("id ASC").Find(&user).Error
	return user, err
}

//get ById
func (r *userRepository) FindByID(id uint) (*models.User, error) {
	var user models.User
	if err := r.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}


// <-- TAMBAHKAN SELURUH FUNGSI INI
func (r *userRepository) FindByEmail(email string) (*models.User, error) {
	var user models.User
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

//update
func (r *userRepository) Update(user *models.User) error {
	return r.db.Save(user).Error
}


// delete
func (r *userRepository) Delete(id uint) error {
	return r.db.Delete(&models.User{}, id).Error
}