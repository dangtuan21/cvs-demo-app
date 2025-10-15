package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/lib/pq"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "github.com/SelfMadeEngineerCode/cvs-demo-app/backend/docs" // This will be auto-generated
	"github.com/SelfMadeEngineerCode/cvs-demo-app/backend/handlers"
	custommiddleware "github.com/SelfMadeEngineerCode/cvs-demo-app/backend/middleware"
)

// @title CVS Demo Healthcare API
// @version 1.0
// @description A minimal healthcare system API demonstrating prescription management with role-based access control.
// @contact.name API Support
// @contact.email support@example.com
// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey RoleAuth
// @in header
// @name X-Role
func main() {
	// Database connection
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/cvs_demo?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Test database connection
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	// Initialize router
	r := chi.NewRouter()

	// Global middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(custommiddleware.CORSMiddleware) // Add CORS middleware

	// Swagger UI route - no auth required
	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	// API routes with authentication
	r.Group(func(r chi.Router) {
		r.Use(custommiddleware.RBACMiddleware)

		// Initialize handlers
		h := handlers.NewHandler(db)

		// Protected routes
		r.Post("/prescriptions", h.CreatePrescription)
		r.Get("/analytics/top-drugs", h.GetTopDrugs)
	})

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
