package handlers

import (
	"net/http"

	"s4s-backend/internal/modules/workflow/models"
	"s4s-backend/internal/modules/workflow/services"

	"github.com/gin-gonic/gin"
)

type TemplateHandler struct {
	templateService *services.TemplateService
}

func NewTemplateHandler(templateService *services.TemplateService) *TemplateHandler {
	return &TemplateHandler{
		templateService: templateService,
	}
}

// CreateTemplate godoc
// @Summary Create a new template
// @Description Create a new workflow template
// @Tags templates
// @Accept  json
// @Produce  json
// @Param template body models.Template true "Template data"
// @Security BearerAuth
// @Success 201 {object} models.Template
// @Failure 400 {object} map[string]string
// @Router /templates [post]
func (h *TemplateHandler) CreateTemplate(c *gin.Context) {
	var template models.Template
	if err := c.ShouldBindJSON(&template); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if err := h.templateService.CreateTemplate(&template); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create template"})
		return
	}

	c.JSON(http.StatusCreated, template)
}

// GetTemplate godoc
// @Summary Get a template by ID
// @Description Get a workflow template by its ID
// @Tags templates
// @Produce  json
// @Param id path string true "Template ID"
// @Security BearerAuth
// @Success 200 {object} models.Template
// @Failure 404 {object} map[string]string
// @Router /templates/{id} [get]
func (h *TemplateHandler) GetTemplate(c *gin.Context) {
	id := c.Param("id")
	template, err := h.templateService.GetTemplate(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Template not found"})
		return
	}

	c.JSON(http.StatusOK, template)
}

// ListTemplates godoc
// @Summary List all templates
// @Description List all workflow templates, optionally filtered by category
// @Tags templates
// @Produce  json
// @Param category query string false "Filter by category"
// @Security BearerAuth
// @Success 200 {array} models.Template
// @Router /templates [get]
func (h *TemplateHandler) ListTemplates(c *gin.Context) {
	category := c.Query("category")
	templates, err := h.templateService.ListTemplates(category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch templates"})
		return
	}

	c.JSON(http.StatusOK, templates)
}

// UpdateTemplate godoc
// @Summary Update a template
// @Description Update an existing workflow template
// @Tags templates
// @Accept  json
// @Produce  json
// @Param id path string true "Template ID"
// @Param template body models.Template true "Updated template data"
// @Security BearerAuth
// @Success 200 {object} models.Template
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /templates/{id} [put]
func (h *TemplateHandler) UpdateTemplate(c *gin.Context) {
	id := c.Param("id")

	var updateData models.Template
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	updateData.ID = id

	if err := h.templateService.UpdateTemplate(&updateData); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update template"})
		return
	}

	// Fetch the updated template to get all fields
	updatedTemplate, err := h.templateService.GetTemplate(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch updated template"})
		return
	}

	c.JSON(http.StatusOK, updatedTemplate)
}

// DeleteTemplate godoc
// @Summary Delete a template
// @Description Delete a workflow template by its ID
// @Tags templates
// @Produce  json
// @Param id path string true "Template ID"
// @Security BearerAuth
// @Success 204
// @Failure 404 {object} map[string]string
// @Router /templates/{id} [delete]
func (h *TemplateHandler) DeleteTemplate(c *gin.Context) {
	id := c.Param("id")

	if err := h.templateService.DeleteTemplate(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete template"})
		return
	}

	c.Status(http.StatusNoContent)
}
