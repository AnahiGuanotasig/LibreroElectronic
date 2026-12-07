package models

import (
	"fmt"
	"strings"
)

type Usuario struct {
	ID           int
	Nombre       string
	Email        string
	passwordHash string
	rol          Rol
}

func NuevoUsuario(id int, nombre, email, passwordHash string, rol Rol) (*Usuario, error) {
	u := &Usuario{
		ID:     id,
		Nombre: strings.TrimSpace(nombre),
		Email:  strings.ToLower(strings.TrimSpace(email)),
	}
	if u.Nombre == "" || !strings.Contains(u.Email, "@") {
		return nil, fmt.Errorf("%w: nombre o correo no validos", ErrDatoInvalido)
	}
	if len(strings.TrimSpace(passwordHash)) < 6 {
		return nil, fmt.Errorf("%w: hash demasiado corto", ErrDatoInvalido)
	}
	if err := u.SetRol(rol); err != nil {
		return nil, err
	}
	u.passwordHash = passwordHash
	return u, nil
}

func (u *Usuario) SetRol(nuevoRol Rol) error {
	switch nuevoRol {
	case RolAdmin, RolLector:
		u.rol = nuevoRol
		return nil
	default:
		return fmt.Errorf("%w: rol '%s' no permitido", ErrDatoInvalido, nuevoRol)
	}
}

func (u *Usuario) RolActual() Rol {
	return u.rol
}
