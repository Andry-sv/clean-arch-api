package usecase

import "errors"

var ErrTaskNotFound = errors.New("Task not found in repository")
var ErrInvalidInput = errors.New("Input values don't meet the requirements")
var ErrConflict = errors.New("Conflict task with repository requirements")
