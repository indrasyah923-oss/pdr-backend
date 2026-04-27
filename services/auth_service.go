package services

import (
	"errors"
	"time"
	"PDR/repositories"

	"golang.org/x/crypto/bcrypt"
	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte("your_secret_key")

type AuthService struct {
	UserRepo *repositories.UserRepository
}

func (s *AuthService) Login(email, password string) (string, string, error) {
	user, err := s.UserRepo.GetByEmail(email)
	if err != nil {
		return "","", errors.New("invalid email or password")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", "", errors.New("invalid email or password")
	}

	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", "", errors.New("failed to generate token")
	}

	return tokenString,user.Role, nil
}