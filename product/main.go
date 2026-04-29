package main

import (
	"database/sql"
	"log"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var db *sql.DB

func main() {
	dsn := os.Getenv("DATABASE_URL")
	var err error
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	_, _ = db.Exec(`CREATE TABLE IF NOT EXISTS products (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		price DECIMAL(10,2) NOT NULL,
		stock INT DEFAULT 0
	)`)

	r := gin.Default()
	r.GET("/products", listProducts)
	r.GET("/products/:id", getProduct)
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
	log.Println("Product service listening on :8080")
	r.Run(":8080")
}

func listProducts(c *gin.Context) {
	rows, err := db.Query("SELECT id, name, price, stock FROM products")
	if err != nil {
		c.JSON(500, gin.H{"error": "db error"})
		return
	}
	defer rows.Close()
	var products []gin.H
	for rows.Next() {
		var id, stock int
		var name string
		var price float64
		rows.Scan(&id, &name, &price, &stock)
		products = append(products, gin.H{"id": id, "name": name, "price": price, "stock": stock})
	}
	c.JSON(200, products)
}

func getProduct(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var name string
	var price float64
	var stock int
	err := db.QueryRow("SELECT name, price, stock FROM products WHERE id=$1", id).Scan(&name, &price, &stock)
	if err != nil {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}
	c.JSON(200, gin.H{"id": id, "name": name, "price": price, "stock": stock})
}
