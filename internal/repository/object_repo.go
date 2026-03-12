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

// Create - создание объекта
func (r *ObjectRepository) Create(req *models.CreateObjectRequest) (*models.Object, error) {
	// Нормализуем мощность
	mw, kw, m3h, m3d := req.NormalizePower()

	var object models.Object
	query := `
        INSERT INTO objects (
            name, type, resource_type, 
            max_power_electricity_mw, max_power_electricity_kw,
            max_power_water_m3h, max_power_water_m3d,
            description
        )
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
        RETURNING 
            id, name, type, resource_type,
            max_power_electricity_mw, max_power_electricity_kw,
            max_power_water_m3h, max_power_water_m3d,
            description, created_at, updated_at
    `

	err := r.db.QueryRow(
		query,
		req.Name,
		req.Type,
		req.ResourceType,
		mw,  // max_power_electricity_mw
		kw,  // max_power_electricity_kw
		m3h, // max_power_water_m3h
		m3d, // max_power_water_m3d
		req.Description,
	).Scan(
		&object.ID,
		&object.Name,
		&object.Type,
		&object.ResourceType,
		&object.MaxPowerElectricityMW,
		&object.MaxPowerElectricityKW,
		&object.MaxPowerWaterM3H,
		&object.MaxPowerWaterM3D,
		&object.Description,
		&object.CreatedAt,
		&object.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("ошибка при создании объекта: %w", err)
	}

	return &object, nil
}

