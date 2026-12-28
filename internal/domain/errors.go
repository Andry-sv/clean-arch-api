package domain

import "errors"

var ErrEmptyTitle = errors.New("title must not be empty")
var ErrTitleMaxLen = errors.New("title exceeds maximum length")
var ErrInvalidStatus = errors.New("invalid status value")
var ErrAssigneeMaxLen = errors.New("assignee exceeds maximum length")
var ErrRequiresAssignee = errors.New("assignee is required when status is in progress or complete")
var ErrFutureData = errors.New("datechange must not be in future")
var ErrInvalidTransition = errors.New("status cannot skip or repreat a stage or move backward")
