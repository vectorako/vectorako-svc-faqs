package types

import (
	"errors"
	"vectorako-svc-faqs/internal/domain/helpers"
)

var ErrInvalidId error = errors.New("id must be an uuid v4 string")

type Id struct {
	value string
}

func NewIdFromString(value string) (Id, error) {
	if !helpers.IsValidUUID(value) {
		return Id{}, ErrInvalidId
	}
	return Id{
		value: value,
	}, nil
}

func NewId() (Id, []error) {
	str, err := helpers.GenerateUUID()
	if err != nil {
		return Id{}, []error{err}
	}
	return Id{
		value: str,
	}, nil
}

func (id Id) Value() string {
	return id.value
}
