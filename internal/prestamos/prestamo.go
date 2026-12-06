package prestamos

import (
	"errors"
	"time"
)

type Prestamo struct {
	ID          string `json:"id"`
	IDLibro     string `json:"id_libro"`
	CedulaUser  string `json:"cedula_usuario"`
	FechaInicio string `json:"fecha_inicio"`
	FechaVence  string `json:"fecha_vence"`
	Estado      string `json:"estado"` // "Activo" o "Devuelto"
}

// Constructor con validación
func NuevoPrestamo(id, idLibro, cedulaUser string) (*Prestamo, error) {
	if idLibro == "" || cedulaUser == "" {
		return nil, errors.New("el ID del libro y la cédula del usuario son obligatorios")
	}

	// Calculamos la fecha de hoy y la de vencimiento (ej. 7 días después)
	hoy := time.Now()
	vence := hoy.AddDate(0, 0, 7) // Añade 7 días

	return &Prestamo{
		ID:          id,
		IDLibro:     idLibro,
		CedulaUser:  cedulaUser,
		FechaInicio: hoy.Format("2006-01-02"),
		FechaVence:  vence.Format("2006-01-02"),
		Estado:      "Activo",
	}, nil
}

// Metodo para mostrar la info
func (p Prestamo) MostrarInfo() string {
	return "Préstamo ID: " + p.ID + " | Libro: " + p.IDLibro + " | Usuario: " + p.CedulaUser + " | Vence: " + p.FechaVence + " | Estado: " + p.Estado
}
