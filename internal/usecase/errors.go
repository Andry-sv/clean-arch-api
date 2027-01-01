package usecase

import "errors"

var ErrTaskNotFound = errors.New("task not found in repository")
var ErrInvalidInput = errors.New("input values don't meet the requirements")
var ErrConflict = errors.New("conflict task with repository requirements")
