# Farmacias Automotriz OB

Sistema local de consola en Go para gestionar repuestos de autos y motos en una tienda de Quito. El administrador consulta existencias, registra compradores y reserva unidades cuando crea un pedido. Este proyecto continúa el módulo y el menú del Aprendizaje Autónomo 1.

## Ejecución en VS Code

Abre la carpeta que contiene `go.mod` y selecciona **Terminal → Nueva terminal**. Usa Go 1.22 o posterior.

```sh
go build ./...
go test ./...
go run .
```

Por defecto, el programa guarda el estado en `sistema.json` en la carpeta de ejecución. Si solo existe `existencias.json` de la entrega anterior, recupera sus saldos y escribe el estado nuevo al guardar la primera operación. El archivo anterior se conserva. Usa una instancia por carpeta de datos.

Para probar sin escribir archivos, ejecuta `go run . -memoria`. Los cambios se pierden al salir. Para demostrar persistencia en un directorio de prueba existente, ejecuta `go run . -datos ruta-del-directorio`. Ambas modalidades usan los mismos casos de negocio.

## Operaciones

| Opción | Operación | Entrada |
|---:|---|---|
| 1 | Registrar producto | Código, nombre, categoría y precio en centavos |
| 2 | Consultar producto | Código o alias de una bujía inicial |
| 3 | Modificar producto | Código, nombre, categoría y nuevo precio en centavos |
| 4 | Consultar existencias | Código o alias de una bujía inicial |
| 5 | Ajustar existencias | Código y variación entera, por ejemplo `+3` o `-2` |
| 6 | Registrar cliente | Identificador y nombre |
| 7 | Consultar cliente | Identificador |
| 8 | Crear pedido | Identificador del pedido, identificador del cliente, código o alias y cantidad |
| 9 | Consultar pedido | Identificador del pedido |
| 10 | Cancelar pedido | Identificador del pedido |
| 0 | Salir | |

En una carpeta nueva, consulta `bujía carro` y `bujía moto`. La primera cuesta USD 6.50 y empieza con ocho unidades. La segunda cuesta USD 4.50 y empieza con cinco.

1. Registra el cliente `C-001` con nombre `Ana Torres`.
2. Crea `P-001` para `C-001` con dos unidades de `bujía carro`. El pedido queda pendiente por USD 13.00 y el saldo disponible baja a seis.
3. Consulta `P-001` y cancélalo. El saldo regresa a ocho. Una segunda cancelación devuelve un error y conserva ocho.
4. Intenta pedir 99 unidades. El programa informa existencias insuficientes y conserva el saldo.
5. Cierra el programa con `0` y vuelve a iniciarlo en la misma carpeta de datos. En modo JSON, el pedido continúa cancelado.

## Diseño y tipos

| Paquete | Tipos y responsabilidad |
|---|---|
| `productos` | `Producto` encapsula código y datos comerciales. `NewProducto` y `SetDatos` comprueban que el nombre y la categoría estén presentes y que el precio sea positivo. |
| `inventario` | `Existencias` encapsula las unidades disponibles. `NewExistencias` comprueba el saldo inicial y `Ajustar` rechaza valores que harían negativo o desbordarían el saldo. |
| `clientes` | `Cliente` identifica a un comprador. `NewCliente` valida identificador y nombre. |
| `pedidos` | `Pedido` registra cliente, producto, cantidad y precio unitario histórico. `NewPedido` revisa los datos iniciales y el rango del total. `EstadoPedido` distingue el estado pendiente del cancelado. |
| `sistema` | `Sistema` coordina las diez operaciones. La interfaz `Almacen` permite elegir entre `AlmacenJSON` y `AlmacenMemoria` al iniciar. |

Los getters usan receptores por valor para consultar datos. Los métodos `SetDatos`, `Ajustar` y `Cancelar` usan receptores por puntero porque modifican su entidad después de validar. El precio se almacena en centavos enteros para calcular importes sin redondeo decimal. Los mapas indexados por código o identificador permiten consultas directas y permiten comprobar duplicados al registrar. Una búsqueda en un slice requeriría recorrer los elementos hasta encontrar el identificador.

Para guardar cambios, el servicio prepara una copia del estado y la publica después de guardarla. Al crear un pedido, quedan guardados juntos el registro del pedido y el descuento de sus unidades. Al cancelarlo, quedan guardados el nuevo estado y las unidades devueltas. El almacén JSON escribe en un temporal antes de reemplazar el archivo, para que un fallo previo al reemplazo conserve la última instantánea. Los errores se devuelven a la consola, que explica qué falló.

## Verificación

```sh
go test -v ./...
go test ./sistema -run TestContratoAlmacen -v
go vet ./...
```

La prueba de contrato ejecuta el mismo recorrido en los almacenes JSON y memoria. También se verifican duplicados, inventario insuficiente, cancelación repetida, precio histórico, recuperación de saldos de AA1 y consistencia ante fallos de guardado.

El proyecto cubre un administrador y pedidos de un repuesto por registro. El taller, la facturación y los pagos quedan para otras etapas.

## Referencias del curso

- [Guía de la primera entrega](https://github.com/carlosandresat/uide-poo-go-online/blob/main/entregas/aa1.md)
- [Guía de la segunda entrega](https://github.com/carlosandresat/uide-poo-go-online/blob/main/entregas/aa2.md)
