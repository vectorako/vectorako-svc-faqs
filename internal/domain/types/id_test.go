package types_test

import (
	"testing"
	"vectorako-svc-faqs/internal/domain/types"

	"github.com/stretchr/testify/assert"
)

func TestId_ItShouldCreateAResourceOnValidInput(t *testing.T) {
	value := "dc71a8b7-1560-4e87-9e1d-403af68a2f18"

	sut, err := types.NewIdFromString(value)

	assert.Nil(t, err)
	assert.IsType(t, types.Id{}, sut)
}

func TestId_ItShouldResultAnErrorOnInvalidValue(t *testing.T) {
	value := "dc71a8b7-1560-4e87-9e1d-invalid"

	sut, err := types.NewIdFromString(value)

	assert.Empty(t, sut)
	assert.ErrorIs(t, err, types.ErrInvalidId)
}
