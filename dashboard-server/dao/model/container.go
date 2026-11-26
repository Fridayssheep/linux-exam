package model

import "time"

const TableNameContainer = "container"

const (
	TierBasic    = "basic"
	TierAdvanced = "advanced"
)

const (
	ContainerCreating  = "creating"
	ContainerRunning   = "running"
	ContainerResetting = "resetting"
	ContainerStopped   = "stopped"
	ContainerError     = "error"
	ContainerDisabled  = "disabled"
)

// Container 记录按需创建的考生容器。一个用户每个层级最多一台。
type Container struct {
	ID          int64      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	ContainerID string     `gorm:"column:container_id;size:36;not null;uniqueIndex:uk_container_id" json:"container_id"`
	DockerID    string     `gorm:"column:docker_id;size:64" json:"docker_id"`
	DockerName  string     `gorm:"column:docker_name;size:64;not null;uniqueIndex:uk_docker_name" json:"docker_name"`
	Tier        string     `gorm:"column:tier;type:enum('basic','advanced');not null;uniqueIndex:uk_user_tier" json:"tier"`
	UserID      int64      `gorm:"column:user_id;not null;uniqueIndex:uk_user_tier" json:"user_id"`
	Status      string     `gorm:"column:status;type:enum('creating','running','resetting','stopped','error','disabled');not null;default:creating" json:"status"`
	TokenHash   string     `gorm:"column:token_hash;size:64;not null" json:"-"`
	CPUs        float64    `gorm:"column:cpus;type:decimal(4,2);not null" json:"cpus"`
	MemoryMB    int        `gorm:"column:memory_mb;not null" json:"memory_mb"`
	PidsLimit   int        `gorm:"column:pids_limit;not null" json:"pids_limit"`
	LastError   string     `gorm:"column:last_error;type:text" json:"last_error"`
	LastSeenAt  *time.Time `gorm:"column:last_seen_at" json:"last_seen_at"`
	CreatedAt   time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (*Container) TableName() string { return TableNameContainer }
