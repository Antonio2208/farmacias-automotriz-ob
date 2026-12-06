package sistema

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// AlmacenJSON guarda el sistema en un archivo local.
type AlmacenJSON struct {
	directorio string
}

// NewAlmacenJSON usa un directorio existente para guardar sistema.json.
func NewAlmacenJSON(directorio string) *AlmacenJSON {
	return &AlmacenJSON{directorio: directorio}
}

// Cargar lee sistema.json y, si todavía no existe, recupera los saldos de AA1.
func (a *AlmacenJSON) Cargar() ([]byte, error) {
	contenido, err := os.ReadFile(filepath.Join(a.directorio, "sistema.json"))
	if !errors.Is(err, fs.ErrNotExist) {
		return contenido, err
	}

	info, err := os.Stat(a.directorio)
	if err != nil {
		return nil, fmt.Errorf("el directorio de datos no está disponible: %v", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("la ruta de datos debe ser un directorio")
	}

	contenido, err = os.ReadFile(filepath.Join(a.directorio, "existencias.json"))
	if err != nil {
		return nil, err
	}
	var saldos map[string]*int
	if err := json.Unmarshal(contenido, &saldos); err != nil {
		return nil, fmt.Errorf("leer existencias.json: %w", err)
	}
	inicial := estadoInicial()
	if len(saldos) != len(inicial.Productos) {
		return nil, fmt.Errorf("existencias.json debe contener los saldos de ambos repuestos de AA1")
	}
	for codigo := range inicial.Productos {
		unidades := saldos[codigo]
		if unidades == nil || *unidades < 0 {
			return nil, fmt.Errorf("existencias.json contiene un saldo inválido para %s", codigo)
		}
	}
	inicial.Existencias = saldos
	return json.Marshal(inicial)
}

// Guardar reemplaza sistema.json tras escribir y verificar el archivo temporal.
func (a *AlmacenJSON) Guardar(datos []byte) error {
	// El temporal vive en el mismo directorio para reemplazar el estado
	// completo con un solo renombrado, sin truncar el último archivo válido.
	temporal, err := os.CreateTemp(a.directorio, ".sistema-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(temporal.Name())
	defer temporal.Close()

	if _, err := temporal.Write(append(datos, '\n')); err != nil {
		return err
	}
	if err := temporal.Sync(); err != nil {
		return err
	}
	if err := temporal.Close(); err != nil {
		return err
	}
	return os.Rename(temporal.Name(), filepath.Join(a.directorio, "sistema.json"))
}
