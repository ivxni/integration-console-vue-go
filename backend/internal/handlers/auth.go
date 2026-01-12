package handlers

import (
	"net/http"

	"integration-console/internal/database"
	"integration-console/internal/middleware"
	"integration-console/internal/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	// hash the password before storing
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to hash password"})
		return
	}

	db := database.GetDB()
	var userID int64
	err = db.QueryRow("INSERT INTO users (email, password) VALUES ($1, $2) RETURNING id", req.Email, string(hashedPassword)).Scan(&userID)
	if err != nil {
		c.JSON(http.StatusConflict, models.ErrorResponse{Error: "email already exists"})
		return
	}

	// seed demo integrations for new user
	_ = database.SeedDemoData(userID)

	token, err := middleware.GenerateToken(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to generate token"})
		return
	}

	c.JSON(http.StatusCreated, models.AuthResponse{
		Token: token,
		User: models.User{
			ID:    userID,
			Email: req.Email,
		},
	})
}

func Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	db := database.GetDB()
	var user models.User
	var hashedPassword string

	err := db.QueryRow("SELECT id, email, password FROM users WHERE email = $1", req.Email).
		Scan(&user.ID, &user.Email, &hashedPassword)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "invalid credentials"})
		return
	}

	// compare passwords
	if err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "invalid credentials"})
		return
	}

	token, err := middleware.GenerateToken(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, models.AuthResponse{
		Token: token,
		User:  user,
	})
}
