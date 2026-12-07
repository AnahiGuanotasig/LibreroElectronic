package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/AnahiGuanotasig/LibreroElectronic/internal/models"
	"github.com/AnahiGuanotasig/LibreroElectronic/internal/ports"
)

type ServicioLibrero struct {
	libros    ports.RepositorioLibros
	descargas ports.RepositorioDescargas
	auditoria ports.RegistradorAuditoria
}

func NuevoServicioLibrero(
	libros ports.RepositorioLibros,
	descargas ports.RepositorioDescargas,
	auditoria ports.RegistradorAuditoria,
) (*ServicioLibrero, error) {
	if libros == nil || descargas == nil {
		return nil, fmt.Errorf("%w: repositorios de libros y descargas son obligatorios", models.ErrDatoInvalido)
	}
	return &ServicioLibrero{
		libros:    libros,
		descargas: descargas,
		auditoria: auditoria,
	}, nil
}

func (s *ServicioLibrero) BuscarPorCategoria(ctx context.Context, categoria string) ([]*models.Libro, error) {
	todos, err := s.libros.ListarTodos(ctx)
	if err != nil {
		return nil, fmt.Errorf("listando libros: %w", err)
	}
	objetivo := strings.ToLower(strings.TrimSpace(categoria))
	filtrados := make([]*models.Libro, 0)
	for _, l := range todos {
		if strings.ToLower(l.Categoria) == objetivo {
			filtrados = append(filtrados, l)
		}
	}
	return filtrados, nil
}

func (s *ServicioLibrero) DescargarLibro(ctx context.Context, usuario *models.Usuario, libroID int) (*models.Descarga, error) {
	if usuario == nil {
		return nil, fmt.Errorf("%w: usuario requerido", models.ErrSinPermiso)
	}

	libro, err := s.libros.BuscarPorID(ctx, libroID)
	if err != nil {
		return nil, fmt.Errorf("buscando libro para descarga: %w", err)
	}

	if err := libro.PrestarCopia(); err != nil {
		return nil, fmt.Errorf("procesando disponibilidad: %w", err)
	}

	if err := s.libros.Guardar(ctx, libro); err != nil {
		return nil, fmt.Errorf("actualizando stock del libro: %w", err)
	}

	nueva, err := models.NuevaDescarga(0, usuario.ID, libro.ID, time.Now())
	if err != nil {
		return nil, err
	}

	guardada, err := s.descargas.Registrar(ctx, nueva)
	if err != nil {
		return nil, fmt.Errorf("registrando historial de descarga: %w", err)
	}

	if s.auditoria != nil {
		s.auditoria.EnviarEvento(fmt.Sprintf(
			"Usuario %d (%s) descargo libro %d '%s' (registro #%d)",
			usuario.ID, usuario.RolActual(), libro.ID, libro.Titulo, guardada.ID,
		))
	}

	return guardada, nil
}
