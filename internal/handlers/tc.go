package handlers

import (
	"net/http"
	"strconv"
	"tech-spec-backend/internal/models"
	"tech-spec-backend/internal/repository"

	"github.com/gin-gonic/gin"
)

type TechnicalConditionHandler struct {
	tcRepo  *repository.TechnicalConditionRepository
	orgRepo *repository.OrganizationRepository
}

func NewTechnicalConditionHandler(tcRepo *repository.TechnicalConditionRepository, orgRepo *repository.OrganizationRepository) *TechnicalConditionHandler {
	return &TechnicalConditionHandler{
		tcRepo:  tcRepo,
		orgRepo: orgRepo,
	}
}

// CreateTC - создание ТУ (только админ)
func (h *TechnicalConditionHandler) CreateTC(c *gin.Context) {
	var req models.CreateTCRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Проверяем существование организации
	_, err := h.orgRepo.GetByID(req.OrganizationID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Организация не найдена"})
		return
	}

	// Для временных ТУ проверяем наличие даты окончания
	if req.TCType == "temporary" && req.ExpiryDate == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Для временных ТУ необходимо указать дату окончания"})
		return
	}

	userID := c.GetInt("userID")
	tc, err := h.tcRepo.Create(&req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при создании ТУ"})
		return
	}

	c.JSON(http.StatusCreated, tc)
}

// GetAllTC - получение всех ТУ с фильтрацией
func (h *TechnicalConditionHandler) GetAllTC(c *gin.Context) {
	resourceType := c.Query("resource_type")
	tcType := c.Query("tc_type")

	tcs, err := h.tcRepo.GetAll(resourceType, tcType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении ТУ"})
		return
	}

	c.JSON(http.StatusOK, tcs)
}

// GetTCByID - получение ТУ по ID
func (h *TechnicalConditionHandler) GetTCByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	tc, err := h.tcRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ТУ не найдено"})
		return
	}

	c.JSON(http.StatusOK, tc)
}

// UpdateTC - обновление ТУ
func (h *TechnicalConditionHandler) UpdateTC(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	var req models.CreateTCRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Проверяем существование организации
	_, err = h.orgRepo.GetByID(req.OrganizationID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Организация не найдена"})
		return
	}

	tc, err := h.tcRepo.Update(id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при обновлении ТУ"})
		return
	}

	c.JSON(http.StatusOK, tc)
}

// DeleteTC - удаление ТУ
func (h *TechnicalConditionHandler) DeleteTC(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	err = h.tcRepo.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при удалении ТУ"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ТУ удалено"})
}
