package repository

import (
	"database/sql"
	"fmt"
	"tech-spec-backend/internal/models"
)

type CellRepository struct {
	db *sql.DB
}

func NewCellRepository(db *sql.DB) *CellRepository {
	return &CellRepository{db: db}
}

// Create — создание одной ячейки
func (r *CellRepository) Create(objectID int, req *models.CreateCellRequest) (*models.Cell, error) {
	var cell models.Cell
	query := `
        INSERT INTO cells (object_id, name, side)
        VALUES ($1, $2, $3)
        RETURNING id, object_id, name, side, created_at, updated_at
    `

	err := r.db.QueryRow(query, objectID, req.Name, req.Side).Scan(
		&cell.ID,
		&cell.ObjectID,
		&cell.Name,
		&cell.Side,
		&cell.CreatedAt,
		&cell.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("ошибка при создании ячейки: %w", err)
	}

	return &cell, nil
}

// CreateBatch — создание нескольких ячеек
func (r *CellRepository) CreateBatch(objectID int, cells []models.CreateCellRequest) ([]models.Cell, error) {
	var result []models.Cell

	for _, req := range cells {
		cell, err := r.Create(objectID, &req)
		if err != nil {
			return nil, err
		}
		result = append(result, *cell)
	}

	return result, nil
}

// GetByObjectID — получение всех ячеек объекта
func (r *CellRepository) GetByObjectID(objectID int) ([]models.Cell, error) {
	rows, err := r.db.Query(`
        SELECT id, object_id, name, side, created_at, updated_at
        FROM cells
        WHERE object_id = $1
        ORDER BY id
    `, objectID)
	if err != nil {
		return nil, fmt.Errorf("ошибка при получении ячеек: %w", err)
	}
	defer rows.Close()

	var cells []models.Cell
	for rows.Next() {
		var cell models.Cell
		err := rows.Scan(
			&cell.ID,
			&cell.ObjectID,
			&cell.Name,
			&cell.Side,
			&cell.CreatedAt,
			&cell.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("ошибка при сканировании ячейки: %w", err)
		}
		cells = append(cells, cell)
	}

	return cells, nil
}

// GetByID — получение ячейки по ID
func (r *CellRepository) GetByID(id int) (*models.Cell, error) {
	var cell models.Cell
	query := `
        SELECT id, object_id, name, side, created_at, updated_at
        FROM cells
        WHERE id = $1
    `

	err := r.db.QueryRow(query, id).Scan(
		&cell.ID,
		&cell.ObjectID,
		&cell.Name,
		&cell.Side,
		&cell.CreatedAt,
		&cell.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("ячейка с ID %d не найдена", id)
		}
		return nil, fmt.Errorf("ошибка при получении ячейки: %w", err)
	}

	return &cell, nil
}

// Update — обновление названия/стороны ячейки
func (r *CellRepository) Update(id int, req *models.UpdateCellRequest) (*models.Cell, error) {
	var cell models.Cell
	query := `
        UPDATE cells
        SET name = $1, side = $2, updated_at = CURRENT_TIMESTAMP
        WHERE id = $3
        RETURNING id, object_id, name, side, created_at, updated_at
    `

	err := r.db.QueryRow(query, req.Name, req.Side, id).Scan(
		&cell.ID,
		&cell.ObjectID,
		&cell.Name,
		&cell.Side,
		&cell.CreatedAt,
		&cell.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("ячейка с ID %d не найдена", id)
		}
		return nil, fmt.Errorf("ошибка при обновлении ячейки: %w", err)
	}

	return &cell, nil
}

// Delete — удаление ячейки
func (r *CellRepository) Delete(id int) error {
	result, err := r.db.Exec("DELETE FROM cells WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("ошибка при удалении ячейки: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("ячейка с ID %d не найдена", id)
	}

	return nil
}

// GetOccupiedCells — получение занятых ячеек объекта (по активным ТУ)
func (r *CellRepository) GetOccupiedCells(objectID int) ([]int, error) {
	rows, err := r.db.Query(`
        SELECT DISTINCT cell_id
        FROM technical_conditions
        WHERE object_id = $1 AND status = 'active' AND cell_id IS NOT NULL
    `, objectID)
	if err != nil {
		return nil, fmt.Errorf("ошибка при получении занятых ячеек: %w", err)
	}
	defer rows.Close()

	var occupied []int
	for rows.Next() {
		var cellID int
		if err := rows.Scan(&cellID); err == nil {
			occupied = append(occupied, cellID)
		}
	}

	return occupied, nil
}

// GetAvailableCells — получение свободных ячеек объекта
func (r *CellRepository) GetAvailableCells(objectID int) ([]models.Cell, error) {
	allCells, err := r.GetByObjectID(objectID)
	if err != nil {
		return nil, err
	}

	occupied, err := r.GetOccupiedCells(objectID)
	if err != nil {
		return nil, err
	}

	occupiedMap := make(map[int]bool)
	for _, id := range occupied {
		occupiedMap[id] = true
	}

	var available []models.Cell
	for _, cell := range allCells {
		if !occupiedMap[cell.ID] {
			available = append(available, cell)
		}
	}

	return available, nil
}

// GetCellsByObjectIDAndSide — получение ячеек объекта по стороне
func (r *CellRepository) GetCellsByObjectIDAndSide(objectID int, side string) ([]models.Cell, error) {
	rows, err := r.db.Query(`
        SELECT id, object_id, name, side, created_at, updated_at
        FROM cells
        WHERE object_id = $1 AND side = $2
        ORDER BY id
    `, objectID, side)
	if err != nil {
		return nil, fmt.Errorf("ошибка при получении ячеек по стороне: %w", err)
	}
	defer rows.Close()

	var cells []models.Cell
	for rows.Next() {
		var cell models.Cell
		err := rows.Scan(
			&cell.ID,
			&cell.ObjectID,
			&cell.Name,
			&cell.Side,
			&cell.CreatedAt,
			&cell.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("ошибка при сканировании ячейки: %w", err)
		}
		cells = append(cells, cell)
	}

	return cells, nil
}
