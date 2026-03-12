package handlers

import (
	"net/http"
	"strconv"
	"tech-spec-backend/internal/models"
	"tech-spec-backend/internal/repository"

	"github.com/gin-gonic/gin"
)

type TechnicalConditionHandler struct {
	tcRepo     *repository.TechnicalConditionRepository
	orgRepo    *repository.OrganizationRepository
	objectRepo *repository.ObjectRepository // Добавлено
}

// Обновляем конструктор
func NewTechnicalConditionHandler(
	tcRepo *repository.TechnicalConditionRepository,
	orgRepo *repository.OrganizationRepository,
	objectRepo *repository.ObjectRepository, // Добавляем параметр
) *TechnicalConditionHandler {
	return &TechnicalConditionHandler{
		tcRepo:     tcRepo,
		orgRepo:    orgRepo,
		objectRepo: objectRepo,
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

	// Проверяем существование объекта
	object, err := h.objectRepo.GetByID(req.ObjectID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Объект не найден"})
		return
	}

	// Проверяем соответствие типа ресурса объекта и ТУ
	if object.ResourceType != req.ResourceType {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Тип ресурса ТУ не соответствует типу ресурса объекта",
		})
		return
	}

	// Проверяем соответствие единицы измерения типу ресурса
	if !models.ValidateTCPUponit(req.ResourceType, req.PowerUnit) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Недопустимая единица измерения для данного типа ресурса",
		})
		return
	}

	// Для временных ТУ проверяем наличие даты окончания
	if req.TCType == "temporary" && req.ExpiryDate == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Для временных ТУ необходимо указать дату окончания"})
		return
	}

	// Проверяем доступность мощности на объекте
	available, freePower, err := h.objectRepo.CheckObjectAvailability(
		req.ObjectID,
		req.PowerAmount,
		req.PowerUnit,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при проверке доступности мощности"})
		return
	}

	if !available {
		unitDisplay := models.GetUnitDisplayName(req.PowerUnit)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Недостаточно свободной мощности на объекте",
			"free":  freePower,
			"unit":  unitDisplay,
		})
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
	status := c.Query("status")
	objectID := c.Query("object_id")
	organizationID := c.Query("organization_id")
	search := c.Query("search")

	filter := &models.TCFilter{
		ResourceType: resourceType,
		TCType:       tcType,
		Status:       status,
		Search:       search,
	}

	// Парсим числовые параметры
	if objectID != "" {
		if id, err := strconv.Atoi(objectID); err == nil {
			filter.ObjectID = id
		}
	}
	if organizationID != "" {
		if id, err := strconv.Atoi(organizationID); err == nil {
			filter.OrganizationID = id
		}
	}

	tcs, err := h.tcRepo.GetAll(filter)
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

	// Проверяем существование объекта
	object, err := h.objectRepo.GetByID(req.ObjectID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Объект не найден"})
		return
	}

	// Проверяем соответствие типа ресурса
	if object.ResourceType != req.ResourceType {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Тип ресурса ТУ не соответствует типу ресурса объекта",
		})
		return
	}

	// Проверяем единицы измерения
	if !models.ValidateTCPUponit(req.ResourceType, req.PowerUnit) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Недопустимая единица измерения для данного типа ресурса",
		})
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

// GetTCStats - получение статистики по ТУ
func (h *TechnicalConditionHandler) GetTCStats(c *gin.Context) {
	stats, err := h.tcRepo.GetStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении статистики"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetExpiringTC - получение ТУ с истекающим сроком
func (h *TechnicalConditionHandler) GetExpiringTC(c *gin.Context) {
	daysStr := c.DefaultQuery("days", "30")
	days, err := strconv.Atoi(daysStr)
	if err != nil {
		days = 30
	}

	tcs, err := h.tcRepo.GetExpiringTC(days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении данных"})
		return
	}

	c.JSON(http.StatusOK, tcs)
}

// GetObjectTC - получение ТУ по объекту
func (h *TechnicalConditionHandler) GetObjectTC(c *gin.Context) {
	objectID, err := strconv.Atoi(c.Param("objectId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID объекта"})
		return
	}

	tcs, err := h.tcRepo.GetByObjectID(objectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении ТУ"})
		return
	}

	c.JSON(http.StatusOK, tcs)
}

// CheckPowerAvailability - проверка доступности мощности
func (h *TechnicalConditionHandler) CheckPowerAvailability(c *gin.Context) {
	objectID, err := strconv.Atoi(c.Query("object_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID объекта"})
		return
	}

	powerAmount, err := strconv.ParseFloat(c.Query("power_amount"), 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверное значение мощности"})
		return
	}

	powerUnit := c.Query("power_unit")

	available, freePower, err := h.objectRepo.CheckObjectAvailability(objectID, powerAmount, powerUnit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при проверке доступности"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"available":  available,
		"free_power": freePower,
		"unit":       models.GetUnitDisplayName(powerUnit),
	})
}
