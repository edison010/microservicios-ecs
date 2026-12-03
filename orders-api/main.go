// Orders API: punto de inicio del servicio.
package main

import (
	"context"
	"database/sql" // database/sql: paquete estándar de Go para bases de datos
	_ "embed"      // embed: incluye los archivos de docs/ dentro del ejecutable
	"log"
	"net/http" // net/http: servidor HTTP estándar de Go (sin framework)
	"os"

	"orders-api/internal/order"

	"github.com/aws/aws-sdk-go-v2/aws"              // aws: helpers del SDK de AWS
	"github.com/aws/aws-sdk-go-v2/config"           // config: credenciales y región (en ECS, el task role)
	"github.com/aws/aws-sdk-go-v2/service/dynamodb" // dynamodb: cliente de Amazon DynamoDB
	_ "modernc.org/sqlite"                          // Driver de SQLite escrito en Go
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

// openSQLite abre orders.db (DB_PATH) y crea la tabla si no existe
func openSQLite() (order.Repository, string) {
	dbPath := getenv("DB_PATH", "orders.db")
	db, err := sql.Open("sqlite", dbPath+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		log.Fatal(err)
	}
	db.SetMaxOpenConns(1) // SQLite solo permite un escritor a la vez

	// Crear la tabla si no existe
	repo, err := order.NewSQLiteRepository(db)
	if err != nil {
		log.Fatalf("init db: %v", err)
	}
	return repo, "sqlite " + dbPath
}

// openDynamo conecta con DynamoDB. Las credenciales salen de la configuración
// por defecto del SDK (en ECS, el rol de la tarea); nunca se escriben en el código.
func openDynamo() (order.Repository, string) {
	table := getenv("DYNAMODB_TABLE", "orders_table")
	region := getenv("AWS_REGION", "us-east-1")
	endpoint := os.Getenv("DYNAMODB_ENDPOINT") // solo para pruebas locales

	cfg, err := config.LoadDefaultConfig(context.Background(), config.WithRegion(region))
	if err != nil {
		log.Fatalf("aws config: %v", err)
	}
	client := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		if endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
		}
	})

	// En AWS la tabla ya existe; solo se crea en pruebas locales (DYNAMODB_ENDPOINT)
	repo, err := order.NewDynamoRepository(client, table, endpoint != "")
	if err != nil {
		log.Fatalf("init dynamodb: %v", err)
	}
	return repo, "dynamodb " + table + " (" + region + ")"
}

func main() {
	port := getenv("PORT", "8002")

	// DB_BACKEND elige dónde se guardan los pedidos: sqlite (por defecto) o dynamodb
	var repo order.Repository
	var dbInfo string
	switch backend := getenv("DB_BACKEND", "sqlite"); backend {
	case "sqlite":
		repo, dbInfo = openSQLite()
	case "dynamodb":
		repo, dbInfo = openDynamo()
	default:
		log.Fatalf("DB_BACKEND inválido: %q (usa sqlite o dynamodb)", backend)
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
	log.Printf("orders-api listening on :%s (db: %s)", port, dbInfo)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
