package types

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

var ErrInvalidTags = errors.New("invalid tags")
var tagRegex = regexp.MustCompile(`^\p{L}[\p{L}\p{N}]{2,24}$`)

type Tags struct {
	value string
}

func NewTags(value string) (Tags, error) {
	if strings.TrimSpace(value) == "" {
		return Tags{}, ErrInvalidTags
	}

	rawTags := strings.Split(value, ",")
	if len(rawTags) > 10 {
		return Tags{}, ErrInvalidTags
	}

	var cleanTags []string
	for _, raw := range rawTags {
		tag := strings.TrimSpace(raw)
		length := utf8.RuneCountInString(tag)
		if length < 3 || length > 25 {
			return Tags{}, ErrInvalidTags
		}

		if !tagRegex.MatchString(tag) {
			return Tags{}, ErrInvalidTags
		}

		cleanTags = append(cleanTags, tag)
	}

	return Tags{value: strings.Join(cleanTags, ",")}, nil
}

func (t Tags) Value() string {
	return t.value
}
