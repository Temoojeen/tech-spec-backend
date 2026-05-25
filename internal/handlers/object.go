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
	cellRepo   *repository.CellRepository
	configRepo *repository.ConfigRepository
}

func NewObjectHandler(objectRepo *repository.ObjectRepository, cellRepo *repository.CellRepository, configRepo *repository.ConfigRepository) *ObjectHandler {
	return &ObjectHandler{
		objectRepo: objectRepo,
		cellRepo:   cellRepo,
		configRepo: configRepo,
	}
}

func (h *ObjectHandler) CreateObject(c *gin.Context) {
	var req models.CreateObjectRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if !models.ValidatePowerUnit(req.PowerUnit) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Недопустимая единица измерения. Допустимые: mw, kw"})
		return
	}

	// Валидация ТП
	if req.Type == "tp" {
		if req.VoltageHigh == nil || req.PowerHigh == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Для ТП необходимо указать напряжение и мощность высокой стороны"})
			return
		}
		if req.VoltageLow == nil || req.PowerLow == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Для ТП необходимо указать напряжение и мощность низкой стороны"})
			return
		}
		if *req.PowerHigh+*req.PowerLow > req.PowerValue {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Сумма мощностей высокой и низкой стороны не может превышать общую мощность ТП"})
			return
		}
	}

	if req.Type == "substation" {
		var newPowerMW float64
		if req.PowerUnit == "mw" {
			newPowerMW = req.PowerValue
		} else {
			newPowerMW = req.PowerValue / 1000
		}

		allocated, err := h.configRepo.GetAllocatedPower()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при проверке распределенной мощности"})
			return
		}

		config, err := h.configRepo.GetSystemConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении настроек системы"})
			return
		}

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

		req.ParentID = nil
	}

	if req.Type == "vl" || req.Type == "kl" {
		req.ParentID = nil
	}

	if req.Type == "tp" || req.Type == "kru" {
		if req.ParentID == nil || *req.ParentID == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Для ТП и КРУ необходимо указать родительскую подстанцию"})
			return
		}

		parent, err := h.objectRepo.GetByID(*req.ParentID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Родительская подстанция не найдена"})
			return
		}
		if parent.Type != "substation" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Родительский объект должен быть подстанцией"})
			return
		}

		var newPowerKW float64
		switch req.PowerUnit {
		case "mw":
			newPowerKW = req.PowerValue * 1000
		case "kw":
			newPowerKW = req.PowerValue
		}

		available, freePower, err := h.objectRepo.CheckParentPowerAvailability(*req.ParentID, newPowerKW)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при проверке доступности мощности на подстанции"})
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

	object, err := h.objectRepo.Create(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при создании объекта"})
		return
	}

	// Создаём ячейки, если есть
	if len(req.Cells) > 0 {
		cells, err := h.cellRepo.CreateBatch(object.ID, req.Cells)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при создании ячеек"})
			return
		}
		object.Cells = cells
	}

	c.JSON(http.StatusCreated, object)
}

func (h *ObjectHandler) GetAllObjects(c *gin.Context) {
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

	// Загружаем ячейки
	cells, _ := h.cellRepo.GetByObjectID(id)
	object.Cells = cells

	c.JSON(http.StatusOK, object)
}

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

// GetObjectCells — получение ячеек объекта
func (h *ObjectHandler) GetObjectCells(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	cells, err := h.cellRepo.GetByObjectID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении ячеек"})
		return
	}

	availableCells, _ := h.cellRepo.GetAvailableCells(id)

	c.JSON(http.StatusOK, gin.H{
		"cells":           cells,
		"available_cells": availableCells,
	})
}

// AddCells — добавление новых ячеек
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

	object, err := h.objectRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Объект не найден"})
		return
	}

	if object.Type != "tp" && object.Type != "kru" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Нельзя добавить ячейки к данному типу объекта"})
		return
	}

	cells, err := h.cellRepo.CreateBatch(id, req.Cells)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при добавлении ячеек"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Ячейки успешно добавлены",
		"cells":   cells,
	})
}

// UpdateCell — обновление названия ячейки
func (h *ObjectHandler) UpdateCell(c *gin.Context) {
	cellID, err := strconv.Atoi(c.Param("cellId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID ячейки"})
		return
	}

	var req models.UpdateCellRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cell, err := h.cellRepo.Update(cellID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при обновлении ячейки"})
		return
	}

	c.JSON(http.StatusOK, cell)
}

// DeleteCell — удаление ячейки
func (h *ObjectHandler) DeleteCell(c *gin.Context) {
	cellID, err := strconv.Atoi(c.Param("cellId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID ячейки"})
		return
	}

	err = h.cellRepo.Delete(cellID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при удалении ячейки"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Ячейка удалена"})
}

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

func (h *ObjectHandler) UpdateObject(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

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

	if !models.ValidatePowerUnit(req.PowerUnit) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Недопустимая единица измерения"})
		return
	}

	if req.Type == "tp" {
		if req.VoltageHigh == nil || req.PowerHigh == nil || req.VoltageLow == nil || req.PowerLow == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Для ТП необходимо указать параметры высокой и низкой стороны"})
			return
		}
	}

	if req.Type == "substation" {
		var newPowerMW float64
		if req.PowerUnit == "mw" {
			newPowerMW = req.PowerValue
		} else {
			newPowerMW = req.PowerValue / 1000
		}

		currentPowerMW := currentObject.MaxPowerElectricityMW

		if newPowerMW > currentPowerMW {
			allocated, err := h.configRepo.GetAllocatedPower()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при проверке распределенной мощности"})
				return
			}

			allocatedWithoutCurrent := allocated - currentPowerMW

			config, err := h.configRepo.GetSystemConfig()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении настроек системы"})
				return
			}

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

		req.ParentID = nil
	}

	if req.Type == "vl" || req.Type == "kl" {
		req.ParentID = nil
	}

	object, err := h.objectRepo.Update(id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при обновлении объекта"})
		return
	}

	c.JSON(http.StatusOK, object)
}

func (h *ObjectHandler) DeleteObject(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	var tcCount int
	h.objectRepo.CheckRelatedTC(id, &tcCount)

	if tcCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Невозможно удалить объект, так как с ним связаны ТУ",
			"count": tcCount,
		})
		return
	}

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
		"unit":       "кВт",
	})
}

func (h *ObjectHandler) GetObjectSummary(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	object, err := h.objectRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Объект не найден"})
		return
	}

	cells, _ := h.cellRepo.GetByObjectID(id)
	object.Cells = cells

	stats, err := h.objectRepo.GetObjectStats(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении статистики"})
		return
	}

	var children []models.Object
	if object.Type == "substation" {
		children, _ = h.objectRepo.GetChildren(id)
	}

	availableCells, _ := h.cellRepo.GetAvailableCells(id)

	c.JSON(http.StatusOK, gin.H{
		"object":          object,
		"stats":           stats,
		"children":        children,
		"available_cells": availableCells,
	})
}
