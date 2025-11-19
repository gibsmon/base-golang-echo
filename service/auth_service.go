package service

import (
	"ecom/config/token"
	model "ecom/model/request"
	res "ecom/model/response"
	"ecom/repository"
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"net/http"
	"time"
)

type AuthService struct {
	Repo *repository.UserRepository
}

func NewAuthService(repo *repository.UserRepository) *AuthService {
	return &AuthService{Repo: repo}
}

func (s *AuthService) AuthProcess(dto *model.RequestLoginDTO) (res.ResponseLoginDTO, error) {
	user, err := s.Repo.FindByUsername(dto.Username)
	if err != nil {
		return res.ResponseLoginDTO{}, echo.NewHTTPError(http.StatusUnauthorized)
	}

	if user.Password != dto.Password {
		return res.ResponseLoginDTO{}, echo.NewHTTPError(http.StatusUnauthorized)
	}

	claims := &token.JwtCustomClaims{
		Name: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 1)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	t, err := token.SignedString([]byte("secret"))
	if err != nil {
		return res.ResponseLoginDTO{}, echo.NewHTTPError(http.StatusBadRequest)
	}

	response := res.ResponseLoginDTO{
		Token: t,
	}

	return response, nil
}
