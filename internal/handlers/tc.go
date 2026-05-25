package handlers

import (
	"encoding/base64"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"tech-spec-backend/internal/models"
	"tech-spec-backend/internal/repository"

	"github.com/gin-gonic/gin"
)

type TechnicalConditionHandler struct {
	tcRepo     *repository.TechnicalConditionRepository
	orgRepo    *repository.OrganizationRepository
	objectRepo *repository.ObjectRepository
	cellRepo   *repository.CellRepository
}

func NewTechnicalConditionHandler(
	tcRepo *repository.TechnicalConditionRepository,
	orgRepo *repository.OrganizationRepository,
	objectRepo *repository.ObjectRepository,
	cellRepo *repository.CellRepository,
) *TechnicalConditionHandler {
	return &TechnicalConditionHandler{
		tcRepo:     tcRepo,
		orgRepo:    orgRepo,
		objectRepo: objectRepo,
		cellRepo:   cellRepo,
	}
}

func (h *TechnicalConditionHandler) CreateTC(c *gin.Context) {
	var req models.CreateTCRequest

	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, err := h.orgRepo.GetByID(req.OrganizationID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Организация не найдена"})
		return
	}

	object, err := h.objectRepo.GetByID(req.ObjectID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Объект не найден"})
		return
	}

	if !models.ValidateTCPowerUnit(req.PowerUnit) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Недопустимая единица измерения. Допустимые: kw, mw"})
		return
	}

	if req.TCType == "temporary" && req.ExpiryDate == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Для временных ТУ необходимо указать дату окончания"})
		return
	}

	if req.CellID != nil {
		cell, err := h.cellRepo.GetByID(*req.CellID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Ячейка не найдена"})
			return
		}
		if cell.ObjectID != req.ObjectID {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Ячейка не принадлежит выбранному объекту"})
			return
		}

		if object.Type == "tp" && cell.Side != nil {
			var sidePowerKW float64
			var sideName string

			if *cell.Side == "high" {
				if object.PowerHigh != nil {
					sidePowerKW = *object.PowerHigh * 1000
				}
				sideName = "высокой стороны (ВН)"
			} else {
				if object.PowerLow != nil {
					sidePowerKW = *object.PowerLow * 1000
				}
				sideName = "низкой стороны (НН)"
			}

			var requiredKW float64
			if req.PowerUnit == "mw" {
				requiredKW = req.PowerAmount * 1000
			} else {
				requiredKW = req.PowerAmount
			}

			if requiredKW > sidePowerKW {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": fmt.Sprintf("Мощность ТУ (%.2f кВт) превышает пропускную способность %s (%.2f кВт)",
						requiredKW, sideName, sidePowerKW),
				})
				return
			}
		}
	}

	available, freePower, err := h.objectRepo.CheckObjectAvailability(req.ObjectID, req.PowerAmount, req.PowerUnit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при проверке доступности мощности"})
		return
	}

	if !available {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Недостаточно свободной мощности на объекте", "free": freePower, "unit": "кВт"})
		return
	}

	if req.DocumentFile == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Необходимо прикрепить PDF файл с техническими условиями"})
		return
	}

	documentBase64, documentFileName, err := h.saveUploadedFileToBase64(req.DocumentFile)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при сохранении файла: " + err.Error()})
		return
	}

	userID := c.GetInt("userID")
	tc, err := h.tcRepo.Create(&req, userID, documentBase64, documentFileName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, tc)
}

func (h *TechnicalConditionHandler) GetAllTC(c *gin.Context) {
	tcType := c.Query("tc_type")
	status := c.Query("status")
	objectID := c.Query("object_id")
	organizationID := c.Query("organization_id")
	search := c.Query("search")

	filter := &models.TCFilter{
		TCType: tcType,
		Status: status,
		Search: search,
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

func (h *TechnicalConditionHandler) UpdateTC(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	var req models.CreateTCRequest

	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, err = h.orgRepo.GetByID(req.OrganizationID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Организация не найдена"})
		return
	}

	object, err := h.objectRepo.GetByID(req.ObjectID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Объект не найден"})
		return
	}

	if !models.ValidateTCPowerUnit(req.PowerUnit) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Недопустимая единица измерения"})
		return
	}

	if req.CellID != nil {
		cell, err := h.cellRepo.GetByID(*req.CellID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Ячейка не найдена"})
			return
		}
		if cell.ObjectID != req.ObjectID {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Ячейка не принадлежит выбранному объекту"})
			return
		}

		if object.Type == "tp" && cell.Side != nil {
			var sidePowerKW float64
			var sideName string

			if *cell.Side == "high" {
				if object.PowerHigh != nil {
					sidePowerKW = *object.PowerHigh * 1000
				}
				sideName = "высокой стороны (ВН)"
			} else {
				if object.PowerLow != nil {
					sidePowerKW = *object.PowerLow * 1000
				}
				sideName = "низкой стороны (НН)"
			}

			var requiredKW float64
			if req.PowerUnit == "mw" {
				requiredKW = req.PowerAmount * 1000
			} else {
				requiredKW = req.PowerAmount
			}

			if requiredKW > sidePowerKW {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": fmt.Sprintf("Мощность ТУ (%.2f кВт) превышает пропускную способность %s (%.2f кВт)",
						requiredKW, sideName, sidePowerKW),
				})
				return
			}
		}
	}

	var documentBase64, documentFileName string
	if req.DocumentFile != nil {
		documentBase64, documentFileName, err = h.saveUploadedFileToBase64(req.DocumentFile)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при сохранении файла: " + err.Error()})
			return
		}
	}

	tc, err := h.tcRepo.Update(id, &req, documentBase64, documentFileName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, tc)
}

func (h *TechnicalConditionHandler) DeleteTC(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}

	err = h.tcRepo.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ТУ удалено"})
}

func (h *TechnicalConditionHandler) DownloadDocument(c *gin.Context) {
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

	if tc.DocumentFile == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "Документ не прикреплён"})
		return
	}

	pdfData, err := base64.StdEncoding.DecodeString(tc.DocumentFile)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при декодировании файла"})
		return
	}

	fileName := tc.DocumentFileName
	if fileName == "" {
		fileName = fmt.Sprintf("TU_%s.pdf", sanitizeFileName(tc.TCNumber))
	}

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", fileName))
	c.Data(http.StatusOK, "application/pdf", pdfData)
}

func (h *TechnicalConditionHandler) ViewDocument(c *gin.Context) {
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

	if tc.DocumentFile == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "Документ не прикреплён"})
		return
	}

	pdfData, err := base64.StdEncoding.DecodeString(tc.DocumentFile)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при декодировании файла"})
		return
	}

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", "inline")
	c.Data(http.StatusOK, "application/pdf", pdfData)
}

func (h *TechnicalConditionHandler) GetTCStats(c *gin.Context) {
	stats, err := h.tcRepo.GetStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении статистики"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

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

func (h *TechnicalConditionHandler) saveUploadedFileToBase64(fileHeader *multipart.FileHeader) (string, string, error) {
	file, err := fileHeader.Open()
	if err != nil {
		return "", "", fmt.Errorf("не удалось открыть файл: %w", err)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return "", "", fmt.Errorf("не удалось прочитать файл: %w", err)
	}

	contentType := http.DetectContentType(data)
	if !strings.Contains(contentType, "pdf") {
		return "", "", fmt.Errorf("разрешены только PDF файлы")
	}

	base64Data := base64.StdEncoding.EncodeToString(data)
	return base64Data, fileHeader.Filename, nil
}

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
