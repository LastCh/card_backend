package main

import (
	"log"
	"net/http"

	authpkg "lab2/internal/auth"
	"lab2/internal/config"
	"lab2/internal/database"
	appRouter "lab2/internal/http/router"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := database.Open(cfg)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	jwtManager := authpkg.NewJWTManager(cfg.JWTSecret, cfg.JWTTTL)

	server := &http.Server{
		Addr:    cfg.Addr(),
		Handler: appRouter.New(cfg.BasePath, db, jwtManager),
	}

	log.Printf("server listening on %s%s", cfg.Addr(), cfg.BasePath)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("listen and serve: %v", err)
	}
}
