package main

import (
	"Proyecto-Libros/internal/api"
	"Proyecto-Libros/internal/gestion"
	"Proyecto-Libros/internal/libros"
	"Proyecto-Libros/internal/persistencia"
	"Proyecto-Libros/internal/prestamos"
	"Proyecto-Libros/internal/usuarios"
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	lector := bufio.NewReader(os.Stdin)

	// ==========================================
	// POLIMORFISMO (Tema 2.3): Usamos la misma interfaz para dos archivos distintos
	// ==========================================
	var gestorLibros persistencia.IGestorDatos = persistencia.GestorJSON{Ruta: "datos/libros.json"}
	var gestorUsuarios persistencia.IGestorDatos = persistencia.GestorJSON{Ruta: "datos/usuarios.json"}
	var gestorPrestamos persistencia.IGestorDatos = persistencia.GestorJSON{Ruta: "datos/prestamos.json"}

	// ==========================================
	// CARGA INICIAL DE DATOS (Manejo de Slices/Arrays)
	// ==========================================

	// 1. Cargar Libros
	datosLibros, err := gestorLibros.Cargar()
	if err != nil {
		fmt.Println("Error cargando libros:", err)
	}
	var listaDeLibros []*libros.Libro
	for _, d := range datosLibros {
		m := d.(map[string]interface{})
		listaDeLibros = append(listaDeLibros, &libros.Libro{
			ID: m["id"].(string), Titulo: m["titulo"].(string),
			Autor: m["autor"].(string), ISBN: m["isbn"].(string),
			Disponible: m["disponible"].(bool),
		})
	}

	// 2. Cargar Usuarios
	datosUsers, err := gestorUsuarios.Cargar()
	if err != nil {
		fmt.Println("Error cargando usuarios:", err)
	}
	var listaUsuarios []*usuarios.Usuario
	for _, d := range datosUsers {
		m := d.(map[string]interface{})
		listaUsuarios = append(listaUsuarios, &usuarios.Usuario{
			Cedula: m["cedula"].(string), Nombre: m["nombre"].(string), Correo: m["correo"].(string),
		})
	}

	// 3. Cargar Préstamos
	datosPrestamos, _ := gestorPrestamos.Cargar()
	var listaPrestamos []*prestamos.Prestamo
	for _, d := range datosPrestamos {
		m := d.(map[string]interface{})
		listaPrestamos = append(listaPrestamos, &prestamos.Prestamo{
			ID: m["id"].(string), IDLibro: m["id_libro"].(string), CedulaUser: m["cedula_usuario"].(string),
			FechaInicio: m["fecha_inicio"].(string), FechaVence: m["fecha_vence"].(string), Estado: m["estado"].(string),
		})
	}

	// ==========================================
	// INICIAR EL SERVIDOR WEB EN SEGUNDO PLANO
	// ==========================================
	// La palabra "go" en Go significa "ejecuta esto en un hilo separado".
	// Así, el servidor web se enciende, pero el programa NO se congela;
	// sigue bajando para mostrarte el menú de la consola.
	go api.IniciarServidor("8080", &listaDeLibros, &listaUsuarios, &listaPrestamos, gestorLibros, gestorUsuarios, gestorPrestamos)

	// (Un pequeño aviso para ti)
	fmt.Println("Presiona Enter para ver el menú de consola...")
	lector.ReadString('\n') // Pausa para que veas que el servidor encendió

	// ==========================================
	// BUCLE PRINCIPAL DEL MENÚ
	// ==========================================
	for {
		fmt.Println("\n======================================")
		fmt.Println("   SISTEMA DE BIBLIOTECA DIGITAL")
		fmt.Println("======================================")
		fmt.Println("1. Registrar Libro")
		fmt.Println("2. Listar Libros")
		fmt.Println("3. Buscar/Editar Libro")
		fmt.Println("4. Registrar Usuario")
		fmt.Println("5. Listar Usuarios")
		fmt.Println("6. Registrar Préstamo")
		fmt.Println("7. Listar Préstamos")
		fmt.Println("0. Salir")
		fmt.Print("Elija una opción: ")

		opcion, _ := lector.ReadString('\n')
		opcion = strings.TrimSpace(opcion)

		switch opcion {
		// ==========================================
		// MÓDULO DE LIBROS
		// ==========================================
		case "1":
			fmt.Print("ID del Libro: ")
			id, _ := lector.ReadString('\n')
			fmt.Print("Título: ")
			titulo, _ := lector.ReadString('\n')
			fmt.Print("Autor: ")
			autor, _ := lector.ReadString('\n')
			fmt.Print("ISBN: ")
			isbn, _ := lector.ReadString('\n')

			// Constructor con validación
			nuevoLibro, err := libros.NuevoLibro(strings.TrimSpace(id), strings.TrimSpace(titulo), strings.TrimSpace(autor), strings.TrimSpace(isbn))
			if err != nil {
				fmt.Println("❌ Error:", err)
				continue
			}

			// Agregamos a la lista (Función del paquete gestion)
			listaDeLibros = gestion.AgregarALista(listaDeLibros, nuevoLibro)

			// Preparamos datos para la Interfaz
			var datosParaGuardar []interface{}
			for _, l := range listaDeLibros {
				datosParaGuardar = append(datosParaGuardar, l)
			}

			// Guardamos usando la interfaz
			err = gestorLibros.Guardar(datosParaGuardar)
			if err != nil {
				fmt.Println("❌ Error al guardar libro:", err)
			} else {
				fmt.Println("✅ ¡Libro registrado y guardado en JSON!")
			}

		case "2":
			fmt.Println("\n--- LISTA DE LIBROS ---")
			if len(listaDeLibros) == 0 {
				fmt.Println("No hay libros registrados.")
			}
			for _, l := range listaDeLibros {
				fmt.Println(l.MostrarInfo())
			}

		case "3":
			fmt.Print("Ingrese ID a buscar: ")
			idBuscar, _ := lector.ReadString('\n')

			// Función de búsqueda en Arrays
			encontrado := gestion.BuscarLibroPorID(listaDeLibros, strings.TrimSpace(idBuscar))
			if encontrado != nil {
				fmt.Println("Libro encontrado:", encontrado.Titulo)
				fmt.Print("¿Desea cambiar el título? (s/n): ")
				resp, _ := lector.ReadString('\n')

				if strings.TrimSpace(resp) == "s" {
					fmt.Print("Nuevo título: ")
					nuevoT, _ := lector.ReadString('\n')

					// Uso de MÉTODOS SETTER Y PUNTEROS
					err = encontrado.SetTitulo(strings.TrimSpace(nuevoT))
					if err != nil {
						fmt.Println("Error:", err)
					} else {
						// Guardamos los cambios
						var datosActualizados []interface{}
						for _, l := range listaDeLibros {
							datosActualizados = append(datosActualizados, l)
						}
						gestorLibros.Guardar(datosActualizados)
						fmt.Println("✅ Título actualizado y guardado.")
					}
				}
			} else {
				fmt.Println("❌ Libro no encontrado.")
			}

		// ==========================================
		// MÓDULO DE USUARIOS
		// ==========================================
		case "4": //Registrra Usuario
			fmt.Print("Cédula: ")
			cedula, _ := lector.ReadString('\n')
			fmt.Print("Nombre: ")
			nombre, _ := lector.ReadString('\n')
			fmt.Print("Correo: ")
			correo, _ := lector.ReadString('\n')

			// Constructor de Usuario
			nuevoUser, err := usuarios.NuevoUsuario(strings.TrimSpace(cedula), strings.TrimSpace(nombre), strings.TrimSpace(correo))
			if err != nil {
				fmt.Println("❌ Error:", err)
				continue
			}

			//Añadir al final
			listaUsuarios = append(listaUsuarios, nuevoUser)

			// Preparamos datos para la Interfaz
			var datosGuardarUser []interface{}
			for _, u := range listaUsuarios {
				datosGuardarUser = append(datosGuardarUser, u)
			}

			// GUARDAMOS USANDO LA MISMA INTERFAZ
			err = gestorUsuarios.Guardar(datosGuardarUser)
			if err != nil {
				fmt.Println("❌ Error al guardar usuario:", err)
			} else {
				fmt.Println("✅ ¡Usuario guardado exitosamente!")
			}

		case "5":
			fmt.Println("\n--- LISTA DE USUARIOS ---")
			if len(listaUsuarios) == 0 {
				fmt.Println("No hay usuarios registrados.")
			}
			for _, u := range listaUsuarios {
				fmt.Println(u.MostrarInfo())
			}

		case "6": //Registrar Prestamo
			fmt.Print("ID del Préstamo: ")
			idPres, _ := lector.ReadString('\n')
			fmt.Print("ID del Libro a prestar: ")
			idLib, _ := lector.ReadString('\n')
			fmt.Print("Cédula del Usuario: ")
			cedUser, _ := lector.ReadString('\n')

			// Validar que el libro exista y esté disponible usando funciones anteriores
			libroEncontrado := gestion.BuscarLibroPorID(listaDeLibros, strings.TrimSpace(idLib))
			if libroEncontrado == nil {
				fmt.Println("❌ Error: El libro no existe.")
				continue
			}
			if !libroEncontrado.Disponible {
				fmt.Println("❌ Error: El libro ya está prestado.")
				continue
			}

			// Crear el préstamo
			nuevoPres, err := prestamos.NuevoPrestamo(strings.TrimSpace(idPres), strings.TrimSpace(idLib), strings.TrimSpace(cedUser))
			if err != nil {
				fmt.Println("❌ Error:", err)
				continue
			}

			// Cambiamos el estado del libro (Usando Métodos Setter y Punteros)
			libroEncontrado.SetDisponible(false)

			listaPrestamos = append(listaPrestamos, nuevoPres)

			// Guardar Préstamos y Libros actualizados (Interfaces)
			var datosPres []interface{}
			for _, p := range listaPrestamos {
				datosPres = append(datosPres, p)
			}
			gestorPrestamos.Guardar(datosPres)

			var datosLibs []interface{}
			for _, l := range listaDeLibros {
				datosLibs = append(datosLibs, l)
			}
			gestorLibros.Guardar(datosLibs)

			fmt.Println("✅ ¡Préstamo registrado! El libro ya no está disponible.")

		case "7":
			fmt.Println("\n--- LISTA DE PRÉSTAMOS ---")
			//Revisa si no hay ni un solo préstamo guardado,
			if len(listaPrestamos) == 0 {
				fmt.Println("No hay préstamos registrados.")
			}
			//Recorre toda mi lista de préstamos uno por uno sin importar la posicion
			for _, p := range listaPrestamos {
				//Llama al metodo
				fmt.Println(p.MostrarInfo())
			}

		case "0":
			fmt.Println("Saliendo...")
			return
		}
	}
}
