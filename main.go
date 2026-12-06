package main

import (
	"flag"
	"fmt"
	"os"

	"farmacias-automotriz-ob/sistema"
)

func main() {
	memoria := flag.Bool("memoria", false, "usar una simulación sin archivo de datos")
	directorio := flag.String("datos", ".", "directorio existente para los datos")
	flag.Parse()

	var almacen sistema.Almacen = sistema.NewAlmacenJSON(*directorio)
	modo := "archivo local (sistema.json)"
	if *memoria {
		almacen = sistema.NewAlmacenMemoria()
		modo = "simulación en memoria"
	}
	app, err := sistema.NewSistema(almacen)
	if err != nil {
		fmt.Fprintln(os.Stderr, "No se pudo iniciar:", err)
		os.Exit(1)
	}
	fmt.Println("Almacenamiento:", modo)
	iniciarConsola(app)
}
