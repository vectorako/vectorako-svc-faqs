package types

import (
	"errors"
	"regexp"
	"strings"
)

var (
	ErrInvalidSlug = errors.New("slug must start with a letter, contain only letters, numbers, and hyphens, end with a letter or number, and be between 10 and 150 characters long")
	slugRegex      = regexp.MustCompile(`^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$`)
)

type Slug struct {
	value string
}

func NewSlug(value string) (Slug, error) {
	normalized := strings.ToLower(strings.TrimSpace(value))

	if len(normalized) < 10 || len(normalized) > 150 {
		return Slug{}, ErrInvalidSlug
	}

	if !slugRegex.MatchString(normalized) {
		return Slug{}, ErrInvalidSlug
	}

	return Slug{value: normalized}, nil
}

func (s Slug) Value() string {
	return s.value
}

func (s Slug) String() string {
	return s.value
}
