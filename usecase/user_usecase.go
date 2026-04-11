package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/RandhoB/Golang_API_Food_CRUD/domain"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// userUsecase mengimplementasikan logika bisnis untuk User (Auth).
type userUsecase struct {
	userRepo  domain.UserRepository
	jwtSecret string
}

// NewUserUsecase menginisialisasi usecase user dengan repository dan secret JWT.
func NewUserUsecase(userRepo domain.UserRepository, jwtSecret string) domain.UserUsecase {
	return &userUsecase{userRepo, jwtSecret}
}

// Register menangani pendaftaran user baru dengan melakukan hashing password (bcrypt) 
// sebelum menyimpannya ke database.
func (u *userUsecase) Register(ctx context.Context, user *domain.User) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hashedPassword)
	return u.userRepo.Create(ctx, user)
}

func (u *userUsecase) Login(ctx context.Context, email, password string) (string, error) {
	user, err := u.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	})

	return token.SignedString([]byte(u.jwtSecret))
}
