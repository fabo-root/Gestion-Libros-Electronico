package libros

import (
	"errors"
	"fmt"
)

// Struct Libro
type Libro struct {
	ID         string `json:"id"`
	Titulo     string `json:"titulo"`
	Autor      string `json:"autor"`
	ISBN       string `json:"isbn"`
	Disponible bool   `json:"disponible"`
}

// CONSTRUCTOR con validación (Manejo de errores)
func NuevoLibro(id, titulo, autor, isbn string) (*Libro, error) {
	if titulo == "" || autor == "" || isbn == "" {
		return nil, errors.New("el título, autor e ISBN son obligatorios")
	}
	// Retornamos un PUNTERO (*Libro) para eficiencia
	return &Libro{
		ID:         id,
		Titulo:     titulo,
		Autor:      autor,
		ISBN:       isbn,
		Disponible: true,
	}, nil
}

// --- MÉTODOS SETTER Y GETTER (Usando Punteros) ---
// El asterisco (*) indica que estamos modificando el libro original en memoria.

// SetDisponible cambia el estado del libro
func (l *Libro) SetDisponible(estado bool) {
	l.Disponible = estado
}

// SetTitulo permite editar el título
func (l *Libro) SetTitulo(nuevoTitulo string) error {
	if nuevoTitulo == "" {
		return errors.New("el título no puede estar vacío")
	}
	l.Titulo = nuevoTitulo
	return nil
}

// MostrarInfo es un método normal para imprimir
func (l Libro) MostrarInfo() string {
	estado := "Disponible"
	if !l.Disponible {
		estado = "Prestado"
	}
	return fmt.Sprintf("ID: %s | Título: %s | Autor: %s | Estado: %s", l.ID, l.Titulo, l.Autor, estado)
}
