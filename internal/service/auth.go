package service

import (
	"context"
	"database/sql"
	"errors"
	"time"


	db "github.com/voxpopuli-inc/sentiment-backend/internal/db/sqlc"
	"github.com/voxpopuli-inc/sentiment-backend/pkg/security"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserExists         = errors.New("user already exists")
)

type AuthService struct {
	queries *db.Queries
	JWT     *jwt.Manager // Exported for middleware access
}

func NewAuthService(database *sql.DB, jwtSecret string) *AuthService {
	return &AuthService{
		queries: db.New(database),
		JWT:     jwt.NewManager(jwtSecret),
	}
}

func (a *AuthService) Register(ctx context.Context, email, password, fullName string) (*AuthResponse, error) {
	
	_, err := a.queries.GetUserByEmail(ctx, email)
	if err == nil {
		return nil, ErrUserExists
	}

	
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	
	user, err := a.queries.CreateUser(ctx, db.CreateUserParams{
		Email:        email,
		PasswordHash: string(hash),
		FullName:     fullName,
		CompanyName:  sql.NullString{},
		Phone:        sql.NullString{},
		Plan:         "free",
	})
	if err != nil {
		return nil, err
	}

	//TODO: replace uuid.Nil with brand ID
	accessToken, err := a.JWT.GenerateToken(user.ID, &uuid.Nil, 48*time.Hour)
	if err != nil {
		return nil, err
	}

	refreshToken, err := a.JWT.GenerateToken(user.ID, &uuid.Nil, 7*24*time.Hour)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (a *AuthService) Login(ctx context.Context, email, password string) (*AuthResponse, error) {
	user, err := a.queries.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	//TODO: replace uuid.Nil with brand ID
	accessToken, err := a.JWT.GenerateToken(user.ID, &uuid.Nil, 48*time.Hour)
	if err != nil {
		return nil, err
	}

	refreshToken, err := a.JWT.GenerateToken(user.ID, &uuid.Nil, 7*24*time.Hour)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (a *AuthService) RefreshToken(ctx context.Context, refreshToken string) (string, error) {
	userID, err := a.JWT.ValidateToken(refreshToken)
	if err != nil {
		return "", err
	}

	// Verify user still exists
	_, err = a.queries.GetUserByID(ctx, userID)
	if err != nil {
		return "", ErrInvalidCredentials
	}

	// Generate new access token
	return a.JWT.GenerateToken(userID, &uuid.Nil, 24*time.Hour)
}

func (a *AuthService) GetUserByID(ctx context.Context, userID uuid.UUID) (db.User, error) {
	return a.queries.GetUserByID(ctx, userID)
}

type AuthResponse struct {
	User         db.User `json:"user"`
	AccessToken  string  `json:"access_token"`
	RefreshToken string  `json:"refresh_token"`
}