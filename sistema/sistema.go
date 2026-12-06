package sistema

import (
	"errors"
	"fmt"
	"io/fs"
	"sync"

	"farmacias-automotriz-ob/clientes"
	"farmacias-automotriz-ob/inventario"
	"farmacias-automotriz-ob/pedidos"
	"farmacias-automotriz-ob/productos"
)

// Almacen carga y guarda una instantánea JSON completa.
// Cargar devuelve fs.ErrNotExist si aún no hay datos. Si Guardar devuelve un
// error, la última instantánea guardada debe seguir disponible.
type Almacen interface {
	Cargar() ([]byte, error)
	Guardar([]byte) error
}

// Sistema coordina catálogo, inventario, clientes y pedidos para una sesión.
type Sistema struct {
	mu      sync.RWMutex
	almacen Almacen
	estado  estado
}

// NewSistema recupera los datos guardados o inicializa el catálogo de ejemplo.
func NewSistema(almacen Almacen) (*Sistema, error) {
	datos, err := almacen.Cargar()
	var actual estado
	switch {
	case errors.Is(err, fs.ErrNotExist):
		actual, err = estadoInicial().recuperar()
	case err == nil:
		actual, err = decodificar(datos)
	}
	if err != nil {
		return nil, fmt.Errorf("cargar sistema: %w", err)
	}
	return &Sistema{almacen: almacen, estado: actual}, nil
}

// cambiar mantiene las reglas y el guardado en una sola operación. Publica
// el estado candidato tras guardarlo para evitar que un error deje pedidos
// sin su reserva de inventario o ajustes sin respaldo.
func (s *Sistema) cambiar(aplicar func(*estado) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	candidato := s.estado.clonar()
	if err := aplicar(&candidato); err != nil {
		return err
	}
	datos, err := candidato.codificar()
	if err != nil {
		return fmt.Errorf("preparar los cambios: %w", err)
	}
	if err := s.almacen.Guardar(datos); err != nil {
		return fmt.Errorf("guardar los cambios: %w", err)
	}
	s.estado = candidato
	return nil
}

// RegistrarProducto incorpora un código nuevo con cero existencias.
func (s *Sistema) RegistrarProducto(codigo, nombre, categoria string, precio int) error {
	p, err := productos.NewProducto(codigo, nombre, categoria, precio)
	if err != nil {
		return err
	}
	return s.cambiar(func(e *estado) error {
		if _, encontrado := e.productos[p.Codigo()]; encontrado {
			return fmt.Errorf("el producto %s ya existe", p.Codigo())
		}
		// El valor cero de Existencias representa cero unidades disponibles.
		e.productos[p.Codigo()] = p
		e.existencias[p.Codigo()] = inventario.Existencias{}
		return nil
	})
}

// ConsultarProducto devuelve el repuesto y sus existencias disponibles.
func (s *Sistema) ConsultarProducto(consulta string) (productos.Producto, int, error) {
	codigo := productos.ResolverCodigo(consulta)
	s.mu.RLock()
	defer s.mu.RUnlock()

	p, encontrado := s.estado.productos[codigo]
	if !encontrado {
		return productos.Producto{}, 0, fmt.Errorf("producto no encontrado: %q", consulta)
	}
	return p, s.estado.existencias[codigo].Unidades(), nil
}

// ModificarProducto cambia los datos comerciales sin alterar sus existencias.
func (s *Sistema) ModificarProducto(consulta, nombre, categoria string, precio int) error {
	codigo := productos.ResolverCodigo(consulta)
	return s.cambiar(func(e *estado) error {
		p, encontrado := e.productos[codigo]
		if !encontrado {
			return fmt.Errorf("producto no encontrado: %q", consulta)
		}
		if err := p.SetDatos(nombre, categoria, precio); err != nil {
			return err
		}
		e.productos[codigo] = p
		return nil
	})
}

// ConsultarExistencias devuelve el saldo disponible de un producto conocido.
func (s *Sistema) ConsultarExistencias(consulta string) (int, error) {
	_, unidades, err := s.ConsultarProducto(consulta)
	return unidades, err
}

