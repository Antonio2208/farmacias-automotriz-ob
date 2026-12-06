package clientes

import (
	"fmt"
	"strings"
)

// Cliente identifica a un comprador por su código interno.
type Cliente struct {
	id     string
	nombre string
}

// NewCliente crea un cliente con identificador y nombre.
func NewCliente(id, nombre string) (Cliente, error) {
	id, nombre = NormalizarID(id), strings.TrimSpace(nombre)
	if id == "" || nombre == "" {
		return Cliente{}, fmt.Errorf("el identificador y el nombre del cliente son obligatorios")
	}
	return Cliente{id: id, nombre: nombre}, nil
}

// NormalizarID elimina espacios externos y unifica mayúsculas para búsquedas.
func NormalizarID(id string) string { return strings.ToUpper(strings.TrimSpace(id)) }

// ID devuelve el identificador del cliente.
func (c Cliente) ID() string { return c.id }

// Nombre devuelve el nombre del cliente.
func (c Cliente) Nombre() string { return c.nombre }
