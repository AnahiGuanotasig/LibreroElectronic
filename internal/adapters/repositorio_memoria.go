package adapters

import (
	"context"
	"fmt"
	"sync"

	"github.com/AnahiGuanotasig/LibreroElectronic/internal/models"
)

type RepositorioLibrosMemoria struct {
	mu     sync.RWMutex
	libros map[int]*models.Libro
}

func NuevoRepositorioLibrosMemoria() *RepositorioLibrosMemoria {
	return &RepositorioLibrosMemoria{
		libros: make(map[int]*models.Libro),
	}
}

func (r *RepositorioLibrosMemoria) Guardar(_ context.Context, libro *models.Libro) error {
	if libro == nil {
		return fmt.Errorf("%w: libro nulo", models.ErrDatoInvalido)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.libros[libro.ID] = libro
	return nil
}

func (r *RepositorioLibrosMemoria) BuscarPorID(_ context.Context, id int) (*models.Libro, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	libro, ok := r.libros[id]
	if !ok {
		return nil, fmt.Errorf("%w: libro id=%d", models.ErrNoEncontrado, id)
	}
	return libro, nil
}

func (r *RepositorioLibrosMemoria) ListarTodos(_ context.Context) ([]*models.Libro, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	lista := make([]*models.Libro, 0, len(r.libros))
	for _, l := range r.libros {
		lista = append(lista, l)
	}
	return lista, nil
}
