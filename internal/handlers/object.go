package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"tech-spec-backend/internal/models"
	"tech-spec-backend/internal/repository"

	"github.com/gin-gonic/gin"
)

type ObjectHandler struct {
	objectRepo *repository.ObjectRepository
}

func NewObjectHandler(objectRepo *repository.ObjectRepository) *ObjectHandler {
	return &ObjectHandler{objectRepo: objectRepo}
}

// CreateObject - создание объекта
func (h *ObjectHandler) CreateObject(c *gin.Context) {
	var req models.CreateObjectRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Валидация единиц измерения
	if !models.ValidatePowerUnit(req.ResourceType, req.PowerUnit) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Недопустимая единица измерения для данного типа ресурса",
		})
		return
	}

	object, err := h.objectRepo.Create(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при создании объекта"})
		return
	}

	c.JSON(http.StatusCreated, object)
}

// GetAllObjects - получение всех объектов
func (h *ObjectHandler) GetAllObjects(c *gin.Context) {
	// Проверяем, нужна ли статистика
	withStats := c.Query("with_stats") == "true"

	objects, err := h.objectRepo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении объектов"})
		return
	}

	// Если нужна статистика, добавляем её
	if withStats {
		stats, err := h.objectRepo.GetAllObjectsStats()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении статистики"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"objects": objects,
			"stats":   stats,
		})
		return
	}

	c.JSON(http.StatusOK, objects)
}

// GetObjectByID - получение объекта по ID
func (h *ObjectHandler) GetObjectByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	object, err := h.objectRepo.GetByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Объект не найден"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении объекта"})
		return
	}

	c.JSON(http.StatusOK, object)
}

// GetObjectStats - получение статистики по объекту (НОВЫЙ МЕТОД)
func (h *ObjectHandler) GetObjectStats(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	stats, err := h.objectRepo.GetObjectStats(id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Объект не найден"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении статистики объекта"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetObjectsByResourceType - получение объектов по типу ресурса
func (h *ObjectHandler) GetObjectsByResourceType(c *gin.Context) {
	resourceType := c.Query("resource_type")
	if resourceType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Не указан тип ресурса"})
		return
	}

	if resourceType != "electricity" && resourceType != "water" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный тип ресурса"})
		return
	}

	objects, err := h.objectRepo.GetByResourceType(resourceType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении объектов"})
		return
	}

	c.JSON(http.StatusOK, objects)
}

// UpdateObject - обновление объекта
func (h *ObjectHandler) UpdateObject(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	var req models.CreateObjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Валидация единиц измерения
	if !models.ValidatePowerUnit(req.ResourceType, req.PowerUnit) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Недопустимая единица измерения для данного типа ресурса",
		})
		return
	}

	object, err := h.objectRepo.Update(id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при обновлении объекта"})
		return
	}

	c.JSON(http.StatusOK, object)
}

// DeleteObject - удаление объекта
func (h *ObjectHandler) DeleteObject(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	// Проверяем, есть ли связанные ТУ
	var tcCount int
	err = h.objectRepo.CheckRelatedTC(id, &tcCount)
	if err != nil {
		// Игнорируем ошибку, просто проверяем
	}

	if tcCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Невозможно удалить объект, так как с ним связаны ТУ",
			"count": tcCount,
		})
		return
	}

	err = h.objectRepo.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при удалении объекта"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Объект удален"})
}

// CheckAvailability - проверка доступности мощности на объекте
func (h *ObjectHandler) CheckAvailability(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	powerAmount, err := strconv.ParseFloat(c.Query("power_amount"), 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверное значение мощности"})
		return
	}

	powerUnit := c.Query("power_unit")

	available, freePower, err := h.objectRepo.CheckObjectAvailability(id, powerAmount, powerUnit)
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

// GetObjectSummary - получение сводной информации по объекту
func (h *ObjectHandler) GetObjectSummary(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	// Получаем объект
	object, err := h.objectRepo.GetByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Объект не найден"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении объекта"})
		return
	}

	// Получаем статистику
	stats, err := h.objectRepo.GetObjectStats(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении статистики"})
		return
	}

	// Получаем мощность для отображения
	displayPower, displayUnit := object.GetDisplayPower()

	c.JSON(http.StatusOK, gin.H{
		"object":        object,
		"stats":         stats,
		"display_power": displayPower,
		"display_unit":  displayUnit,
	})
}
