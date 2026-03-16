package repository

import (
	"database/sql"
	"tech-spec-backend/internal/models"
)

type OrganizationRepository struct {
	db *sql.DB
}

func NewOrganizationRepository(db *sql.DB) *OrganizationRepository {
	return &OrganizationRepository{db: db}
}

// Создание организации
func (r *OrganizationRepository) Create(org *models.CreateOrganizationRequest) (*models.Organization, error) {
	var organization models.Organization
	query := `
        INSERT INTO organizations (name, bin, address, contact_person, contact_phone)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING id, name, bin, address, contact_person, contact_phone, created_at, updated_at
    `

	err := r.db.QueryRow(
		query,
		org.Name,
		org.BIN,
		org.Address,
		org.ContactPerson,
		org.ContactPhone,
	).Scan(
		&organization.ID,
		&organization.Name,
		&organization.BIN,
		&organization.Address,
		&organization.ContactPerson,
		&organization.ContactPhone,
		&organization.CreatedAt,
		&organization.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &organization, nil
}

// Получение всех организаций - ИСПРАВЛЕНО
func (r *OrganizationRepository) GetAll() ([]models.Organization, error) {
	rows, err := r.db.Query(`
        SELECT id, name, bin, address, contact_person, contact_phone, created_at, updated_at
        FROM organizations ORDER BY name
    `)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var organizations []models.Organization
	for rows.Next() {
		var org models.Organization

		// Используем sql.NullString для полей, которые могут быть NULL
		var bin, address, contactPerson, contactPhone sql.NullString

		err := rows.Scan(
			&org.ID,
			&org.Name,
			&bin,
			&address,
			&contactPerson,
			&contactPhone,
			&org.CreatedAt,
			&org.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		// Преобразуем NullString в обычные строки
		org.BIN = getStringValue(bin)
		org.Address = getStringValue(address)
		org.ContactPerson = getStringValue(contactPerson)
		org.ContactPhone = getStringValue(contactPhone)

		organizations = append(organizations, org)
	}

	// Проверяем ошибки после итерации
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return organizations, nil
}

// Вспомогательная функция для обработки NULL значений
func getStringValue(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

// Получение организации по ID - ИСПРАВЛЕНО
func (r *OrganizationRepository) GetByID(id int) (*models.Organization, error) {
	var org models.Organization
	var bin, address, contactPerson, contactPhone sql.NullString

	query := `
        SELECT id, name, bin, address, contact_person, contact_phone, created_at, updated_at
        FROM organizations WHERE id = $1
    `

	err := r.db.QueryRow(query, id).Scan(
		&org.ID,
		&org.Name,
		&bin,
		&address,
		&contactPerson,
		&contactPhone,
		&org.CreatedAt,
		&org.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Организация не найдена
		}
		return nil, err
	}

	org.BIN = getStringValue(bin)
	org.Address = getStringValue(address)
	org.ContactPerson = getStringValue(contactPerson)
	org.ContactPhone = getStringValue(contactPhone)

	return &org, nil
}

// Обновление организации
func (r *OrganizationRepository) Update(id int, org *models.CreateOrganizationRequest) (*models.Organization, error) {
	var organization models.Organization
	query := `
        UPDATE organizations 
        SET name = $1, bin = $2, address = $3, contact_person = $4, contact_phone = $5, updated_at = CURRENT_TIMESTAMP
        WHERE id = $6
        RETURNING id, name, bin, address, contact_person, contact_phone, created_at, updated_at
    `

	err := r.db.QueryRow(
		query,
		org.Name,
		org.BIN,
		org.Address,
		org.ContactPerson,
		org.ContactPhone,
		id,
	).Scan(
		&organization.ID,
		&organization.Name,
		&organization.BIN,
		&organization.Address,
		&organization.ContactPerson,
		&organization.ContactPhone,
		&organization.CreatedAt,
		&organization.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &organization, nil
}

// Удаление организации
func (r *OrganizationRepository) Delete(id int) error {
	result, err := r.db.Exec("DELETE FROM organizations WHERE id = $1", id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
