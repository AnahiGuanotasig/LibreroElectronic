package models

import (
	"fmt"
	"time"
)

type Descarga struct {
	ID            int
	UsuarioID     int
	LibroID       int
	FechaDescarga time.Time
}

func NuevaDescarga(id, usuarioID, libroID int, fecha time.Time) (*Descarga, error) {
	if id < 0 {
		return nil, fmt.Errorf("%w: id de descarga invalido", ErrDatoInvalido)
	}
	if usuarioID <= 0 || libroID <= 0 {
		return nil, fmt.Errorf("%w: usuarioID y libroID deben ser mayores a cero", ErrDatoInvalido)
	}
	if fecha.IsZero() {
		fecha = time.Now()
	}
	return &Descarga{
		ID:            id,
		UsuarioID:     usuarioID,
		LibroID:       libroID,
		FechaDescarga: fecha,
	}, nil
}
