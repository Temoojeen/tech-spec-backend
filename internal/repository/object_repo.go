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
            name, type, resource_type, parent_id,
            max_power_electricity_mw, max_power_electricity_kw,
            max_power_water_m3h, max_power_water_m3d,
            total_cells, description
        )
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
        RETURNING 
            id, name, type, resource_type, parent_id,
            max_power_electricity_mw, max_power_electricity_kw,
            max_power_water_m3h, max_power_water_m3d,
            total_cells, description, created_at, updated_at
    `

	err := r.db.QueryRow(
		query,
		req.Name,
		req.Type,
		req.ResourceType,
		req.ParentID,
		mw,
		kw,
		m3h,
		m3d,
		req.TotalCells,
		req.Description,
	).Scan(
		&object.ID,
		&object.Name,
		&object.Type,
		&object.ResourceType,
		&object.ParentID,
		&object.MaxPowerElectricityMW,
		&object.MaxPowerElectricityKW,
		&object.MaxPowerWaterM3H,
		&object.MaxPowerWaterM3D,
		&object.TotalCells,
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
            id, name, type, resource_type, parent_id,
            max_power_electricity_mw, max_power_electricity_kw,
            max_power_water_m3h, max_power_water_m3d,
            total_cells, description, created_at, updated_at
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
			&obj.ResourceType,
			&obj.ParentID,
			&obj.MaxPowerElectricityMW,
			&obj.MaxPowerElectricityKW,
			&obj.MaxPowerWaterM3H,
			&obj.MaxPowerWaterM3D,
			&obj.TotalCells,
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

// GetAllWithStats - получение всех объектов со статистикой (для отображения)
func (r *ObjectRepository) GetAllWithStats() ([]models.ObjectWithStats, error) {
	objects, err := r.GetAll()
	if err != nil {
		return nil, err
	}

	var result []models.ObjectWithStats
	for _, obj := range objects {
		stats, err := r.GetObjectStats(obj.ID)
		if err != nil {
			// Если ошибка, пропускаем этот объект
			continue
		}

		occupiedCells, availableCells := r.getCellStats(obj.ID, obj.TotalCells)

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

// GetByID - получение объекта по ID
func (r *ObjectRepository) GetByID(id int) (*models.Object, error) {
	var obj models.Object
	query := `
        SELECT 
            id, name, type, resource_type, parent_id,
            max_power_electricity_mw, max_power_electricity_kw,
            max_power_water_m3h, max_power_water_m3d,
            total_cells, description, created_at, updated_at
        FROM objects 
        WHERE id = $1
    `

	err := r.db.QueryRow(query, id).Scan(
		&obj.ID,
		&obj.Name,
		&obj.Type,
		&obj.ResourceType,
		&obj.ParentID,
		&obj.MaxPowerElectricityMW,
		&obj.MaxPowerElectricityKW,
		&obj.MaxPowerWaterM3H,
		&obj.MaxPowerWaterM3D,
		&obj.TotalCells,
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
            id, name, type, resource_type, parent_id,
            max_power_electricity_mw, max_power_electricity_kw,
            max_power_water_m3h, max_power_water_m3d,
            total_cells, description, created_at, updated_at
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
			&obj.ParentID,
			&obj.MaxPowerElectricityMW,
			&obj.MaxPowerElectricityKW,
			&obj.MaxPowerWaterM3H,
			&obj.MaxPowerWaterM3D,
			&obj.TotalCells,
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
            parent_id = $4,
            max_power_electricity_mw = $5, 
            max_power_electricity_kw = $6,
            max_power_water_m3h = $7, 
            max_power_water_m3d = $8,
            total_cells = $9,
            description = $10,
            updated_at = CURRENT_TIMESTAMP
        WHERE id = $11
        RETURNING 
            id, name, type, resource_type, parent_id,
            max_power_electricity_mw, max_power_electricity_kw,
            max_power_water_m3h, max_power_water_m3d,
            total_cells, description, created_at, updated_at
    `

	err := r.db.QueryRow(
		query,
		req.Name,
		req.Type,
		req.ResourceType,
		req.ParentID,
		mw,
		kw,
		m3h,
		m3d,
		req.TotalCells,
		req.Description,
		id,
	).Scan(
		&object.ID,
		&object.Name,
		&object.Type,
		&object.ResourceType,
		&object.ParentID,
		&object.MaxPowerElectricityMW,
		&object.MaxPowerElectricityKW,
		&object.MaxPowerWaterM3H,
		&object.MaxPowerWaterM3D,
		&object.TotalCells,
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

// CheckRelatedTC - проверяет, есть ли связанные ТУ с объектом
func (r *ObjectRepository) CheckRelatedTC(objectID int, count *int) error {
	query := `SELECT COUNT(*) FROM technical_conditions WHERE object_id = $1`
	err := r.db.QueryRow(query, objectID).Scan(count)
	if err != nil {
		return fmt.Errorf("ошибка при проверке связанных ТУ: %w", err)
	}
	return nil
}

// getCellStats - вспомогательный метод для подсчета занятых/свободных ячеек
func (r *ObjectRepository) getCellStats(objectID int, totalCells int) (occupied, available int) {
	var occupiedCount int
	err := r.db.QueryRow(`
        SELECT COUNT(DISTINCT cell_number) 
        FROM technical_conditions 
        WHERE object_id = $1 AND status = 'active'
    `, objectID).Scan(&occupiedCount)

	if err != nil {
		occupiedCount = 0
	}

	occupied = occupiedCount
	available = totalCells - occupied
	if available < 0 {
		available = 0
	}
	return
}

// GetAvailableCells - возвращает список свободных номеров ячеек
func (r *ObjectRepository) GetAvailableCells(objectID int) ([]int, error) {
	// Получаем объект
	object, err := r.GetByID(objectID)
	if err != nil {
		return nil, err
	}

	// Для подстанций ячеек нет
	if object.Type == "substation" {
		return []int{}, nil
	}

	// Получаем занятые ячейки
	rows, err := r.db.Query(`
        SELECT DISTINCT cell_number 
        FROM technical_conditions 
        WHERE object_id = $1 AND status = 'active'
        ORDER BY cell_number
    `, objectID)
	if err != nil {
		return nil, fmt.Errorf("ошибка при получении занятых ячеек: %w", err)
	}
	defer rows.Close()

	occupiedMap := make(map[int]bool)
	for rows.Next() {
		var cell int
		if err := rows.Scan(&cell); err == nil {
			occupiedMap[cell] = true
		}
	}

	// Формируем список свободных ячеек
	var available []int
	for cell := 1; cell <= object.TotalCells; cell++ {
		if !occupiedMap[cell] {
			available = append(available, cell)
		}
	}

	return available, nil
}

// UpdateTotalCells - увеличивает количество ячеек
func (r *ObjectRepository) UpdateTotalCells(objectID int, additionalCells int) error {
	result, err := r.db.Exec(`
        UPDATE objects 
        SET total_cells = total_cells + $1, updated_at = CURRENT_TIMESTAMP
        WHERE id = $2
    `, additionalCells, objectID)

	if err != nil {
		return fmt.Errorf("ошибка при обновлении количества ячеек: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("объект с ID %d не найден", objectID)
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

	// Получаем сумму мощностей активных ТУ по этому объекту (в кВт)
	var issuedPower float64
	var activeCount int
	var totalCount int

	err = r.db.QueryRow(`
        SELECT 
            COALESCE(SUM(
                CASE 
                    WHEN power_unit = 'mw' THEN power_amount * 1000
                    ELSE power_amount
                END
            ), 0) as issued_power,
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

	// Получаем статистику по ячейкам
	occupiedCells, availableCells := r.getCellStats(id, object.TotalCells)

	// Определяем общую мощность в кВт
	var totalPower float64
	switch object.ResourceType {
	case "electricity":
		totalPower = object.MaxPowerElectricityKW
	case "water":
		totalPower = object.MaxPowerWaterM3H
	}

	// Рассчитываем процент загрузки
	usagePercent := 0.0
	if totalPower > 0 {
		usagePercent = (issuedPower / totalPower) * 100
		if usagePercent > 100 {
			usagePercent = 100
		}
	}

	// Определяем единицу отображения
	displayUnit := "кВт"
	if object.ResourceType == "water" {
		displayUnit = "м³/ч"
	}

	stats := &models.ObjectStats{
		ObjectID:       object.ID,
		ObjectName:     object.Name,
		ResourceType:   object.ResourceType,
		TotalPower:     totalPower,
		IssuedPower:    issuedPower,
		FreePower:      totalPower - issuedPower,
		UsagePercent:   usagePercent,
		TotalTC:        totalCount,
		ActiveTC:       activeCount,
		TotalCells:     object.TotalCells,
		OccupiedCells:  occupiedCells,
		AvailableCells: availableCells,
		DisplayUnit:    displayUnit,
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

	// Конвертируем требуемую мощность в кВт (базовую единицу)
	var requiredInKW float64
	switch powerUnit {
	case "mw":
		requiredInKW = requiredPower * 1000
	case "kw":
		requiredInKW = requiredPower
	case "m3h":
		requiredInKW = requiredPower
	case "m3d":
		requiredInKW = requiredPower / 24
	}

	return stats.FreePower >= requiredInKW, stats.FreePower, nil
}

// GetChildren - получает все дочерние объекты (ТП/КРУ для подстанции)
func (r *ObjectRepository) GetChildren(parentID int) ([]models.Object, error) {
	rows, err := r.db.Query(`
        SELECT 
            id, name, type, resource_type, parent_id,
            max_power_electricity_mw, max_power_electricity_kw,
            max_power_water_m3h, max_power_water_m3d,
            total_cells, description, created_at, updated_at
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
			&obj.ID,
			&obj.Name,
			&obj.Type,
			&obj.ResourceType,
			&obj.ParentID,
			&obj.MaxPowerElectricityMW,
			&obj.MaxPowerElectricityKW,
			&obj.MaxPowerWaterM3H,
			&obj.MaxPowerWaterM3D,
			&obj.TotalCells,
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

// GetChildrenOccupiedPower - получает суммарную мощность всех дочерних объектов
func (r *ObjectRepository) GetChildrenOccupiedPower(parentID int) (float64, error) {
	var totalPower float64

	// Получаем все дочерние объекты
	children, err := r.GetChildren(parentID)
	if err != nil {
		return 0, err
	}

	// Суммируем их максимальную мощность в кВт
	for _, child := range children {
		if child.ResourceType == "electricity" {
			totalPower += child.MaxPowerElectricityKW
		} else {
			totalPower += child.MaxPowerWaterM3H
		}
	}

	return totalPower, nil
}

// CheckParentPowerAvailability - проверяет, достаточно ли мощности на родительской подстанции
func (r *ObjectRepository) CheckParentPowerAvailability(parentID int, newPowerKW float64) (bool, float64, error) {
	// Получаем родительский объект
	parent, err := r.GetByID(parentID)
	if err != nil {
		return false, 0, err
	}

	// Получаем суммарную мощность всех дочерних объектов
	occupiedPower, err := r.GetChildrenOccupiedPower(parentID)
	if err != nil {
		return false, 0, err
	}

	// Получаем общую мощность родителя в кВт
	var parentTotalPower float64
	if parent.ResourceType == "electricity" {
		parentTotalPower = parent.MaxPowerElectricityKW
	} else {
		parentTotalPower = parent.MaxPowerWaterM3H
	}

	// Проверяем, не превысит ли новый объект лимит
	freePower := parentTotalPower - occupiedPower
	available := freePower >= newPowerKW

	return available, freePower, nil
}
