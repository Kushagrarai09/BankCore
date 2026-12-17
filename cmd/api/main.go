package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"bankcore/internal/config"
	"bankcore/internal/db"
	"bankcore/internal/handlers"
	"bankcore/internal/middleware"
	"bankcore/internal/repository"
	"bankcore/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil { log.Fatalf("database connection failed: %v", err) }
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil { log.Fatalf("migration failed: %v", err) }

	repo := repository.New(pool)
	authService := services.NewAuthService(repo, cfg.JWTSecret)
	bankService := services.NewBankService(repo)

	r := gin.Default()
	r.GET("/health", func(c *gin.Context) {
		if err := pool.Ping(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status":"unhealthy","database":"down"}); return
		}
		c.JSON(http.StatusOK, gin.H{"status":"ok","database":"connected"})
	})
	api := r.Group("/api/v1")
	handlers.RegisterAuthRoutes(api, authService)
	handlers.RegisterBankRoutes(api, bankService, middleware.Auth(cfg.JWTSecret), middleware.AdminOnly())

	srv := &http.Server{Addr: ":"+cfg.Port, Handler:r, ReadHeaderTimeout:5*time.Second}
	go func(){ log.Printf("BankCore API listening on :%s", cfg.Port); if err:=srv.ListenAndServe(); err!=nil && err!=http.ErrServerClosed { log.Fatal(err) } }()
	stop := make(chan os.Signal,1); signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM); <-stop
	shutdown, cancelShutdown := context.WithTimeout(context.Background(),10*time.Second); defer cancelShutdown()
	_ = srv.Shutdown(shutdown)
}
