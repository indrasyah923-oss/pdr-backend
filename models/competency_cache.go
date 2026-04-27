package models

import "time"

type CompetencyCache struct {
	ID               int         `json:"id" db:"id"`
	CompetencyUnitID int         `json:"competency_unit_id" db:"competency_unit_id"`
	SheetName        string      `json:"sheet_name" db:"sheet_name"`
	SheetRange       string      `json:"sheet_range" db:"sheet_range"`
	Data             interface{} `json:"data" db:"data"`
	UpdatedAt        time.Time   `json:"updated_at" db:"updated_at"`
	UpdatedBy        string      `json:"updated_by" db:"updated_by"`
}