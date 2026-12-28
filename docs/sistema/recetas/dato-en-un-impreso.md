# Receta: mostrar un dato en un impreso

Para sumar, cambiar o sacar un renglón del ticket, de la factura, del Cierre Z o de otro papel de la caja. No sirve para
etiquetas y carteles, que tienen [su flujo](../flujos/etiquetas-y-carteles.md), ni para los datos del local: esos se
cargan en Configuración.

## Antes de empezar

- **Mirá si ya sale.** Los archivos `.txt` de `testdata/escpos/` muestran cada papel como queda impreso.
- **Lo que tiene que llevar cada papel** está en la sección 11 de `docs/analisis-funcional.md`. Un renglón nuevo lo
  aprueba el Dueño.
- `.claude/rules/impresion.md`. Del [módulo hardware](../modulos/hardware.md) alcanza con «Trampas».

## Qué lleva hoy el ticket

Lo arma `ComponerTicket` (`backend/internal/hardware/dominio/ticket.go`), en este orden: datos del local, «REIMPRESIÓN»
si corresponde, número y fecha, **«Operador»**, renglones con sus ofertas, descuentos y recargos, total, pagos, vuelto,
cliente y saldo si hay fiado, «Documento no válido como factura», «Comprobante en trámite» si falta el CAE, la nota y el
mensaje del pie. Un dato vacío no imprime su renglón.

**«Operador» es quien empezó el ticket, no quien lo cobró.** Sale de `venta.usuario_id`, que no cambia nunca. Si uno lo
deja en espera y otro lo cobra, el papel nombra al primero. Dónde se puede averiguar quién cobró está en
[Datos: la venta](../datos/ventas.md#trampas).

## Pasos

El dato viaja de la base al papel. Para el ticket, en `backend/internal/`:

1. **La consulta**: `VentaParaTicket` (`pos/adaptadores/sqlite/ticket_impreso.go`). Una columna de `venta` va en
   `columnasVenta` y `escanearVenta` (`repositorio.go`, en esa carpeta) y en `Venta` (`pos/dominio`); un dato de otra
   tabla, en `VentaTicket` (`pos/servicio/servicio.go`).
2. **El servicio**: el campo en `TicketImpreso` y `DatosTicket` (`pos/servicio/ticket_impreso.go`).
3. **El traductor** entre módulos: `DatosTicket` (`hardware/adaptadores/pos/fuente.go`).
4. **El papel**: el campo en `DatosTicket` y el renglón en `ComponerTicket`, en `hardware/dominio/ticket.go`.
5. **Las muestras**, que se explican abajo.

Si el dato no está guardado, antes va la receta [Migración](migracion.md), y se escribe **en la misma transacción** que
la operación. No lo busques al imprimir: la cola imprime después y no sabe quién estaba operando.

| Otro papel | Cómo se arma | De dónde salen los datos |
| :--- | :--- | :--- |
| Factura | `hardware/dominio/factura.go` | `hardware/adaptadores/fiscal/fuente.go` |
| Cierre X y Z, retiros, ingresos | `hardware/dominio/cierre.go` y sus vecinos | `hardware/adaptadores/contabilidad/` |
| Cobro de una deuda | `hardware/dominio/cobro_cc.go` | `hardware/adaptadores/cobrocc/` |

## Los archivos de referencia

Cada papel se compara, byte por byte, con un archivo de `testdata/escpos/`: el `.bin` es lo que recibe la impresora y el
`.txt`, lo mismo para leer. Con el cambio hecho, la prueba falla. Desde `backend/`:

```bash
go test ./internal/hardware/dominio -actualizar
```

Reescribe **todos**, así que después mirá `git diff` de los `.txt`: solo tiene que cambiar tu renglón. Regenerar sin
mirar es aprobar cualquier cosa. Un caso nuevo se suma a la tabla de `golden_test.go`, en esa carpeta.

## Qué se olvida siempre

- **El ancho.** El papel puede ser de 42 o 48 columnas: probá con el nombre más largo.
- **Los acentos y la ñ** pasan por `pc858.go`; lo que no existe ahí sale `?`.
- **La reimpresión** usa el mismo armado con los datos de hoy: una venta vieja puede no tener el dato.
- **Un secreto o un documento** no va al papel del ticket. El Cajero tampoco tiene que ver costos.
- **La vista previa de Configuración** (`frontend/src/components/configuracion/LocalYEquipos.svelte`) es un ejemplo
  escrito a mano: no se entera sola.

## Cómo comprobarlo

Desde `backend/`:

```bash
go test ./internal/hardware/...
go test ./internal/pos/adaptadores/http ./internal/pos/servicio -run 'Ticket|Impres'
```

En desarrollo la impresora es falsa y escribe en `impresora-falsa.bin`. La impresión real la
mira el Dueño.
