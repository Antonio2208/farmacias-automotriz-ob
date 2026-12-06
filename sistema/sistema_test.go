package sistema_test

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"farmacias-automotriz-ob/pedidos"
	"farmacias-automotriz-ob/sistema"
)

func TestContratoAlmacen(t *testing.T) {
	for _, caso := range []struct {
		nombre string
		nuevo  func(*testing.T) sistema.Almacen
	}{
		{"JSON", func(t *testing.T) sistema.Almacen { return sistema.NewAlmacenJSON(t.TempDir()) }},
		{"memoria", func(t *testing.T) sistema.Almacen { return sistema.NewAlmacenMemoria() }},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			almacen := caso.nuevo(t)
			app := abrir(t, almacen)
			p, unidades, err := app.ConsultarProducto("BUJÍA CARRO")
			sinError(t, err)
			if unidades != 8 || p.PrecioCentavos() != 650 {
				t.Fatalf("catálogo inicial: saldo %d, precio %d", unidades, p.PrecioCentavos())
			}
			saldoEsperado(t, app, "BUJ-002", 5)

			sinError(t, app.RegistrarProducto("flt-001", "Filtro", "Filtros", 1250))
			conError(t, app.RegistrarProducto("FLT-001", "Duplicado", "Filtros", 1300))
			saldoEsperado(t, app, "FLT-001", 0)
			_, err = app.AjustarExistencias("FLT-001", 4)
			sinError(t, err)

			sinError(t, app.RegistrarCliente("c-001", "Ana Torres"))
			conError(t, app.RegistrarCliente("C-001", "Duplicado"))
			cliente, err := app.ConsultarCliente(" c-001 ")
			sinError(t, err)
			if cliente.Nombre() != "Ana Torres" {
				t.Fatalf("nombre del cliente: %q", cliente.Nombre())
			}

			_, err = app.CrearPedido("P-001", "C-999", "FLT-001", 2)
			conError(t, err)
			_, err = app.CrearPedido("P-001", "C-001", "FLT-001", 5)
			conError(t, err)
			_, err = app.CrearPedido("P-001", "C-001", "FLT-001", math.MaxInt)
			conError(t, err)
			saldoEsperado(t, app, "FLT-001", 4)

			pedido, err := app.CrearPedido("P-001", "c-001", "flt-001", 2)
			sinError(t, err)
			if pedido.Estado() != pedidos.Pendiente || pedido.TotalCentavos() != 2500 {
				t.Fatalf("pedido creado: estado %q, total %d", pedido.Estado(), pedido.TotalCentavos())
			}
			_, err = app.CrearPedido("p-001", "C-001", "FLT-001", 2)
			conError(t, err)
			saldoEsperado(t, app, "FLT-001", 2)

			conError(t, app.ModificarProducto("FLT-001", "Filtro inválido", "Filtros", 0))
			actual, _, err := app.ConsultarProducto("FLT-001")
			sinError(t, err)
			if actual.Nombre() != "Filtro" || actual.PrecioCentavos() != 1250 {
				t.Fatalf("la modificación inválida cambió el producto: %q, %d", actual.Nombre(), actual.PrecioCentavos())
			}
			sinError(t, app.ModificarProducto("FLT-001", "Filtro de aire", "Filtros", 1500))

			reabierto := abrir(t, almacen)
			saldoEsperado(t, reabierto, "FLT-001", 2)
			pedido, err = reabierto.ConsultarPedido("p-001")
			sinError(t, err)
			if pedido.TotalCentavos() != 2500 {
				t.Fatalf("cambió el total original del pedido: %d", pedido.TotalCentavos())
			}
			sinError(t, reabierto.CancelarPedido("p-001"))
			conError(t, reabierto.CancelarPedido("P-001"))

			reabierto = abrir(t, almacen)
			saldoEsperado(t, reabierto, "FLT-001", 4)
			pedido, err = reabierto.ConsultarPedido("P-001")
			sinError(t, err)
			if pedido.Estado() != pedidos.Cancelado {
				t.Fatalf("estado al reabrir: %q", pedido.Estado())
			}
		})
	}
}

