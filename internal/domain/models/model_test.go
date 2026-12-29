package models_test

import (
	"testing"
	"time"
	"vectorako-svc-faqs/internal/domain/models"

	"github.com/stretchr/testify/assert"
)

func TestModel_ItShouldCreateAResourceOnValidValues(t *testing.T) {
	currentTime := time.Now()
	id := "f8410f56-074a-49d8-b9bd-0b32982abd0e"
	description := "a valid description"
	slug := "a-valid-slug"
	tags := "tag1,tag2"

	sut, errs := models.NewFaq(id, slug, description, tags, currentTime, currentTime)

	assert.Nil(t, errs)
	assert.IsType(t, models.Faq{}, sut)
	assert.Equal(t, id, sut.Id)
	assert.Equal(t, description, sut.Description)
	assert.Equal(t, slug, sut.Slug)
	assert.Equal(t, tags, sut.Tags)
	assert.Equal(t, currentTime, sut.CreatedAt)
	assert.Equal(t, currentTime, sut.UpdatedAt)
}
