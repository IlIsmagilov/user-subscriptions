package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"os"
	"os/signal"
	"syscall"
	"users-subscriptions/config"
	"users-subscriptions/db/postgres"
	"users-subscriptions/httpserver"
	"users-subscriptions/internal/http"
	"users-subscriptions/internal/usecase"
	"users-subscriptions/logger"
)

// @title           Test project
// @description     Тестовый проект для агрегации данных об онлайн подписках пользователей.
// @host 			0.0.0.0:8080
// @BasePath		/

func main() {
	cfg := config.MustLoad()
	l := logger.New(cfg.Env)

	pg, err := postgres.New(cfg.Postgres.Url)
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - postgres.New: %w", err))
	}
	defer pg.Pool.Close()

	userSubscriptionUseCase := usecase.New(
		usecase.NewSubscriptionsRepo(pg),
	)

	handler := gin.New()
	http.NewRouter(handler, l, userSubscriptionUseCase)
	httpServer := httpserver.New(handler, cfg.HTTPServer.Host, cfg.HTTPServer.Port)

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	select {
	case s := <-interrupt:
		l.Info("app - Run - signal: " + s.String())
	case err = <-httpServer.Notify():
		l.Error(fmt.Errorf("app - Run - httpServer.Notify: %w", err))
	}

	err = httpServer.Shutdown()
	if err != nil {
		l.Error(fmt.Errorf("app - Run - httpServer.Shutdown: %w", err))
	}
}
