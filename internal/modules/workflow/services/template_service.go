package services

import (
	"s4s-backend/internal/modules/workflow/models"
	"s4s-backend/internal/modules/workflow/repository"
)

type TemplateService struct {
	templateRepo *repository.TemplateRepository
}

func NewTemplateService(templateRepo *repository.TemplateRepository) *TemplateService {
	return &TemplateService{
		templateRepo: templateRepo,
	}
}

func (s *TemplateService) CreateTemplate(template *models.Template) error {
	return s.templateRepo.Create(template)
}

func (s *TemplateService) GetTemplate(id string) (*models.Template, error) {
	return s.templateRepo.FindByID(id)
}

func (s *TemplateService) ListTemplates(category string) ([]models.Template, error) {
	return s.templateRepo.FindByCategory(category)
}

func (s *TemplateService) UpdateTemplate(template *models.Template) error {
	return s.templateRepo.Update(template)
}

func (s *TemplateService) DeleteTemplate(id string) error {
	return s.templateRepo.Delete(id)
}
