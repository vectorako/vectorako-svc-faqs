package application_test

import (
	"testing"
	"vectorako-svc-faqs/internal/application"
	"vectorako-svc-faqs/internal/domain/types"
	"vectorako-svc-faqs/internal/tests"

	"github.com/stretchr/testify/assert"
)

var updateRepository = tests.NewMockSpyRepository()
var updateLogger = tests.NewStubLogger()

func TestUpdate_ItShouldUpdateAResourceOnValidValues(t *testing.T) {
	sut := application.NewUpdateService(&updateRepository, updateLogger)
	err := sut.Do(tests.ValidId, tests.ValidSlug, tests.ValidDescription, tests.ValidTags)

	assert.Nil(t, err)
	assert.True(t, updateRepository.UpdateHaveBeenCalled())
}

func TestUpdate_ItShouldResultAnErrorOnInvalidId(t *testing.T) {
	sut := application.NewUpdateService(&updateRepository, updateLogger)
	err := sut.Do(tests.NotValidId, tests.ValidSlug, tests.ValidDescription, tests.ValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidId.Error())
	assert.False(t, updateRepository.UpdateHaveBeenCalled())
}

func TestUpdate_ItShouldResultAnErrorOnInvalidSlug(t *testing.T) {
	sut := application.NewUpdateService(&updateRepository, updateLogger)
	err := sut.Do(tests.ValidId, tests.NotValidSlug, tests.ValidDescription, tests.ValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidSlug.Error())
	assert.False(t, updateRepository.UpdateHaveBeenCalled())
}

func TestUpdate_ItShouldResultAnErrorOnInvalidDescription(t *testing.T) {
	sut := application.NewUpdateService(&updateRepository, updateLogger)
	err := sut.Do(tests.ValidId, tests.ValidSlug, tests.NotValidDescription, tests.ValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidDescription.Error())
	assert.False(t, updateRepository.UpdateHaveBeenCalled())
}

func TestUpdate_ItShouldResultAnErrorOnInvalidTags(t *testing.T) {
	sut := application.NewUpdateService(&updateRepository, updateLogger)
	err := sut.Do(tests.ValidId, tests.ValidSlug, tests.ValidDescription, tests.NotValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidTags.Error())
	assert.False(t, updateRepository.UpdateHaveBeenCalled())
}

func TestUpdate_ItShouldResultAnErrorOnInvalidValues(t *testing.T) {
	sut := application.NewUpdateService(&updateRepository, updateLogger)
	err := sut.Do(tests.ValidId, tests.ValidSlug, tests.NotValidDescription, tests.NotValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidTags.Error())
	assert.ErrorContains(t, err, types.ErrInvalidDescription.Error())
	assert.False(t, updateRepository.UpdateHaveBeenCalled())
}
