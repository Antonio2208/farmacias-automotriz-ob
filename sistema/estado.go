package sistema

import (
	"encoding/json"
	"fmt"
	"maps"

	"farmacias-automotriz-ob/clientes"
	"farmacias-automotriz-ob/inventario"
	"farmacias-automotriz-ob/pedidos"
	"farmacias-automotriz-ob/productos"
)

type estado struct {
	productos   map[string]productos.Producto
	clientes    map[string]clientes.Cliente
	existencias map[string]inventario.Existencias
	pedidos     map[string]pedidos.Pedido
}

func (e estado) clonar() estado {
	// Los valores de los mapas contienen únicamente números y cadenas.
	return estado{
		productos: maps.Clone(e.productos), clientes: maps.Clone(e.clientes),
		existencias: maps.Clone(e.existencias), pedidos: maps.Clone(e.pedidos),
	}
}

// Los campos exportados de los registros sirven a encoding/json y están
// separados de las entidades, para que la carga respete sus validaciones.
type estadoJSON struct {
	Productos   map[string]productoJSON `json:"productos"`
	Clientes    map[string]string       `json:"clientes"`
	Existencias map[string]*int         `json:"existencias"`
	Pedidos     map[string]pedidoJSON   `json:"pedidos"`
}

type productoJSON struct {
	Nombre         string `json:"nombre"`
	Categoria      string `json:"categoria"`
	PrecioCentavos int    `json:"precioCentavos"`
}

type pedidoJSON struct {
	IDCliente              string               `json:"idCliente"`
	CodigoProducto         string               `json:"codigoProducto"`
	Cantidad               int                  `json:"cantidad"`
	PrecioUnitarioCentavos int                  `json:"precioUnitarioCentavos"`
	Estado                 pedidos.EstadoPedido `json:"estado"`
}

func estadoInicial() estadoJSON {
	carro, moto := 8, 5
	return estadoJSON{
		Productos: map[string]productoJSON{
			productos.CodigoBujiaCarro: {"Bujía para carro", "Bujías", 650},
			productos.CodigoBujiaMoto:  {"Bujía para moto", "Bujías", 450},
		},
		Clientes: make(map[string]string),
		Existencias: map[string]*int{
			productos.CodigoBujiaCarro: &carro,
			productos.CodigoBujiaMoto:  &moto,
		},
		Pedidos: make(map[string]pedidoJSON),
	}
}

func decodificar(datos []byte) (estado, error) {
	var registro estadoJSON
	if err := json.Unmarshal(datos, &registro); err != nil {
		return estado{}, fmt.Errorf("los datos guardados no son JSON válido: %w", err)
	}
	return registro.recuperar()
}

func (r estadoJSON) recuperar() (estado, error) {
	if r.Productos == nil || r.Clientes == nil || r.Existencias == nil || r.Pedidos == nil {
		return estado{}, fmt.Errorf("faltan secciones de datos en la instantánea")
	}
	if len(r.Productos) != len(r.Existencias) {
		return estado{}, fmt.Errorf("cada producto debe tener un saldo guardado")
	}
	e := estado{
		productos:   make(map[string]productos.Producto, len(r.Productos)),
		clientes:    make(map[string]clientes.Cliente, len(r.Clientes)),
		existencias: make(map[string]inventario.Existencias, len(r.Existencias)),
		pedidos:     make(map[string]pedidos.Pedido, len(r.Pedidos)),
	}
	for codigo, dato := range r.Productos {
		if productos.ResolverCodigo(codigo) != codigo {
			return estado{}, fmt.Errorf("código de producto guardado inválido: %q", codigo)
		}
		p, err := productos.NewProducto(codigo, dato.Nombre, dato.Categoria, dato.PrecioCentavos)
		if err != nil {
			return estado{}, fmt.Errorf("producto %s: %w", codigo, err)
		}
		n := r.Existencias[codigo]
		if n == nil {
			return estado{}, fmt.Errorf("faltan las existencias de %s", codigo)
		}
		saldo, err := inventario.NewExistencias(*n)
		if err != nil {
			return estado{}, fmt.Errorf("inventario de %s: %w", codigo, err)
		}
		e.productos[codigo], e.existencias[codigo] = p, saldo
	}

	for id, nombre := range r.Clientes {
		if clientes.NormalizarID(id) != id {
			return estado{}, fmt.Errorf("identificador de cliente guardado inválido: %q", id)
		}
		c, err := clientes.NewCliente(id, nombre)
		if err != nil {
			return estado{}, fmt.Errorf("cliente %s: %w", id, err)
		}
		e.clientes[id] = c
	}

	for id, dato := range r.Pedidos {
		if pedidos.NormalizarID(id) != id {
			return estado{}, fmt.Errorf("identificador de pedido guardado inválido: %q", id)
		}
		if _, encontrado := e.clientes[dato.IDCliente]; !encontrado {
			return estado{}, fmt.Errorf("el pedido %s referencia un cliente inexistente", id)
		}
		if _, encontrado := e.productos[dato.CodigoProducto]; !encontrado {
			return estado{}, fmt.Errorf("el pedido %s referencia un producto inexistente", id)
		}
		p, err := pedidos.NewPedido(id, dato.IDCliente, dato.CodigoProducto, dato.Cantidad, dato.PrecioUnitarioCentavos)
		if err != nil {
			return estado{}, fmt.Errorf("pedido %s: %w", id, err)
		}
		switch dato.Estado {
		case pedidos.Pendiente:
		case pedidos.Cancelado:
			// El saldo guardado ya incluye el reintegro, aquí solo se recupera el estado.
			if err := p.Cancelar(); err != nil {
				return estado{}, fmt.Errorf("pedido %s: %w", id, err)
			}
		default:
			return estado{}, fmt.Errorf("estado inválido del pedido %s: %q", id, dato.Estado)
		}
		e.pedidos[id] = p
	}
	return e, nil
}

func (e estado) codificar() ([]byte, error) {
	r := estadoJSON{
		Productos:   make(map[string]productoJSON, len(e.productos)),
		Clientes:    make(map[string]string, len(e.clientes)),
		Existencias: make(map[string]*int, len(e.existencias)),
		Pedidos:     make(map[string]pedidoJSON, len(e.pedidos)),
	}
	for codigo, producto := range e.productos {
		r.Productos[codigo] = productoJSON{
			Nombre: producto.Nombre(), Categoria: producto.Categoria(),
			PrecioCentavos: producto.PrecioCentavos(),
		}
		n := e.existencias[codigo].Unidades()
		r.Existencias[codigo] = &n
	}
	for id, cliente := range e.clientes {
		r.Clientes[id] = cliente.Nombre()
	}
	for id, pedido := range e.pedidos {
		r.Pedidos[id] = pedidoJSON{
			IDCliente: pedido.IDCliente(), CodigoProducto: pedido.CodigoProducto(),
			Cantidad: pedido.Cantidad(), PrecioUnitarioCentavos: pedido.PrecioUnitarioCentavos(),
			Estado: pedido.Estado(),
		}
	}
	return json.MarshalIndent(r, "", "  ")
}
