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

func (s *TemplateService) UpdateTemplate(updateData *models.Template) error {
	// First, get the existing template
	existingTemplate, err := s.templateRepo.FindByID(updateData.ID)
	if err != nil {
		return err
	}

	// Update only the fields that are provided in the updateData
	if updateData.Name != "" {
		existingTemplate.Name = updateData.Name
	}

	if updateData.Category != "" {
		existingTemplate.Category = updateData.Category
	}

	if updateData.JSON != "" {
		existingTemplate.JSON = updateData.JSON
	}

	// Save the updated template
	return s.templateRepo.Update(existingTemplate)
}

func (s *TemplateService) DeleteTemplate(id string) error {
	return s.templateRepo.Delete(id)
}
