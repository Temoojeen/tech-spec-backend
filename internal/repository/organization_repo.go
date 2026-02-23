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

// Получение всех организаций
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
		err := rows.Scan(
			&org.ID,
			&org.Name,
			&org.BIN,
			&org.Address,
			&org.ContactPerson,
			&org.ContactPhone,
			&org.CreatedAt,
			&org.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		organizations = append(organizations, org)
	}

	return organizations, nil
}

// Получение организации по ID
func (r *OrganizationRepository) GetByID(id int) (*models.Organization, error) {
	var org models.Organization
	query := `
        SELECT id, name, bin, address, contact_person, contact_phone, created_at, updated_at
        FROM organizations WHERE id = $1
    `

	err := r.db.QueryRow(query, id).Scan(
		&org.ID,
		&org.Name,
		&org.BIN,
		&org.Address,
		&org.ContactPerson,
		&org.ContactPhone,
		&org.CreatedAt,
		&org.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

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
		return nil, err
	}

	return &organization, nil
}

// Удаление организации
func (r *OrganizationRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM organizations WHERE id = $1", id)
	return err
}
