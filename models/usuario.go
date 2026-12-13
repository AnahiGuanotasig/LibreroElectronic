package models

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUsuarioNoEncontrado = errors.New("usuario no encontrado")
	ErrEmailDuplicado      = errors.New("el email ya esta registrado")
)

type Usuario struct {
	ID            int       `json:"id"`
	Nombre        string    `json:"nombre"`
	Email         string    `json:"email"`
	PasswordHash  string    `json:"-"`
	Rol           string    `json:"rol"`
	FechaCreacion time.Time `json:"fecha_creacion"`
}

type UsuarioModel struct {
	DB *sql.DB
}

func (m *UsuarioModel) Crear(ctx context.Context, nombre, email, password, rol string) (*Usuario, error) {
	hashBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("error generando hash de contraseña: %w", err)
	}

	query := `
		INSERT INTO usuarios (nombre, email, password_hash, rol)
		VALUES ($1, $2, $3, $4)
		RETURNING id, nombre, email, password_hash, rol, fecha_creacion;
	`

	var u Usuario
	err = m.DB.QueryRowContext(ctx, query, nombre, email, string(hashBytes), rol).Scan(
		&u.ID,
		&u.Nombre,
		&u.Email,
		&u.PasswordHash,
		&u.Rol,
		&u.FechaCreacion,
	)
	if err != nil {
		msg := strings.ToLower(err.Error())
		if strings.Contains(msg, "23505") || strings.Contains(msg, "unique") {
			return nil, ErrEmailDuplicado
		}
		return nil, fmt.Errorf("error creando usuario: %w", err)
	}

	return &u, nil
}

func (m *UsuarioModel) ObtenerPorEmail(ctx context.Context, email string) (*Usuario, error) {
	query := `
		SELECT id, nombre, email, password_hash, rol, fecha_creacion
		FROM usuarios
		WHERE LOWER(email) = LOWER($1);
	`

	var u Usuario
	err := m.DB.QueryRowContext(ctx, query, email).Scan(
		&u.ID,
		&u.Nombre,
		&u.Email,
		&u.PasswordHash,
		&u.Rol,
		&u.FechaCreacion,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUsuarioNoEncontrado
		}
		return nil, fmt.Errorf("error buscando usuario por email: %w", err)
	}

	return &u, nil
}

func (m *UsuarioModel) ObtenerPorID(ctx context.Context, id int) (*Usuario, error) {
	query := `
		SELECT id, nombre, email, password_hash, rol, fecha_creacion
		FROM usuarios
		WHERE id = $1;
	`

	var u Usuario
	err := m.DB.QueryRowContext(ctx, query, id).Scan(
		&u.ID,
		&u.Nombre,
		&u.Email,
		&u.PasswordHash,
		&u.Rol,
		&u.FechaCreacion,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUsuarioNoEncontrado
		}
		return nil, fmt.Errorf("error buscando usuario por id: %w", err)
	}

	return &u, nil
}

func (m *UsuarioModel) Listar(ctx context.Context) ([]Usuario, error) {
	query := `
		SELECT id, nombre, email, rol, fecha_creacion
		FROM usuarios
		ORDER BY fecha_creacion DESC, id DESC;
	`

	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("error consultando usuarios: %w", err)
	}
	defer rows.Close()

	usuarios := make([]Usuario, 0)
	for rows.Next() {
		var u Usuario
		if err := rows.Scan(&u.ID, &u.Nombre, &u.Email, &u.Rol, &u.FechaCreacion); err != nil {
			return nil, fmt.Errorf("error escaneando usuario: %w", err)
		}
		usuarios = append(usuarios, u)
	}

	return usuarios, rows.Err()
}
