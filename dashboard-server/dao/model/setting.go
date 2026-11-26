package model

import "time"

const TableNameSetting = "setting"

// Setting 运行期可动态修改的配置（容器资源、上限等）。
type Setting struct {
	K         string    `gorm:"column:k;primaryKey;size:64" json:"k"`
	V         string    `gorm:"column:v;size:255;not null" json:"v"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (*Setting) TableName() string { return TableNameSetting }
