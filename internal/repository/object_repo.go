package repository

import (
	"database/sql"
	"fmt"
	"tech-spec-backend/internal/models"
)

type ObjectRepository struct {
	db *sql.DB
}

func NewObjectRepository(db *sql.DB) *ObjectRepository {
	return &ObjectRepository{db: db}
}

func (r *ObjectRepository) Create(req *models.CreateObjectRequest) (*models.Object, error) {
	mw, kw := req.NormalizePower()

	var object models.Object
	query := `
        INSERT INTO objects (
            name, type, parent_id,
            max_power_electricity_mw, max_power_electricity_kw,
            voltage_high, power_high, voltage_low, power_low,
            description
        )
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
        RETURNING 
            id, name, type, parent_id,
            max_power_electricity_mw, max_power_electricity_kw,
            voltage_high, power_high, voltage_low, power_low,
            description, created_at, updated_at
    `

	err := r.db.QueryRow(
		query,
		req.Name,
		req.Type,
		req.ParentID,
		mw,
		kw,
		req.VoltageHigh,
		req.PowerHigh,
		req.VoltageLow,
		req.PowerLow,
		req.Description,
	).Scan(
		&object.ID,
		&object.Name,
		&object.Type,
		&object.ParentID,
		&object.MaxPowerElectricityMW,
		&object.MaxPowerElectricityKW,
		&object.VoltageHigh,
		&object.PowerHigh,
		&object.VoltageLow,
		&object.PowerLow,
		&object.Description,
		&object.CreatedAt,
		&object.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("ошибка при создании объекта: %w", err)
	}

	return &object, nil
}

func (r *ObjectRepository) GetAll() ([]models.Object, error) {
	rows, err := r.db.Query(`
        SELECT 
            id, name, type, parent_id,
            max_power_electricity_mw, max_power_electricity_kw,
            voltage_high, power_high, voltage_low, power_low,
            description, created_at, updated_at
        FROM objects 
        ORDER BY 
            CASE 
                WHEN type = 'substation' THEN 1
                WHEN type = 'tp' THEN 2
                ELSE 3
            END,
            name
    `)
	if err != nil {
		return nil, fmt.Errorf("ошибка при получении списка объектов: %w", err)
	}
	defer rows.Close()

	var objects []models.Object
	for rows.Next() {
		var obj models.Object
		err := rows.Scan(
			&obj.ID,
			&obj.Name,
			&obj.Type,
			&obj.ParentID,
			&obj.MaxPowerElectricityMW,
			&obj.MaxPowerElectricityKW,
			&obj.VoltageHigh,
			&obj.PowerHigh,
			&obj.VoltageLow,
			&obj.PowerLow,
			&obj.Description,
			&obj.CreatedAt,
			&obj.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("ошибка при сканировании объекта: %w", err)
		}
		objects = append(objects, obj)
	}

	return objects, nil
}

func (r *ObjectRepository) GetAllWithStats() ([]models.ObjectWithStats, error) {
	objects, err := r.GetAll()
	if err != nil {
		return nil, err
	}

	var result []models.ObjectWithStats
	for _, obj := range objects {
		stats, err := r.GetObjectStats(obj.ID)
		if err != nil {
			continue
		}

		cells, _ := r.getCellsByObjectID(obj.ID)
		occupiedCells, _ := r.getOccupiedCellCount(obj.ID)
		totalCells := len(cells)
		availableCells := totalCells - occupiedCells

		result = append(result, models.ObjectWithStats{
			Object:         obj,
			AvailableCells: availableCells,
			OccupiedCells:  occupiedCells,
			OccupiedPower:  stats.IssuedPower,
			FreePower:      stats.FreePower,
			FreePowerUnit:  stats.DisplayUnit,
		})
	}

	return result, nil
}

func (r *ObjectRepository) GetByID(id int) (*models.Object, error) {
	var obj models.Object
	query := `
        SELECT 
            id, name, type, parent_id,
            max_power_electricity_mw, max_power_electricity_kw,
            voltage_high, power_high, voltage_low, power_low,
            description, created_at, updated_at
        FROM objects 
        WHERE id = $1
    `

	err := r.db.QueryRow(query, id).Scan(
		&obj.ID,
		&obj.Name,
		&obj.Type,
		&obj.ParentID,
		&obj.MaxPowerElectricityMW,
		&obj.MaxPowerElectricityKW,
		&obj.VoltageHigh,
		&obj.PowerHigh,
		&obj.VoltageLow,
		&obj.PowerLow,
		&obj.Description,
		&obj.CreatedAt,
		&obj.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("объект с ID %d не найден", id)
		}
		return nil, fmt.Errorf("ошибка при получении объекта: %w", err)
	}

	return &obj, nil
}

