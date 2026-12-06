package productos

import (
	"fmt"
	"strings"
)

const (
	CodigoBujiaCarro = "BUJ-001"
	CodigoBujiaMoto  = "BUJ-002"
)

// Producto representa un repuesto del catálogo en centavos de dólar.
type Producto struct {
	codigo         string
	nombre         string
	categoria      string
	precioCentavos int
}

// NewProducto crea un repuesto con código y datos comerciales válidos.
func NewProducto(codigo, nombre, categoria string, precioCentavos int) (Producto, error) {
	codigo = ResolverCodigo(codigo)
	if codigo == "" {
		return Producto{}, fmt.Errorf("el código del producto es obligatorio")
	}
	p := Producto{codigo: codigo}
	if err := p.SetDatos(nombre, categoria, precioCentavos); err != nil {
		return Producto{}, err
	}
	return p, nil
}

// SetDatos actualiza nombre, categoría y precio después de validar los tres.
func (p *Producto) SetDatos(nombre, categoria string, precioCentavos int) error {
	nombre, categoria = strings.TrimSpace(nombre), strings.TrimSpace(categoria)
	if nombre == "" || categoria == "" {
		return fmt.Errorf("el nombre y la categoría son obligatorios")
	}
	if precioCentavos <= 0 {
		return fmt.Errorf("el precio en centavos debe ser mayor que cero")
	}
	p.nombre, p.categoria, p.precioCentavos = nombre, categoria, precioCentavos
	return nil
}

// Codigo devuelve el identificador del repuesto.
func (p Producto) Codigo() string { return p.codigo }

// Nombre devuelve el nombre comercial del repuesto.
func (p Producto) Nombre() string { return p.nombre }

// Categoria devuelve la categoría comercial del repuesto.
func (p Producto) Categoria() string { return p.categoria }

// PrecioCentavos devuelve el precio unitario en centavos.
func (p Producto) PrecioCentavos() int { return p.precioCentavos }

// ResolverCodigo conserva los alias del catálogo inicial y admite códigos nuevos.
func ResolverCodigo(consulta string) string {
	texto := strings.Join(strings.Fields(strings.ToLower(consulta)), " ")
	texto = strings.ReplaceAll(texto, "í", "i")
	switch texto {
	case "bujia carro", "bujia de carro", "bujia para carro":
		return CodigoBujiaCarro
	case "bujia moto", "bujia de moto", "bujia para moto":
		return CodigoBujiaMoto
	default:
		return strings.ToUpper(strings.TrimSpace(consulta))
	}
}
