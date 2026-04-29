package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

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
	dsn := os.Getenv("DATABASE_URL")
	var err error
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS chat_messages (
		id SERIAL PRIMARY KEY,
		from_user_id INT NOT NULL,
		to_user_id INT NOT NULL,
		content TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT NOW()
	)`)
	if err != nil {
		log.Fatal(err)
	}

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// Protected API routes
	api := router.Group("/")
	api.Use(authMiddleware())
	{
		api.POST("/messages", sendMessage)
		api.GET("/messages", getConversation)
	}

	log.Println("Chat service listening on :8080")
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

func sendMessage(c *gin.Context) {
	fromUserID := c.GetInt("user_id")
	var req struct {
		ToUserID int    `json:"to_user_id"`
		Content  string `json:"content"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}
	if req.ToUserID == fromUserID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot message yourself"})
		return
	}
	_, err := db.Exec(
		"INSERT INTO chat_messages (from_user_id, to_user_id, content) VALUES ($1, $2, $3)",
		fromUserID, req.ToUserID, req.Content,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to send message"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "sent"})
}

func getConversation(c *gin.Context) {
	userID := c.GetInt("user_id")
	withUserStr := c.Query("with")
	if withUserStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing 'with' query parameter"})
		return
	}
	withUserID, err := strconv.Atoi(withUserStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}
	rows, err := db.Query(
		`SELECT id, from_user_id, to_user_id, content, created_at FROM chat_messages
		 WHERE (from_user_id = $1 AND to_user_id = $2) OR (from_user_id = $2 AND to_user_id = $1)
		 ORDER BY created_at ASC`,
		userID, withUserID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	defer rows.Close()

	var messages []gin.H
	for rows.Next() {
		var id, from, to int
		var content string
		var createdAt time.Time
		rows.Scan(&id, &from, &to, &content, &createdAt)
		messages = append(messages, gin.H{
			"id":         id,
			"from":       from,
			"to":         to,
			"content":    content,
			"created_at": createdAt.Format(time.RFC3339),
		})
	}
	c.JSON(http.StatusOK, messages)
}
