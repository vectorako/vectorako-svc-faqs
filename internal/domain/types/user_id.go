package types

import (
	"errors"
	"vectorako-svc-faqs/internal/domain/helpers"
)

var ErrInvalidUserId error = errors.New("user id must be an uuid v4 string")

type UserId struct {
	value string
}

func NewUserIdFromString(value string) (UserId, error) {
	if !helpers.IsValidUUID(value) {
		return UserId{}, ErrInvalidId
	}
	return UserId{
		value: value,
	}, nil
}

func NewUserId() (UserId, []error) {
	str, err := helpers.GenerateUUID()
	if err != nil {
		return UserId{}, []error{err}
	}
	return UserId{
		value: str,
	}, nil
}

func (id UserId) Value() string {
	return id.value
}