func TestFalloAlGuardarNoPublicaReservaNiCancelacion(t *testing.T) {
	almacen := &almacenConFallo{AlmacenMemoria: sistema.NewAlmacenMemoria()}
	app := abrir(t, almacen)
	sinError(t, app.RegistrarCliente("C-001", "Ana"))
	almacen.fallar = true

	_, err := app.CrearPedido("P-001", "C-001", "BUJ-001", 2)
	if !errors.Is(err, errGuardar) {
		t.Fatalf("crear con almacén defectuoso: %v", err)
	}
	saldoEsperado(t, app, "BUJ-001", 8)
	_, err = app.ConsultarPedido("P-001")
	conError(t, err)

	almacen.fallar = false
	_, err = app.CrearPedido("P-001", "C-001", "BUJ-001", 2)
	sinError(t, err)
	almacen.fallar = true

	if err := app.CancelarPedido("P-001"); !errors.Is(err, errGuardar) {
		t.Fatalf("cancelar con almacén defectuoso: %v", err)
	}
	saldoEsperado(t, app, "BUJ-001", 6)
	pedido, err := app.ConsultarPedido("P-001")
	sinError(t, err)
	if pedido.Estado() != pedidos.Pendiente {
		t.Fatalf("cambió el estado pese al fallo: %q", pedido.Estado())
	}
}

func TestMigraSaldosDelAutonomo1(t *testing.T) {
	dir := t.TempDir()
	anterior := filepath.Join(dir, "existencias.json")
	contenido := "{\"BUJ-001\":6,\"BUJ-002\":0}\n"
	sinError(t, os.WriteFile(anterior, []byte(contenido), 0o600))

	almacen := sistema.NewAlmacenJSON(dir)
	app := abrir(t, almacen)
	saldoEsperado(t, app, "BUJ-001", 6)
	saldoEsperado(t, app, "BUJ-002", 0)
	_, err := app.AjustarExistencias("BUJ-001", 1)
	sinError(t, err)

	saldoEsperado(t, abrir(t, almacen), "BUJ-001", 7)
	datos, err := os.ReadFile(anterior)
	sinError(t, err)
	if string(datos) != contenido {
		t.Fatalf("el archivo original cambió a %q", datos)
	}
}

func TestArchivoActualInvalidoNoUsaElAnterior(t *testing.T) {
	dir := t.TempDir()
	sinError(t, os.WriteFile(filepath.Join(dir, "existencias.json"), []byte(`{"BUJ-001":6,"BUJ-002":0}`), 0o600))
	actual := filepath.Join(dir, "sistema.json")
	contenido := `{"productos":null}`
	sinError(t, os.WriteFile(actual, []byte(contenido), 0o600))

	_, err := sistema.NewSistema(sistema.NewAlmacenJSON(dir))
	if err == nil || !strings.Contains(err.Error(), "faltan secciones") {
		t.Fatalf("carga del archivo inválido: %v", err)
	}
	datos, err := os.ReadFile(actual)
	sinError(t, err)
	if string(datos) != contenido {
		t.Fatalf("se sobrescribió el archivo inválido: %q", datos)
	}
}

var errGuardar = errors.New("fallo de guardado simulado")

type almacenConFallo struct {
	*sistema.AlmacenMemoria
	fallar bool
}

func (a *almacenConFallo) Guardar(datos []byte) error {
	if a.fallar {
		return errGuardar
	}
	return a.AlmacenMemoria.Guardar(datos)
}

func abrir(t *testing.T, almacen sistema.Almacen) *sistema.Sistema {
	t.Helper()
	app, err := sistema.NewSistema(almacen)
	sinError(t, err)
	return app
}

func saldoEsperado(t *testing.T, app *sistema.Sistema, codigo string, esperado int) {
	t.Helper()
	saldo, err := app.ConsultarExistencias(codigo)
	sinError(t, err)
	if saldo != esperado {
		t.Fatalf("saldo de %s: %d, se esperaba %d", codigo, saldo, esperado)
	}
}

func sinError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func conError(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("la operación debía devolver un error")
	}
}
