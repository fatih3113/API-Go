package database

import (
	"log"
	"strings"

	"notes_api/internal/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// SeedAdmin memastikan ada satu akun admin.
//   - Kalau email belum terdaftar: dibuat user baru dengan role admin.
//   - Kalau email sudah terdaftar: role-nya dinaikkan jadi admin (password tidak diubah).
//
// Kalau email/password kosong, seeding dilewati.
func SeedAdmin(db *gorm.DB, email, password string) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || password == "" {
		log.Println("seed admin dilewati (ADMIN_EMAIL / ADMIN_PASSWORD kosong)")
		return
	}

	var existing models.User
	err := db.Where("email = ?", email).First(&existing).Error
	if err == nil {
		if existing.Role != models.RoleAdmin {
			if err := db.Model(&existing).Update("role", models.RoleAdmin).Error; err != nil {
				log.Fatal("gagal menaikkan role admin: ", err)
			}
			log.Println("user " + email + " dinaikkan menjadi admin")
		}
		return
	}
	if err != gorm.ErrRecordNotFound {
		log.Fatal("gagal mengecek admin: ", err)
	}

	if len(password) < 8 {
		log.Fatal("ADMIN_PASSWORD minimal 8 karakter")
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal("gagal hash password admin: ", err)
	}

	admin := models.User{
		Name:     "Admin",
		Email:    email,
		Password: string(hashed),
		Role:     models.RoleAdmin,
	}
	if err := db.Create(&admin).Error; err != nil {
		log.Fatal("gagal membuat admin: ", err)
	}
	log.Println("akun admin dibuat: " + email)
}package database

import (
	"log"
	"strings"

	"notes_api/internal/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// SeedAdmin memastikan ada satu akun admin.
//   - Kalau email belum terdaftar: dibuat user baru dengan role admin.
//   - Kalau email sudah terdaftar: role-nya dinaikkan jadi admin (password tidak diubah).
//
// Kalau email/password kosong, seeding dilewati.
func SeedAdmin(db *gorm.DB, email, password string) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || password == "" {
		log.Println("seed admin dilewati (ADMIN_EMAIL / ADMIN_PASSWORD kosong)")
		return
	}

	var existing models.User
	err := db.Where("email = ?", email).First(&existing).Error
	if err == nil {
		if existing.Role != models.RoleAdmin {
			if err := db.Model(&existing).Update("role", models.RoleAdmin).Error; err != nil {
				log.Fatal("gagal menaikkan role admin: ", err)
			}
			log.Println("user " + email + " dinaikkan menjadi admin")
		}
		return
	}
	if err != gorm.ErrRecordNotFound {
		log.Fatal("gagal mengecek admin: ", err)
	}

	if len(password) < 8 {
		log.Fatal("ADMIN_PASSWORD minimal 8 karakter")
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal("gagal hash password admin: ", err)
	}

	admin := models.User{
		Name:     "Admin",
		Email:    email,
		Password: string(hashed),
		Role:     models.RoleAdmin,
	}
	if err := db.Create(&admin).Error; err != nil {
		log.Fatal("gagal membuat admin: ", err)
	}
	log.Println("akun admin dibuat: " + email)
}