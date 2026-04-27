package models
import "time"
type User struct {
	ID        int       `json:"id" db:"id"`
	Username  string    `json:"username" db:"name"`
	Email     string    `json:"email" db:"email"`
	Password  string    `json:"-" db:"password"`
	Photo	 string    `json:"photo" db:"photo"`
	CompetencyUnitID int `json:"competency_unit_id" db:"competency_unit_id"`
	Level	 int    `json:"level" db:"level"`
	Role	  string    `json:"role" db:"role"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
	updatedBy string    `json:"updated_by" db:"updated_by"`
	createdBy string    `json:"created_by" db:"created_by"`
	deletedAt *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
	deletedBy *string    `json:"deleted_by,omitempty" db:"deleted_by"`
}