package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"tech-spec-backend/internal/models"
	"tech-spec-backend/internal/repository"

	"github.com/gin-gonic/gin"
)

type OrganizationHandler struct {
	orgRepo *repository.OrganizationRepository
}

func NewOrganizationHandler(orgRepo *repository.OrganizationRepository) *OrganizationHandler {
	return &OrganizationHandler{orgRepo: orgRepo}
}

// CreateOrganization - создание организации (только админ)
func (h *OrganizationHandler) CreateOrganization(c *gin.Context) {
	var req models.CreateOrganizationRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	org, err := h.orgRepo.Create(&req)
	if err != nil {
		// Проверяем на уникальность имени (если есть ограничение в БД)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при создании организации"})
		return
	}

	c.JSON(http.StatusCreated, org)
}

// GetAllOrganizations - получение всех организаций
func (h *OrganizationHandler) GetAllOrganizations(c *gin.Context) {
	orgs, err := h.orgRepo.GetAll()
	if err != nil {
		// Логируем ошибку для отладки
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении организаций"})
		return
	}

	// Возвращаем пустой массив, если организаций нет
	if orgs == nil {
		orgs = []models.Organization{}
	}

	c.JSON(http.StatusOK, orgs)
}

// GetOrganizationByID - получение организации по ID
func (h *OrganizationHandler) GetOrganizationByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	org, err := h.orgRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении организации"})
		return
	}

	if org == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Организация не найдена"})
		return
	}

	c.JSON(http.StatusOK, org)
}

// UpdateOrganization - обновление организации
func (h *OrganizationHandler) UpdateOrganization(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	var req models.CreateOrganizationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	org, err := h.orgRepo.Update(id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при обновлении организации"})
		return
	}

	if org == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Организация не найдена"})
		return
	}

	c.JSON(http.StatusOK, org)
}

// DeleteOrganization - удаление организации
func (h *OrganizationHandler) DeleteOrganization(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	err = h.orgRepo.Delete(id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Организация не найдена"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при удалении организации"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Организация удалена"})
}
