package api

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"ai-backend/internal/auth"
	"ai-backend/internal/todo"
	"ai-backend/internal/user"
)

// NewRouter sets up the HTTP server, middleware and routes.
func NewRouter(todoRepo todo.Repository, userRepo user.Repository, jwtSecret string) *gin.Engine {
	r := gin.Default()

	// CORS: allow local frontend (Vite default port 5173)
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: true,
	}))

	// Health check
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": gin.H{"status": "ok"},
		})
	})

	// Register domain routes
	apiGroup := r.Group("/api")

	// Public auth routes (register, login)
	user.RegisterRoutes(apiGroup, userRepo, jwtSecret)

	// Protected routes require JWT
	protected := apiGroup.Group("")
	protected.Use(auth.JWTMiddleware(jwtSecret))
	todo.RegisterRoutes(protected, todoRepo)

	return r
}
