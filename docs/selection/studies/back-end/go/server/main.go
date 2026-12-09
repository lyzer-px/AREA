package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
)

type PingOutput struct {
	Body struct {
		Status string `json:"status" example:"ok" doc:"Always \"ok\" while the server is running."`
	}
}

func backgroundTask(ctx context.Context, period time.Duration) {
	ticker := time.NewTicker(period)
	defer ticker.Stop()
	for {
		log.Println("background: tick")
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func newRouter() *gin.Engine {
	router := gin.Default()
	router.Use(gin.Recovery())

	config := huma.DefaultConfig("AREA spike", "0.1.0")
	config.CreateHooks = nil // no "$schema" field in responses
	api := humagin.New(router, config)

	huma.Register(api, huma.Operation{
		OperationID: "ping",
		Method:      http.MethodGet,
		Path:        "/ping",
		Summary:     "Check the server is up",
		Description: "Answers 200 with {\"status\":\"ok\"} while the server runs. Needs no session.",
	}, func(ctx context.Context, input *struct{}) (*PingOutput, error) {
		out := &PingOutput{}
		out.Body.Status = "ok"
		return out, nil
	})
	return router
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go backgroundTask(ctx, 5*time.Second)

	srv := &http.Server{Addr: ":" + port, Handler: newRouter()}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()
	log.Printf("listening on %s", port)

	<-ctx.Done()
	log.Println("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
	log.Println("stopped")
}
