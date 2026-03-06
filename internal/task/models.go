package task

type Task struct {
	ID     uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Task   string `json:"task"`
	IsDone bool   `json:"is_done"`
	UserID *uint  `json:"user_id"`
}
