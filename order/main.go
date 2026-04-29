package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var db *sql.DB

func main() {
	dsn := os.Getenv("DATABASE_URL") // e.g. "postgres://order_user:pass@postgres:5432/ecommerce?sslmode=disable"
	var err error
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("DB connection error: %v", err)
	}
	err = db.Ping()
	if err != nil {
		log.Fatalf("Cannot ping DB: %v", err) // incident will be triggered here
	}

	_, _ = db.Exec(`CREATE TABLE IF NOT EXISTS orders (
		id SERIAL PRIMARY KEY,
		user_id INT NOT NULL,
		product_id INT NOT NULL,
		quantity INT NOT NULL,
		total_price DECIMAL(10,2),
		created_at TIMESTAMP DEFAULT NOW()
	)`)

	r := gin.Default()
	r.POST("/orders", createOrder)
	r.GET("/orders", listOrders)
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
	log.Println("Order service listening on :8080")
	r.Run(":8080")
}

func createOrder(c *gin.Context) {
	var ord struct {
		UserID    int `json:"user_id"`
		ProductID int `json:"product_id"`
		Quantity  int `json:"quantity"`
	}
	if err := c.ShouldBindJSON(&ord); err != nil {
		c.JSON(400, gin.H{"error": "bad request"})
		return
	}
	// Call Product Service to fetch price and stock
	resp, err := http.Get("http://product-service:8080/products/" + strconv.Itoa(ord.ProductID))
	if err != nil || resp.StatusCode != 200 {
		c.JSON(502, gin.H{"error": "product service unavailable"})
		return
	}
	var product struct {
		Price float64 `json:"price"`
		Stock int     `json:"stock"`
	}
	json.NewDecoder(resp.Body).Decode(&product)
	resp.Body.Close()

	if product.Stock < ord.Quantity {
		c.JSON(400, gin.H{"error": "insufficient stock"})
		return
	}
	total := product.Price * float64(ord.Quantity)

	_, err = db.Exec("INSERT INTO orders (user_id, product_id, quantity, total_price) VALUES ($1,$2,$3,$4)",
		ord.UserID, ord.ProductID, ord.Quantity, total)
	if err != nil {
		c.JSON(500, gin.H{"error": "order creation failed"})
		return
	}
	c.JSON(201, gin.H{"message": "order placed", "total": total})
}

func listOrders(c *gin.Context) {
	userID := c.Query("user_id")
	rows, err := db.Query("SELECT id, user_id, product_id, quantity, total_price, created_at FROM orders WHERE user_id=$1", userID)
	if err != nil {
		c.JSON(500, gin.H{"error": "db error"})
		return
	}
	defer rows.Close()
	var orders []gin.H
	for rows.Next() {
		var id, uid, pid, qty int
		var total float64
		var createdAt time.Time
		rows.Scan(&id, &uid, &pid, &qty, &total, &createdAt)
		orders = append(orders, gin.H{"id": id, "user_id": uid, "product_id": pid, "quantity": qty, "total_price": total, "created_at": createdAt})
	}
	c.JSON(200, orders)
}
