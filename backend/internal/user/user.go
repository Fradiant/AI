package user

import (
	"net/http"
	"strings"
	"time"

	"ai-backend/internal/auth"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// User represents an application user.
type User struct {
	ID           int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Username     string    `json:"username" gorm:"uniqueIndex;size:64;not null"`
	PasswordHash string    `json:"-" gorm:"size:255;not null"`
	CreatedAt    time.Time `json:"created_at"`
}

// Repository defines operations on users.
type Repository interface {
	CreateUser(username, passwordHash string) (*User, error)
	FindByUsername(username string) (*User, error)
	FindByID(id int64) (*User, error)
}

// GormRepository is a GORM-backed implementation of Repository.
type GormRepository struct {
	db *gorm.DB
}

// NewGormRepository creates a new user repository.
func NewGormRepository(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func (r *GormRepository) CreateUser(username, passwordHash string) (*User, error) {
	u := &User{
		Username:     username,
		PasswordHash: passwordHash,
	}
	if err := r.db.Create(u).Error; err != nil {
		return nil, err
	}
	return u, nil
}

func (r *GormRepository) FindByUsername(username string) (*User, error) {
	var u User
	if err := r.db.Where("username = ?", username).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *GormRepository) FindByID(id int64) (*User, error) {
	var u User
	if err := r.db.First(&u, id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

// RegisterRoutes registers authentication-related HTTP routes under /api/auth.
func RegisterRoutes(rg *gin.RouterGroup, repo Repository, jwtSecret string) {
	authGroup := rg.Group("/auth")

	type registerRequest struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	authGroup.POST("/register", func(c *gin.Context) {
		var req registerRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    400,
				"message": "username and password are required",
			})
			return
		}

		username := strings.TrimSpace(req.Username)
		if len(username) < 3 {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    400,
				"message": "username must be at least 3 characters",
			})
			return
		}
		if len(req.Password) < 6 {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    400,
				"message": "password must be at least 6 characters",
			})
			return
		}

		// Check if user already exists
		if _, err := repo.FindByUsername(username); err == nil {
			c.JSON(http.StatusConflict, gin.H{
				"code":    409,
				"message": "username already exists",
			})
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    500,
				"message": "failed to hash password",
			})
			return
		}

		u, err := repo.CreateUser(username, string(hash))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    500,
				"message": "failed to create user",
			})
			return
		}

		token, err := auth.GenerateToken(u.ID, u.Username, jwtSecret, 24*time.Hour)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    500,
				"message": "failed to generate token",
			})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"code": 0,
			"data": gin.H{
				"token": token,
				"user": gin.H{
					"id":       u.ID,
					"username": u.Username,
				},
			},
		})
	})

	type loginRequest struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	authGroup.POST("/login", func(c *gin.Context) {
		var req loginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    400,
				"message": "username and password are required",
			})
			return
		}

		username := strings.TrimSpace(req.Username)
		u, err := repo.FindByUsername(username)
		if err != nil {
			// Do not reveal whether user exists
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "invalid credentials",
			})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "invalid credentials",
			})
			return
		}

		token, err := auth.GenerateToken(u.ID, u.Username, jwtSecret, 24*time.Hour)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    500,
				"message": "failed to generate token",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": gin.H{
				"token": token,
				"user": gin.H{
					"id":       u.ID,
					"username": u.Username,
				},
			},
		})
	})
}

