package gestion

import (
	"Proyecto-Libros/internal/libros"
)

// Función que recibe un Array (Slice) de libros y busca uno por su ID.
// MANEJO DE ARRAYS/SLICES: Recorremos el slice con un for.
func BuscarLibroPorID(lista []*libros.Libro, id string) *libros.Libro {
	for _, l := range lista {
		if l.ID == id {
			return l // Retorna el puntero al libro encontrado
		}
	}
	return nil // No encontrado
}

// Función para agregar un libro al Array (Slice) y devolver el nuevo Array
func AgregarALista(lista []*libros.Libro, nuevo *libros.Libro) []*libros.Libro {
	lista = append(lista, nuevo)
	return lista
}
