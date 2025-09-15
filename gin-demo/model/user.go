package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name     string `json:"name" gorm:"column:name;not null;comment:用户名"`
	Password string `json:"password" gorm:"column:password;not null;comment:密码"`
}

func (u User) GetAll() *[]User {
	var user []User
	DB.Raw("select * from user").Scan(&user)
	// DB.Find(&user)
	return &user
}

func (u User) GetById(id int) *User {
	var user User
	DB.Raw("select * from user where id = ?", id).Scan(&user)
	return &user
}

func (u *User) Update() *User {
	var user User
	DB.Raw("update user set name = ?, password = ?, updated_at = ? where id = ?", u.Name, u.Password, time.Now(), u.ID).Scan(&user)
	return &user
}