// GetAll - получение всех объектов
func (r *ObjectRepository) GetAll() ([]models.Object, error) {
	rows, err := r.db.Query(`
        SELECT 
            id, name, type, resource_type,
            max_power_electricity_mw, max_power_electricity_kw,
            max_power_water_m3h, max_power_water_m3d,
            description, created_at, updated_at
        FROM objects 
        ORDER BY name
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
			&obj.ResourceType,
			&obj.MaxPowerElectricityMW,
			&obj.MaxPowerElectricityKW,
			&obj.MaxPowerWaterM3H,
			&obj.MaxPowerWaterM3D,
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

// GetByID - получение объекта по ID
func (r *ObjectRepository) GetByID(id int) (*models.Object, error) {
	var obj models.Object
	query := `
        SELECT 
            id, name, type, resource_type,
            max_power_electricity_mw, max_power_electricity_kw,
            max_power_water_m3h, max_power_water_m3d,
            description, created_at, updated_at
        FROM objects 
        WHERE id = $1
    `

	err := r.db.QueryRow(query, id).Scan(
		&obj.ID,
		&obj.Name,
		&obj.Type,
		&obj.ResourceType,
		&obj.MaxPowerElectricityMW,
		&obj.MaxPowerElectricityKW,
		&obj.MaxPowerWaterM3H,
		&obj.MaxPowerWaterM3D,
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

// GetByResourceType - получение объектов по типу ресурса
func (r *ObjectRepository) GetByResourceType(resourceType string) ([]models.Object, error) {
	rows, err := r.db.Query(`
        SELECT 
            id, name, type, resource_type,
            max_power_electricity_mw, max_power_electricity_kw,
            max_power_water_m3h, max_power_water_m3d,
            description, created_at, updated_at
        FROM objects 
        WHERE resource_type = $1
        ORDER BY name
    `, resourceType)
	if err != nil {
		return nil, fmt.Errorf("ошибка при получении объектов по типу ресурса: %w", err)
	}
	defer rows.Close()

	var objects []models.Object
	for rows.Next() {
		var obj models.Object
		err := rows.Scan(
			&obj.ID,
			&obj.Name,
			&obj.Type,
			&obj.ResourceType,
			&obj.MaxPowerElectricityMW,
			&obj.MaxPowerElectricityKW,
			&obj.MaxPowerWaterM3H,
			&obj.MaxPowerWaterM3D,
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

// Update - обновление объекта
func (r *ObjectRepository) Update(id int, req *models.CreateObjectRequest) (*models.Object, error) {
	// Нормализуем мощность
	mw, kw, m3h, m3d := req.NormalizePower()

	var object models.Object
	query := `
        UPDATE objects 
        SET 
            name = $1, 
            type = $2, 
            resource_type = $3,
            max_power_electricity_mw = $4, 
            max_power_electricity_kw = $5,
            max_power_water_m3h = $6, 
            max_power_water_m3d = $7,
            description = $8,
            updated_at = CURRENT_TIMESTAMP
        WHERE id = $9
        RETURNING 
            id, name, type, resource_type,
            max_power_electricity_mw, max_power_electricity_kw,
            max_power_water_m3h, max_power_water_m3d,
            description, created_at, updated_at
    `

	err := r.db.QueryRow(
		query,
		req.Name,
		req.Type,
		req.ResourceType,
		mw,
		kw,
		m3h,
		m3d,
		req.Description,
		id,
	).Scan(
		&object.ID,
		&object.Name,
		&object.Type,
		&object.ResourceType,
		&object.MaxPowerElectricityMW,
		&object.MaxPowerElectricityKW,
		&object.MaxPowerWaterM3H,
		&object.MaxPowerWaterM3D,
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

// Delete - удаление объекта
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

// CheckRelatedTC - проверяет, есть ли связанные ТУ с объектом (НОВЫЙ МЕТОД)
func (r *ObjectRepository) CheckRelatedTC(objectID int, count *int) error {
	query := `SELECT COUNT(*) FROM technical_conditions WHERE object_id = $1`
	err := r.db.QueryRow(query, objectID).Scan(count)
	if err != nil {
		return fmt.Errorf("ошибка при проверке связанных ТУ: %w", err)
	}
	return nil
}

// GetObjectStats - получение статистики по объекту (загруженность)
func (r *ObjectRepository) GetObjectStats(id int) (*models.ObjectStats, error) {
	// Получаем объект
	object, err := r.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Получаем сумму мощностей активных ТУ по этому объекту
	var issuedPower float64
	var activeCount int
	var totalCount int

	// Считаем активные ТУ и их мощность
	err = r.db.QueryRow(`
        SELECT 
            COALESCE(SUM(power_amount), 0) as issued_power,
            COUNT(*) as active_count
        FROM technical_conditions 
        WHERE object_id = $1 AND status = 'active'
    `, id).Scan(&issuedPower, &activeCount)
	if err != nil {
		return nil, fmt.Errorf("ошибка при подсчете активных ТУ: %w", err)
	}

	// Считаем общее количество ТУ
	err = r.db.QueryRow(`
        SELECT COUNT(*) 
        FROM technical_conditions 
        WHERE object_id = $1
    `, id).Scan(&totalCount)
	if err != nil {
		return nil, fmt.Errorf("ошибка при подсчете общего количества ТУ: %w", err)
	}

	// Определяем единицы отображения и общую мощность
	var totalPower float64
	var displayUnit string
	var issuedPowerUnit string
	var freePower float64

	switch object.ResourceType {
	case "electricity":
		// Для электричества используем кВт как базовую единицу
		totalPower = object.MaxPowerElectricityKW
		issuedPowerUnit = "кВт"

		// Определяем удобную единицу для отображения
		if totalPower >= 1000 {
			displayUnit = "МВт"
			totalPower = object.MaxPowerElectricityMW
			issuedPower = issuedPower / 1000
			freePower = totalPower - issuedPower
		} else {
			displayUnit = "кВт"
			freePower = totalPower - issuedPower
		}

	case "water":
		// Для воды используем м³/ч как базовую
		totalPower = object.MaxPowerWaterM3H
		issuedPowerUnit = "м³/ч"
		displayUnit = "м³/ч"
		freePower = totalPower - issuedPower
	}

	// Рассчитываем процент загрузки
	usagePercent := 0.0
	if totalPower > 0 {
		usagePercent = (issuedPower / totalPower) * 100
		if usagePercent > 100 {
			usagePercent = 100
		}
	}

	stats := &models.ObjectStats{
		ObjectID:        object.ID,
		ObjectName:      object.Name,
		ResourceType:    object.ResourceType,
		TotalPower:      totalPower,
		IssuedPower:     issuedPower,
		IssuedPowerUnit: issuedPowerUnit,
		FreePower:       freePower,
		FreePowerUnit:   issuedPowerUnit,
		UsagePercent:    usagePercent,
		TotalTC:         totalCount,
		ActiveTC:        activeCount,
		DisplayUnit:     displayUnit,
	}

	return stats, nil
}

// GetAllObjectsStats - получение статистики по всем объектам
func (r *ObjectRepository) GetAllObjectsStats() ([]models.ObjectStats, error) {
	objects, err := r.GetAll()
	if err != nil {
		return nil, err
	}

	var stats []models.ObjectStats
	for _, obj := range objects {
		objStats, err := r.GetObjectStats(obj.ID)
		if err != nil {
			// Логируем ошибку, но продолжаем с другими объектами
			continue
		}
		stats = append(stats, *objStats)
	}

	return stats, nil
}

// CheckObjectAvailability - проверяет доступность мощности на объекте
func (r *ObjectRepository) CheckObjectAvailability(objectID int, requiredPower float64, powerUnit string) (bool, float64, error) {
	stats, err := r.GetObjectStats(objectID)
	if err != nil {
		return false, 0, err
	}

	// Конвертируем требуемую мощность в единицы объекта
	var requiredInObjectUnit float64
	switch stats.ResourceType {
	case "electricity":
		if powerUnit == "mw" {
			requiredInObjectUnit = requiredPower * 1000 // МВт -> кВт
		} else {
			requiredInObjectUnit = requiredPower // кВт
		}
	case "water":
		if powerUnit == "m3d" {
			requiredInObjectUnit = requiredPower / 24 // м³/сут -> м³/ч
		} else {
			requiredInObjectUnit = requiredPower // м³/ч
		}
	}

	return stats.FreePower >= requiredInObjectUnit, stats.FreePower, nil
}
