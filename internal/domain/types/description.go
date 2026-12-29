package types

import (
	"errors"
	"regexp"
	"unicode/utf8"
)

var ErrInvalidDescription = errors.New("invalid description")

var (
	startRegex        = regexp.MustCompile(`^\p{L}`)
	endRegex          = regexp.MustCompile(`[\p{L}\p{N}]$`)
	allowedCharsRegex = regexp.MustCompile(`^[\p{L}\p{N}_.,\ -]+$`)
)

type Description struct {
	value string
}

func NewDescription(val string) (Description, error) {
	length := utf8.RuneCountInString(val)
	if length < 10 || length > 200 {
		return Description{}, ErrInvalidDescription
	}

	if !startRegex.MatchString(val) || !endRegex.MatchString(val) || !allowedCharsRegex.MatchString(val) {
		return Description{}, ErrInvalidDescription
	}

	return Description{value: val}, nil
}

func (d Description) Value() string {
	return d.value
}
