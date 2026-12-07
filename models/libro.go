package models

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrLibroNoEncontrado = errors.New("libro no encontrado")

type Libro struct {
	ID               int        `json:"id"`
	Titulo           string     `json:"titulo"`
	Autor            string     `json:"autor"`
	ISBN             string     `json:"isbn"`
	CategoriaID      *int       `json:"categoria_id"`
	CategoriaNombre  *string    `json:"categoria_nombre,omitempty"`
	RutaArchivo      string     `json:"ruta_archivo"`
	FechaPublicacion *time.Time `json:"fecha_publicacion,omitempty"`
}

type LibroModel struct {
	DB *pgxpool.Pool
}

func (m *LibroModel) Listar(ctx context.Context, categoriaID *int) ([]Libro, error) {
	query := `
		SELECT
			l.id,
			l.titulo,
			l.autor,
			l.isbn,
			l.categoria_id,
			c.nombre AS categoria_nombre,
			l.ruta_archivo,
			l.fecha_publicacion
		FROM libros l
		LEFT JOIN categorias c ON c.id = l.categoria_id
		WHERE ($1::int IS NULL OR l.categoria_id = $1)
		ORDER BY l.id ASC;
	`

	rows, err := m.DB.Query(ctx, query, categoriaID)
	if err != nil {
		return nil, fmt.Errorf("error consultando libros: %w", err)
	}
	defer rows.Close()

	var libros []Libro
	for rows.Next() {
		var l Libro
		if err := rows.Scan(
			&l.ID,
			&l.Titulo,
			&l.Autor,
			&l.ISBN,
			&l.CategoriaID,
			&l.CategoriaNombre,
			&l.RutaArchivo,
			&l.FechaPublicacion,
		); err != nil {
			return nil, fmt.Errorf("error escaneando libro: %w", err)
		}
		libros = append(libros, l)
	}

	return libros, rows.Err()
}

func (m *LibroModel) ObtenerPorID(ctx context.Context, id int) (*Libro, error) {
	query := `
		SELECT
			l.id,
			l.titulo,
			l.autor,
			l.isbn,
			l.categoria_id,
			c.nombre AS categoria_nombre,
			l.ruta_archivo,
			l.fecha_publicacion
		FROM libros l
		LEFT JOIN categorias c ON c.id = l.categoria_id
		WHERE l.id = $1;
	`

	var l Libro
	err := m.DB.QueryRow(ctx, query, id).Scan(
		&l.ID,
		&l.Titulo,
		&l.Autor,
		&l.ISBN,
		&l.CategoriaID,
		&l.CategoriaNombre,
		&l.RutaArchivo,
		&l.FechaPublicacion,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrLibroNoEncontrado
		}
		return nil, fmt.Errorf("error buscando libro por id: %w", err)
	}

	return &l, nil
}
