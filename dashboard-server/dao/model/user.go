package model

import "time"

const TableNameUser = "user"

// User 考生账号。一个账号可以绑定 basic + advanced 两台容器。
type User struct {
	ID           int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Username     string    `gorm:"column:username;size:20;not null;uniqueIndex:uk_username" json:"username"`
	PasscodeHash string    `gorm:"column:passcode_hash;size:255;not null" json:"-"`
	CreatedAt    time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (*User) TableName() string { return TableNameUser }
