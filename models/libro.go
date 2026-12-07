package models

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrLibroNoEncontrado = errors.New("libro no encontrado")
	ErrISBNDuplicado     = errors.New("el isbn ya existe")
)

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

type CrearLibroInput struct {
	Titulo           string     `json:"titulo"`
	Autor            string     `json:"autor"`
	ISBN             string     `json:"isbn"`
	CategoriaID      *int       `json:"categoria_id"`
	RutaArchivo      string     `json:"ruta_archivo"`
	FechaPublicacion *time.Time `json:"fecha_publicacion"`
}

type LibroModel struct {
	DB *sql.DB
}

func scanLibro(
	id int,
	titulo, autor, isbn string,
	categoriaID sql.NullInt64,
	categoriaNombre sql.NullString,
	rutaArchivo string,
	fechaPub sql.NullTime,
) Libro {
	l := Libro{
		ID:          id,
		Titulo:      titulo,
		Autor:       autor,
		ISBN:        isbn,
		RutaArchivo: rutaArchivo,
	}

	if categoriaID.Valid {
		v := int(categoriaID.Int64)
		l.CategoriaID = &v
	}
	if categoriaNombre.Valid {
		v := categoriaNombre.String
		l.CategoriaNombre = &v
	}
	if fechaPub.Valid {
		t := fechaPub.Time
		l.FechaPublicacion = &t
	}

	return l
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

	rows, err := m.DB.QueryContext(ctx, query, categoriaID)
	if err != nil {
		return nil, fmt.Errorf("error consultando libros: %w", err)
	}
	defer rows.Close()

	libros := make([]Libro, 0)
	for rows.Next() {
		var (
			id               int
			titulo           string
			autor            string
			isbn             string
			catID            sql.NullInt64
			catNombre        sql.NullString
			rutaArchivo      string
			fechaPublicacion sql.NullTime
		)
		if err := rows.Scan(
			&id,
			&titulo,
			&autor,
			&isbn,
			&catID,
			&catNombre,
			&rutaArchivo,
			&fechaPublicacion,
		); err != nil {
			return nil, fmt.Errorf("error escaneando libro: %w", err)
		}
		libros = append(libros, scanLibro(id, titulo, autor, isbn, catID, catNombre, rutaArchivo, fechaPublicacion))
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

	var (
		libroID          int
		titulo           string
		autor            string
		isbn             string
		catID            sql.NullInt64
		catNombre        sql.NullString
		rutaArchivo      string
		fechaPublicacion sql.NullTime
	)

	err := m.DB.QueryRowContext(ctx, query, id).Scan(
		&libroID,
		&titulo,
		&autor,
		&isbn,
		&catID,
		&catNombre,
		&rutaArchivo,
		&fechaPublicacion,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLibroNoEncontrado
		}
		return nil, fmt.Errorf("error buscando libro por id: %w", err)
	}

	libro := scanLibro(libroID, titulo, autor, isbn, catID, catNombre, rutaArchivo, fechaPublicacion)
	return &libro, nil
}

func (m *LibroModel) Crear(ctx context.Context, input CrearLibroInput) (*Libro, error) {
	query := `
		INSERT INTO libros (titulo, autor, isbn, categoria_id, ruta_archivo, fecha_publicacion)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, titulo, autor, isbn, categoria_id, ruta_archivo, fecha_publicacion;
	`

	var (
		id      int
		titulo  string
		autor   string
		isbn    string
		catID   sql.NullInt64
		ruta    string
		fechaPu sql.NullTime
	)

	err := m.DB.QueryRowContext(
		ctx,
		query,
		input.Titulo,
		input.Autor,
		input.ISBN,
		input.CategoriaID,
		input.RutaArchivo,
		input.FechaPublicacion,
	).Scan(&id, &titulo, &autor, &isbn, &catID, &ruta, &fechaPu)
	if err != nil {
		msg := strings.ToLower(err.Error())
		if strings.Contains(msg, "23505") || strings.Contains(msg, "unique") {
			return nil, ErrISBNDuplicado
		}
		return nil, fmt.Errorf("error insertando libro: %w", err)
	}

	libro := scanLibro(id, titulo, autor, isbn, catID, sql.NullString{}, ruta, fechaPu)
	return &libro, nil
}

func (m *LibroModel) Actualizar(ctx context.Context, id int, input CrearLibroInput) (*Libro, error) {
	query := `
		UPDATE libros
		SET titulo = $1,
		    autor = $2,
		    isbn = $3,
		    categoria_id = $4,
		    ruta_archivo = $5,
		    fecha_publicacion = $6
		WHERE id = $7
		RETURNING id, titulo, autor, isbn, categoria_id, ruta_archivo, fecha_publicacion;
	`

	var (
		libroID int
		titulo  string
		autor   string
		isbn    string
		catID   sql.NullInt64
		ruta    string
		fechaPu sql.NullTime
	)

	err := m.DB.QueryRowContext(
		ctx,
		query,
		input.Titulo,
		input.Autor,
		input.ISBN,
		input.CategoriaID,
		input.RutaArchivo,
		input.FechaPublicacion,
		id,
	).Scan(&libroID, &titulo, &autor, &isbn, &catID, &ruta, &fechaPu)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLibroNoEncontrado
		}
		msg := strings.ToLower(err.Error())
		if strings.Contains(msg, "23505") || strings.Contains(msg, "unique") {
			return nil, ErrISBNDuplicado
		}
		return nil, fmt.Errorf("error actualizando libro: %w", err)
	}

	libro := scanLibro(libroID, titulo, autor, isbn, catID, sql.NullString{}, ruta, fechaPu)
	return &libro, nil
}

func (m *LibroModel) Eliminar(ctx context.Context, id int) error {
	query := `DELETE FROM libros WHERE id = $1;`
	res, err := m.DB.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("error eliminando libro: %w", err)
	}
	filas, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error verificando filas eliminadas: %w", err)
	}
	if filas == 0 {
		return ErrLibroNoEncontrado
	}
	return nil
}