// AjustarExistencias guarda una entrada o salida de inventario.
func (s *Sistema) AjustarExistencias(consulta string, variacion int) (int, error) {
	codigo := productos.ResolverCodigo(consulta)
	var unidades int
	err := s.cambiar(func(e *estado) error {
		saldo, encontrado := e.existencias[codigo]
		if !encontrado {
			return fmt.Errorf("producto no encontrado: %q", consulta)
		}
		if err := saldo.Ajustar(variacion); err != nil {
			return err
		}
		e.existencias[codigo] = saldo
		unidades = saldo.Unidades()
		return nil
	})
	if err != nil {
		return 0, err
	}
	return unidades, nil
}

// RegistrarCliente guarda un cliente con identificador único.
func (s *Sistema) RegistrarCliente(id, nombre string) error {
	c, err := clientes.NewCliente(id, nombre)
	if err != nil {
		return err
	}
	return s.cambiar(func(e *estado) error {
		if _, encontrado := e.clientes[c.ID()]; encontrado {
			return fmt.Errorf("el cliente %s ya existe", c.ID())
		}
		e.clientes[c.ID()] = c
		return nil
	})
}

// ConsultarCliente localiza un cliente por su identificador.
func (s *Sistema) ConsultarCliente(id string) (clientes.Cliente, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	c, encontrado := s.estado.clientes[clientes.NormalizarID(id)]
	if !encontrado {
		return clientes.Cliente{}, fmt.Errorf("cliente no encontrado: %q", id)
	}
	return c, nil
}

// CrearPedido registra un pedido pendiente y reserva sus unidades.
func (s *Sistema) CrearPedido(id, idCliente, consulta string, cantidad int) (pedidos.Pedido, error) {
	idCliente = clientes.NormalizarID(idCliente)
	codigo := productos.ResolverCodigo(consulta)
	var nuevo pedidos.Pedido
	err := s.cambiar(func(e *estado) error {
		producto, encontrado := e.productos[codigo]
		if !encontrado {
			return fmt.Errorf("producto no encontrado: %q", consulta)
		}
		if _, encontrado := e.clientes[idCliente]; !encontrado {
			return fmt.Errorf("cliente no encontrado: %q", idCliente)
		}
		p, err := pedidos.NewPedido(id, idCliente, codigo, cantidad, producto.PrecioCentavos())
		if err != nil {
			return err
		}
		if _, encontrado := e.pedidos[p.ID()]; encontrado {
			return fmt.Errorf("el pedido %s ya existe", p.ID())
		}
		saldo := e.existencias[codigo]
		if err := saldo.Ajustar(-p.Cantidad()); err != nil {
			return err
		}

		// La reserva y el pedido solo se publican si ambos quedan guardados.
		e.existencias[codigo], e.pedidos[p.ID()] = saldo, p
		nuevo = p
		return nil
	})
	if err != nil {
		return pedidos.Pedido{}, err
	}
	return nuevo, nil
}

// ConsultarPedido devuelve estado, cantidad y precio histórico de un pedido.
func (s *Sistema) ConsultarPedido(id string) (pedidos.Pedido, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	p, encontrado := s.estado.pedidos[pedidos.NormalizarID(id)]
	if !encontrado {
		return pedidos.Pedido{}, fmt.Errorf("pedido no encontrado: %q", id)
	}
	return p, nil
}

// CancelarPedido cancela el pedido y reintegra la reserva una sola vez.
func (s *Sistema) CancelarPedido(id string) error {
	id = pedidos.NormalizarID(id)
	return s.cambiar(func(e *estado) error {
		p, encontrado := e.pedidos[id]
		if !encontrado {
			return fmt.Errorf("pedido no encontrado: %q", id)
		}
		if err := p.Cancelar(); err != nil {
			return err
		}
		codigo := p.CodigoProducto()
		saldo := e.existencias[codigo]
		if err := saldo.Ajustar(p.Cantidad()); err != nil {
			return err
		}

		// Si el reintegro falla, las copias de pedido y saldo se descartan.
		e.existencias[codigo], e.pedidos[id] = saldo, p
		return nil
	})
}
