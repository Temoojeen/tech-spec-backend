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
	configRepo *repository.ConfigRepository // Добавляем репозиторий конфигурации
}

func NewObjectHandler(objectRepo *repository.ObjectRepository, configRepo *repository.ConfigRepository) *ObjectHandler {
	return &ObjectHandler{
		objectRepo: objectRepo,
		configRepo: configRepo,
	}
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

	// Для подстанций - проверяем глобальный лимит мощности
	if req.Type == "substation" {
		// Конвертируем мощность в МВт для проверки
		var newPowerMW float64
		if req.PowerUnit == "mw" {
			newPowerMW = req.PowerValue
		} else {
			newPowerMW = req.PowerValue / 1000
		}

		// Получаем текущую распределенную мощность по всем подстанциям
		allocated, err := h.configRepo.GetAllocatedPower()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при проверке распределенной мощности"})
			return
		}

		// Получаем глобальные настройки
		config, err := h.configRepo.GetSystemConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении настроек системы"})
			return
		}

		// Проверяем, не превысит ли новый лимит общую мощность компании
		if allocated+newPowerMW > config.TotalPowerMW {
			freePower := config.TotalPowerMW - allocated
			c.JSON(http.StatusBadRequest, gin.H{
				"error":           "Превышение общей мощности компании",
				"total_power_mw":  config.TotalPowerMW,
				"allocated_power": allocated,
				"free_power_mw":   freePower,
				"required_power":  newPowerMW,
				"unit":            "МВт",
			})
			return
		}

		// Для подстанций parent_id не нужен, total_cells = 0
		req.TotalCells = 0
		req.ParentID = nil
	}

	// Для ВЛ и КЛ - parent_id и total_cells не нужны
	if req.Type == "vl" || req.Type == "kl" {
		req.TotalCells = 0
		req.ParentID = nil
	}

	// Для ТП и КРУ проверяем наличие parent_id и количества ячеек
	if req.Type == "tp" || req.Type == "kru" {
		if req.ParentID == nil || *req.ParentID == 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Для ТП и КРУ необходимо указать родительскую подстанцию",
			})
			return
		}

		if req.TotalCells <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Для ТП и КРУ необходимо указать количество ячеек",
			})
			return
		}

		// Проверяем, что родительский объект существует и является подстанцией
		parent, err := h.objectRepo.GetByID(*req.ParentID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Родительская подстанция не найдена",
			})
			return
		}
		if parent.Type != "substation" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Родительский объект должен быть подстанцией",
			})
			return
		}

		// Проверяем, достаточно ли мощности на родительской подстанции
		// Конвертируем мощность нового объекта в кВт
		var newPowerKW float64
		if req.ResourceType == "electricity" {
			switch req.PowerUnit {
			case "mw":
				newPowerKW = req.PowerValue * 1000
			case "kw":
				newPowerKW = req.PowerValue
			}
		} else {
			// Для водоснабжения конвертируем в м³/ч (базовая единица)
			switch req.PowerUnit {
			case "m3d":
				newPowerKW = req.PowerValue / 24
			case "m3h":
				newPowerKW = req.PowerValue
			}
		}

		available, freePower, err := h.objectRepo.CheckParentPowerAvailability(*req.ParentID, newPowerKW)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Ошибка при проверке доступности мощности на подстанции",
			})
			return
		}

		if !available {
			// Определяем единицу отображения
			var displayUnit string
			var displayFreePower float64

			if parent.MaxPowerElectricityMW >= 1 {
				displayFreePower = freePower / 1000
				displayUnit = "МВт"
			} else {
				displayFreePower = freePower
				displayUnit = "кВт"
			}

			c.JSON(http.StatusBadRequest, gin.H{
				"error":         "Недостаточно свободной мощности на подстанции",
				"free_power":    displayFreePower,
				"unit":          displayUnit,
				"required":      req.PowerValue,
				"required_unit": req.PowerUnit,
			})
			return
		}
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

	if withStats {
		objects, err := h.objectRepo.GetAllWithStats()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении объектов"})
			return
		}
		c.JSON(http.StatusOK, objects)
		return
	}

	objects, err := h.objectRepo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении объектов"})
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

