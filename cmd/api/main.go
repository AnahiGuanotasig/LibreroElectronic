package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/AnahiGuanotasig/LibreroElectronic/controllers"
	"github.com/AnahiGuanotasig/LibreroElectronic/models"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func cargarEnv(ruta string) {
	archivo, err := os.Open(ruta)
	if err != nil {
		return
	}
	defer archivo.Close()

	scanner := bufio.NewScanner(archivo)
	for scanner.Scan() {
		linea := strings.TrimSpace(scanner.Text())
		if linea == "" || strings.HasPrefix(linea, "#") {
			continue
		}
		partes := strings.SplitN(linea, "=", 2)
		if len(partes) == 2 {
			clave := strings.TrimSpace(partes[0])
			valor := strings.Trim(strings.TrimSpace(partes[1]), `"'`)
			if os.Getenv(clave) == "" {
				_ = os.Setenv(clave, valor)
			}
		}
	}
}

func construirDSN() string {
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		return dsn
	}
	host := getEnvDefault("DB_HOST", "localhost")
	port := getEnvDefault("DB_PORT", "5432")
	user := getEnvDefault("DB_USER", "postgres")
	pass := getEnvDefault("DB_PASSWORD", "")
	name := getEnvDefault("DB_NAME", "postgres")
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", user, pass, host, port, name)
}

func getEnvDefault(clave, def string) string {
	if v := strings.TrimSpace(os.Getenv(clave)); v != "" {
		return v
	}
	return def
}

func main() {
	cargarEnv(".env")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := models.AbrirConexionPostgres(ctx, construirDSN())
	if err != nil {
		log.Fatalf("Error conexion BD: %v", err)
	}
	defer db.Close()

	descargaPool, err := pgxpool.New(ctx, construirDSN())
	if err != nil {
		log.Fatalf("Error conexion BD para descargas: %v", err)
	}
	defer descargaPool.Close()

	libroModel := &models.LibroModel{DB: db}
	descargaModel := &models.DescargaModel{DB: db}

	libroCtrl := &controllers.LibroController{Libros: libroModel}
	descargaCtrl := &controllers.DescargaController{Descargas: descargaModel}
	categoriaModel := &models.CategoriaModel{DB: db}

	categoriaCtrl := &controllers.CategoriaController{Categorias: categoriaModel}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /libros", libroCtrl.Listar)
	mux.HandleFunc("GET /libros/{id}", libroCtrl.ObtenerPorID)
	mux.HandleFunc("POST /libros", libroCtrl.Crear)
	mux.HandleFunc("PUT /libros/{id}", libroCtrl.Actualizar)
	mux.HandleFunc("DELETE /libros/{id}", libroCtrl.Eliminar)
	mux.HandleFunc("GET /libros/{id}/archivo", libroCtrl.DescargarArchivo)

	mux.HandleFunc("POST /descargas", descargaCtrl.Registrar)
	mux.HandleFunc("GET /usuarios/{id}/descargas", descargaCtrl.ListarPorUsuario)
	mux.HandleFunc("GET /categorias", categoriaCtrl.Listar)
	mux.HandleFunc("POST /categorias", categoriaCtrl.Crear)

	puerto := getEnvDefault("SERVER_PORT", "8080")
	log.Printf("Servidor API escuchando en http://localhost:%s", puerto)
	if err := http.ListenAndServe(":"+puerto, mux); err != nil {
		log.Fatalf("Error servidor HTTP: %v", err)
	}
}
