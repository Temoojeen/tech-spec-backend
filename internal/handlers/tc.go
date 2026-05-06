package handlers

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"tech-spec-backend/internal/models"
	"tech-spec-backend/internal/repository"
	"time"

	"github.com/gin-gonic/gin"
)

type TechnicalConditionHandler struct {
	tcRepo     *repository.TechnicalConditionRepository
	orgRepo    *repository.OrganizationRepository
	objectRepo *repository.ObjectRepository
}

func NewTechnicalConditionHandler(
	tcRepo *repository.TechnicalConditionRepository,
	orgRepo *repository.OrganizationRepository,
	objectRepo *repository.ObjectRepository,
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

	// Принимаем multipart/form-data
	if err := c.ShouldBind(&req); err != nil {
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
	if !models.ValidateTCPowerUnit(req.ResourceType, req.PowerUnit) {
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

	// Проверяем, что объект не является подстанцией
	if object.Type == "substation" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "ТУ нельзя выдать напрямую на подстанцию. Выберите ТП, КРУ, ВЛ или КЛ",
		})
		return
	}

	// Для ВЛ и КЛ ячейка не требуется, устанавливаем 0
	if object.Type == "vl" || object.Type == "kl" {
		req.CellNumber = 0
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

	// Проверяем ячейку только для ТП и КРУ
	if object.Type == "tp" || object.Type == "kru" {
		// Проверяем, что номер ячейки в допустимых пределах
		if req.CellNumber < 1 || req.CellNumber > object.TotalCells {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":           "Недопустимый номер ячейки",
				"available_range": []int{1, object.TotalCells},
			})
			return
		}

		// Проверяем, свободна ли ячейка
		existingTC, err := h.tcRepo.GetByCellNumber(req.ObjectID, req.CellNumber)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при проверке ячейки"})
			return
		}
		if existingTC != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":       "Ячейка уже занята",
				"cell":        req.CellNumber,
				"tc_number":   existingTC.TCNumber,
				"expiry_date": existingTC.ExpiryDate,
			})
			return
		}
	}

	// Проверяем наличие PDF файла (обязательно)
	if req.DocumentFile == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Необходимо прикрепить PDF файл с техническими условиями"})
		return
	}

	// Сохраняем PDF файл
	documentFilePath, err := h.saveUploadedFile(req.DocumentFile, "tc")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при сохранении файла: " + err.Error()})
		return
	}

	userID := c.GetInt("userID")
	tc, err := h.tcRepo.Create(&req, userID, documentFilePath)
	if err != nil {
		// Удаляем сохранённый файл если создание ТУ не удалось
		os.Remove(documentFilePath)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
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

// GetTCDetails - получение детальной информации о ТУ
func (h *TechnicalConditionHandler) GetTCDetails(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	details, err := h.tcRepo.GetByIDWithDetails(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ТУ не найдено"})
		return
	}

	c.JSON(http.StatusOK, details)
}

// UpdateTC - обновление ТУ
func (h *TechnicalConditionHandler) UpdateTC(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	var req models.CreateTCRequest

	// Принимаем multipart/form-data
	if err := c.ShouldBind(&req); err != nil {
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
	if !models.ValidateTCPowerUnit(req.ResourceType, req.PowerUnit) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Недопустимая единица измерения для данного типа ресурса",
		})
		return
	}

	// Проверяем, что объект не является подстанцией
	if object.Type == "substation" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "ТУ нельзя выдать напрямую на подстанцию. Выберите ТП, КРУ, ВЛ или КЛ",
		})
		return
	}

	// Для ВЛ и КЛ ячейка не требуется, устанавливаем 0
	if object.Type == "vl" || object.Type == "kl" {
		req.CellNumber = 0
	}

	// Проверяем ячейку только для ТП и КРУ
	if object.Type == "tp" || object.Type == "kru" {
		// Проверяем, что номер ячейки в допустимых пределах
		if req.CellNumber < 1 || req.CellNumber > object.TotalCells {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":           "Недопустимый номер ячейки",
				"available_range": []int{1, object.TotalCells},
			})
			return
		}
	}

	// Обработка PDF файла (опционально при обновлении)
	var documentFilePath string
	if req.DocumentFile != nil {
		// Сохраняем новый файл
		documentFilePath, err = h.saveUploadedFile(req.DocumentFile, "tc")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при сохранении файла: " + err.Error()})
			return
		}

		// Удаляем старый файл если он был
		oldFilePath, _ := h.tcRepo.GetDocumentFilePath(id)
		if oldFilePath != "" {
			os.Remove(oldFilePath)
		}
	}

	tc, err := h.tcRepo.Update(id, &req, documentFilePath)
	if err != nil {
		// Удаляем новый файл если обновление не удалось
		if documentFilePath != "" {
			os.Remove(documentFilePath)
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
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

	// Удаляем файл документа перед удалением записи
	filePath, _ := h.tcRepo.GetDocumentFilePath(id)
	if filePath != "" {
		os.Remove(filePath)
	}

	err = h.tcRepo.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ТУ удалено"})
}

// DownloadDocument - скачивание PDF документа ТУ
func (h *TechnicalConditionHandler) DownloadDocument(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	// Получаем путь к файлу
	filePath, err := h.tcRepo.GetDocumentFilePath(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Документ не найден"})
		return
	}

	if filePath == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "Документ не прикреплён"})
		return
	}

	// Проверяем существование файла
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Файл документа не найден на сервере"})
		return
	}

	// Получаем информацию о ТУ для имени файла
	tc, err := h.tcRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ТУ не найдено"})
		return
	}

	// Формируем безопасное имя файла
	safeFileName := fmt.Sprintf("TU_%s_%s.pdf",
		sanitizeFileName(tc.TCNumber),
		sanitizeFileName(tc.Organization),
	)

	// Отдаём файл
	c.FileAttachment(filePath, safeFileName)
}

