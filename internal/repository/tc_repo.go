package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"tech-spec-backend/internal/models"
)

type TechnicalConditionRepository struct {
	db *sql.DB
}

func NewTechnicalConditionRepository(db *sql.DB) *TechnicalConditionRepository {
	return &TechnicalConditionRepository{db: db}
}

// Create - создание ТУ
func (r *TechnicalConditionRepository) Create(tc *models.CreateTCRequest, createdBy int) (*models.TechnicalCondition, error) {
	var condition models.TechnicalCondition
	query := `
        INSERT INTO technical_conditions 
        (organization_id, object_id, tc_type, resource_type, tc_number, 
         power_amount, power_unit, issue_date, expiry_date, document_link, notes, created_by)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
        RETURNING id, organization_id, object_id, tc_type, resource_type, tc_number, 
                  power_amount, power_unit, issue_date, expiry_date, status, 
                  document_link, notes, created_by, created_at, updated_at
    `

	err := r.db.QueryRow(
		query,
		tc.OrganizationID,
		tc.ObjectID,
		tc.TCType,
		tc.ResourceType,
		tc.TCNumber,
		tc.PowerAmount,
		tc.PowerUnit, // Добавлено поле power_unit
		tc.IssueDate,
		tc.ExpiryDate,
		tc.DocumentLink,
		tc.Notes,
		createdBy,
	).Scan(
		&condition.ID,
		&condition.OrganizationID,
		&condition.ObjectID,
		&condition.TCType,
		&condition.ResourceType,
		&condition.TCNumber,
		&condition.PowerAmount,
		&condition.PowerUnit, // Добавлено поле power_unit
		&condition.IssueDate,
		&condition.ExpiryDate,
		&condition.Status,
		&condition.DocumentLink,
		&condition.Notes,
		&condition.CreatedBy,
		&condition.CreatedAt,
		&condition.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("ошибка при создании ТУ: %w", err)
	}

	// Получаем название организации
	var orgName string
	err = r.db.QueryRow("SELECT name FROM organizations WHERE id = $1", condition.OrganizationID).Scan(&orgName)
	if err == nil {
		condition.Organization = orgName
	}

	// Получаем название и тип объекта
	var objName, objType string
	err = r.db.QueryRow("SELECT name, type FROM objects WHERE id = $1", condition.ObjectID).Scan(&objName, &objType)
	if err == nil {
		condition.ObjectName = objName
		condition.ObjectType = objType
	}

	return &condition, nil
}

