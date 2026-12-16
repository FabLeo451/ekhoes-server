package common

type StatusType string

const (
	StatusUndefined StatusType = "undefined"
	StatusInactive  StatusType = "inactive"
	StatusActive    StatusType = "active"
	StatusError     StatusType = "error"
)
