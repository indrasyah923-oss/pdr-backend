package repositories

import (
	"database/sql"
	"encoding/json"
	"PDR/models"
)

type CompetencyCacheRepository struct {
	db *sql.DB
}

func NewCompetencyCacheRepository(db *sql.DB) *CompetencyCacheRepository {
	return &CompetencyCacheRepository{db: db}
}

// GetByUnitID - Ambil cache berdasarkan unit ID (default behavior, ambil yang pertama)
func (r *CompetencyCacheRepository) GetByUnitID(unitID int) (*models.CompetencyCache, error) {
	query := `
		SELECT id, competency_unit_id, sheet_name, sheet_range, data, updated_at, updated_by
		FROM competency_cache
		WHERE competency_unit_id = ?
		LIMIT 1
	`

	var cache models.CompetencyCache
	var dataJSON []byte

	err := r.db.QueryRow(query, unitID).Scan(
		&cache.ID,
		&cache.CompetencyUnitID,
		&cache.SheetName,
		&cache.SheetRange,
		&dataJSON,
		&cache.UpdatedAt,
		&cache.UpdatedBy,
	)

	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(dataJSON, &cache.Data); err != nil {
		return nil, err
	}

	return &cache, nil
}

// GetByUnitIDAndSheet - Ambil cache berdasarkan unit ID DAN sheet name
func (r *CompetencyCacheRepository) GetByUnitIDAndSheet(unitID int, sheetName string) (*models.CompetencyCache, error) {
	query := `
		SELECT id, competency_unit_id, sheet_name, sheet_range, data, updated_at, updated_by
		FROM competency_cache
		WHERE competency_unit_id = ? AND sheet_name = ?
	`

	var cache models.CompetencyCache
	var dataJSON []byte

	err := r.db.QueryRow(query, unitID, sheetName).Scan(
		&cache.ID,
		&cache.CompetencyUnitID,
		&cache.SheetName,
		&cache.SheetRange,
		&dataJSON,
		&cache.UpdatedAt,
		&cache.UpdatedBy,
	)

	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(dataJSON, &cache.Data); err != nil {
		return nil, err
	}

	return &cache, nil
}

// GetAllByUnitID - Ambil SEMUA cache untuk unit_id tertentu (core + unit)
func (r *CompetencyCacheRepository) GetAllByUnitID(unitID int) ([]models.CompetencyCache, error) {
	query := `
		SELECT id, competency_unit_id, sheet_name, sheet_range, data, updated_at, updated_by
		FROM competency_cache
		WHERE competency_unit_id = ?
		ORDER BY sheet_name
	`

	rows, err := r.db.Query(query, unitID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var caches []models.CompetencyCache

	for rows.Next() {
		var cache models.CompetencyCache
		var dataJSON []byte

		err := rows.Scan(
			&cache.ID,
			&cache.CompetencyUnitID,
			&cache.SheetName,
			&cache.SheetRange,
			&dataJSON,
			&cache.UpdatedAt,
			&cache.UpdatedBy,
		)

		if err != nil {
			return nil, err
		}

		if err := json.Unmarshal(dataJSON, &cache.Data); err != nil {
			return nil, err
		}

		caches = append(caches, cache)
	}

	return caches, nil
}

// Upsert - Insert atau Update cache (support multiple sheet per unit)
func (r *CompetencyCacheRepository) Upsert(cache *models.CompetencyCache) error {
	dataJSON, err := json.Marshal(cache.Data)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO competency_cache 
			(competency_unit_id, sheet_name, sheet_range, data, updated_at, updated_by)
		VALUES (?, ?, ?, ?, NOW(), ?)
		ON DUPLICATE KEY UPDATE
			sheet_range = VALUES(sheet_range),
			data = VALUES(data),
			updated_at = NOW(),
			updated_by = VALUES(updated_by)
	`

	_, err = r.db.Exec(query,
		cache.CompetencyUnitID,
		cache.SheetName,
		cache.SheetRange,
		dataJSON,
		cache.UpdatedBy,
	)

	return err
}

// Delete - Hapus cache berdasarkan unit ID
func (r *CompetencyCacheRepository) Delete(unitID int) error {
	query := `DELETE FROM competency_cache WHERE competency_unit_id = ?`
	_, err := r.db.Exec(query, unitID)
	return err
}

// DeleteBySheet - Hapus cache berdasarkan unit ID dan sheet name
func (r *CompetencyCacheRepository) DeleteBySheet(unitID int, sheetName string) error {
	query := `DELETE FROM competency_cache WHERE competency_unit_id = ? AND sheet_name = ?`
	_, err := r.db.Exec(query, unitID, sheetName)
	return err
}