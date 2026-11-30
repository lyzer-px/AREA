package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type rowIn struct {
	Name  string `json:"name"`
	Value *int   `json:"value"`
}

type rowOut struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Value int    `json:"value"`
}

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgresql://postgres@127.0.0.1:5433/poc"
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		panic(err)
	}
	cfg.MinConns = 2
	cfg.MaxConns = 10
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		panic(err)
	}
	defer pool.Close()

	r := gin.New()
	r.Use(gin.Recovery())

	r.POST("/rows", func(c *gin.Context) {
		var in rowIn
		if err := c.ShouldBindJSON(&in); err != nil || in.Value == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
			return
		}
		var out rowOut
		err := pool.QueryRow(c.Request.Context(),
			"INSERT INTO poc_rows (name, value) VALUES ($1, $2) RETURNING id, name, value",
			in.Name, *in.Value,
		).Scan(&out.ID, &out.Name, &out.Value)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database"})
			return
		}
		c.JSON(http.StatusCreated, out)
	})

	r.GET("/rows/:id", func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		var out rowOut
		err = pool.QueryRow(c.Request.Context(),
			"SELECT id, name, value FROM poc_rows WHERE id = $1", id,
		).Scan(&out.ID, &out.Name, &out.Value)
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database"})
			return
		}
		c.JSON(http.StatusOK, out)
	})

	if err := r.Run("127.0.0.1:8002"); err != nil {
		panic(err)
	}
}