func (r *ObjectRepository) Update(id int, req *models.CreateObjectRequest) (*models.Object, error) {
	mw, kw := req.NormalizePower()

	var object models.Object
	query := `
        UPDATE objects 
        SET 
            name = $1, 
            type = $2, 
            parent_id = $3,
            max_power_electricity_mw = $4, 
            max_power_electricity_kw = $5,
            voltage_high = $6,
            power_high = $7,
            voltage_low = $8,
            power_low = $9,
            description = $10,
            updated_at = CURRENT_TIMESTAMP
        WHERE id = $11
        RETURNING 
            id, name, type, parent_id,
            max_power_electricity_mw, max_power_electricity_kw,
            voltage_high, power_high, voltage_low, power_low,
            description, created_at, updated_at
    `

	err := r.db.QueryRow(
		query,
		req.Name,
		req.Type,
		req.ParentID,
		mw,
		kw,
		req.VoltageHigh,
		req.PowerHigh,
		req.VoltageLow,
		req.PowerLow,
		req.Description,
		id,
	).Scan(
		&object.ID,
		&object.Name,
		&object.Type,
		&object.ParentID,
		&object.MaxPowerElectricityMW,
		&object.MaxPowerElectricityKW,
		&object.VoltageHigh,
		&object.PowerHigh,
		&object.VoltageLow,
		&object.PowerLow,
		&object.Description,
		&object.CreatedAt,
		&object.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("объект с ID %d не найден", id)
		}
		return nil, fmt.Errorf("ошибка при обновлении объекта: %w", err)
	}

	return &object, nil
}

func (r *ObjectRepository) Delete(id int) error {
	result, err := r.db.Exec("DELETE FROM objects WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("ошибка при удалении объекта: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка при проверке удаления: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("объект с ID %d не найден", id)
	}

	return nil
}

func (r *ObjectRepository) CheckRelatedTC(objectID int, count *int) error {
	query := `SELECT COUNT(*) FROM technical_conditions WHERE object_id = $1`
	err := r.db.QueryRow(query, objectID).Scan(count)
	if err != nil {
		return fmt.Errorf("ошибка при проверке связанных ТУ: %w", err)
	}
	return nil
}

