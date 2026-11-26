package comm

type Response[T any] struct {
	Code    int64  `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

type VerifyData struct {
	Correct bool   `json:"correct"`
	Score   int    `json:"score"`
	Message string `json:"message"`
	Output  string `json:"output"`
}

type Problem struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Tier        string `json:"tier"`
	Score       int    `json:"score"`
	Order       int    `json:"order"`
	Description string `json:"description"`
	Solved      bool   `json:"solved"`
}

type Container struct {
	ContainerID string `json:"container_id"`
	DockerName  string `json:"docker_name"`
	Tier        string `json:"tier"`
	Status      string `json:"status"`
}

type InfoData struct {
	UserID           int64       `json:"user_id"`
	Username         string      `json:"username"`
	TotalScore       int         `json:"total_score"`
	BasicScore       int         `json:"basic_score"`
	AdvancedScore    int         `json:"advanced_score"`
	BasicCompleted   bool        `json:"basic_completed"`
	AdvancedUnlocked bool        `json:"advanced_unlocked"`
	Containers       []Container `json:"containers"`
	AllProblems      []Problem   `json:"all_problems"`
}
