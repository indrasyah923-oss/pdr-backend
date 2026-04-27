package repositories

import (
    "database/sql"
    "PDR/models"
)

type UserRepository struct {
    DB *sql.DB
}

func (r *UserRepository) GetByEmail(email string) (*models.User, error) {
    user := &models.User{}

    query := "SELECT id, email, password FROM users WHERE email = ?"
    err := r.DB.QueryRow(query, email).Scan(
        &user.ID,
        &user.Email,
        &user.Password,
    )

    if err != nil {
        return nil, err
    }

    return user, nil
}