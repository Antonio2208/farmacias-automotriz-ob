package inventario

import (
	"fmt"
	"math"
)

// Existencias representa el saldo disponible de un repuesto.
type Existencias struct {
	unidades int
}

// NewExistencias representa una cantidad inicial no negativa.
func NewExistencias(unidades int) (Existencias, error) {
	if unidades < 0 {
		return Existencias{}, fmt.Errorf("las existencias no pueden ser negativas")
	}
	return Existencias{unidades: unidades}, nil
}

// Unidades devuelve la cantidad disponible.
func (e Existencias) Unidades() int { return e.unidades }

// Ajustar suma o resta unidades después de comprobar el nuevo saldo.
func (e *Existencias) Ajustar(variacion int) error {
	if variacion == 0 {
		return fmt.Errorf("escribe un ajuste distinto de cero")
	}
	if variacion < -e.unidades {
		return fmt.Errorf("existencias insuficientes: hay %d unidades disponibles", e.unidades)
	}
	if variacion > math.MaxInt-e.unidades {
		return fmt.Errorf("el ajuste supera el máximo que admite el programa")
	}
	e.unidades += variacion
	return nil
}