// ViewDocument - просмотр PDF документа ТУ в браузере (inline)
func (h *TechnicalConditionHandler) ViewDocument(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	// Получаем путь к файлу
	filePath, err := h.tcRepo.GetDocumentFilePath(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Документ не найден"})
		return
	}

	if filePath == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "Документ не прикреплён"})
		return
	}

	// Проверяем существование файла
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Файл документа не найден на сервере"})
		return
	}

	// Отдаём файл для просмотра в браузере (inline)
	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", "inline")
	c.File(filePath)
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

// GetCellInfo - получение информации о ячейке
func (h *TechnicalConditionHandler) GetCellInfo(c *gin.Context) {
	objectID, err := strconv.Atoi(c.Param("objectId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID объекта"})
		return
	}

	cellNumber, err := strconv.Atoi(c.Param("cellNumber"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный номер ячейки"})
		return
	}

	// Проверяем существование объекта
	object, err := h.objectRepo.GetByID(objectID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Объект не найден"})
		return
	}

	// Для ВЛ и КЛ ячеек нет
	if object.Type == "vl" || object.Type == "kl" || object.Type == "substation" {
		c.JSON(http.StatusOK, gin.H{
			"object_id":   objectID,
			"object_name": object.Name,
			"cell_number": 0,
			"status":      "no_cells",
			"message":     "Данный тип объекта не имеет ячеек",
		})
		return
	}

	// Проверяем, что ячейка существует
	if cellNumber < 1 || cellNumber > object.TotalCells {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":           "Ячейка не существует",
			"available_range": []int{1, object.TotalCells},
		})
		return
	}

	// Получаем ТУ на этой ячейке (если есть)
	tc, err := h.tcRepo.GetByCellNumber(objectID, cellNumber)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении информации о ячейке"})
		return
	}

	if tc == nil {
		c.JSON(http.StatusOK, gin.H{
			"object_id":   objectID,
			"object_name": object.Name,
			"cell_number": cellNumber,
			"status":      "free",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"object_id":    objectID,
		"object_name":  object.Name,
		"cell_number":  cellNumber,
		"status":       "occupied",
		"tc_id":        tc.ID,
		"tc_number":    tc.TCNumber,
		"organization": tc.Organization,
		"power_amount": tc.PowerAmount,
		"power_unit":   tc.PowerUnit,
		"expiry_date":  tc.ExpiryDate,
	})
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

	availableCells, _ := h.objectRepo.GetAvailableCells(objectID)

	c.JSON(http.StatusOK, gin.H{
		"available":       available,
		"free_power":      freePower,
		"unit":            models.GetUnitDisplayName(powerUnit),
		"available_cells": availableCells,
	})
}

// saveUploadedFile - сохраняет загруженный файл и возвращает путь
func (h *TechnicalConditionHandler) saveUploadedFile(file *multipart.FileHeader, prefix string) (string, error) {
	// Создаём директорию если не существует
	uploadDir := filepath.Join("uploads", prefix)
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return "", fmt.Errorf("не удалось создать директорию для загрузки: %w", err)
	}

	// Генерируем уникальное имя файла
	timestamp := time.Now().UnixNano()
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".pdf" {
		return "", fmt.Errorf("разрешены только PDF файлы")
	}

	fileName := fmt.Sprintf("%s_%d%s", prefix, timestamp, ext)
	filePath := filepath.Join(uploadDir, fileName)

	// Открываем исходный файл
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("не удалось открыть загруженный файл: %w", err)
	}
	defer src.Close()

	// Создаём целевой файл
	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("не удалось создать файл: %w", err)
	}
	defer dst.Close()

	// Копируем содержимое
	if _, err := io.Copy(dst, src); err != nil {
		return "", fmt.Errorf("не удалось сохранить файл: %w", err)
	}

	return filePath, nil
}

// sanitizeFileName - очищает строку для использования в имени файла
func sanitizeFileName(name string) string {
	replacer := strings.NewReplacer(
		" ", "_",
		"\"", "",
		"'", "",
		"\\", "",
		"/", "_",
		":", "_",
		"*", "_",
		"?", "_",
		"<", "_",
		">", "_",
		"|", "_",
		"&", "_",
		"%", "_",
		"#", "_",
	)
	return replacer.Replace(name)
}
