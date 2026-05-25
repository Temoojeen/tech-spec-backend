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

func (r *TechnicalConditionRepository) Create(tc *models.CreateTCRequest, createdBy int, documentBase64 string, documentFileName string) (*models.TechnicalCondition, error) {
	if tc.CellID != nil {
		var occupied int
		err := r.db.QueryRow(`
			SELECT COUNT(*) FROM technical_conditions 
			WHERE cell_id = $1 AND status = 'active'
		`, *tc.CellID).Scan(&occupied)

		if err != nil {
			return nil, fmt.Errorf("ошибка при проверке ячейки: %w", err)
		}

		if occupied > 0 {
			return nil, fmt.Errorf("ячейка уже занята")
		}
	}

	var condition models.TechnicalCondition
	query := `
        INSERT INTO technical_conditions 
        (organization_id, object_id, cell_id, tc_type, tc_number, 
         power_amount, power_unit, issue_date, expiry_date, document_link, document_file, document_file_name, notes, created_by)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
        RETURNING id, organization_id, object_id, cell_id, tc_type, tc_number, 
                  power_amount, power_unit, issue_date, expiry_date, status, 
                  document_link, document_file, document_file_name, notes, created_by, created_at, updated_at
    `

	err := r.db.QueryRow(
		query,
		tc.OrganizationID, tc.ObjectID, tc.CellID, tc.TCType, tc.TCNumber,
		tc.PowerAmount, tc.PowerUnit, tc.IssueDate, tc.ExpiryDate,
		tc.DocumentLink, documentBase64, documentFileName, tc.Notes, createdBy,
	).Scan(
		&condition.ID, &condition.OrganizationID, &condition.ObjectID, &condition.CellID,
		&condition.TCType, &condition.TCNumber, &condition.PowerAmount, &condition.PowerUnit,
		&condition.IssueDate, &condition.ExpiryDate, &condition.Status,
		&condition.DocumentLink, &condition.DocumentFile, &condition.DocumentFileName, &condition.Notes,
		&condition.CreatedBy, &condition.CreatedAt, &condition.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("ошибка при создании ТУ: %w", err)
	}

	var orgName string
	r.db.QueryRow("SELECT name FROM organizations WHERE id = $1", condition.OrganizationID).Scan(&orgName)
	condition.Organization = orgName

	var objName, objType string
	r.db.QueryRow("SELECT name, type FROM objects WHERE id = $1", condition.ObjectID).Scan(&objName, &objType)
	condition.ObjectName = objName
	condition.ObjectType = objType

	if condition.CellID != nil {
		var cellName string
		r.db.QueryRow("SELECT name FROM cells WHERE id = $1", *condition.CellID).Scan(&cellName)
		condition.CellName = cellName
	}

	var createdByName string
	r.db.QueryRow("SELECT username FROM users WHERE id = $1", condition.CreatedBy).Scan(&createdByName)
	condition.CreatedByName = createdByName

	return &condition, nil
}

