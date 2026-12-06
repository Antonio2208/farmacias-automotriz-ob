package sistema

import (
	"bytes"
	"io/fs"
	"sync"
)

// AlmacenMemoria conserva la última instantánea durante la simulación.
type AlmacenMemoria struct {
	mu    sync.RWMutex
	datos []byte
}

// NewAlmacenMemoria crea un almacén vacío para pruebas y demostraciones.
func NewAlmacenMemoria() *AlmacenMemoria {
	return &AlmacenMemoria{}
}

// Cargar devuelve una copia de la instantánea o fs.ErrNotExist.
func (a *AlmacenMemoria) Cargar() ([]byte, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	if a.datos == nil {
		return nil, fs.ErrNotExist
	}
	return bytes.Clone(a.datos), nil
}

// Guardar conserva una copia de los datos en memoria.
func (a *AlmacenMemoria) Guardar(datos []byte) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.datos = bytes.Clone(datos)
	return nil
}
