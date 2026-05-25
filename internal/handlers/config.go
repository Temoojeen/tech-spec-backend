package handlers

import (
	"net/http"
	"tech-spec-backend/internal/models"
	"tech-spec-backend/internal/repository"

	"github.com/gin-gonic/gin"
)

type ConfigHandler struct {
	configRepo *repository.ConfigRepository
	objectRepo *repository.ObjectRepository
}

func NewConfigHandler(configRepo *repository.ConfigRepository, objectRepo *repository.ObjectRepository) *ConfigHandler {
	return &ConfigHandler{
		configRepo: configRepo,
		objectRepo: objectRepo,
	}
}

func (h *ConfigHandler) GetSystemStats(c *gin.Context) {
	stats, err := h.configRepo.GetSystemStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении статистики"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

func (h *ConfigHandler) UpdateSubstationPower(c *gin.Context) {
	var req models.UpdateSubstationPowerRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	substation, err := h.objectRepo.GetByID(req.SubstationID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Подстанция не найдена"})
		return
	}

	if substation.Type != "substation" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Объект не является подстанцией"})
		return
	}

	success, freePower, err := h.configRepo.CheckAndUpdateSubstationPower(req.SubstationID, req.NewPowerMW)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при обновлении мощности"})
		return
	}

	if !success {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":      "Недостаточно свободной мощности в системе",
			"free_power": freePower,
			"unit":       "МВт",
		})
		return
	}

	updatedSubstation, err := h.objectRepo.GetByID(req.SubstationID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении обновленных данных"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":           "Мощность подстанции успешно обновлена",
		"substation":        updatedSubstation,
		"free_power_system": freePower,
	})
}

// UpdateTotalPower — обновление общей мощности компании
func (h *ConfigHandler) UpdateTotalPower(c *gin.Context) {
	var req struct {
		TotalPowerMW float64 `json:"total_power_mw" binding:"required,min=0"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Проверяем, что новая мощность не меньше уже распределённой
	allocated, err := h.configRepo.GetAllocatedPower()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при проверке распределённой мощности"})
		return
	}

	if req.TotalPowerMW < allocated {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":           "Нельзя установить общую мощность меньше уже распределённой",
			"allocated_power": allocated,
			"unit":            "МВт",
		})
		return
	}

	config, err := h.configRepo.UpdateTotalPower(req.TotalPowerMW)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при обновлении мощности компании"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":        "Общая мощность компании обновлена",
		"total_power_mw": config.TotalPowerMW,
		"free_power_mw":  config.TotalPowerMW - allocated,
	})
}

func (h *ConfigHandler) GetAllocatedPower(c *gin.Context) {
	objects, err := h.objectRepo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении объектов"})
		return
	}

	substations := make([]models.Object, 0)
	for _, obj := range objects {
		if obj.Type == "substation" {
			substations = append(substations, obj)
		}
	}

	config, err := h.configRepo.GetSystemConfig()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении настроек"})
		return
	}

	allocated, err := h.configRepo.GetAllocatedPower()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при расчете распределенной мощности"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total_power_mw":     config.TotalPowerMW,
		"allocated_power_mw": allocated,
		"free_power_mw":      config.TotalPowerMW - allocated,
		"substations":        substations,
	})
}
