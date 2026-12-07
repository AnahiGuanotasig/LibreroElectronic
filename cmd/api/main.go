package main

import (
	"context"
	"fmt"
	"time"

	"github.com/AnahiGuanotasig/LibreroElectronic/internal/adapters"
	"github.com/AnahiGuanotasig/LibreroElectronic/internal/config"
	"github.com/AnahiGuanotasig/LibreroElectronic/internal/models"
	"github.com/AnahiGuanotasig/LibreroElectronic/internal/services"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cfg, err := config.Cargar(".env")
	if err != nil {
		fmt.Println("Error configuracion:", err)
		return
	}

	db, err := adapters.AbrirConexionPostgres(ctx, cfg.DSN())
	if err != nil {
		fmt.Println("Error conexion BD:", err)
		return
	}
	defer db.Close()

	repoLibros, err := adapters.NuevoRepositorioLibrosPostgres(db)
	if err != nil {
		fmt.Println("Error repositorio libros:", err)
		return
	}
	repoDescargas := adapters.NuevoRepositorioDescargasMemoria()
	auditoria := adapters.NuevaAuditoriaCanal(10)
	defer auditoria.Cerrar()

	servicio, err := services.NuevoServicioLibrero(repoLibros, repoDescargas, auditoria)
	if err != nil {
		fmt.Println("Error servicio:", err)
		return
	}

	libros, err := repoLibros.ListarTodos(ctx)
	if err != nil {
		fmt.Println("Error listando libros:", err)
		return
	}

	fmt.Printf("Libros cargados desde PostgreSQL: %d\n", len(libros))
	for _, l := range libros {
		fmt.Printf("- [%d] %s | Autor: %s | Categoria: %s\n", l.ID, l.Titulo, l.Autor, l.Categoria)
	}

	if len(libros) > 0 {
		usuario, err := models.NuevoUsuario(1, "Anahi", "anahi@ejemplo.com", "hash_seguro_123", models.RolLector)
		if err != nil {
			fmt.Println("Error usuario:", err)
			return
		}
		descarga, err := servicio.DescargarLibro(ctx, usuario, libros[0].ID)
		if err != nil {
			fmt.Println("Error descarga:", err)
			return
		}
		fmt.Printf("Descarga #%d registrada para '%s'.\n", descarga.ID, libros[0].Titulo)
	}
}
