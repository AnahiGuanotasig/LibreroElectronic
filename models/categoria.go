package models

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

var (
	ErrCategoriaNoEncontrada = errors.New("categoria no encontrada")
	ErrCategoriaDuplicada    = errors.New("la categoria ya existe")
)

type Categoria struct {
	ID          int     `json:"id"`
	Nombre      string  `json:"nombre"`
	Descripcion *string `json:"descripcion,omitempty"`
}

type CategoriaModel struct {
	DB *sql.DB
}

func (m *CategoriaModel) Listar(ctx context.Context) ([]Categoria, error) {
	query := `
		SELECT id, nombre, descripcion
		FROM categorias
		ORDER BY nombre ASC;
	`

	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("error consultando categorias: %w", err)
	}
	defer rows.Close()

	categorias := make([]Categoria, 0)
	for rows.Next() {
		var c Categoria
		var desc sql.NullString
		if err := rows.Scan(&c.ID, &c.Nombre, &desc); err != nil {
			return nil, fmt.Errorf("error escaneando categoria: %w", err)
		}
		if desc.Valid {
			v := desc.String
			c.Descripcion = &v
		}
		categorias = append(categorias, c)
	}

	return categorias, rows.Err()
}

func (m *CategoriaModel) Crear(ctx context.Context, nombre string, descripcion *string) (*Categoria, error) {
	query := `
		INSERT INTO categorias (nombre, descripcion)
		VALUES ($1, $2)
		RETURNING id, nombre, descripcion;
	`

	var c Categoria
	var desc sql.NullString
	err := m.DB.QueryRowContext(ctx, query, nombre, descripcion).Scan(
		&c.ID,
		&c.Nombre,
		&desc,
	)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "23505") || strings.Contains(strings.ToLower(err.Error()), "duplicate") || strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, ErrCategoriaDuplicada
		}
		return nil, fmt.Errorf("error creando categoria: %w", err)
	}

	if desc.Valid {
		v := desc.String
		c.Descripcion = &v
	}

	return &c, nil
}
