package pedidos

import (
	"fmt"
	"math"
	"strings"
)

// EstadoPedido identifica una de las etapas admitidas para un pedido.
type EstadoPedido string

const (
	// Pendiente indica que las unidades siguen reservadas.
	Pendiente EstadoPedido = "pendiente"
	// Cancelado indica que las unidades se devolvieron al inventario.
	Cancelado EstadoPedido = "cancelado"
)

// Pedido conserva la cantidad y el precio unitario acordados al crearlo.
type Pedido struct {
	id                     string
	idCliente              string
	codigoProducto         string
	cantidad               int
	precioUnitarioCentavos int
	estado                 EstadoPedido
}

// NewPedido crea un pedido pendiente y comprueba que su total cabe en un int.
func NewPedido(id, idCliente, codigoProducto string, cantidad, precioUnitarioCentavos int) (Pedido, error) {
	id = NormalizarID(id)
	if id == "" || idCliente == "" || codigoProducto == "" {
		return Pedido{}, fmt.Errorf("el pedido, el cliente y el producto requieren identificadores")
	}
	if cantidad <= 0 || precioUnitarioCentavos <= 0 {
		return Pedido{}, fmt.Errorf("la cantidad y el precio unitario deben ser mayores que cero")
	}
	if cantidad > math.MaxInt/precioUnitarioCentavos {
		return Pedido{}, fmt.Errorf("el total del pedido supera el máximo que admite el programa")
	}
	return Pedido{
		id: id, idCliente: idCliente, codigoProducto: codigoProducto, cantidad: cantidad,
		precioUnitarioCentavos: precioUnitarioCentavos, estado: Pendiente,
	}, nil
}

// NormalizarID elimina espacios externos y unifica mayúsculas para búsquedas.
func NormalizarID(id string) string { return strings.ToUpper(strings.TrimSpace(id)) }

// ID devuelve el identificador del pedido.
func (p Pedido) ID() string { return p.id }

// IDCliente devuelve el identificador del comprador.
func (p Pedido) IDCliente() string { return p.idCliente }

// CodigoProducto devuelve el código del repuesto reservado.
func (p Pedido) CodigoProducto() string { return p.codigoProducto }

// Cantidad devuelve el número de repuestos del pedido.
func (p Pedido) Cantidad() int { return p.cantidad }

// PrecioUnitarioCentavos devuelve el precio al momento de crear el pedido.
func (p Pedido) PrecioUnitarioCentavos() int { return p.precioUnitarioCentavos }

// Estado devuelve la etapa actual del pedido.
func (p Pedido) Estado() EstadoPedido { return p.estado }

// TotalCentavos multiplica el precio unitario original por la cantidad.
func (p Pedido) TotalCentavos() int { return p.cantidad * p.precioUnitarioCentavos }

// Cancelar realiza la transición permitida de pendiente a cancelado.
func (p *Pedido) Cancelar() error {
	if p.estado != Pendiente {
		return fmt.Errorf("el pedido %s ya está cancelado", p.id)
	}
	p.estado = Cancelado
	return nil
}
