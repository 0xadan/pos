# Receta: sumar un dato a la ficha del cliente

Para guardar algo más de un cliente, como el plazo para pagar o una dirección. No sirve para tocar su deuda: el saldo
no es un campo, es la suma de sus movimientos ([cuenta corriente](../modulos/contabilidad-cuenta-corriente.md)).

## Antes de empezar

- [contabilidad: cuenta corriente](../modulos/contabilidad-cuenta-corriente.md) y
  [los datos](../datos/cuenta-corriente.md).
- [Gestión: clientes y cobros](../frontend/gestion-clientes-y-cobros.md).
- **¿Es un dato personal?** Un teléfono o una dirección no van al registro, a los avisos por WebSocket ni a la IA. La
  regla está en `.claude/rules/seguridad.md` y `.claude/rules/consultas-externas.md`.
- **¿Lo puede cambiar un Cajero?** Hoy el alta y la edición de clientes están permitidas al Cajero, y el límite le
  pide el PIN del Dueño.

## Pasos

En el servidor:

1. **La columna en `cliente`**, con la receta [Migración](migracion.md). Que admita `NULL` o tenga valor por defecto.
2. **`backend/internal/contabilidad/dominio/clientes.go`**: el campo en `DatosCliente` (lo que entra) y en `Cliente`
   (lo que sale). En `ValidarCliente`, el control **y también el campo en lo que devuelve**: esa función arma los
   datos de nuevo, y lo que no se copia ahí se pierde.
3. **`backend/internal/contabilidad/adaptadores/sqlite/clientes.go`**: `escanearClienteConSaldo` y **las tres
   consultas que lo usan** (uno solo, la lista y los deudores),  en el mismo orden. Después, `InsertarCliente` y
   `ActualizarCliente`.
4. **`backend/internal/contabilidad/adaptadores/http/clientes.go`**: las dos entradas (`crearClienteEntrada` y
   `actualizarClienteEntrada`), los dos manejadores, `clienteSalida` y `salidaCliente`, que la llena.
5. **`backend/internal/contabilidad/servicio/clientes.go`**, si el cambio pide PIN o queda en la auditoría. El modelo
   es `autorizarCambioLimite` con `auditarLimite`.

En la pantalla (`frontend/src/`):

6. **`lib/clientesApi.ts`**: el tipo `Cliente`, lo que mandan `crear` y `actualizar`, y `mapearCliente`.
7. **`components/clientes/ModalCliente.svelte`**: el campo, con su error al lado.
8. **`components/clientes/CuentaClientePanel.svelte`**, si se muestra en la ficha.

## Ejemplo para imitar

El plazo propio de pago, commit `638fc104`, migración `0036_cliente_plazo_dias.sql`. Buscá `PlazoDias` en el servidor
y `plazoDias` en la pantalla: el recorrido de hoy es el mismo. Lo más útil para copiar es cómo distingue tres casos:

| Llega | Qué hace |
| :--- | :--- |
| El campo no vino | No cambia lo guardado |
| Vino `null` | Lo borra (en el plazo, vuelve a regir el general) |
| Vino un valor | Lo guarda |

Lo resuelven `plazoDeJSON` y la marca `CambiarPlazo`, que llega hasta el `UPDATE`.

### Si es una fecha

El modelo es la fecha de vencimiento del producto. No hay ninguno para un día sin año.

- **La base**: texto con su control, como en `0127_producto_vence_el.sql`.
- **El servidor**: `ValidarVenceEl` (`backend/internal/catalogo/dominio/producto.go`) rechaza un día que no existe y
  toma vacía como «sin fecha». Solo acepta años de 2000 a 2100: para un nacimiento, cambiá ese rango.
- **La pantalla**: `Campo` con `type="date"`. **A medio escribir llega vacía**, y guardarla borraría la que había:
  `components/productos/Vencimiento.svelte` lo evita mirando `validity.badInput`. Copiá eso, no el componente, que
  guarda por su cuenta.

## Qué se olvida siempre

- **`PUT /api/clientes/{id}` reemplaza la ficha entera, salvo el plazo.** Si el pedido no trae el teléfono, lo borra;
  si no trae el límite, queda en 0, que quiere decir **sin límite**. La pantalla manda siempre todos, pero otro
  programa que use la API puede no hacerlo. Para un dato nuevo, usá el modelo del plazo.
- **Las tres consultas.** Si falta en una, esa lista falla entera al leer: la cantidad de columnas no coincide.
- **El límite y la deuda inicial tienen reglas propias.** No los toques de paso.
- **El alta rápida desde la caja** (`frontend/src/components/ModalAsignarCliente.svelte`) manda solo nombre y
  teléfono. Un dato obligatorio la rompe.
- **Buscar por ese dato** no sale solo: la búsqueda está en
  `backend/internal/contabilidad/adaptadores/sqlite/clientes.go`. En la caja, la elección del cliente es otra
  pantalla.
- **Lo que ya se imprimió o facturó no cambia.** El receptor de una factura se copia a la venta al cobrar
  ([qué se factura](../modulos/fiscal-politica.md#el-receptor-y-su-tope)). Corregir la ficha no corrige una factura.
- **Cambios sin guardar.** La ventana del cliente no pregunta al cerrarla: lo escrito se pierde
  ([lo común](../frontend/gestion-comun.md#cambios-sin-guardar)).

## Lo que piden las pruebas

- `TestClientes0007_ColumnasIndicesYCheck` (`backend/migrations/clientes_cc_pagos_test.go`) tiene la lista a mano de
  las columnas de `cliente`. Se comprobó agregando una.
- `frontend/src/lib/clientesApi.test.ts` compara objetos enteros: si el campo sale siempre, hay que sumarlo ahí.

## Cómo comprobarlo

Desde `backend/`:

```bash
go test ./migrations -run 'TestClientes'
go test ./internal/contabilidad/dominio ./internal/contabilidad/adaptadores/... ./internal/contabilidad/servicio
```

En la pantalla, `make test-frontend`. Probá con el rol Cajero, y mirá la lista de clientes y la de deudores, no solo
la ficha.
