package comm

import "time"

// BizConf 业务配置
var BizConf *BizConfig

type BizConfig struct {
	ChallengesDir string          `mapstructure:"challenges_dir"`
	Judge         JudgeConfig     `mapstructure:"judge"`
	Gateway       GatewayConfig   `mapstructure:"gateway"`
	Admin         AdminConfig     `mapstructure:"admin"`
	Container     ContainerConfig `mapstructure:"container"`
	Contest       ContestConfig   `mapstructure:"contest"`
}

type JudgeConfig struct {
	Timeout        time.Duration `mapstructure:"timeout"`
	Cooldown       time.Duration `mapstructure:"cooldown"`
	MaxConcurrency int           `mapstructure:"max_concurrency"`
	OutputLimit    int           `mapstructure:"output_limit"`
}

type GatewayConfig struct {
	Secret string `mapstructure:"secret"`
}

type AdminConfig struct {
	Token string `mapstructure:"token"`
}

type ContainerConfig struct {
	Network       string        `mapstructure:"network"`
	APIURL        string        `mapstructure:"api_url"`
	HostGateway   string        `mapstructure:"host_gateway"`
	ImageBasic    string        `mapstructure:"image_basic"`
	ImageAdvanced string        `mapstructure:"image_advanced"`
	CPUs          float64       `mapstructure:"cpus"`
	MemoryMB      int           `mapstructure:"memory_mb"`
	PidsLimit     int           `mapstructure:"pids_limit"`
	MaxTotal      int           `mapstructure:"max_total"`
	MaxBasic      int           `mapstructure:"max_basic"`
	MaxAdvanced   int           `mapstructure:"max_advanced"`
	CreateTimeout time.Duration `mapstructure:"create_timeout"`
}

type ContestConfig struct {
	StartAt time.Time `mapstructure:"start_at"`
	EndAt   time.Time `mapstructure:"end_at"`
}
