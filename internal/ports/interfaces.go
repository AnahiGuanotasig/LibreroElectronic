package ports

import (
	"context"

	"github.com/AnahiGuanotasig/LibreroElectronic/internal/models"
)

type RepositorioLibros interface {
	Guardar(ctx context.Context, libro *models.Libro) error
	BuscarPorID(ctx context.Context, id int) (*models.Libro, error)
	ListarTodos(ctx context.Context) ([]*models.Libro, error)
}

type RepositorioDescargas interface {
	Registrar(ctx context.Context, descarga *models.Descarga) (*models.Descarga, error)
	ListarPorUsuario(ctx context.Context, usuarioID int) ([]*models.Descarga, error)
}

type RegistradorAuditoria interface {
	EnviarEvento(evento string)
	Cerrar()
}
