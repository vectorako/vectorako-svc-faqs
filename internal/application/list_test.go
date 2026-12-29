package application_test

import (
	"testing"
	"vectorako-svc-faqs/internal/application"
	"vectorako-svc-faqs/internal/domain/models"
	"vectorako-svc-faqs/internal/tests"

	"github.com/stretchr/testify/assert"
)

var listRepository = tests.NewMockSpyRepository()
var listLogger = tests.NewStubLogger()

func TestList_ItShouldCreateAResources(t *testing.T) {
	sut := application.NewListService(&listRepository, listLogger)
	model, err := sut.Do()

	assert.Nil(t, err)
	assert.IsType(t, []models.Faq{}, model)
	assert.True(t, listRepository.ListHaveBeenCalled())
}
