package todo

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"ai-backend/internal/auth"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Todo represents a single task item.
type Todo struct {
	ID           int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID       int64      `json:"user_id" gorm:"index;not null"`
	Title        string     `json:"title"`
	Completed    bool       `json:"completed"`
	PlannedEndAt *time.Time `json:"planned_end_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// Repository defines storage operations for Todo.
type Repository interface {
	ListByUser(userID int64) ([]Todo, error)
	Create(userID int64, title string, plannedEndAt *time.Time) (*Todo, error)
	Update(userID, id int64, title string, completed bool, plannedEndAt *time.Time) (*Todo, error)
	Delete(userID, id int64) error
}

// GormRepository is a database-backed implementation using GORM.
type GormRepository struct {
	db *gorm.DB
}

// NewGormRepository creates a new GormRepository instance.
func NewGormRepository(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func (r *GormRepository) ListByUser(userID int64) ([]Todo, error) {
	var todos []Todo
	if err := r.db.Where("user_id = ?", userID).Order("id").Find(&todos).Error; err != nil {
		return nil, err
	}
	return todos, nil
}

func (r *GormRepository) Create(userID int64, title string, plannedEndAt *time.Time) (*Todo, error) {
	t := &Todo{
		UserID:       userID,
		Title:        title,
		Completed:    false,
		PlannedEndAt: plannedEndAt,
	}
	if err := r.db.Create(t).Error; err != nil {
		return nil, err
	}
	return t, nil
}

func (r *GormRepository) Update(userID, id int64, title string, completed bool, plannedEndAt *time.Time) (*Todo, error) {
	var t Todo
	if err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&t).Error; err != nil {
		return nil, err
	}
	t.Title = title
	t.Completed = completed
	t.PlannedEndAt = plannedEndAt
	if err := r.db.Save(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *GormRepository) Delete(userID, id int64) error {
	if err := r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&Todo{}).Error; err != nil {
		return err
	}
	return nil
}

// RegisterRoutes registers todo-related HTTP routes under /api.
func RegisterRoutes(rg *gin.RouterGroup, repo Repository) {
	todos := rg.Group("/todos")

	// GET /api/todos
	todos.GET("", func(c *gin.Context) {
		userID, ok := auth.GetUserIDFromContext(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "unauthorized",
			})
			return
		}

		items, err := repo.ListByUser(userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    500,
				"message": "failed to list todos",
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": items,
		})
	})

	type createRequest struct {
		Title        string  `json:"title" binding:"required"`
		PlannedEndAt *string `json:"planned_end_at"`
	}

	// POST /api/todos
	todos.POST("", func(c *gin.Context) {
		userID, ok := auth.GetUserIDFromContext(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "unauthorized",
			})
			return
		}

		var req createRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    400,
				"message": "title is required",
			})
			return
		}

		var planned *time.Time
		if req.PlannedEndAt != nil && *req.PlannedEndAt != "" {
			tm, err := time.Parse(time.RFC3339, *req.PlannedEndAt)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{
					"code":    400,
					"message": "invalid planned_end_at format",
				})
				return
			}
			planned = &tm
		}

		t, err := repo.Create(userID, req.Title, planned)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    500,
				"message": "failed to create todo",
			})
			return
		}
		c.JSON(http.StatusCreated, gin.H{
			"code": 0,
			"data": t,
		})
	})

	type updateRequest struct {
		Title        string  `json:"title" binding:"required"`
		Completed    bool    `json:"completed"`
		PlannedEndAt *string `json:"planned_end_at"`
	}

	// PUT /api/todos/:id
	todos.PUT("/:id", func(c *gin.Context) {
		userID, ok := auth.GetUserIDFromContext(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "unauthorized",
			})
			return
		}

		idParam := c.Param("id")
		id, err := strconv.ParseInt(idParam, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    400,
				"message": "invalid id",
			})
			return
		}

		var req updateRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    400,
				"message": "invalid body",
			})
			return
		}

		var planned *time.Time
		if req.PlannedEndAt != nil && *req.PlannedEndAt != "" {
			tm, err := time.Parse(time.RFC3339, *req.PlannedEndAt)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{
					"code":    400,
					"message": "invalid planned_end_at format",
				})
				return
			}
			planned = &tm
		}

		t, err := repo.Update(userID, id, req.Title, req.Completed, planned)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{
					"code":    404,
					"message": "todo not found",
				})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    500,
				"message": "failed to update todo",
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": t,
		})
	})

	// DELETE /api/todos/:id
	todos.DELETE("/:id", func(c *gin.Context) {
		userID, ok := auth.GetUserIDFromContext(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "unauthorized",
			})
			return
		}

		idParam := c.Param("id")
		id, err := strconv.ParseInt(idParam, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    400,
				"message": "invalid id",
			})
			return
		}

		if err := repo.Delete(userID, id); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{
					"code":    404,
					"message": "todo not found",
				})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    500,
				"message": "failed to delete todo",
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": nil,
		})
	})
}


