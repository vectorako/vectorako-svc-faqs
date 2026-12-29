package application

import (
	"vectorako-svc-faqs/internal/domain/contracts"
	"vectorako-svc-faqs/internal/domain/models"
)

type ListService struct {
	repository contracts.Persistence
	logger     contracts.Logger
}

func NewListService(repository contracts.Persistence, logger contracts.Logger) ListService {
	return ListService{
		repository: repository,
		logger:     logger,
	}
}

func (s ListService) Do() ([]models.Faq, error) {
	return s.repository.List()
}
