package repository

import "errors"

var (
	// ErrNotFound — сущность не найдена.
	ErrNotFound = errors.New("not found")
	// ErrConflict — конфликт (например, уже существует / нарушен уникальный ключ).
	ErrConflict = errors.New("conflict")
)
