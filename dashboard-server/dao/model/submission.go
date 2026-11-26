package model

import "time"

const TableNameSubmission = "submission"

// Submission 一次成功判题记录。unique(user_id, question_id) 保证不会重复得分。
type Submission struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserID      int64     `gorm:"column:user_id;not null;uniqueIndex:uk_user_question" json:"user_id"`
	QuestionID  int64     `gorm:"column:question_id;not null;uniqueIndex:uk_user_question" json:"question_id"`
	ContainerID string    `gorm:"column:container_id;size:36" json:"container_id"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (*Submission) TableName() string { return TableNameSubmission }
