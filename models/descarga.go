package models

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Descarga struct {
	ID            int       `json:"id"`
	UsuarioID     int       `json:"usuario_id"`
	LibroID       int       `json:"libro_id"`
	FechaDescarga time.Time `json:"fecha_descarga"`
}

type DescargaModel struct {
	DB *pgxpool.Pool
}

func (m *DescargaModel) Registrar(ctx context.Context, usuarioID, libroID int) (*Descarga, error) {
	query := `
		INSERT INTO historial_descargas (usuario_id, libro_id)
		VALUES ($1, $2)
		RETURNING id, usuario_id, libro_id, fecha_descarga;
	`

	var d Descarga
	err := m.DB.QueryRow(ctx, query, usuarioID, libroID).Scan(
		&d.ID,
		&d.UsuarioID,
		&d.LibroID,
		&d.FechaDescarga,
	)
	if err != nil {
		return nil, fmt.Errorf("error insertando en historial_descargas: %w", err)
	}

	return &d, nil
}

func (m *DescargaModel) ListarPorUsuario(ctx context.Context, usuarioID int) ([]Descarga, error) {
	query := `
		SELECT id, usuario_id, libro_id, fecha_descarga
		FROM historial_descargas
		WHERE usuario_id = $1
		ORDER BY fecha_descarga DESC;
	`

	rows, err := m.DB.Query(ctx, query, usuarioID)
	if err != nil {
		return nil, fmt.Errorf("error consultando historial_descargas: %w", err)
	}
	defer rows.Close()

	var historial []Descarga
	for rows.Next() {
		var d Descarga
		if err := rows.Scan(&d.ID, &d.UsuarioID, &d.LibroID, &d.FechaDescarga); err != nil {
			return nil, fmt.Errorf("error escaneando fila: %w", err)
		}
		historial = append(historial, d)
	}

	return historial, rows.Err()
}
