package repository

import (
	"database/sql"
	"strconv"
	"tech-spec-backend/internal/models"
)

type TechnicalConditionRepository struct {
	db *sql.DB
}

func NewTechnicalConditionRepository(db *sql.DB) *TechnicalConditionRepository {
	return &TechnicalConditionRepository{db: db}
}

// Создание ТУ
func (r *TechnicalConditionRepository) Create(tc *models.CreateTCRequest, createdBy int) (*models.TechnicalCondition, error) {
	var condition models.TechnicalCondition
	query := `
        INSERT INTO technical_conditions 
        (organization_id, object_id, tc_type, resource_type, tc_number, power_amount, issue_date, expiry_date, document_link, notes, created_by)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
        RETURNING id, organization_id, object_id, tc_type, resource_type, tc_number, power_amount, 
                  issue_date, expiry_date, status, document_link, notes, created_by, created_at, updated_at
    `

	err := r.db.QueryRow(
		query,
		tc.OrganizationID,
		tc.ObjectID, // Добавлено поле object_id
		tc.TCType,
		tc.ResourceType,
		tc.TCNumber,
		tc.PowerAmount,
		tc.IssueDate,
		tc.ExpiryDate,
		tc.DocumentLink,
		tc.Notes,
		createdBy,
	).Scan(
		&condition.ID,
		&condition.OrganizationID,
		&condition.ObjectID, // Добавлено поле object_id
		&condition.TCType,
		&condition.ResourceType,
		&condition.TCNumber,
		&condition.PowerAmount,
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
		return nil, err
	}

	// Получаем название организации
	var orgName string
	err = r.db.QueryRow("SELECT name FROM organizations WHERE id = $1", condition.OrganizationID).Scan(&orgName)
	if err == nil {
		condition.Organization = orgName
	}

	// Получаем название объекта
	var objName string
	err = r.db.QueryRow("SELECT name FROM objects WHERE id = $1", condition.ObjectID).Scan(&objName)
	if err == nil {
		condition.ObjectName = objName
	}

	return &condition, nil
}

// Получение всех ТУ с фильтрацией
func (r *TechnicalConditionRepository) GetAll(resourceType, tcType string) ([]models.TechnicalCondition, error) {
	// Сначала обновляем статусы просроченных ТУ
	r.UpdateExpiredStatus()

	query := `
        SELECT tc.id, tc.organization_id, o.name as organization_name, 
               tc.object_id, obj.name as object_name,
               tc.tc_type, tc.resource_type, tc.tc_number, tc.power_amount,
               tc.issue_date, tc.expiry_date, tc.status, tc.document_link, tc.notes,
               tc.created_by, tc.created_at, tc.updated_at
        FROM technical_conditions tc
        JOIN organizations o ON tc.organization_id = o.id
        LEFT JOIN objects obj ON tc.object_id = obj.id
        WHERE 1=1
    `
	args := []interface{}{}
	argCount := 1

	if resourceType != "" {
		query += " AND tc.resource_type = $" + strconv.Itoa(argCount)
		args = append(args, resourceType)
		argCount++
	}

	if tcType != "" {
		query += " AND tc.tc_type = $" + strconv.Itoa(argCount)
		args = append(args, tcType)
		argCount++
	}

	query += " ORDER BY tc.issue_date DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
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
			&tc.TCType,
			&tc.ResourceType,
			&tc.TCNumber,
			&tc.PowerAmount,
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
			return nil, err
		}
		conditions = append(conditions, tc)
	}

	return conditions, nil
}

// Получение ТУ по ID
func (r *TechnicalConditionRepository) GetByID(id int) (*models.TechnicalCondition, error) {
	// Сначала обновляем статусы просроченных ТУ
	r.UpdateExpiredStatus()

	var tc models.TechnicalCondition
	query := `
        SELECT tc.id, tc.organization_id, o.name as organization_name, 
               tc.object_id, obj.name as object_name,
               tc.tc_type, tc.resource_type, tc.tc_number, tc.power_amount,
               tc.issue_date, tc.expiry_date, tc.status, tc.document_link, tc.notes,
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
		&tc.TCType,
		&tc.ResourceType,
		&tc.TCNumber,
		&tc.PowerAmount,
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
		return nil, err
	}

	return &tc, nil
}

// Обновление ТУ
func (r *TechnicalConditionRepository) Update(id int, tc *models.CreateTCRequest) (*models.TechnicalCondition, error) {
	var condition models.TechnicalCondition
	query := `
        UPDATE technical_conditions 
        SET organization_id = $1, object_id = $2, tc_type = $3, resource_type = $4, 
            tc_number = $5, power_amount = $6, issue_date = $7, 
            expiry_date = $8, document_link = $9, notes = $10,
            updated_at = CURRENT_TIMESTAMP
        WHERE id = $11
        RETURNING id, organization_id, object_id, tc_type, resource_type, tc_number, power_amount, 
                  issue_date, expiry_date, status, document_link, notes, created_by, created_at, updated_at
    `

	err := r.db.QueryRow(
		query,
		tc.OrganizationID,
		tc.ObjectID, // Добавлено поле object_id
		tc.TCType,
		tc.ResourceType,
		tc.TCNumber,
		tc.PowerAmount,
		tc.IssueDate,
		tc.ExpiryDate,
		tc.DocumentLink,
		tc.Notes,
		id,
	).Scan(
		&condition.ID,
		&condition.OrganizationID,
		&condition.ObjectID, // Добавлено поле object_id
		&condition.TCType,
		&condition.ResourceType,
		&condition.TCNumber,
		&condition.PowerAmount,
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
		return nil, err
	}

	// Получаем название организации
	var orgName string
	err = r.db.QueryRow("SELECT name FROM organizations WHERE id = $1", condition.OrganizationID).Scan(&orgName)
	if err == nil {
		condition.Organization = orgName
	}

	// Получаем название объекта
	var objName string
	err = r.db.QueryRow("SELECT name FROM objects WHERE id = $1", condition.ObjectID).Scan(&objName)
	if err == nil {
		condition.ObjectName = objName
	}

	return &condition, nil
}

// Удаление ТУ
func (r *TechnicalConditionRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM technical_conditions WHERE id = $1", id)
	return err
}

// Обновление статуса ТУ (просрочено/активно)
func (r *TechnicalConditionRepository) UpdateStatus(id int, status string) error {
	_, err := r.db.Exec("UPDATE technical_conditions SET status = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2", status, id)
	return err
}

// UpdateExpiredStatus обновляет статусы просроченных ТУ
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
