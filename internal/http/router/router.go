package router

import (
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	authpkg "lab2/internal/auth"
	"lab2/internal/http/handlers"
	"lab2/internal/http/middleware"
	"lab2/internal/repository"
	"lab2/internal/service"
)

func New(basePath string, db *sql.DB, jwtManager *authpkg.JWTManager) http.Handler {
	repo := repository.New(db)

	authService := service.NewAuthService(repo, jwtManager)
	terminalService := service.NewTerminalService(repo)
	cardService := service.NewCardService(repo)
	transactionService := service.NewTransactionService(repo)
	keyService := service.NewKeyService(repo)
	userService := service.NewUserService(repo)
	terminalAPIService := service.NewTerminalAPIService(repo)

	authHandler := handlers.NewAuthHandler(authService)
	terminalHandler := handlers.NewTerminalHandler(terminalService)
	cardHandler := handlers.NewCardHandler(cardService)
	transactionHandler := handlers.NewTransactionHandler(transactionService)
	keyHandler := handlers.NewKeyHandler(keyService)
	userHandler := handlers.NewUserHandler(userService)
	terminalAPIHandler := handlers.NewTerminalAPIHandler(terminalAPIService)
	authMiddleware := middleware.NewAuthMiddleware(jwtManager)

	router := chi.NewRouter()
	router.Get(basePath+"/health", handlers.Health)
	router.Post(basePath+"/auth/login", authHandler.Login)
	router.With(authMiddleware.RequireAuth).Get(basePath+"/auth/me", authHandler.Me)

	router.Get(basePath+"/swagger", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, basePath+"/swagger/index.html", http.StatusFound)
	})
	router.Get(basePath+"/swagger/doc.yaml", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "docs/swagger.yaml")
	})
	router.Handle(basePath+"/swagger/*", httpSwagger.Handler(
		httpSwagger.URL(basePath+"/swagger/doc.yaml"),
		httpSwagger.InstanceName("transport-card-api"),
		httpSwagger.DomID("swagger-ui"),
		httpSwagger.DocExpansion("list"),
		httpSwagger.DeepLinking(true),
	))

	router.Post(basePath+"/terminal/authorize", terminalAPIHandler.AuthorizePayment)
	router.Get(basePath+"/terminal/keys", terminalAPIHandler.LoadKeys)

	router.Route(basePath+"/terminals", func(r chi.Router) {
		r.Use(authMiddleware.RequireAuth)
		r.Get("/", terminalHandler.List)
		r.Post("/", terminalHandler.Create)
		r.Get("/{terminalID}", terminalHandler.GetByID)
		r.Put("/{terminalID}", terminalHandler.Update)
		r.Delete("/{terminalID}", terminalHandler.Delete)
	})

	router.Route(basePath+"/cards", func(r chi.Router) {
		r.Use(authMiddleware.RequireAuth)
		r.Get("/", cardHandler.List)
		r.Post("/", cardHandler.Create)
		r.Get("/{cardID}", cardHandler.GetByID)
		r.Put("/{cardID}", cardHandler.Update)
		r.Delete("/{cardID}", cardHandler.Delete)
	})

	router.Route(basePath+"/transactions", func(r chi.Router) {
		r.Use(authMiddleware.RequireAuth)
		r.Get("/", transactionHandler.List)
		r.Post("/", transactionHandler.Create)
		r.Get("/{transactionID}", transactionHandler.GetByID)
		r.Put("/{transactionID}", transactionHandler.Update)
		r.Delete("/{transactionID}", transactionHandler.Delete)
	})

	router.Route(basePath+"/keys", func(r chi.Router) {
		r.Use(authMiddleware.RequireAuth)
		r.Get("/", keyHandler.List)
		r.Get("/{keyID}", keyHandler.GetByID)
		r.With(authMiddleware.RequireAdmin).Post("/", keyHandler.Create)
		r.With(authMiddleware.RequireAdmin).Put("/{keyID}", keyHandler.Update)
		r.With(authMiddleware.RequireAdmin).Delete("/{keyID}", keyHandler.Delete)
	})

	router.Route(basePath+"/users", func(r chi.Router) {
		r.Use(authMiddleware.RequireAuth)
		r.Get("/", userHandler.List)
		r.Post("/", userHandler.Create)
		r.Get("/{userID}", userHandler.GetByID)
		r.Put("/{userID}", userHandler.Update)
		r.Delete("/{userID}", userHandler.Delete)
	})

	return router
}
