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

	// Нормализуем мощность
	req.NormalizePower()

	object, err := h.objectRepo.Create(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при создании объекта"})
		return
	}

	c.JSON(http.StatusCreated, object)
}

// GetAllObjects - получение всех объектов
func (h *ObjectHandler) GetAllObjects(c *gin.Context) {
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

	// Нормализуем мощность
	req.NormalizePower()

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

	err = h.objectRepo.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при удалении объекта"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Объект удален"})
}
