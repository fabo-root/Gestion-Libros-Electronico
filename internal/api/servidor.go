package api

import (
	"Proyecto-Libros/internal/libros"
	"Proyecto-Libros/internal/persistencia"
	"Proyecto-Libros/internal/prestamos"
	"Proyecto-Libros/internal/usuarios"
	"encoding/json"
	"fmt"
	"net/http"
)

// Struct Libro
type APIServer struct {
	ListaLibros     *[]*libros.Libro
	ListaUsuarios   *[]*usuarios.Usuario
	ListaPrestamos  *[]*prestamos.Prestamo
	GestorLibros    persistencia.IGestorDatos
	GestorUsuarios  persistencia.IGestorDatos
	GestorPrestamos persistencia.IGestorDatos
}

// CONSTRUCTOR
func IniciarServidor(puerto string, l *[]*libros.Libro, u *[]*usuarios.Usuario, p *[]*prestamos.Prestamo, gl persistencia.IGestorDatos, gu persistencia.IGestorDatos, gp persistencia.IGestorDatos) {
	servidor := &APIServer{
		ListaLibros: l, ListaUsuarios: u, ListaPrestamos: p,
		GestorLibros: gl, GestorUsuarios: gu, GestorPrestamos: gp,
	}
	//Mapa de rutas
	http.HandleFunc("/libros", servidor.ListarLibros)
	http.HandleFunc("/libros/registrar", servidor.RegistrarLibro)
	http.HandleFunc("/libros/buscar", servidor.BuscarLibro)
	http.HandleFunc("/libros/actualizar", servidor.ActualizarLibro)
	http.HandleFunc("/libros/eliminar", servidor.EliminarLibro)

	http.HandleFunc("/usuarios/registrar", servidor.RegistrarUsuario)
	http.HandleFunc("/usuarios", servidor.ListarUsuarios)

	http.HandleFunc("/prestamos/registrar", servidor.RegistrarPrestamo)

	fmt.Println("🌐 Servidor Web encendido en http://localhost:" + puerto)
	//el programa no se cierra de golpe; se queda "colgado" esperando a que Postman le envíe mensajes.
	err := http.ListenAndServe(":"+puerto, nil)
	if err != nil {
		fmt.Println("Error al iniciar el servidor:", err)
	}
}

// Función que responde a la petición GET en la ruta "/libros"
func (s *APIServer) ListarLibros(w http.ResponseWriter, r *http.Request) {
	//Le decimos al cliente (Postman o navegador) que le vamos a devolver un JSON, no una página web.
	w.Header().Set("Content-Type", "application/json")
	//Toma la lista de libros (s.ListaLibros), la convierte a texto JSON
	// y la escribe directamente en la respuesta (w). Esto es la SERIALIZACIÓN.
	json.NewEncoder(w).Encode(s.ListaLibros)
}

func (s *APIServer) RegistrarLibro(w http.ResponseWriter, r *http.Request) {
	var nuevo libros.Libro
	// CORRECCIÓN 1: Manejar el error del JSON (Go es estricto con esto)
	if err := json.NewDecoder(r.Body).Decode(&nuevo); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	libroVal, err := libros.NuevoLibro(nuevo.ID, nuevo.Titulo, nuevo.Autor, nuevo.ISBN)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	*s.ListaLibros = append(*s.ListaLibros, libroVal)

	var datos []interface{}
	for _, l := range *s.ListaLibros {
		datos = append(datos, l)
	}
	s.GestorLibros.Guardar(datos)

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"mensaje": "Libro registrado"}`))
}

func (s *APIServer) BuscarLibro(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idBuscado := r.URL.Query().Get("id")

	for _, l := range *s.ListaLibros {
		if l.ID == idBuscado {
			json.NewEncoder(w).Encode(l)
			return
		}
	}
	http.Error(w, "Libro no encontrado", http.StatusNotFound)
}

func (s *APIServer) ActualizarLibro(w http.ResponseWriter, r *http.Request) {
	idBuscado := r.URL.Query().Get("id")

	var datosNuevos struct {
		Titulo string `json:"titulo"`
	}
	// Manejo de error del JSON
	if err := json.NewDecoder(r.Body).Decode(&datosNuevos); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	for _, l := range *s.ListaLibros {
		if l.ID == idBuscado {
			err := l.SetTitulo(datosNuevos.Titulo)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			var datos []interface{}
			for _, lb := range *s.ListaLibros {
				datos = append(datos, lb)
			}
			s.GestorLibros.Guardar(datos)

			w.Write([]byte(`{"mensaje": "Libro actualizado"}`))
			return
		}
	}
	http.Error(w, "Libro no encontrado", http.StatusNotFound)
}

func (s *APIServer) EliminarLibro(w http.ResponseWriter, r *http.Request) {
	idBuscado := r.URL.Query().Get("id")

	var listaActualizada []*libros.Libro
	encontrado := false

	for _, l := range *s.ListaLibros {
		if l.ID != idBuscado {
			listaActualizada = append(listaActualizada, l)
		} else {
			encontrado = true
		}
	}

	if !encontrado {
		http.Error(w, "Libro no encontrado", http.StatusNotFound)
		return
	}

	*s.ListaLibros = listaActualizada
	var datos []interface{}
	for _, lb := range *s.ListaLibros {
		datos = append(datos, lb)
	}
	s.GestorLibros.Guardar(datos)

	w.Write([]byte(`{"mensaje": "Libro eliminado"}`))
}

func (s *APIServer) RegistrarUsuario(w http.ResponseWriter, r *http.Request) {
	var nuevo usuarios.Usuario
	// Manejo de error del JSON
	if err := json.NewDecoder(r.Body).Decode(&nuevo); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	userVal, err := usuarios.NuevoUsuario(nuevo.Cedula, nuevo.Nombre, nuevo.Correo)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	*s.ListaUsuarios = append(*s.ListaUsuarios, userVal)
	var datos []interface{}
	for _, u := range *s.ListaUsuarios {
		datos = append(datos, u)
	}
	s.GestorUsuarios.Guardar(datos)

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"mensaje": "Usuario registrado"}`))
}

func (s *APIServer) ListarUsuarios(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.ListaUsuarios)
}

func (s *APIServer) RegistrarPrestamo(w http.ResponseWriter, r *http.Request) {
	var nuevoP prestamos.Prestamo
	// Manejo de error del JSON
	if err := json.NewDecoder(r.Body).Decode(&nuevoP); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	var libroEncontrado *libros.Libro
	for _, l := range *s.ListaLibros {
		if l.ID == nuevoP.IDLibro {
			libroEncontrado = l
			break
		}
	}

	if libroEncontrado == nil {
		http.Error(w, "El libro no existe", http.StatusNotFound)
		return
	}
	if !libroEncontrado.Disponible {
		http.Error(w, "El libro ya está prestado", http.StatusBadRequest)
		return
	}

	prestamoVal, err := prestamos.NuevoPrestamo(nuevoP.ID, nuevoP.IDLibro, nuevoP.CedulaUser)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	libroEncontrado.SetDisponible(false)

	*s.ListaPrestamos = append(*s.ListaPrestamos, prestamoVal)

	var datosP []interface{}
	for _, p := range *s.ListaPrestamos {
		datosP = append(datosP, p)
	}
	s.GestorPrestamos.Guardar(datosP)

	var datosL []interface{}
	for _, l := range *s.ListaLibros {
		datosL = append(datosL, l)
	}
	s.GestorLibros.Guardar(datosL)

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"mensaje": "Préstamo registrado y libro bloqueado"}`))
}