// GetObjectStats - получение статистики по объекту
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

// GetAvailableCells - получение списка свободных ячеек объекта
func (h *ObjectHandler) GetAvailableCells(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	// Проверяем, что объект существует
	object, err := h.objectRepo.GetByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Объект не найден"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении объекта"})
		return
	}

	// Получаем статистику (нужна для всех типов объектов)
	stats, err := h.objectRepo.GetObjectStats(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении статистики"})
		return
	}

	// Для подстанций ячеек нет
	if object.Type == "substation" {
		c.JSON(http.StatusOK, gin.H{
			"available_cells": []int{},
			"free_power":      stats.FreePower,
			"free_power_unit": stats.DisplayUnit,
			"total_cells":     0,
			"occupied_cells":  0,
		})
		return
	}

	// Для ВЛ и КЛ — нет ячеек, но показываем свободную мощность
	if object.Type == "vl" || object.Type == "kl" {
		c.JSON(http.StatusOK, gin.H{
			"available_cells": []int{},
			"free_power":      stats.FreePower,
			"free_power_unit": stats.DisplayUnit,
			"total_cells":     0,
			"occupied_cells":  0,
		})
		return
	}

	// Для ТП/КРУ — получаем ячейки
	cells, err := h.objectRepo.GetAvailableCells(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении списка ячеек"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"available_cells": cells,
		"free_power":      stats.FreePower,
		"free_power_unit": stats.DisplayUnit,
		"total_cells":     object.TotalCells,
		"occupied_cells":  stats.OccupiedCells,
	})
}

// AddCells - добавление новых ячеек к объекту
func (h *ObjectHandler) AddCells(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	var req models.AddCellsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Проверяем, что объект существует и это ТП или КРУ
	object, err := h.objectRepo.GetByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Объект не найден"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении объекта"})
		return
	}

	// Ячейки можно добавлять только к ТП и КРУ
	if object.Type != "tp" && object.Type != "kru" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Нельзя добавить ячейки к данному типу объекта. Ячейки доступны только для ТП и КРУ",
		})
		return
	}

	// Проверяем, есть ли свободная мощность для новых ячеек
	stats, err := h.objectRepo.GetObjectStats(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при проверке мощности"})
		return
	}

	// Проверяем, что свободной мощности достаточно (минимально 1 кВт на ячейку)
	if stats.FreePower <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":      "Нет свободной мощности для добавления новых ячеек",
			"free_power": stats.FreePower,
			"unit":       stats.DisplayUnit,
		})
		return
	}

	// Добавляем ячейки
	err = h.objectRepo.UpdateTotalCells(id, req.AdditionalCells)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при добавлении ячеек"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":          "Ячейки успешно добавлены",
		"additional_cells": req.AdditionalCells,
		"new_total_cells":  object.TotalCells + req.AdditionalCells,
	})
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

// GetObjectChildren - получение дочерних объектов (ТП/КРУ для подстанции)
func (h *ObjectHandler) GetObjectChildren(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	children, err := h.objectRepo.GetChildren(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении дочерних объектов"})
		return
	}

	c.JSON(http.StatusOK, children)
}

