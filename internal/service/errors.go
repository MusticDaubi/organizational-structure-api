package service

import "errors"

var (
	ErrNotFound               = errors.New("not found")
	ErrInvalidInput           = errors.New("invalid input data")
	ErrNameNotUnique          = errors.New("department name must be unique within parent")
	ErrCycleDetected          = errors.New("cannot create cycle in department tree")
	ErrSelfReference          = errors.New("department cannot be its own parent")
	ErrInvalidDepth           = errors.New("depth must be between 1 and 5")
	ErrReassignTargetRequired = errors.New("reassign_to_department_id is required when mode=reassign")
	ErrReassignTargetInvalid  = errors.New("reassign_to_department_id must be valid and different from deleted department")
)