// GetAll - получение всех ТУ с фильтрацией (ОБНОВЛЕННЫЙ МЕТОД)
func (r *TechnicalConditionRepository) GetAll(filter *models.TCFilter) ([]models.TechnicalCondition, error) {
	// Сначала обновляем статусы просроченных ТУ
	r.UpdateExpiredStatus()

	query := `
        SELECT 
            tc.id, tc.organization_id, o.name as organization_name, 
            tc.object_id, obj.name as object_name, obj.type as object_type,
            tc.tc_type, tc.resource_type, tc.tc_number, 
            tc.power_amount, tc.power_unit,
            tc.issue_date, tc.expiry_date, tc.status, 
            tc.document_link, tc.notes,
            tc.created_by, tc.created_at, tc.updated_at
        FROM technical_conditions tc
        JOIN organizations o ON tc.organization_id = o.id
        LEFT JOIN objects obj ON tc.object_id = obj.id
        WHERE 1=1
    `
	args := []interface{}{}
	argCount := 1

	// Фильтр по типу ресурса
	if filter != nil && filter.ResourceType != "" {
		query += " AND tc.resource_type = $" + fmt.Sprint(argCount)
		args = append(args, filter.ResourceType)
		argCount++
	}

	// Фильтр по типу ТУ
	if filter != nil && filter.TCType != "" {
		query += " AND tc.tc_type = $" + fmt.Sprint(argCount)
		args = append(args, filter.TCType)
		argCount++
	}

	// Фильтр по статусу
	if filter != nil && filter.Status != "" {
		query += " AND tc.status = $" + fmt.Sprint(argCount)
		args = append(args, filter.Status)
		argCount++
	}

	// Фильтр по организации
	if filter != nil && filter.OrganizationID > 0 {
		query += " AND tc.organization_id = $" + fmt.Sprint(argCount)
		args = append(args, filter.OrganizationID)
		argCount++
	}

	// Фильтр по объекту
	if filter != nil && filter.ObjectID > 0 {
		query += " AND tc.object_id = $" + fmt.Sprint(argCount)
		args = append(args, filter.ObjectID)
		argCount++
	}

	// Фильтр по дате начала
	if filter != nil && filter.DateFrom != nil {
		query += " AND tc.issue_date >= $" + fmt.Sprint(argCount)
		args = append(args, *filter.DateFrom)
		argCount++
	}

	// Фильтр по дате окончания
	if filter != nil && filter.DateTo != nil {
		query += " AND tc.issue_date <= $" + fmt.Sprint(argCount)
		args = append(args, *filter.DateTo)
		argCount++
	}

	// Поиск по тексту
	if filter != nil && filter.Search != "" {
		searchTerm := "%" + strings.ToLower(filter.Search) + "%"
		query += fmt.Sprintf(` AND (
			LOWER(o.name) LIKE $%d OR 
			LOWER(tc.tc_number) LIKE $%d OR 
			LOWER(obj.name) LIKE $%d
		)`, argCount, argCount+1, argCount+2)
		args = append(args, searchTerm, searchTerm, searchTerm)
		argCount += 3
	}

	query += " ORDER BY tc.issue_date DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("ошибка при получении списка ТУ: %w", err)
	}
	defer rows.Close()

	var conditions []models.TechnicalCondition
	for rows.Next() {
		var tc models.TechnicalCondition
		err := rows.Scan(
			&tc.ID,
			&tc.OrganizationID,
			&tc.Organization,
			&tc.ObjectID,
			&tc.ObjectName,
			&tc.ObjectType,
			&tc.TCType,
			&tc.ResourceType,
			&tc.TCNumber,
			&tc.PowerAmount,
			&tc.PowerUnit,
			&tc.IssueDate,
			&tc.ExpiryDate,
			&tc.Status,
			&tc.DocumentLink,
			&tc.Notes,
			&tc.CreatedBy,
			&tc.CreatedAt,
			&tc.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("ошибка при сканировании ТУ: %w", err)
		}
		conditions = append(conditions, tc)
	}

	return conditions, nil
}

// GetByID - получение ТУ по ID
func (r *TechnicalConditionRepository) GetByID(id int) (*models.TechnicalCondition, error) {
	// Сначала обновляем статусы просроченных ТУ
	r.UpdateExpiredStatus()

	var tc models.TechnicalCondition
	query := `
        SELECT 
            tc.id, tc.organization_id, o.name as organization_name, 
            tc.object_id, obj.name as object_name, obj.type as object_type,
            tc.tc_type, tc.resource_type, tc.tc_number, 
            tc.power_amount, tc.power_unit,
            tc.issue_date, tc.expiry_date, tc.status, 
            tc.document_link, tc.notes,
            tc.created_by, tc.created_at, tc.updated_at
        FROM technical_conditions tc
        JOIN organizations o ON tc.organization_id = o.id
        LEFT JOIN objects obj ON tc.object_id = obj.id
        WHERE tc.id = $1
    `

	err := r.db.QueryRow(query, id).Scan(
		&tc.ID,
		&tc.OrganizationID,
		&tc.Organization,
		&tc.ObjectID,
		&tc.ObjectName,
		&tc.ObjectType,
		&tc.TCType,
		&tc.ResourceType,
		&tc.TCNumber,
		&tc.PowerAmount,
		&tc.PowerUnit,
		&tc.IssueDate,
		&tc.ExpiryDate,
		&tc.Status,
		&tc.DocumentLink,
		&tc.Notes,
		&tc.CreatedBy,
		&tc.CreatedAt,
		&tc.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("ТУ с ID %d не найдено", id)
		}
		return nil, fmt.Errorf("ошибка при получении ТУ: %w", err)
	}

	return &tc, nil
}

// GetByObjectID - получение ТУ по ID объекта
func (r *TechnicalConditionRepository) GetByObjectID(objectID int) ([]models.TechnicalCondition, error) {
	filter := &models.TCFilter{
		ObjectID: objectID,
	}
	return r.GetAll(filter)
}

