package types_test

import (
	"testing"
	"vectorako-svc-faqs/internal/domain/types"

	"github.com/stretchr/testify/assert"
)

func TestSlug_ItShouldCreateAResourceOnValidValues(t *testing.T) {
	value := "valid-value"

	sut, err := types.NewSlug(value)

	assert.Nil(t, err)
	assert.IsType(t, types.Slug{}, sut)
}

func TestSlug_ItShouldResultAnErrorOnInvalidValue(t *testing.T) {
	value := "123invalid-bad"

	sut, err := types.NewSlug(value)

	assert.Empty(t, sut)
	assert.ErrorIs(t, types.ErrInvalidSlug, err)
}
