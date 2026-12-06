package usuarios

import "errors"

// Struct Usuario con encapsulamiento (campos en mayúscula para JSON)
type Usuario struct {
	Cedula string `json:"cedula"`
	Nombre string `json:"nombre"`
	Correo string `json:"correo"`
}

// Constructor con validación (Manejo de errores)
func NuevoUsuario(cedula, nombre, correo string) (*Usuario, error) {
	if cedula == "" || nombre == "" {
		return nil, errors.New("la cédula y el nombre son obligatorios")
	}
	return &Usuario{
		Cedula: cedula,
		Nombre: nombre,
		Correo: correo,
	}, nil
}

// Método Setter (para demostrar encapsulamiento)
func (u *Usuario) SetCorreo(nuevoCorreo string) error {
	if nuevoCorreo == "" {
		return errors.New("el correo no puede estar vacío")
	}
	u.Correo = nuevoCorreo
	return nil
}

// Método para mostrar info
func (u Usuario) MostrarInfo() string {
	return "Cédula: " + u.Cedula + " | Nombre: " + u.Nombre + " | Correo: " + u.Correo
}
