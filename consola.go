package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"farmacias-automotriz-ob/pedidos"
	"farmacias-automotriz-ob/sistema"
)

type consola struct {
	entrada *bufio.Scanner
	app     *sistema.Sistema
}

func iniciarConsola(app *sistema.Sistema) {
	c := consola{entrada: bufio.NewScanner(os.Stdin), app: app}
	c.ejecutarMenu()

	if err := c.entrada.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "No se pudo leer la entrada:", err)
	}
}

func (c consola) ejecutarMenu() {
	fmt.Println("Farmacias Automotriz OB | Repuestos para autos y motos")
	fmt.Println("Productos de prueba: bujía carro y bujía moto.")
	for {
		mostrarMenu()
		opcion, leido := c.leerCampos("Opción: ")
		if !leido {
			return
		}
		if opcion[0] == "0" {
			fmt.Println("Hasta luego.")
			return
		}
		if !c.ejecutarOpcion(opcion[0]) {
			return
		}
	}
}

func (c consola) ejecutarOpcion(opcion string) bool {
	switch opcion {
	case "1", "3":
		return c.guardarProducto(opcion)
	case "2", "4", "5":
		return c.operarInventario(opcion)
	case "6", "7":
		return c.operarClientes(opcion)
	case "8", "9", "10":
		return c.operarPedidos(opcion)
	default:
		fmt.Println("Opción no válida. Elige un número del 0 al 10.")
		return true
	}
}

func mostrarMenu() {
	fmt.Print(`
PRODUCTOS
 1. Registrar producto
 2. Consultar producto
 3. Modificar producto
INVENTARIO
 4. Consultar existencias
 5. Ajustar existencias
CLIENTES
 6. Registrar cliente
 7. Consultar cliente
PEDIDOS
 8. Crear pedido
 9. Consultar pedido
10. Cancelar pedido
 0. Salir
`)
}

func (c consola) leerCampos(mensajes ...string) ([]string, bool) {
	campos := make([]string, len(mensajes))
	for i, mensaje := range mensajes {
		fmt.Print(mensaje)
		if !c.entrada.Scan() {
			return nil, false
		}
		campos[i] = strings.TrimSpace(c.entrada.Text())
	}
	return campos, true
}

func (c consola) guardarProducto(opcion string) bool {
	valores, leido := c.leerCampos("Código: ", "Nombre: ", "Categoría: ", "Precio en centavos: ")
	if !leido {
		return false
	}
	precio, err := strconv.Atoi(valores[3])
	if err != nil {
		fmt.Println("Escribe el precio como un entero en centavos.")
		return true
	}
	if opcion == "1" {
		informar(c.app.RegistrarProducto(valores[0], valores[1], valores[2], precio), "Producto registrado.")
	} else {
		informar(c.app.ModificarProducto(valores[0], valores[1], valores[2], precio), "Producto modificado.")
	}
	return true
}

func (c consola) operarInventario(opcion string) bool {
	campos, leido := c.leerCampos("Producto (código o alias): ")
	if !leido {
		return false
	}
	codigo := campos[0]
	switch opcion {
	case "2":
		producto, unidades, err := c.app.ConsultarProducto(codigo)
		if informar(err, "") {
			fmt.Println("Producto:", producto.Nombre())
			fmt.Println("Categoría:", producto.Categoria())
			fmt.Println("Precio unitario:", dinero(producto.PrecioCentavos()))
			fmt.Printf("Existencias: %d unidades\n", unidades)
		}
	case "4":
		unidades, err := c.app.ConsultarExistencias(codigo)
		if informar(err, "") {
			fmt.Printf("Existencias: %d unidades\n", unidades)
		}
	case "5":
		valores, leido := c.leerCampos("Variación (ej. +3 para entrada o -2 para salida): ")
		if !leido {
			return false
		}
		variacion, err := strconv.Atoi(valores[0])
		if err != nil {
			fmt.Println("Escribe un número entero para ajustar el inventario.")
			return true
		}
		unidades, err := c.app.AjustarExistencias(codigo, variacion)
		if informar(err, "Ajuste aplicado y guardado.") {
			fmt.Printf("Existencias después del ajuste: %d unidades\n", unidades)
		}
	}
	return true
}

func (c consola) operarClientes(opcion string) bool {
	if opcion == "6" {
		valores, leido := c.leerCampos("ID del cliente: ", "Nombre: ")
		if !leido {
			return false
		}
		informar(c.app.RegistrarCliente(valores[0], valores[1]), "Cliente registrado.")
		return true
	}

	valores, leido := c.leerCampos("ID del cliente: ")
	if !leido {
		return false
	}
	cliente, err := c.app.ConsultarCliente(valores[0])
	if informar(err, "") {
		fmt.Printf("Cliente %s: %s\n", cliente.ID(), cliente.Nombre())
	}
	return true
}

func (c consola) operarPedidos(opcion string) bool {
	if opcion == "8" {
		valores, leido := c.leerCampos("ID del pedido: ", "ID del cliente: ", "Producto (código o alias): ", "Cantidad: ")
		if !leido {
			return false
		}
		cantidad, err := strconv.Atoi(valores[3])
		if err != nil {
			fmt.Println("Escribe la cantidad como un número entero.")
			return true
		}
		pedido, err := c.app.CrearPedido(valores[0], valores[1], valores[2], cantidad)
		if informar(err, "Pedido creado y unidades reservadas.") {
			mostrarPedido(pedido)
		}
		return true
	}

	valores, leido := c.leerCampos("ID del pedido: ")
	if !leido {
		return false
	}
	if opcion == "10" {
		informar(c.app.CancelarPedido(valores[0]), "Pedido cancelado y unidades devueltas.")
		return true
	}
	pedido, err := c.app.ConsultarPedido(valores[0])
	if informar(err, "") {
		mostrarPedido(pedido)
	}
	return true
}

func mostrarPedido(p pedidos.Pedido) {
	fmt.Printf("Pedido %s | Cliente %s | Producto %s | Cantidad %d | %s | Total: %s\n",
		p.ID(), p.IDCliente(), p.CodigoProducto(), p.Cantidad(), p.Estado(), dinero(p.TotalCentavos()))
}

func dinero(centavos int) string {
	return fmt.Sprintf("USD %d.%02d", centavos/100, centavos%100)
}

func informar(err error, mensaje string) bool {
	if err != nil {
		fmt.Println("Error:", err)
		return false
	}
	if mensaje != "" {
		fmt.Println(mensaje)
	}
	return true
}
