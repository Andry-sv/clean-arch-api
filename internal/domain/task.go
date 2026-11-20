package domain

import (
	"time"
)

type Status string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in progress"
	StatusComplete   Status = "complete"
)

type Task struct {
	title      string
	status     Status
	assignee   string
	dateChange time.Time
}

func (t *Task) TakeInProgress(assignee string) error {
	if t.status != StatusNew {
		return ErrInvalidTransition
	}
	if err := validateAssigneeForStatus(StatusInProgress, assignee); err != nil {
		return err
	}
	t.status = StatusInProgress
	t.assignee = assignee
	t.dateChange = time.Now()
	return nil
}

func (t *Task) Complete() error {
	if t.status != StatusInProgress {
		return ErrInvalidTransition
	}
	t.status = StatusComplete
	t.dateChange = time.Now()
	return nil
}

func ParseStatus(s string) (Status, error) {
	status := Status(s)
	if err := validateStatus(status); err != nil {
		return "", err
	}
	return status, nil
}

func validateStatus(status Status) error {
	switch status {
	case StatusNew:
		return nil
	case StatusInProgress:
		return nil
	case StatusComplete:
		return nil
	default:
		return ErrInvalidStatus
	}
}

func validateTitle(title string) error {
	if title == "" {
		return ErrEmptyTitle
	}
	if len(title) > 100 {
		return ErrTitleMaxLen
	}
	return nil
}

func validateAssignee(assignee string) error {
	if len(assignee) > 100 {
		return ErrAssigneeMaxLen
	}
	return nil
}

func validateAssigneeForStatus(status Status, assignee string) error {
	if status != StatusNew && assignee == "" {
		return ErrRequiresAssignee
	}
	if err := validateAssignee(assignee); err != nil {
		return err
	}
	return nil
}

func validateDate(dateChange time.Time) error {
	if dateChange.After(time.Now()) {
		return ErrFutureData
	}
	return nil
}

func NewTask(title string) (*Task, error) {
	if err := validateTitle(title); err != nil {
		return nil, err
	}
	return &Task{title, StatusNew, "", time.Now()}, nil
}

func RestoreTask(title string, status Status, assignee string, dateChange time.Time) (*Task, error) {
	if err := validateTitle(title); err != nil {
		return nil, err
	}
	if err := validateStatus(status); err != nil {
		return nil, err
	}
	if err := validateAssigneeForStatus(status, assignee); err != nil {
		return nil, err
	}
	if err := validateDate(dateChange); err != nil {
		return nil, err
	}
	return &Task{title, status, assignee, dateChange}, nil
}