// GetByOrganizationID - получение ТУ по ID организации
func (r *TechnicalConditionRepository) GetByOrganizationID(organizationID int) ([]models.TechnicalCondition, error) {
	filter := &models.TCFilter{
		OrganizationID: organizationID,
	}
	return r.GetAll(filter)
}

// Update - обновление ТУ
func (r *TechnicalConditionRepository) Update(id int, tc *models.CreateTCRequest) (*models.TechnicalCondition, error) {
	var condition models.TechnicalCondition
	query := `
        UPDATE technical_conditions 
        SET organization_id = $1, object_id = $2, tc_type = $3, 
            resource_type = $4, tc_number = $5, power_amount = $6, 
            power_unit = $7, issue_date = $8, expiry_date = $9, 
            document_link = $10, notes = $11, updated_at = CURRENT_TIMESTAMP
        WHERE id = $12
        RETURNING id, organization_id, object_id, tc_type, resource_type, tc_number, 
                  power_amount, power_unit, issue_date, expiry_date, status, 
                  document_link, notes, created_by, created_at, updated_at
    `

	err := r.db.QueryRow(
		query,
		tc.OrganizationID,
		tc.ObjectID,
		tc.TCType,
		tc.ResourceType,
		tc.TCNumber,
		tc.PowerAmount,
		tc.PowerUnit,
		tc.IssueDate,
		tc.ExpiryDate,
		tc.DocumentLink,
		tc.Notes,
		id,
	).Scan(
		&condition.ID,
		&condition.OrganizationID,
		&condition.ObjectID,
		&condition.TCType,
		&condition.ResourceType,
		&condition.TCNumber,
		&condition.PowerAmount,
		&condition.PowerUnit,
		&condition.IssueDate,
		&condition.ExpiryDate,
		&condition.Status,
		&condition.DocumentLink,
		&condition.Notes,
		&condition.CreatedBy,
		&condition.CreatedAt,
		&condition.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("ТУ с ID %d не найдено", id)
		}
		return nil, fmt.Errorf("ошибка при обновлении ТУ: %w", err)
	}

	// Получаем название организации
	var orgName string
	err = r.db.QueryRow("SELECT name FROM organizations WHERE id = $1", condition.OrganizationID).Scan(&orgName)
	if err == nil {
		condition.Organization = orgName
	}

	// Получаем название и тип объекта
	var objName, objType string
	err = r.db.QueryRow("SELECT name, type FROM objects WHERE id = $1", condition.ObjectID).Scan(&objName, &objType)
	if err == nil {
		condition.ObjectName = objName
		condition.ObjectType = objType
	}

	return &condition, nil
}

// Delete - удаление ТУ
func (r *TechnicalConditionRepository) Delete(id int) error {
	result, err := r.db.Exec("DELETE FROM technical_conditions WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("ошибка при удалении ТУ: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка при проверке удаления: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("ТУ с ID %d не найдено", id)
	}

	return nil
}

// UpdateStatus - обновление статуса ТУ
func (r *TechnicalConditionRepository) UpdateStatus(id int, status string) error {
	_, err := r.db.Exec(
		"UPDATE technical_conditions SET status = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2",
		status, id,
	)
	return err
}

// UpdateExpiredStatus - обновляет статусы просроченных ТУ
func (r *TechnicalConditionRepository) UpdateExpiredStatus() error {
	// Обновляем статус для временных ТУ, у которых дата окончания прошла
	_, err := r.db.Exec(`
        UPDATE technical_conditions 
        SET status = 'expired', updated_at = CURRENT_TIMESTAMP
        WHERE tc_type = 'temporary' 
        AND expiry_date < CURRENT_DATE 
        AND status = 'active'
    `)
	return err
}