func (r *ObjectRepository) getCellsByObjectID(objectID int) ([]models.Cell, error) {
	rows, err := r.db.Query(`
        SELECT id, object_id, name, side, created_at, updated_at
        FROM cells WHERE object_id = $1 ORDER BY id
    `, objectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cells []models.Cell
	for rows.Next() {
		var cell models.Cell
		if err := rows.Scan(&cell.ID, &cell.ObjectID, &cell.Name, &cell.Side, &cell.CreatedAt, &cell.UpdatedAt); err != nil {
			return nil, err
		}
		cells = append(cells, cell)
	}
	return cells, nil
}

func (r *ObjectRepository) getOccupiedCellCount(objectID int) (int, error) {
	var count int
	err := r.db.QueryRow(`
        SELECT COUNT(DISTINCT cell_id) 
        FROM technical_conditions 
        WHERE object_id = $1 AND status = 'active' AND cell_id IS NOT NULL
    `, objectID).Scan(&count)
	return count, err
}

func (r *ObjectRepository) GetObjectStats(id int) (*models.ObjectStats, error) {
	object, err := r.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Выданная мощность = сумма активных ТУ на этом объекте
	var issuedPower float64
	err = r.db.QueryRow(`
        SELECT COALESCE(SUM(
            CASE 
                WHEN power_unit = 'mw' THEN power_amount * 1000
                ELSE power_amount
            END
        ), 0) as issued_power
        FROM technical_conditions 
        WHERE object_id = $1 AND status = 'active'
    `, id).Scan(&issuedPower)
	if err != nil {
		return nil, fmt.Errorf("ошибка при подсчете выданной мощности: %w", err)
	}

	// Если это подстанция, добавляем мощность ТУ на дочерних объектах
	if object.Type == "substation" {
		var childrenIssuedPower float64
		err = r.db.QueryRow(`
            SELECT COALESCE(SUM(
                CASE 
                    WHEN tc.power_unit = 'mw' THEN tc.power_amount * 1000
                    ELSE tc.power_amount
                END
            ), 0)
            FROM technical_conditions tc
            JOIN objects obj ON tc.object_id = obj.id
            WHERE obj.parent_id = $1 AND tc.status = 'active'
        `, id).Scan(&childrenIssuedPower)
		if err == nil {
			issuedPower += childrenIssuedPower
		}
	}

	totalPower := object.GetTotalPowerKW()

	var activeCount int
	err = r.db.QueryRow(`SELECT COUNT(*) FROM technical_conditions WHERE object_id = $1 AND status = 'active'`, id).Scan(&activeCount)
	if err != nil {
		activeCount = 0
	}

	var totalCount int
	err = r.db.QueryRow(`SELECT COUNT(*) FROM technical_conditions WHERE object_id = $1`, id).Scan(&totalCount)
	if err != nil {
		totalCount = 0
	}

	cells, _ := r.getCellsByObjectID(id)
	occupiedCells, _ := r.getOccupiedCellCount(id)
	totalCells := len(cells)
	availableCells := totalCells - occupiedCells

	usagePercent := 0.0
	if totalPower > 0 {
		usagePercent = (issuedPower / totalPower) * 100
		if usagePercent > 100 {
			usagePercent = 100
		}
	}

	displayUnit := "кВт"

	stats := &models.ObjectStats{
		ObjectID:       object.ID,
		ObjectName:     object.Name,
		TotalPower:     totalPower,
		IssuedPower:    issuedPower,
		FreePower:      totalPower - issuedPower,
		UsagePercent:   usagePercent,
		TotalTC:        totalCount,
		ActiveTC:       activeCount,
		TotalCells:     totalCells,
		OccupiedCells:  occupiedCells,
		AvailableCells: availableCells,
		DisplayUnit:    displayUnit,
	}

	return stats, nil
}

func (r *ObjectRepository) CheckObjectAvailability(objectID int, requiredPower float64, powerUnit string) (bool, float64, error) {
	stats, err := r.GetObjectStats(objectID)
	if err != nil {
		return false, 0, err
	}

	var requiredInKW float64
	switch powerUnit {
	case "mw":
		requiredInKW = requiredPower * 1000
	case "kw":
		requiredInKW = requiredPower
	}

	return stats.FreePower >= requiredInKW, stats.FreePower, nil
}

func (r *ObjectRepository) GetChildren(parentID int) ([]models.Object, error) {
	rows, err := r.db.Query(`
        SELECT 
            id, name, type, parent_id,
            max_power_electricity_mw, max_power_electricity_kw,
            voltage_high, power_high, voltage_low, power_low,
            description, created_at, updated_at
        FROM objects 
        WHERE parent_id = $1
        ORDER BY name
    `, parentID)
	if err != nil {
		return nil, fmt.Errorf("ошибка при получении дочерних объектов: %w", err)
	}
	defer rows.Close()

	var objects []models.Object
	for rows.Next() {
		var obj models.Object
		err := rows.Scan(
			&obj.ID, &obj.Name, &obj.Type, &obj.ParentID,
			&obj.MaxPowerElectricityMW, &obj.MaxPowerElectricityKW,
			&obj.VoltageHigh, &obj.PowerHigh, &obj.VoltageLow, &obj.PowerLow,
			&obj.Description, &obj.CreatedAt, &obj.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		objects = append(objects, obj)
	}

	return objects, nil
}

func (r *ObjectRepository) GetChildrenOccupiedPower(parentID int) (float64, error) {
	var totalPower float64
	err := r.db.QueryRow(`
        SELECT COALESCE(SUM(
            CASE 
                WHEN tc.power_unit = 'mw' THEN tc.power_amount * 1000
                ELSE tc.power_amount
            END
        ), 0)
        FROM technical_conditions tc
        JOIN objects obj ON tc.object_id = obj.id
        WHERE obj.parent_id = $1 AND tc.status = 'active'
    `, parentID).Scan(&totalPower)
	return totalPower, err
}

func (r *ObjectRepository) CheckParentPowerAvailability(parentID int, newPowerKW float64) (bool, float64, error) {
	parent, err := r.GetByID(parentID)
	if err != nil {
		return false, 0, err
	}

	// Мощность, уже выданная с дочерних объектов
	childrenOccupied, err := r.GetChildrenOccupiedPower(parentID)
	if err != nil {
		return false, 0, err
	}

	// Мощность, выданная напрямую с подстанции
	var parentIssued float64
	err = r.db.QueryRow(`
        SELECT COALESCE(SUM(
            CASE 
                WHEN power_unit = 'mw' THEN power_amount * 1000
                ELSE power_amount
            END
        ), 0)
        FROM technical_conditions 
        WHERE object_id = $1 AND status = 'active'
    `, parentID).Scan(&parentIssued)
	if err != nil {
		parentIssued = 0
	}

	totalIssued := parentIssued + childrenOccupied
	parentTotalPower := parent.GetTotalPowerKW()

	freePower := parentTotalPower - totalIssued
	available := freePower >= newPowerKW

	return available, freePower, nil
}
