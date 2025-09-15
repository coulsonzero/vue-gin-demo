package model

import "time"

type BaseModel struct {
	ID        int       `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	CreatedAt time.Time `gorm:"column:created_at;type:datetime" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;type:datetime" json:"updated_at"`
	DeletedAt time.Time `gorm:"index;type:datetime" json:"-"`
}
