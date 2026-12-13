package models

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Descarga struct {
	ID            int       `json:"id"`
	UsuarioID     int       `json:"usuario_id"`
	LibroID       int       `json:"libro_id"`
	LibroTitulo   string    `json:"libro_titulo,omitempty"`
	FechaDescarga time.Time `json:"fecha_descarga"`
}

type DescargaAdmin struct {
	ID            int       `json:"id"`
	UsuarioID     int       `json:"usuario_id"`
	UsuarioNombre string    `json:"usuario_nombre"`
	UsuarioEmail  string    `json:"usuario_email"`
	LibroID       int       `json:"libro_id"`
	LibroTitulo   string    `json:"libro_titulo"`
	FechaDescarga time.Time `json:"fecha_descarga"`
}

type DescargaModel struct {
	DB *sql.DB
}

func (m *DescargaModel) Registrar(ctx context.Context, usuarioID, libroID int) (*Descarga, error) {
	query := `
		INSERT INTO historial_descargas (usuario_id, libro_id)
		VALUES ($1, $2)
		RETURNING id, usuario_id, libro_id, fecha_descarga;
	`

	var d Descarga
	err := m.DB.QueryRowContext(ctx, query, usuarioID, libroID).Scan(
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
		SELECT d.id, d.usuario_id, d.libro_id, l.titulo, d.fecha_descarga
		FROM historial_descargas d
		JOIN libros l ON l.id = d.libro_id
		WHERE d.usuario_id = $1
		ORDER BY d.fecha_descarga DESC, d.id DESC;
	`

	rows, err := m.DB.QueryContext(ctx, query, usuarioID)
	if err != nil {
		return nil, fmt.Errorf("error consultando historial_descargas: %w", err)
	}
	defer rows.Close()

	historial := make([]Descarga, 0)
	for rows.Next() {
		var d Descarga
		if err := rows.Scan(&d.ID, &d.UsuarioID, &d.LibroID, &d.LibroTitulo, &d.FechaDescarga); err != nil {
			return nil, fmt.Errorf("error escaneando fila: %w", err)
		}
		historial = append(historial, d)
	}

	return historial, rows.Err()
}

func (m *DescargaModel) ListarTodas(ctx context.Context) ([]DescargaAdmin, error) {
	query := `
		SELECT
			d.id,
			d.usuario_id,
			u.nombre,
			u.email,
			d.libro_id,
			l.titulo,
			d.fecha_descarga
		FROM historial_descargas d
		JOIN usuarios u ON u.id = d.usuario_id
		JOIN libros l ON l.id = d.libro_id
		ORDER BY d.fecha_descarga DESC, d.id DESC;
	`

	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("error consultando historial_descargas: %w", err)
	}
	defer rows.Close()

	historial := make([]DescargaAdmin, 0)
	for rows.Next() {
		var d DescargaAdmin
		if err := rows.Scan(
			&d.ID,
			&d.UsuarioID,
			&d.UsuarioNombre,
			&d.UsuarioEmail,
			&d.LibroID,
			&d.LibroTitulo,
			&d.FechaDescarga,
		); err != nil {
			return nil, fmt.Errorf("error escaneando historial_descargas: %w", err)
		}
		historial = append(historial, d)
	}

	return historial, rows.Err()
}
