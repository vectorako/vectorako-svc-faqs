package application_test

import (
	"testing"
	"vectorako-svc-faqs/internal/application"
	"vectorako-svc-faqs/internal/domain/models"
	"vectorako-svc-faqs/internal/domain/types"
	"vectorako-svc-faqs/internal/tests"

	"github.com/stretchr/testify/assert"
)

var getRepository = tests.NewMockSpyRepository()
var getLogger = tests.NewStubLogger()

func TestGet_ItShouldCreateAResourceOnValidValues(t *testing.T) {
	sut := application.NewGetService(&getRepository, getLogger)
	model, err := sut.Do(tests.ValidId)

	assert.Nil(t, err)
	assert.IsType(t, models.Faq{}, model)
	assert.True(t, getRepository.GetHaveBeenCalled())
}

func TestGet_ItShouldResultAnErrorOnInvalidId(t *testing.T) {
	sut := application.NewGetService(&getRepository, getLogger)
	model, err := sut.Do(tests.NotValidId)

	assert.Empty(t, model)
	assert.ErrorContains(t, err, types.ErrInvalidId.Error())
	assert.False(t, getRepository.GetHaveBeenCalled())
}