// UpdateObject - обновление объекта
func (h *ObjectHandler) UpdateObject(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	// Получаем текущий объект для сравнения
	currentObject, err := h.objectRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Объект не найден"})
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

	// Для подстанций - проверяем глобальный лимит при изменении мощности
	if req.Type == "substation" {
		// Конвертируем новую мощность в МВт
		var newPowerMW float64
		if req.PowerUnit == "mw" {
			newPowerMW = req.PowerValue
		} else {
			newPowerMW = req.PowerValue / 1000
		}

		// Конвертируем текущую мощность в МВт
		currentPowerMW := currentObject.MaxPowerElectricityMW

		// Если мощность увеличивается, проверяем глобальный лимит
		if newPowerMW > currentPowerMW {
			// Получаем текущую распределенную мощность по всем подстанциям (исключая текущую)
			allocated, err := h.configRepo.GetAllocatedPower()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при проверке распределенной мощности"})
				return
			}

			// Вычитаем текущую мощность подстанции из распределенной
			allocatedWithoutCurrent := allocated - currentPowerMW

			// Получаем глобальные настройки
			config, err := h.configRepo.GetSystemConfig()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении настроек системы"})
				return
			}

			// Проверяем, не превысит ли новый лимит общую мощность компании
			if allocatedWithoutCurrent+newPowerMW > config.TotalPowerMW {
				freePower := config.TotalPowerMW - allocatedWithoutCurrent
				c.JSON(http.StatusBadRequest, gin.H{
					"error":           "Превышение общей мощности компании",
					"total_power_mw":  config.TotalPowerMW,
					"allocated_power": allocated,
					"free_power_mw":   freePower,
					"required_power":  newPowerMW - currentPowerMW,
					"unit":            "МВт",
				})
				return
			}
		}

		req.TotalCells = 0
		req.ParentID = nil
	}

	// Для ВЛ и КЛ - parent_id и total_cells не нужны
	if req.Type == "vl" || req.Type == "kl" {
		req.TotalCells = 0
		req.ParentID = nil
	}

	// Для ТП и КРУ проверяем наличие parent_id и количества ячеек
	if req.Type == "tp" || req.Type == "kru" {
		if req.ParentID == nil || *req.ParentID == 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Для ТП и КРУ необходимо указать родительскую подстанцию",
			})
			return
		}

		if req.TotalCells <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Для ТП и КРУ необходимо указать количество ячеек",
			})
			return
		}

		// Если меняется родитель или мощность, проверяем доступность на новой подстанции
		if (currentObject.ParentID == nil || *req.ParentID != *currentObject.ParentID) ||
			(req.PowerValue != currentObject.GetPowerInUnit(req.PowerUnit)) {

			// Конвертируем новую мощность в кВт
			var newPowerKW float64
			if req.ResourceType == "electricity" {
				switch req.PowerUnit {
				case "mw":
					newPowerKW = req.PowerValue * 1000
				case "kw":
					newPowerKW = req.PowerValue
				}
			}

			available, freePower, err := h.objectRepo.CheckParentPowerAvailability(*req.ParentID, newPowerKW)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Ошибка при проверке доступности мощности на подстанции",
				})
				return
			}

			if !available {
				c.JSON(http.StatusBadRequest, gin.H{
					"error":      "Недостаточно свободной мощности на подстанции",
					"free_power": freePower,
					"unit":       "кВт",
				})
				return
			}
		}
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

	// Проверяем, есть ли дочерние объекты
	children, err := h.objectRepo.GetChildren(id)
	if err == nil && len(children) > 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Невозможно удалить объект, так как у него есть дочерние объекты",
			"count": len(children),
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

	// Получаем единицу отображения
	displayUnit := "кВт"
	switch powerUnit {
	case "mw":
		displayUnit = "МВт"
	case "m3h":
		displayUnit = "м³/ч"
	case "m3d":
		displayUnit = "м³/сут"
	}

	c.JSON(http.StatusOK, gin.H{
		"available":  available,
		"free_power": freePower,
		"unit":       displayUnit,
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

	// Получаем дочерние объекты для подстанции
	var children []models.Object
	if object.Type == "substation" {
		children, _ = h.objectRepo.GetChildren(id)
	}

	// Получаем свободные ячейки для ТП/КРУ
	var availableCells []int
	if object.Type == "tp" || object.Type == "kru" {
		availableCells, _ = h.objectRepo.GetAvailableCells(id)
	}

	c.JSON(http.StatusOK, gin.H{
		"object":          object,
		"stats":           stats,
		"children":        children,
		"available_cells": availableCells,
	})
}
