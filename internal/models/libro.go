package models

import (
	"fmt"
	"strings"
)

type Libro struct {
	ID        int
	Titulo    string
	Autor     string
	Categoria string
	copias    int
}

func NuevoLibro(id int, titulo, autor, categoria string, copias int) (*Libro, error) {
	if strings.TrimSpace(titulo) == "" || strings.TrimSpace(autor) == "" {
		return nil, fmt.Errorf("%w: titulo y autor son requeridos", ErrDatoInvalido)
	}
	l := &Libro{
		ID:        id,
		Titulo:    strings.TrimSpace(titulo),
		Autor:     strings.TrimSpace(autor),
		Categoria: strings.TrimSpace(categoria),
	}
	if err := l.SetCopias(copias); err != nil {
		return nil, err
	}
	return l, nil
}

func (l *Libro) SetCopias(cantidad int) error {
	if cantidad < 0 {
		return fmt.Errorf("%w: copias no pueden ser negativas", ErrDatoInvalido)
	}
	l.copias = cantidad
	return nil
}

func (l *Libro) CopiasDisponibles() int {
	return l.copias
}

func (l *Libro) PrestarCopia() error {
	if l.copias <= 0 {
		return fmt.Errorf("%w: no hay copias disponibles para '%s'", ErrDatoInvalido, l.Titulo)
	}
	l.copias--
	return nil
}

func (l *Libro) DevolverCopia(maxCopias int) error {
	if maxCopias > 0 && l.copias >= maxCopias {
		return fmt.Errorf("%w: ya se alcanzo el maximo de copias para '%s'", ErrDatoInvalido, l.Titulo)
	}
	l.copias++
	return nil
}
