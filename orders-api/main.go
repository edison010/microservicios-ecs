// Orders API: punto de inicio del servicio.
package main

import (
	"database/sql" // database/sql: paquete estándar de Go para bases de datos
	_ "embed"      // embed: incluye los archivos de docs/ dentro del ejecutable
	"log"
	"net/http" // net/http: servidor HTTP estándar de Go (sin framework)
	"os"

	"orders-api/internal/order"

	_ "modernc.org/sqlite" // Driver de SQLite escrito en Go
)

// Swagger: página de la interfaz y especificación OpenAPI
//
//go:embed docs/index.html
var docsHTML []byte

//go:embed docs/openapi.json
var openAPISpec []byte

// Lee una variable de entorno o usa un valor por defecto
func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	dbPath := getenv("DB_PATH", "orders.db")
	port := getenv("PORT", "8002")

	// Abrir la base de datos SQLite
	db, err := sql.Open("sqlite", dbPath+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1) // SQLite solo permite un escritor a la vez

	// Crear la tabla si no existe
	repo, err := order.NewRepository(db)
	if err != nil {
		log.Fatalf("init db: %v", err)
	}

	// Registrar las rutas
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok","service":"orders-api"}`))
	})
	// "/{$}" responde solo en la raíz exacta; otras rutas siguen dando 404
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"service":"orders-api","docs":"/docs","endpoints":["/health","/orders","/orders/{id}","/orders/{id}/status"]}`))
	})
	// Swagger: interfaz gráfica en /docs
	mux.HandleFunc("GET /docs", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(docsHTML)
	})
	mux.HandleFunc("GET /openapi.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(openAPISpec)
	})
	order.NewHandler(repo).Register(mux)

	// Iniciar el servidor HTTP
	log.Printf("orders-api listening on :%s (db: %s)", port, dbPath)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
