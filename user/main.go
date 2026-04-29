package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	_ "github.com/lib/pq"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	db        *sql.DB
	jwtSecret = []byte(os.Getenv("JWT_SECRET"))
)

func main() {
	dsn := os.Getenv("DATABASE_URL") // e.g. postgres://admin:secret@postgres:5432/ecommerce?sslmode=disable
	var err error
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS user_profiles (
		user_id INT PRIMARY KEY,
		full_name VARCHAR(100) NOT NULL DEFAULT '',
		email VARCHAR(100) NOT NULL DEFAULT '',
		address TEXT NOT NULL DEFAULT ''
	)`)
	if err != nil {
		log.Fatal(err)
	}

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	api := router.Group("/")
	api.Use(authMiddleware())
	{
		api.POST("/users", createProfile)
		api.GET("/users/:id", getProfile)
		api.PUT("/users/:id", updateProfile)
	}

	log.Println("User service listening on :8080")
	router.Run(":8080")
}

func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing or invalid token"})
			return
		}
		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims"})
			return
		}
		userIDFloat, ok := claims["user_id"].(float64)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "user_id missing in token"})
			return
		}
		c.Set("user_id", int(userIDFloat))
		c.Next()
	}
}

func createProfile(c *gin.Context) {
	userID := c.GetInt("user_id")
	var req struct {
		FullName string `json:"full_name"`
		Email    string `json:"email"`
		Address  string `json:"address"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}
	_, err := db.Exec(
		"INSERT INTO user_profiles (user_id, full_name, email, address) VALUES ($1, $2, $3, $4) ON CONFLICT (user_id) DO UPDATE SET full_name=$2, email=$3, address=$4",
		userID, req.FullName, req.Email, req.Address,
	)
	if err != nil {
		log.Printf("Insert profile error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "profile created/updated"})
}

func getProfile(c *gin.Context) {
	idParam := c.Param("id")
	userID, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}
	var fullName, email, address string
	err = db.QueryRow("SELECT full_name, email, address FROM user_profiles WHERE user_id = $1", userID).Scan(&fullName, &email, &address)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "profile not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"user_id":   userID,
		"full_name": fullName,
		"email":     email,
		"address":   address,
	})
}

func updateProfile(c *gin.Context) {
	idParam := c.Param("id")
	profileUserID, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}
	authUserID := c.GetInt("user_id")
	if authUserID != profileUserID {
		c.JSON(http.StatusForbidden, gin.H{"error": "can only update your own profile"})
		return
	}
	var req struct {
		FullName string `json:"full_name"`
		Email    string `json:"email"`
		Address  string `json:"address"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}
	_, err = db.Exec("UPDATE user_profiles SET full_name=$1, email=$2, address=$3 WHERE user_id=$4",
		req.FullName, req.Email, req.Address, profileUserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "update failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "profile updated"})
}
