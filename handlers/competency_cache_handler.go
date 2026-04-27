package handlers

import (
	"net/http"
	"strconv"
	"PDR/services"
	"encoding/json"
	"github.com/gin-gonic/gin"
)

sheetsBase := os.Getenv("SHEETS_API_URL")
type CompetencyCacheHandler struct {
	service *services.CompetencyCacheService
}

func NewCompetencyCacheHandler(service *services.CompetencyCacheService) *CompetencyCacheHandler {
	return &CompetencyCacheHandler{service: service}
}

// GetCache - GET /api/competency/cache/:unit_id
func (h *CompetencyCacheHandler) GetCache(c *gin.Context) {
	unitID, err := strconv.Atoi(c.Param("unit_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid unit ID"})
		return
	}

	cache, err := h.service.GetCachedData(unitID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data cache tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, cache)
}

// RefreshCache - POST /api/competency/cache/:unit_id/refresh
func (h *CompetencyCacheHandler) RefreshCache(c *gin.Context) {
	unitID, err := strconv.Atoi(c.Param("unit_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid unit ID"})
		return
	}

	var req struct {
		SheetName  string     `json:"sheet_name"`
		SheetRange string     `json:"sheet_range"`
		Data       [][]string `json:"data"`
		UpdatedBy  string     `json:"updated_by"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// Jika updated_by kosong, set default "admin"
	if req.UpdatedBy == "" {
		req.UpdatedBy = "admin"
	}

	err = h.service.UpdateCache(
		unitID,
		req.SheetName,
		req.SheetRange,
		req.Data,
		req.UpdatedBy,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update cache"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "Cache berhasil diupdate",
		"unit_id":    unitID,
		"updated_by": req.UpdatedBy,
	})
}

// DeleteCache - DELETE /api/competency/cache/:unit_id
func (h *CompetencyCacheHandler) DeleteCache(c *gin.Context) {
	unitID, err := strconv.Atoi(c.Param("unit_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid unit ID"})
		return
	}

	err = h.service.DeleteCache(unitID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal hapus cache"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Cache berhasil dihapus"})
}
// GetCombinedCache - GET /api/competency/cache/:unit_id/combined
func (h *CompetencyCacheHandler) GetCombinedCache(c *gin.Context) {
	unitID, err := strconv.Atoi(c.Param("unit_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid unit ID"})
		return
	}

	// Ambil semua cache untuk unit ini (core + unit)
	caches, err := h.service.GetAllCachedData(unitID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Cache tidak ditemukan"})
		return
	}

	// Pisahkan core dan unit berdasarkan sheet_name
	var coreData [][]string
	var unitData [][]string

	for _, item := range caches {
		// Data dari DB tersimpan sebagai interface{}, perlu di-konversi dulu
		// JSON unmarshal menghasilkan []interface{}, bukan [][]string langsung
		raw, err := json.Marshal(item.Data)
		if err != nil {
			continue
		}

		var parsed [][]string
		if err := json.Unmarshal(raw, &parsed); err != nil {
			continue
		}

		if item.SheetName == "core" {
			coreData = parsed
		} else {
			unitData = parsed
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"core": coreData,
		"unit": unitData,
	})
}
// ============================================
// REFRESH ALL (NEW)
// ============================================
func (h *CompetencyCacheHandler) RefreshAll(c *gin.Context) {
	
	// fetcher function (ambil dari Google Sheets API)
	fetcher := func(sheet, rng string) ([][]string, error) {
		url := sheetsBase + "?sheet=" + sheet + "&range=" + rng

        // Kamu tetap boleh pakai net/http di Gin — tidak masalah sama sekali
		resp, err := http.Get(url)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		var result struct {
			Values [][]string `json:"values"`
		}

		err = json.NewDecoder(resp.Body).Decode(&result)
		if err != nil {
			return nil, err
		}

		return result.Values, nil
	}

	// Panggil service
	err := h.service.RefreshAll(fetcher)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Semua cache berhasil direfresh",
	})
}