// GetStats - получение статистики по ТУ
func (r *TechnicalConditionRepository) GetStats() (*models.TCStats, error) {
	stats := &models.TCStats{}

	// Общее количество
	err := r.db.QueryRow(`SELECT COUNT(*) FROM technical_conditions`).Scan(&stats.TotalCount)
	if err != nil {
		return nil, fmt.Errorf("ошибка при подсчете общего количества: %w", err)
	}

	// Активные
	err = r.db.QueryRow(`SELECT COUNT(*) FROM technical_conditions WHERE status = 'active'`).Scan(&stats.ActiveCount)
	if err != nil {
		return nil, fmt.Errorf("ошибка при подсчете активных: %w", err)
	}

	// Истекшие
	err = r.db.QueryRow(`SELECT COUNT(*) FROM technical_conditions WHERE status = 'expired'`).Scan(&stats.ExpiredCount)
	if err != nil {
		return nil, fmt.Errorf("ошибка при подсчете истекших: %w", err)
	}

	// По электроснабжению
	err = r.db.QueryRow(`SELECT COUNT(*) FROM technical_conditions WHERE resource_type = 'electricity'`).Scan(&stats.ElectricityCount)
	if err != nil {
		return nil, fmt.Errorf("ошибка при подсчете по электроснабжению: %w", err)
	}

	// По водоснабжению
	err = r.db.QueryRow(`SELECT COUNT(*) FROM technical_conditions WHERE resource_type = 'water'`).Scan(&stats.WaterCount)
	if err != nil {
		return nil, fmt.Errorf("ошибка при подсчете по водоснабжению: %w", err)
	}

	// Суммарная мощность в кВт (конвертируем МВт в кВт)
	err = r.db.QueryRow(`
        SELECT COALESCE(SUM(
            CASE 
                WHEN resource_type = 'electricity' AND power_unit = 'mw' THEN power_amount * 1000
                WHEN resource_type = 'electricity' AND power_unit = 'kw' THEN power_amount
                ELSE 0
            END
        ), 0) FROM technical_conditions WHERE status = 'active'
    `).Scan(&stats.TotalPowerKW)
	if err != nil {
		return nil, fmt.Errorf("ошибка при подсчете суммарной мощности: %w", err)
	}

	// Суммарная мощность в м³/ч (конвертируем м³/сут в м³/ч)
	err = r.db.QueryRow(`
        SELECT COALESCE(SUM(
            CASE 
                WHEN resource_type = 'water' AND power_unit = 'm3d' THEN power_amount / 24
                WHEN resource_type = 'water' AND power_unit = 'm3h' THEN power_amount
                ELSE 0
            END
        ), 0) FROM technical_conditions WHERE status = 'active'
    `).Scan(&stats.TotalPowerM3H)
	if err != nil {
		return nil, fmt.Errorf("ошибка при подсчете суммарной мощности водоснабжения: %w", err)
	}

	return stats, nil
}

// GetExpiringTC - получение ТУ с истекающим сроком
func (r *TechnicalConditionRepository) GetExpiringTC(days int) ([]models.TechnicalCondition, error) {
	query := `
        SELECT 
            tc.id, tc.organization_id, o.name as organization_name, 
            tc.object_id, obj.name as object_name, obj.type as object_type,
            tc.tc_type, tc.resource_type, tc.tc_number, 
            tc.power_amount, tc.power_unit,
            tc.issue_date, tc.expiry_date, tc.status, 
            tc.document_link, tc.notes,
            tc.created_by, tc.created_at, tc.updated_at
        FROM technical_conditions tc
        JOIN organizations o ON tc.organization_id = o.id
        LEFT JOIN objects obj ON tc.object_id = obj.id
        WHERE tc.tc_type = 'temporary' 
        AND tc.status = 'active'
        AND tc.expiry_date BETWEEN CURRENT_DATE AND CURRENT_DATE + $1::integer
        ORDER BY tc.expiry_date ASC
    `

	rows, err := r.db.Query(query, days)
	if err != nil {
		return nil, fmt.Errorf("ошибка при получении истекающих ТУ: %w", err)
	}
	defer rows.Close()

	var conditions []models.TechnicalCondition
	for rows.Next() {
		var tc models.TechnicalCondition
		err := rows.Scan(
			&tc.ID,
			&tc.OrganizationID,
			&tc.Organization,
			&tc.ObjectID,
			&tc.ObjectName,
			&tc.ObjectType,
			&tc.TCType,
			&tc.ResourceType,
			&tc.TCNumber,
			&tc.PowerAmount,
			&tc.PowerUnit,
			&tc.IssueDate,
			&tc.ExpiryDate,
			&tc.Status,
			&tc.DocumentLink,
			&tc.Notes,
			&tc.CreatedBy,
			&tc.CreatedAt,
			&tc.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("ошибка при сканировании ТУ: %w", err)
		}
		conditions = append(conditions, tc)
	}

	return conditions, nil
}
