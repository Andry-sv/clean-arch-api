package domain

// допустимые значения статуса работы над задачей
const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in progress"
	StatusComplete   Status = "complete"
)

// максимальные значения длины
const (
	maxTitleLen    = 100
	maxAssigneeLen = 100
)
