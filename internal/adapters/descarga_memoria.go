package adapters

import (
	"context"
	"fmt"
	"sync"

	"github.com/AnahiGuanotasig/LibreroElectronic/internal/models"
)

type RepositorioDescargasMemoria struct {
	mu        sync.RWMutex
	siguiente int
	registros []*models.Descarga
}

func NuevoRepositorioDescargasMemoria() *RepositorioDescargasMemoria {
	return &RepositorioDescargasMemoria{
		siguiente: 1,
		registros: make([]*models.Descarga, 0),
	}
}

func (r *RepositorioDescargasMemoria) Registrar(_ context.Context, descarga *models.Descarga) (*models.Descarga, error) {
	if descarga == nil {
		return nil, fmt.Errorf("%w: descarga nula", models.ErrDatoInvalido)
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	copia := *descarga
	copia.ID = r.siguiente
	r.siguiente++
	r.registros = append(r.registros, &copia)
	return &copia, nil
}

func (r *RepositorioDescargasMemoria) ListarPorUsuario(_ context.Context, usuarioID int) ([]*models.Descarga, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	resultado := make([]*models.Descarga, 0)
	for _, d := range r.registros {
		if d.UsuarioID == usuarioID {
			resultado = append(resultado, d)
		}
	}
	return resultado, nil
}
