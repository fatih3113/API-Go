package models

import "time"

type User struct{
	Id				uint
	Nama			string
	Email			string
	nomor			uint
	Alamat			string
	CreatedAt		time.Time
	UpdatedAt		time.Time

}