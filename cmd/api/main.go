package main

import (
	"context"
	"fmt"

	"github.com/AnahiGuanotasig/LibreroElectronic/internal/adapters"
	"github.com/AnahiGuanotasig/LibreroElectronic/internal/models"
	"github.com/AnahiGuanotasig/LibreroElectronic/internal/services"
)

func main() {
	ctx := context.Background()
	repoLibros := adapters.NuevoRepositorioLibrosMemoria()
	repoDescargas := adapters.NuevoRepositorioDescargasMemoria()
	auditoria := adapters.NuevaAuditoriaCanal(10)
	defer auditoria.Cerrar()

	servicio, err := services.NuevoServicioLibrero(repoLibros, repoDescargas, auditoria)
	if err != nil {
		fmt.Println("Error servicio:", err)
		return
	}

	usuario, err := models.NuevoUsuario(1, "Anahi", "anahi@ejemplo.com", "hash_seguro_123", models.RolLector)
	if err != nil {
		fmt.Println("Error usuario:", err)
		return
	}

	libro, err := models.NuevoLibro(101, "Fundamentos de Go", "Autor Demo", "Programacion", 3)
	if err != nil {
		fmt.Println("Error libro:", err)
		return
	}
	_ = repoLibros.Guardar(ctx, libro)

	descarga, err := servicio.DescargarLibro(ctx, usuario, libro.ID)
	if err != nil {
		fmt.Println("Error descarga:", err)
		return
	}

	fmt.Printf("Descarga #%d registrada. Copias restantes: %d\n", descarga.ID, libro.CopiasDisponibles())
}
