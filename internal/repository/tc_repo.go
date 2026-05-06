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
func (r *TechnicalConditionRepository) Create(tc *models.CreateTCRequest, createdBy int, documentFilePath string) (*models.TechnicalCondition, error) {
	// Проверяем, свободна ли ячейка
	var occupied int
	err := r.db.QueryRow(`
		SELECT COUNT(*) FROM technical_conditions 
		WHERE object_id = $1 AND cell_number = $2 AND status = 'active'
	`, tc.ObjectID, tc.CellNumber).Scan(&occupied)

	if err != nil {
		return nil, fmt.Errorf("ошибка при проверке ячейки: %w", err)
	}

	if occupied > 0 {
		return nil, fmt.Errorf("ячейка %d уже занята", tc.CellNumber)
	}

	// Проверяем, что ячейка существует в объекте
	var totalCells int
	err = r.db.QueryRow(`SELECT total_cells FROM objects WHERE id = $1`, tc.ObjectID).Scan(&totalCells)
	if err != nil {
		return nil, fmt.Errorf("ошибка при проверке объекта: %w", err)
	}

	if tc.CellNumber > totalCells {
		return nil, fmt.Errorf("ячейка %d не существует. Доступны ячейки 1-%d", tc.CellNumber, totalCells)
	}

	var condition models.TechnicalCondition
	query := `
        INSERT INTO technical_conditions 
        (organization_id, object_id, cell_number, tc_type, resource_type, tc_number, 
         power_amount, power_unit, issue_date, expiry_date, document_link, document_file, notes, created_by)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
        RETURNING id, organization_id, object_id, cell_number, tc_type, resource_type, tc_number, 
                  power_amount, power_unit, issue_date, expiry_date, status, 
                  document_link, document_file, notes, created_by, created_at, updated_at
    `

	err = r.db.QueryRow(
		query,
		tc.OrganizationID,
		tc.ObjectID,
		tc.CellNumber,
		tc.TCType,
		tc.ResourceType,
		tc.TCNumber,
		tc.PowerAmount,
		tc.PowerUnit,
		tc.IssueDate,
		tc.ExpiryDate,
		tc.DocumentLink,
		documentFilePath,
		tc.Notes,
		createdBy,
	).Scan(
		&condition.ID,
		&condition.OrganizationID,
		&condition.ObjectID,
		&condition.CellNumber,
		&condition.TCType,
		&condition.ResourceType,
		&condition.TCNumber,
		&condition.PowerAmount,
		&condition.PowerUnit,
		&condition.IssueDate,
		&condition.ExpiryDate,
		&condition.Status,
		&condition.DocumentLink,
		&condition.DocumentFile,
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

	// Получаем имя создателя
	var createdByName string
	err = r.db.QueryRow("SELECT username FROM users WHERE id = $1", condition.CreatedBy).Scan(&createdByName)
	if err == nil {
		condition.CreatedByName = createdByName
	}

	return &condition, nil
}

// GetAll - получение всех ТУ с фильтрацией
func (r *TechnicalConditionRepository) GetAll(filter *models.TCFilter) ([]models.TechnicalCondition, error) {
	// Сначала обновляем статусы просроченных ТУ
	r.UpdateExpiredStatus()

	query := `
        SELECT 
            tc.id, tc.organization_id, o.name as organization_name, 
            tc.object_id, obj.name as object_name, obj.type as object_type,
            tc.cell_number,
            tc.tc_type, tc.resource_type, tc.tc_number, 
            tc.power_amount, tc.power_unit,
            tc.issue_date, tc.expiry_date, tc.status, 
            tc.document_link, COALESCE(tc.document_file, '') as document_file, tc.notes,
            tc.created_by, COALESCE(u.username, '') as created_by_name,
            tc.created_at, tc.updated_at
        FROM technical_conditions tc
        JOIN organizations o ON tc.organization_id = o.id
        JOIN objects obj ON tc.object_id = obj.id
        LEFT JOIN users u ON tc.created_by = u.id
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
			LOWER(obj.name) LIKE $%d OR
			CAST(tc.cell_number AS TEXT) LIKE $%d
		)`, argCount, argCount+1, argCount+2, argCount+3)
		args = append(args, searchTerm, searchTerm, searchTerm, searchTerm)
		argCount += 4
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
			&tc.CellNumber,
			&tc.TCType,
			&tc.ResourceType,
			&tc.TCNumber,
			&tc.PowerAmount,
			&tc.PowerUnit,
			&tc.IssueDate,
			&tc.ExpiryDate,
			&tc.Status,
			&tc.DocumentLink,
			&tc.DocumentFile,
			&tc.Notes,
			&tc.CreatedBy,
			&tc.CreatedByName,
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
            tc.cell_number,
            tc.tc_type, tc.resource_type, tc.tc_number, 
            tc.power_amount, tc.power_unit,
            tc.issue_date, tc.expiry_date, tc.status, 
            tc.document_link, COALESCE(tc.document_file, '') as document_file, tc.notes,
            tc.created_by, COALESCE(u.username, '') as created_by_name,
            tc.created_at, tc.updated_at
        FROM technical_conditions tc
        JOIN organizations o ON tc.organization_id = o.id
        JOIN objects obj ON tc.object_id = obj.id
        LEFT JOIN users u ON tc.created_by = u.id
        WHERE tc.id = $1
    `

	err := r.db.QueryRow(query, id).Scan(
		&tc.ID,
		&tc.OrganizationID,
		&tc.Organization,
		&tc.ObjectID,
		&tc.ObjectName,
		&tc.ObjectType,
		&tc.CellNumber,
		&tc.TCType,
		&tc.ResourceType,
		&tc.TCNumber,
		&tc.PowerAmount,
		&tc.PowerUnit,
		&tc.IssueDate,
		&tc.ExpiryDate,
		&tc.Status,
		&tc.DocumentLink,
		&tc.DocumentFile,
		&tc.Notes,
		&tc.CreatedBy,
		&tc.CreatedByName,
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

// GetByIDWithDetails - получение ТУ с полной информацией об организации и объекте
func (r *TechnicalConditionRepository) GetByIDWithDetails(id int) (*models.TCDetails, error) {
	tc, err := r.GetByID(id)
	if err != nil {
		return nil, err
	}

	details := &models.TCDetails{
		TechnicalCondition: *tc,
	}

	// Получаем детальную информацию об организации
	var org models.Organization
	var bin, address, contactPerson, contactPhone sql.NullString
	err = r.db.QueryRow(`
		SELECT id, name, bin, address, contact_person, contact_phone, created_at, updated_at
		FROM organizations WHERE id = $1
	`, tc.OrganizationID).Scan(
		&org.ID, &org.Name, &bin, &address, &contactPerson, &contactPhone,
		&org.CreatedAt, &org.UpdatedAt,
	)
	if err == nil {
		org.BIN = getStringValue(bin)
		org.Address = getStringValue(address)
		org.ContactPerson = getStringValue(contactPerson)
		org.ContactPhone = getStringValue(contactPhone)
		details.OrganizationDetails = &org
	}

	// Получаем детальную информацию об объекте
	var obj models.Object
	err = r.db.QueryRow(`
		SELECT 
			id, name, type, resource_type, parent_id,
			max_power_electricity_mw, max_power_electricity_kw,
			max_power_water_m3h, max_power_water_m3d,
			total_cells, description, created_at, updated_at
		FROM objects WHERE id = $1
	`, tc.ObjectID).Scan(
		&obj.ID, &obj.Name, &obj.Type, &obj.ResourceType, &obj.ParentID,
		&obj.MaxPowerElectricityMW, &obj.MaxPowerElectricityKW,
		&obj.MaxPowerWaterM3H, &obj.MaxPowerWaterM3D,
		&obj.TotalCells, &obj.Description,
		&obj.CreatedAt, &obj.UpdatedAt,
	)
	if err == nil {
		details.ObjectDetails = &obj
	}

	return details, nil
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

// GetByCellNumber - получение ТУ по номеру ячейки
func (r *TechnicalConditionRepository) GetByCellNumber(objectID int, cellNumber int) (*models.TechnicalCondition, error) {
	var tc models.TechnicalCondition
	query := `
        SELECT 
            tc.id, tc.organization_id, o.name as organization_name, 
            tc.object_id, obj.name as object_name, obj.type as object_type,
            tc.cell_number,
            tc.tc_type, tc.resource_type, tc.tc_number, 
            tc.power_amount, tc.power_unit,
            tc.issue_date, tc.expiry_date, tc.status, 
            tc.document_link, COALESCE(tc.document_file, '') as document_file, tc.notes,
            tc.created_by, COALESCE(u.username, '') as created_by_name,
            tc.created_at, tc.updated_at
        FROM technical_conditions tc
        JOIN organizations o ON tc.organization_id = o.id
        JOIN objects obj ON tc.object_id = obj.id
        LEFT JOIN users u ON tc.created_by = u.id
        WHERE tc.object_id = $1 AND tc.cell_number = $2 AND tc.status = 'active'
    `

	err := r.db.QueryRow(query, objectID, cellNumber).Scan(
		&tc.ID,
		&tc.OrganizationID,
		&tc.Organization,
		&tc.ObjectID,
		&tc.ObjectName,
		&tc.ObjectType,
		&tc.CellNumber,
		&tc.TCType,
		&tc.ResourceType,
		&tc.TCNumber,
		&tc.PowerAmount,
		&tc.PowerUnit,
		&tc.IssueDate,
		&tc.ExpiryDate,
		&tc.Status,
		&tc.DocumentLink,
		&tc.DocumentFile,
		&tc.Notes,
		&tc.CreatedBy,
		&tc.CreatedByName,
		&tc.CreatedAt,
		&tc.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Ячейка свободна
		}
		return nil, fmt.Errorf("ошибка при получении ТУ по ячейке: %w", err)
	}

	return &tc, nil
}

// Update - обновление ТУ
func (r *TechnicalConditionRepository) Update(id int, tc *models.CreateTCRequest, documentFilePath string) (*models.TechnicalCondition, error) {
	// Проверяем, свободна ли новая ячейка (если она изменилась)
	var currentCell int
	err := r.db.QueryRow(`SELECT cell_number FROM technical_conditions WHERE id = $1`, id).Scan(&currentCell)
	if err != nil {
		return nil, fmt.Errorf("ошибка при получении текущей ячейки: %w", err)
	}

	if currentCell != tc.CellNumber {
		// Проверяем, свободна ли новая ячейка
		var occupied int
		err = r.db.QueryRow(`
			SELECT COUNT(*) FROM technical_conditions 
			WHERE object_id = $1 AND cell_number = $2 AND status = 'active' AND id != $3
		`, tc.ObjectID, tc.CellNumber, id).Scan(&occupied)

		if err != nil {
			return nil, fmt.Errorf("ошибка при проверке ячейки: %w", err)
		}

		if occupied > 0 {
			return nil, fmt.Errorf("ячейка %d уже занята", tc.CellNumber)
		}
	}

	var condition models.TechnicalCondition
	query := `
        UPDATE technical_conditions 
        SET organization_id = $1, object_id = $2, cell_number = $3, tc_type = $4, 
            resource_type = $5, tc_number = $6, power_amount = $7, 
            power_unit = $8, issue_date = $9, expiry_date = $10, 
            document_link = $11, document_file = COALESCE($12, document_file), 
            notes = $13, updated_at = CURRENT_TIMESTAMP
        WHERE id = $14
        RETURNING id, organization_id, object_id, cell_number, tc_type, resource_type, tc_number, 
                  power_amount, power_unit, issue_date, expiry_date, status, 
                  document_link, document_file, notes, created_by, created_at, updated_at
    `

	err = r.db.QueryRow(
		query,
		tc.OrganizationID,
		tc.ObjectID,
		tc.CellNumber,
		tc.TCType,
		tc.ResourceType,
		tc.TCNumber,
		tc.PowerAmount,
		tc.PowerUnit,
		tc.IssueDate,
		tc.ExpiryDate,
		tc.DocumentLink,
		documentFilePath, // Если пустая строка, COALESCE оставит старый файл
		tc.Notes,
		id,
	).Scan(
		&condition.ID,
		&condition.OrganizationID,
		&condition.ObjectID,
		&condition.CellNumber,
		&condition.TCType,
		&condition.ResourceType,
		&condition.TCNumber,
		&condition.PowerAmount,
		&condition.PowerUnit,
		&condition.IssueDate,
		&condition.ExpiryDate,
		&condition.Status,
		&condition.DocumentLink,
		&condition.DocumentFile,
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

	// Получаем имя создателя
	var createdByName string
	err = r.db.QueryRow("SELECT username FROM users WHERE id = $1", condition.CreatedBy).Scan(&createdByName)
	if err == nil {
		condition.CreatedByName = createdByName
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

// GetDocumentFilePath - получает путь к файлу документа
func (r *TechnicalConditionRepository) GetDocumentFilePath(id int) (string, error) {
	var filePath string
	err := r.db.QueryRow(`
		SELECT COALESCE(document_file, '') FROM technical_conditions WHERE id = $1
	`, id).Scan(&filePath)

	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("ТУ с ID %d не найдено", id)
		}
		return "", err
	}

	return filePath, nil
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

	// Суммарная мощность в кВт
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

	// Суммарная мощность в м³/ч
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
            tc.cell_number,
            tc.tc_type, tc.resource_type, tc.tc_number, 
            tc.power_amount, tc.power_unit,
            tc.issue_date, tc.expiry_date, tc.status, 
            tc.document_link, COALESCE(tc.document_file, '') as document_file, tc.notes,
            tc.created_by, COALESCE(u.username, '') as created_by_name,
            tc.created_at, tc.updated_at
        FROM technical_conditions tc
        JOIN organizations o ON tc.organization_id = o.id
        JOIN objects obj ON tc.object_id = obj.id
        LEFT JOIN users u ON tc.created_by = u.id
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
			&tc.CellNumber,
			&tc.TCType,
			&tc.ResourceType,
			&tc.TCNumber,
			&tc.PowerAmount,
			&tc.PowerUnit,
			&tc.IssueDate,
			&tc.ExpiryDate,
			&tc.Status,
			&tc.DocumentLink,
			&tc.DocumentFile,
			&tc.Notes,
			&tc.CreatedBy,
			&tc.CreatedByName,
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