func (r *TechnicalConditionRepository) GetAll(filter *models.TCFilter) ([]models.TechnicalCondition, error) {
	r.UpdateExpiredStatus()

	query := `
        SELECT 
            tc.id, tc.organization_id, o.name as organization_name, 
            tc.object_id, obj.name as object_name, obj.type as object_type,
            tc.cell_id, COALESCE(c.name, '') as cell_name,
            tc.tc_type, tc.tc_number, 
            tc.power_amount, tc.power_unit,
            tc.issue_date, tc.expiry_date, tc.status, 
            tc.document_link, COALESCE(tc.document_file, '') as document_file, COALESCE(tc.document_file_name, '') as document_file_name, tc.notes,
            tc.created_by, COALESCE(u.username, '') as created_by_name,
            tc.created_at, tc.updated_at
        FROM technical_conditions tc
        JOIN organizations o ON tc.organization_id = o.id
        JOIN objects obj ON tc.object_id = obj.id
        LEFT JOIN cells c ON tc.cell_id = c.id
        LEFT JOIN users u ON tc.created_by = u.id
        WHERE 1=1
    `
	args := []interface{}{}
	argCount := 1

	if filter != nil && filter.TCType != "" {
		query += " AND tc.tc_type = $" + fmt.Sprint(argCount)
		args = append(args, filter.TCType)
		argCount++
	}
	if filter != nil && filter.Status != "" {
		query += " AND tc.status = $" + fmt.Sprint(argCount)
		args = append(args, filter.Status)
		argCount++
	}
	if filter != nil && filter.OrganizationID > 0 {
		query += " AND tc.organization_id = $" + fmt.Sprint(argCount)
		args = append(args, filter.OrganizationID)
		argCount++
	}
	if filter != nil && filter.ObjectID > 0 {
		query += " AND tc.object_id = $" + fmt.Sprint(argCount)
		args = append(args, filter.ObjectID)
		argCount++
	}
	if filter != nil && filter.DateFrom != nil {
		query += " AND tc.issue_date >= $" + fmt.Sprint(argCount)
		args = append(args, *filter.DateFrom)
		argCount++
	}
	if filter != nil && filter.DateTo != nil {
		query += " AND tc.issue_date <= $" + fmt.Sprint(argCount)
		args = append(args, *filter.DateTo)
		argCount++
	}
	if filter != nil && filter.Search != "" {
		searchTerm := "%" + strings.ToLower(filter.Search) + "%"
		query += fmt.Sprintf(` AND (
			LOWER(o.name) LIKE $%d OR 
			LOWER(tc.tc_number) LIKE $%d OR 
			LOWER(obj.name) LIKE $%d OR
			LOWER(COALESCE(c.name, '')) LIKE $%d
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
			&tc.ID, &tc.OrganizationID, &tc.Organization,
			&tc.ObjectID, &tc.ObjectName, &tc.ObjectType,
			&tc.CellID, &tc.CellName,
			&tc.TCType, &tc.TCNumber, &tc.PowerAmount, &tc.PowerUnit,
			&tc.IssueDate, &tc.ExpiryDate, &tc.Status,
			&tc.DocumentLink, &tc.DocumentFile, &tc.DocumentFileName, &tc.Notes,
			&tc.CreatedBy, &tc.CreatedByName,
			&tc.CreatedAt, &tc.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("ошибка при сканировании ТУ: %w", err)
		}
		conditions = append(conditions, tc)
	}

	return conditions, nil
}

func (r *TechnicalConditionRepository) GetByID(id int) (*models.TechnicalCondition, error) {
	r.UpdateExpiredStatus()

	var tc models.TechnicalCondition
	query := `
        SELECT 
            tc.id, tc.organization_id, o.name as organization_name, 
            tc.object_id, obj.name as object_name, obj.type as object_type,
            tc.cell_id, COALESCE(c.name, '') as cell_name,
            tc.tc_type, tc.tc_number, 
            tc.power_amount, tc.power_unit,
            tc.issue_date, tc.expiry_date, tc.status, 
            tc.document_link, COALESCE(tc.document_file, '') as document_file, COALESCE(tc.document_file_name, '') as document_file_name, tc.notes,
            tc.created_by, COALESCE(u.username, '') as created_by_name,
            tc.created_at, tc.updated_at
        FROM technical_conditions tc
        JOIN organizations o ON tc.organization_id = o.id
        JOIN objects obj ON tc.object_id = obj.id
        LEFT JOIN cells c ON tc.cell_id = c.id
        LEFT JOIN users u ON tc.created_by = u.id
        WHERE tc.id = $1
    `

	err := r.db.QueryRow(query, id).Scan(
		&tc.ID, &tc.OrganizationID, &tc.Organization,
		&tc.ObjectID, &tc.ObjectName, &tc.ObjectType,
		&tc.CellID, &tc.CellName,
		&tc.TCType, &tc.TCNumber, &tc.PowerAmount, &tc.PowerUnit,
		&tc.IssueDate, &tc.ExpiryDate, &tc.Status,
		&tc.DocumentLink, &tc.DocumentFile, &tc.DocumentFileName, &tc.Notes,
		&tc.CreatedBy, &tc.CreatedByName,
		&tc.CreatedAt, &tc.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("ТУ с ID %d не найдено", id)
		}
		return nil, fmt.Errorf("ошибка при получении ТУ: %w", err)
	}

	return &tc, nil
}

func (r *TechnicalConditionRepository) GetByIDWithDetails(id int) (*models.TCDetails, error) {
	tc, err := r.GetByID(id)
	if err != nil {
		return nil, err
	}

	details := &models.TCDetails{TechnicalCondition: *tc}

	var org models.Organization
	var bin, address, contactPerson, contactPhone sql.NullString
	r.db.QueryRow(`SELECT id, name, bin, address, contact_person, contact_phone, created_at, updated_at FROM organizations WHERE id = $1`, tc.OrganizationID).Scan(
		&org.ID, &org.Name, &bin, &address, &contactPerson, &contactPhone, &org.CreatedAt, &org.UpdatedAt,
	)
	org.BIN = getStringValue(bin)
	org.Address = getStringValue(address)
	org.ContactPerson = getStringValue(contactPerson)
	org.ContactPhone = getStringValue(contactPhone)
	details.OrganizationDetails = &org

	var obj models.Object
	r.db.QueryRow(`
		SELECT id, name, type, parent_id, max_power_electricity_mw, max_power_electricity_kw,
		       voltage_high, power_high, voltage_low, power_low, description, created_at, updated_at
		FROM objects WHERE id = $1
	`, tc.ObjectID).Scan(
		&obj.ID, &obj.Name, &obj.Type, &obj.ParentID,
		&obj.MaxPowerElectricityMW, &obj.MaxPowerElectricityKW,
		&obj.VoltageHigh, &obj.PowerHigh, &obj.VoltageLow, &obj.PowerLow,
		&obj.Description, &obj.CreatedAt, &obj.UpdatedAt,
	)
	details.ObjectDetails = &obj

	return details, nil
}

func (r *TechnicalConditionRepository) GetByObjectID(objectID int) ([]models.TechnicalCondition, error) {
	return r.GetAll(&models.TCFilter{ObjectID: objectID})
}

func (r *TechnicalConditionRepository) Update(id int, tc *models.CreateTCRequest, documentBase64 string, documentFileName string) (*models.TechnicalCondition, error) {
	if tc.CellID != nil {
		var currentCellID *int
		r.db.QueryRow(`SELECT cell_id FROM technical_conditions WHERE id = $1`, id).Scan(&currentCellID)

		if currentCellID == nil || *currentCellID != *tc.CellID {
			var occupied int
			r.db.QueryRow(`SELECT COUNT(*) FROM technical_conditions WHERE cell_id = $1 AND status = 'active' AND id != $2`, *tc.CellID, id).Scan(&occupied)
			if occupied > 0 {
				return nil, fmt.Errorf("ячейка уже занята")
			}
		}
	}

	var condition models.TechnicalCondition
	query := `
        UPDATE technical_conditions 
        SET organization_id = $1, object_id = $2, cell_id = $3, tc_type = $4, 
            tc_number = $5, power_amount = $6, power_unit = $7, 
            issue_date = $8, expiry_date = $9, document_link = $10, 
            document_file = CASE WHEN $11 != '' THEN $11 ELSE document_file END,
            document_file_name = CASE WHEN $12 != '' THEN $12 ELSE document_file_name END,
            notes = $13, updated_at = CURRENT_TIMESTAMP
        WHERE id = $14
        RETURNING id, organization_id, object_id, cell_id, tc_type, tc_number, 
                  power_amount, power_unit, issue_date, expiry_date, status, 
                  document_link, document_file, document_file_name, notes, created_by, created_at, updated_at
    `

	err := r.db.QueryRow(
		query,
		tc.OrganizationID, tc.ObjectID, tc.CellID, tc.TCType, tc.TCNumber,
		tc.PowerAmount, tc.PowerUnit, tc.IssueDate, tc.ExpiryDate,
		tc.DocumentLink, documentBase64, documentFileName, tc.Notes, id,
	).Scan(
		&condition.ID, &condition.OrganizationID, &condition.ObjectID, &condition.CellID,
		&condition.TCType, &condition.TCNumber, &condition.PowerAmount, &condition.PowerUnit,
		&condition.IssueDate, &condition.ExpiryDate, &condition.Status,
		&condition.DocumentLink, &condition.DocumentFile, &condition.DocumentFileName, &condition.Notes,
		&condition.CreatedBy, &condition.CreatedAt, &condition.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("ошибка при обновлении ТУ: %w", err)
	}

	var orgName, objName, objType string
	r.db.QueryRow("SELECT name FROM organizations WHERE id = $1", condition.OrganizationID).Scan(&orgName)
	r.db.QueryRow("SELECT name, type FROM objects WHERE id = $1", condition.ObjectID).Scan(&objName, &objType)
	condition.Organization = orgName
	condition.ObjectName = objName
	condition.ObjectType = objType

	if condition.CellID != nil {
		var cellName string
		r.db.QueryRow("SELECT name FROM cells WHERE id = $1", *condition.CellID).Scan(&cellName)
		condition.CellName = cellName
	}

	var createdByName string
	r.db.QueryRow("SELECT username FROM users WHERE id = $1", condition.CreatedBy).Scan(&createdByName)
	condition.CreatedByName = createdByName

	return &condition, nil
}

func (r *TechnicalConditionRepository) Delete(id int) error {
	result, err := r.db.Exec("DELETE FROM technical_conditions WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("ошибка при удалении ТУ: %w", err)
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("ТУ с ID %d не найдено", id)
	}
	return nil
}

func (r *TechnicalConditionRepository) UpdateStatus(id int, status string) error {
	_, err := r.db.Exec("UPDATE technical_conditions SET status = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2", status, id)
	return err
}

func (r *TechnicalConditionRepository) UpdateExpiredStatus() error {
	_, err := r.db.Exec(`
        UPDATE technical_conditions SET status = 'expired', updated_at = CURRENT_TIMESTAMP
        WHERE tc_type = 'temporary' AND expiry_date < CURRENT_DATE AND status = 'active'
    `)
	return err
}

func (r *TechnicalConditionRepository) GetDocumentFilePath(id int) (string, error) {
	return "", nil // больше не используется
}

func (r *TechnicalConditionRepository) GetStats() (*models.TCStats, error) {
	stats := &models.TCStats{}

	r.db.QueryRow(`SELECT COUNT(*) FROM technical_conditions`).Scan(&stats.TotalCount)
	r.db.QueryRow(`SELECT COUNT(*) FROM technical_conditions WHERE status = 'active'`).Scan(&stats.ActiveCount)
	r.db.QueryRow(`SELECT COUNT(*) FROM technical_conditions WHERE status = 'expired'`).Scan(&stats.ExpiredCount)
	r.db.QueryRow(`
        SELECT COALESCE(SUM(CASE WHEN power_unit = 'mw' THEN power_amount * 1000 ELSE power_amount END), 0)
        FROM technical_conditions WHERE status = 'active'
    `).Scan(&stats.TotalPowerKW)

	return stats, nil
}

func (r *TechnicalConditionRepository) GetExpiringTC(days int) ([]models.TechnicalCondition, error) {
	query := `
        SELECT 
            tc.id, tc.organization_id, o.name as organization_name, 
            tc.object_id, obj.name as object_name, obj.type as object_type,
            tc.cell_id, COALESCE(c.name, '') as cell_name,
            tc.tc_type, tc.tc_number, 
            tc.power_amount, tc.power_unit,
            tc.issue_date, tc.expiry_date, tc.status, 
            tc.document_link, COALESCE(tc.document_file, '') as document_file, COALESCE(tc.document_file_name, '') as document_file_name, tc.notes,
            tc.created_by, COALESCE(u.username, '') as created_by_name,
            tc.created_at, tc.updated_at
        FROM technical_conditions tc
        JOIN organizations o ON tc.organization_id = o.id
        JOIN objects obj ON tc.object_id = obj.id
        LEFT JOIN cells c ON tc.cell_id = c.id
        LEFT JOIN users u ON tc.created_by = u.id
        WHERE tc.tc_type = 'temporary' AND tc.status = 'active'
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
		rows.Scan(
			&tc.ID, &tc.OrganizationID, &tc.Organization,
			&tc.ObjectID, &tc.ObjectName, &tc.ObjectType,
			&tc.CellID, &tc.CellName,
			&tc.TCType, &tc.TCNumber, &tc.PowerAmount, &tc.PowerUnit,
			&tc.IssueDate, &tc.ExpiryDate, &tc.Status,
			&tc.DocumentLink, &tc.DocumentFile, &tc.DocumentFileName, &tc.Notes,
			&tc.CreatedBy, &tc.CreatedByName,
			&tc.CreatedAt, &tc.UpdatedAt,
		)
		conditions = append(conditions, tc)
	}

	return conditions, nil
}
