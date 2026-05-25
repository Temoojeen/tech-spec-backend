package repository

import (
	"database/sql"
	"tech-spec-backend/internal/models"
)

type ConfigRepository struct {
	db *sql.DB
}

func NewConfigRepository(db *sql.DB) *ConfigRepository {
	return &ConfigRepository{db: db}
}

func (r *ConfigRepository) InitSystemConfig(totalPowerMW float64) error {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM system_config`).Scan(&count)
	if err != nil {
		return err
	}

	if count == 0 {
		_, err = r.db.Exec(`
            INSERT INTO system_config (total_power_mw, total_power_kw, reserved_power_mw, reserved_power_kw)
            VALUES ($1, $2, 0, 0)
        `, totalPowerMW, totalPowerMW*1000)
		return err
	}
	return nil
}

func (r *ConfigRepository) GetSystemConfig() (*models.SystemConfig, error) {
	var config models.SystemConfig
	query := `
        SELECT id, total_power_mw, total_power_kw, reserved_power_mw, reserved_power_kw, updated_at
        FROM system_config LIMIT 1
    `

	err := r.db.QueryRow(query).Scan(
		&config.ID,
		&config.TotalPowerMW,
		&config.TotalPowerKW,
		&config.ReservedPowerMW,
		&config.ReservedPowerKW,
		&config.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &config, nil
}

// UpdateTotalPower — обновление общей мощности компании
func (r *ConfigRepository) UpdateTotalPower(totalPowerMW float64) (*models.SystemConfig, error) {
	var config models.SystemConfig
	query := `
        UPDATE system_config
        SET total_power_mw = $1, total_power_kw = $2, updated_at = CURRENT_TIMESTAMP
        WHERE id = (SELECT id FROM system_config LIMIT 1)
        RETURNING id, total_power_mw, total_power_kw, reserved_power_mw, reserved_power_kw, updated_at
    `

	err := r.db.QueryRow(query, totalPowerMW, totalPowerMW*1000).Scan(
		&config.ID,
		&config.TotalPowerMW,
		&config.TotalPowerKW,
		&config.ReservedPowerMW,
		&config.ReservedPowerKW,
		&config.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &config, nil
}

func (r *ConfigRepository) GetAllocatedPower() (float64, error) {
	var total float64
	query := `
        SELECT COALESCE(SUM(max_power_electricity_mw), 0)
        FROM objects
        WHERE type = 'substation'
    `
	err := r.db.QueryRow(query).Scan(&total)
	return total, err
}

func (r *ConfigRepository) CheckAndUpdateSubstationPower(substationID int, newPowerMW float64) (bool, float64, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return false, 0, err
	}
	defer tx.Rollback()

	var currentPowerMW float64
	err = tx.QueryRow(`
        SELECT max_power_electricity_mw 
        FROM objects 
        WHERE id = $1 AND type = 'substation'
    `, substationID).Scan(&currentPowerMW)

	if err != nil {
		return false, 0, err
	}

	var totalPowerMW float64
	var allocatedPowerMW float64
	err = tx.QueryRow(`SELECT total_power_mw FROM system_config LIMIT 1`).Scan(&totalPowerMW)
	if err != nil {
		return false, 0, err
	}

	err = tx.QueryRow(`
        SELECT COALESCE(SUM(max_power_electricity_mw), 0)
        FROM objects
        WHERE type = 'substation' AND id != $1
    `, substationID).Scan(&allocatedPowerMW)
	if err != nil {
		return false, 0, err
	}

	newTotalAllocated := allocatedPowerMW + newPowerMW
	if newTotalAllocated > totalPowerMW {
		return false, totalPowerMW - allocatedPowerMW, nil
	}

	_, err = tx.Exec(`
        UPDATE objects 
        SET max_power_electricity_mw = $1,
            max_power_electricity_kw = $1 * 1000,
            updated_at = CURRENT_TIMESTAMP
        WHERE id = $2
    `, newPowerMW, substationID)

	if err != nil {
		return false, 0, err
	}

	err = tx.Commit()
	if err != nil {
		return false, 0, err
	}

	return true, totalPowerMW - (allocatedPowerMW + newPowerMW), nil
}

func (r *ConfigRepository) GetSystemStats() (*models.SystemStats, error) {
	stats := &models.SystemStats{}

	err := r.db.QueryRow(`SELECT total_power_mw FROM system_config LIMIT 1`).Scan(&stats.TotalPowerMW)
	if err != nil {
		return nil, err
	}

	err = r.db.QueryRow(`
        SELECT COALESCE(SUM(max_power_electricity_mw), 0)
        FROM objects WHERE type = 'substation'
    `).Scan(&stats.AllocatedPowerMW)
	if err != nil {
		return nil, err
	}

	stats.FreePowerMW = stats.TotalPowerMW - stats.AllocatedPowerMW

	err = r.db.QueryRow(`SELECT COUNT(*) FROM objects WHERE type = 'substation'`).Scan(&stats.Substations)
	if err != nil {
		return nil, err
	}

	err = r.db.QueryRow(`SELECT COUNT(*) FROM objects`).Scan(&stats.TotalObjects)
	if err != nil {
		return nil, err
	}

	err = r.db.QueryRow(`SELECT COUNT(*) FROM technical_conditions WHERE status = 'active'`).Scan(&stats.TotalActiveTC)
	if err != nil {
		return nil, err
	}

	return stats, nil
}
