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
	_ "github.com/jackc/pgx/v5/stdlib"
)

func cargarEnv(ruta string) error {
	f, err := os.Open(ruta)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		linea := strings.TrimSpace(scanner.Text())
		if linea == "" || strings.HasPrefix(linea, "#") {
			continue
		}
		linea = strings.TrimPrefix(linea, "export ")

		clave, valor, ok := strings.Cut(linea, "=")
		if !ok {
			continue
		}
		clave = strings.TrimSpace(clave)
		valor = strings.TrimSpace(valor)

		if len(valor) >= 2 && ((valor[0] == '"' && valor[len(valor)-1] == '"') || (valor[0] == '\'' && valor[len(valor)-1] == '\'')) {
			valor = valor[1 : len(valor)-1]
		}

		if os.Getenv(clave) == "" {
			if err := os.Setenv(clave, valor); err != nil {
				return err
			}
		}
	}

	return scanner.Err()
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
	if err := cargarEnv(".env"); err != nil {
		log.Printf("Aviso: no se pudo cargar .env (%v); usando variables de entorno del sistema", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := models.AbrirConexionPostgres(ctx, construirDSN())
	if err != nil {
		log.Fatalf("Error conexion BD: %v", err)
	}
	defer db.Close()

	libroModel := &models.LibroModel{DB: db}
	descargaModel := &models.DescargaModel{DB: db}
	categoriaModel := &models.CategoriaModel{DB: db}
	usuarioModel := &models.UsuarioModel{DB: db}

	libroCtrl := &controllers.LibroController{Libros: libroModel, Descargas: descargaModel}
	descargaCtrl := &controllers.DescargaController{Descargas: descargaModel}
	categoriaCtrl := &controllers.CategoriaController{Categorias: categoriaModel}
	usuarioCtrl := controllers.NuevoUsuarioController(usuarioModel)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /libros", libroCtrl.Listar)
	mux.HandleFunc("GET /libros/{id}", libroCtrl.ObtenerPorID)
	mux.HandleFunc("POST /libros", usuarioCtrl.RequiereRol("admin", libroCtrl.Crear))
	mux.HandleFunc("PUT /libros/{id}", usuarioCtrl.RequiereRol("admin", libroCtrl.Actualizar))
	mux.HandleFunc("DELETE /libros/{id}", usuarioCtrl.RequiereRol("admin", libroCtrl.Eliminar))
	mux.HandleFunc("GET /libros/{id}/archivo", libroCtrl.DescargarArchivo)

	mux.HandleFunc("POST /descargas", descargaCtrl.Registrar)
	mux.HandleFunc("GET /descargas", usuarioCtrl.RequiereRol("admin", descargaCtrl.ListarTodas))
	mux.HandleFunc("GET /usuarios/{id}/descargas", usuarioCtrl.Autenticar(descargaCtrl.ListarPorUsuario))

	mux.HandleFunc("GET /categorias", categoriaCtrl.Listar)
	mux.HandleFunc("POST /categorias", usuarioCtrl.RequiereRol("admin", categoriaCtrl.Crear))

	mux.HandleFunc("POST /usuarios", usuarioCtrl.Registrar)
	mux.HandleFunc("GET /usuarios", usuarioCtrl.RequiereRol("admin", usuarioCtrl.Listar))
	mux.HandleFunc("POST /login", usuarioCtrl.Login)
	mux.HandleFunc("GET /perfil", usuarioCtrl.Autenticar(usuarioCtrl.Perfil))

	mux.Handle("/", http.FileServer(http.Dir("./web")))

	puerto := getEnvDefault("SERVER_PORT", "8080")
	log.Printf("Servidor API escuchando en http://localhost:%s", puerto)
	if err := http.ListenAndServe(":"+puerto, mux); err != nil {
		log.Fatalf("Error servidor HTTP: %v", err)
	}
}
