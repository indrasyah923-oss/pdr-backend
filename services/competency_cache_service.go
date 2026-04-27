package services

import (
	"PDR/models"
	"PDR/repositories"
)

type CompetencyCacheService struct {
	repo *repositories.CompetencyCacheRepository
}

func NewCompetencyCacheService(repo *repositories.CompetencyCacheRepository) *CompetencyCacheService {
	return &CompetencyCacheService{repo: repo}
}

// GetCachedData - Ambil data cache dari database (default, ambil 1)
func (s *CompetencyCacheService) GetCachedData(unitID int) (*models.CompetencyCache, error) {
	return s.repo.GetByUnitID(unitID)
}

// GetCachedDataBySheet - Ambil data cache berdasarkan sheet name
func (s *CompetencyCacheService) GetCachedDataBySheet(unitID int, sheetName string) (*models.CompetencyCache, error) {
	return s.repo.GetByUnitIDAndSheet(unitID, sheetName)
}

// GetAllCachedData - Ambil SEMUA data cache untuk unit (core + unit)
func (s *CompetencyCacheService) GetAllCachedData(unitID int) ([]models.CompetencyCache, error) {
	return s.repo.GetAllByUnitID(unitID)
}

// UpdateCache - Update cache dari Google Sheets
func (s *CompetencyCacheService) UpdateCache(
	unitID int,
	sheetName string,
	sheetRange string,
	data interface{},
	updatedBy string,
) error {
	cache := &models.CompetencyCache{
		CompetencyUnitID: unitID,
		SheetName:        sheetName,
		SheetRange:       sheetRange,
		Data:             data,
		UpdatedBy:        updatedBy,
	}

	return s.repo.Upsert(cache)
}

// DeleteCache - Hapus cache
func (s *CompetencyCacheService) DeleteCache(unitID int) error {
	return s.repo.Delete(unitID)
}

// DeleteCacheBySheet - Hapus cache berdasarkan sheet
func (s *CompetencyCacheService) DeleteCacheBySheet(unitID int, sheetName string) error {
	return s.repo.DeleteBySheet(unitID, sheetName)
}
// ============================================
// REFRESH ALL (NEW)
// ============================================
func (s *CompetencyCacheService) RefreshAll(fetcher func(sheet, rng string) ([][]string, error)) error {

	CORE_SHEET := "core"
	CORE_RANGE := "A4:D15"

	SHEET_CONFIG := map[int]struct {
		SheetName string
		Range     string
	}{
		1: {"software", "B2:E7"},
		2: {"software", "B8:E13"},
		3: {"software", "B14:E20"},
		4: {"software", "B21:E24"},
		5: {"business", "B2:E4"},
		6: {"business", "B5:E7"},
		7: {"business", "G2:K4"},
		8: {"business", "G5:K7"},
	}

	for unitID, config := range SHEET_CONFIG {

		// 1. fetch core
		coreData, err := fetcher(CORE_SHEET, CORE_RANGE)
		if err != nil {
			return err
		}

		err = s.UpdateCache(unitID, CORE_SHEET, CORE_RANGE, coreData, "admin")
		if err != nil {
			return err
		}

		// 2. fetch unit
		unitData, err := fetcher(config.SheetName, config.Range)
		if err != nil {
			return err
		}

		err = s.UpdateCache(unitID, config.SheetName, config.Range, unitData, "admin")
		if err != nil {
			return err
		}
	}

	return nil
}