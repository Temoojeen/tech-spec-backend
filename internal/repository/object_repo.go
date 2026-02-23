package repository

import (
	"database/sql"
	"tech-spec-backend/internal/models"
)

type ObjectRepository struct {
	db *sql.DB
}

func NewObjectRepository(db *sql.DB) *ObjectRepository {
	return &ObjectRepository{db: db}
}

// Создание объекта
func (r *ObjectRepository) Create(obj *models.CreateObjectRequest) (*models.Object, error) {
	obj.NormalizePower()

	var object models.Object
	query := `
        INSERT INTO objects (name, type, max_power_mw, max_power_kw, description)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING id, name, type, max_power_mw, max_power_kw, description, created_at, updated_at
    `

	err := r.db.QueryRow(
		query,
		obj.Name,
		obj.Type,
		obj.MaxPowerMW,
		obj.MaxPowerKW,
		obj.Description,
	).Scan(
		&object.ID,
		&object.Name,
		&object.Type,
		&object.MaxPowerMW,
		&object.MaxPowerKW,
		&object.Description,
		&object.CreatedAt,
		&object.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &object, nil
}

// Получение всех объектов
func (r *ObjectRepository) GetAll() ([]models.Object, error) {
	rows, err := r.db.Query(`
        SELECT id, name, type, max_power_mw, max_power_kw, description, created_at, updated_at
        FROM objects ORDER BY name
    `)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var objects []models.Object
	for rows.Next() {
		var obj models.Object
		err := rows.Scan(
			&obj.ID,
			&obj.Name,
			&obj.Type,
			&obj.MaxPowerMW,
			&obj.MaxPowerKW,
			&obj.Description,
			&obj.CreatedAt,
			&obj.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		objects = append(objects, obj)
	}

	return objects, nil
}

// Получение объекта по ID
func (r *ObjectRepository) GetByID(id int) (*models.Object, error) {
	var obj models.Object
	query := `
        SELECT id, name, type, max_power_mw, max_power_kw, description, created_at, updated_at
        FROM objects WHERE id = $1
    `

	err := r.db.QueryRow(query, id).Scan(
		&obj.ID,
		&obj.Name,
		&obj.Type,
		&obj.MaxPowerMW,
		&obj.MaxPowerKW,
		&obj.Description,
		&obj.CreatedAt,
		&obj.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &obj, nil
}

// Обновление объекта
func (r *ObjectRepository) Update(id int, obj *models.CreateObjectRequest) (*models.Object, error) {
	obj.NormalizePower()

	var object models.Object
	query := `
        UPDATE objects 
        SET name = $1, type = $2, max_power_mw = $3, max_power_kw = $4, description = $5, updated_at = CURRENT_TIMESTAMP
        WHERE id = $6
        RETURNING id, name, type, max_power_mw, max_power_kw, description, created_at, updated_at
    `

	err := r.db.QueryRow(
		query,
		obj.Name,
		obj.Type,
		obj.MaxPowerMW,
		obj.MaxPowerKW,
		obj.Description,
		id,
	).Scan(
		&object.ID,
		&object.Name,
		&object.Type,
		&object.MaxPowerMW,
		&object.MaxPowerKW,
		&object.Description,
		&object.CreatedAt,
		&object.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &object, nil
}

// Удаление объекта
func (r *ObjectRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM objects WHERE id = $1", id)
	return err
}

// Получение статистики по объекту (выданная мощность)
func (r *ObjectRepository) GetObjectStats(id int) (float64, int, error) {
	var issuedPower float64
	var activeCount int

	query := `
        SELECT COALESCE(SUM(power_amount), 0) as total_power, COUNT(*) as active_count
        FROM technical_conditions 
        WHERE object_id = $1 AND status = 'active'
    `

	err := r.db.QueryRow(query, id).Scan(&issuedPower, &activeCount)
	if err != nil {
		return 0, 0, err
	}

	return issuedPower, activeCount, nil
}
