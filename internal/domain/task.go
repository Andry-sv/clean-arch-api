package domain

import (
	"time"
)

type Status string
type TaskID uint64

// структура "задача"
// title - название; status - статус работы над задаче;
// assignee - запись об отвественном сотруднике;
// dateChange - время последнего изменения статуса
type Task struct {
	id         TaskID
	title      string
	status     Status
	assignee   string
	dateChange time.Time
}

// задает id задачи
func (t *Task) SetID(id TaskID) {
	t.id = id
}

func (t *Task) ID() TaskID {
	return t.id
}

func (t *Task) Title() string {
	return t.title
}

func (t *Task) Status() Status {
	return t.status
}

func (t *Task) Assignee() string {
	return t.assignee
}

func (t *Task) DateChange() time.Time {
	return t.dateChange
}

// перевод задачи в статус "в работе", требует
// добавление ответсвенного за задачу сотрдника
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

// перевод задачи в статус "завершена"
func (t *Task) Complete() error {
	if t.status != StatusInProgress {
		return ErrInvalidTransition
	}
	t.status = StatusComplete
	t.dateChange = time.Now()
	return nil
}

// перевод строки в соответсвующий возможный статус задачи
func ParseStatus(s string) (Status, error) {
	status := Status(s)
	if err := validateStatus(status); err != nil {
		return "", err
	}
	return status, nil
}

// проверка, что переданная строка в качестве статуса содержит допустимое значение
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

// проверка на соответсвие требованиям названия задачи
func validateTitle(title string) error {
	if title == "" {
		return ErrEmptyTitle
	}
	if len(title) > maxTitleLen {
		return ErrTitleMaxLen
	}
	return nil
}

// проверка на соответсвие требованиям значения записи о сотруднике
func validateAssignee(assignee string) error {
	if len(assignee) > maxAssigneeLen {
		return ErrAssigneeMaxLen
	}
	return nil
}

// проверка соответсвия наличие ответсвенного сотрудника относительно этапа работы над задачей
func validateAssigneeForStatus(status Status, assignee string) error {
	if status != StatusNew && assignee == "" {
		return ErrRequiresAssignee
	}
	if err := validateAssignee(assignee); err != nil {
		return err
	}
	return nil
}

// проверка даты
func validateDate(dateChange time.Time) error {
	if dateChange.After(time.Now()) {
		return ErrFutureData
	}
	return nil
}

// создание новой задачи
func NewTask(title string) (*Task, error) {
	if err := validateTitle(title); err != nil {
		return nil, err
	}
	return &Task{0, title, StatusNew, "", time.Now()}, nil
}

// создание структуры "задача" из данных
func RestoreTask(id TaskID, title string, status Status, assignee string, dateChange time.Time) (*Task, error) {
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
	return &Task{id, title, status, assignee, dateChange}, nil
}
