package persistencia

import (
	"encoding/json"
	"os"
)

// ==========================================
// INTERFAZ (El contrato de comportamiento)
// ==========================================
// IGestorDatos define que cualquier "guardador" debe tener Guardar y Cargar.
// Usamos interface{} para que sirva para Libros, Usuarios o Prestamos.
type IGestorDatos interface {
	Guardar(datos []interface{}) error
	Cargar() ([]interface{}, error)
}

// ==========================================
// IMPLEMENTACIÓN (La lógica real en JSON)
// ==========================================
type GestorJSON struct {
	Ruta string
}

func (g GestorJSON) Guardar(datos []interface{}) error {
	bytes, err := json.MarshalIndent(datos, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(g.Ruta, bytes, 0644)
}

func (g GestorJSON) Cargar() ([]interface{}, error) {
	var datos []interface{}
	bytes, err := os.ReadFile(g.Ruta)
	if err != nil {
		if os.IsNotExist(err) {
			return datos, nil // Si no existe, devuelve vacío
		}
		return nil, err
	}
	err = json.Unmarshal(bytes, &datos)
	return datos, err
}
