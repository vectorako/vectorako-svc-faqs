package types_test

import (
	"testing"
	"vectorako-svc-faqs/internal/domain/types"

	"github.com/stretchr/testify/assert"
)

func TestDescription_ItShouldCreateAResourceOnValidValue(t *testing.T) {
	value := "its a valid description"

	sut, err := types.NewDescription(value)

	assert.Nil(t, err)
	assert.IsType(t, types.Description{}, sut)
}

func TestDescription_ItShouldAnErrorOnInvalidValue(t *testing.T) {
	value := "a"

	sut, err := types.NewDescription(value)

	assert.Empty(t, sut)
	assert.ErrorIs(t, types.ErrInvalidDescription, err)
}
