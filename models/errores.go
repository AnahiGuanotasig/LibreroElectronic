package models

import "errors"

var (
	ErrNoEncontrado = errors.New("recurso no encontrado")
	ErrDatoInvalido = errors.New("dato invalido")
	ErrSinPermiso   = errors.New("sin permiso")
)

type Rol string

const (
	RolAdmin  Rol = "admin"
	RolLector Rol = "lector"
)
