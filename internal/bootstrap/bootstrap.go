package bootstrap

import (
	"context"
	"log"
	"minidi-example/internal/handler"
	"minidi-example/internal/infrastucture"
	"minidi-example/internal/repository"
	"minidi-example/internal/service"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/defrian8/minidi"
)

func Run() {
	di := minidi.New()
	bootstrapContext, cancel := context.WithCancel(context.Background())

	// register dependency
	di.MustRegister("sqlite", new(infrastucture.Sqlite))
	di.MustRegister("gin", new(handler.Gin))

	//repository
	di.MustRegister("assetRepository", repository.NewSQLiteAssetRepo())
	// service
	di.MustRegister("assetService", service.NewAssetService())
	//handler
	di.MustRegister("assetHandler", handler.NewAssetHandler())

	// api
	di.MustRegister("api", new(handler.API))

	// start all service
	if err := di.Start(); err != nil {
		panic(err)
	}

	// get instance of gin
	ginApp := di.Get("api").(*handler.API)

	errs := make(chan error, 2)
	go func() {
		errs <- ginApp.Gin.Run(":8080")
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-quit
		cancel()
	}()

	<-bootstrapContext.Done()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	log.Println("Cleaning up resources...")

	di.Stop()

	shutdownCtx.Done()

	log.Println("Bye")
}
