# Receta: agregar un medio de cobro

Para que se pueda cobrar de una forma nueva. Es la receta más cara de todas: el medio aparece en la base, el cobro,
las facturas, el cierre, los informes y lo impreso. No sirve para sumar otra cuenta u otra terminal del mismo tipo:
eso se carga en Configuración, sin programar.

## Antes de empezar

**¿Es un medio nuevo, o una forma nueva de uno que ya existe?** Es la pregunta que más trabajo ahorra. Hoy hay cinco:
`EFECTIVO`, `TRANSFERENCIA`, `QR`, `TARJETA` y `FIADO`.

| Caso | Ejemplo | Qué lleva |
| :--- | :--- | :--- |
| Otra terminal de tarjeta que se anota a mano | Otro posnet | Nada: es otra cuenta de cobro |
| Otra terminal que se maneja sola | Point se suma a la tarjeta a mano | Sigue siendo `TARJETA`: solo el camino A |
| Algo que el cliente, el contador o ARCA distinguen | Un medio que no es ninguno de los cinco | Los caminos A y B |

Un medio nuevo es un cambio de requisitos: el Dueño lo aprueba y lo pasa al documento maestro. Tiene que contestar
**si se factura siempre** (los digitales, sí: RN-04), **si da vuelto**, **si paga comisión**, **si sirve para cobrar
una deuda** y **cómo se devuelve**.

Leer: [pagos](../modulos/pagos.md), [pos: el cobro](../modulos/pos-cobro.md),
[qué se factura](../modulos/fiscal-politica.md), [cobro mixto](../flujos/cobro-mixto.md) y
[la ventana de cobro](../frontend/cobro.md). Las reglas son `.claude/rules/cobros.md`, `arca.md` y `dinero.md`.

## Camino A: que se cobre solo, hablando con un sistema

1. **El puerto y sus dos adaptadores**, con la receta [Sistema externo](sistema-externo.md). Tiene que saber crear,
   **consultar**, cancelar y devolver. Sin consultar no se puede reintentar sin riesgo de cobrar dos veces.
2. **El intento de cobro.** Cada pedido de cobro es una fila de `intento_cobro`, con su clave propia. Su `medio` es
   otra lista cerrada en la base (`QR`, `POINT`, `PAYWAY`, `TRANSFERENCIA`): uno nuevo obliga a rehacer la tabla.
3. **El motor**, en `backend/internal/pos/servicio/`: abrir, esperar, confirmar, cancelar. El modelo es
   `cobro_point.go`.
4. **La espera**, que usa la consulta periódica por cuenta que ya existe. Con Mercado Pago no se agrega otra, porque
   comparten el límite de pedidos. Otro proveedor lleva la suya, con el mismo control.
5. **La pantalla**: la espera, el que llega tarde, el rechazo y «pasar a mano» si no hay internet.
6. **Cobrar una deuda** es otro recorrido, con su tabla `intento_cobro_cc` y su motor.

## Camino B: un valor nuevo en la lista de medios

No hay un solo lugar. Los nombres cortos cuelgan de `backend/internal/`. Estos son los que hay que revisar; en cada
uno hay una lista escrita a mano:

| Zona | Dónde |
| :--- | :--- |
| La base | `CHECK` de `pago`, `comision_cobro`, `comision_informada`, `devolucion_tramo` y, según el caso, `intento_cobro_cc`: cambiarlos es rehacer la tabla ([Migración](migracion.md)). En `cuenta_cobro`, qué admite cada cuenta son columnas (`admite_qr`…), con un `CHECK` que exige al menos una |
| Validar el cobro | `cobro.go`, en `pos/dominio/` y en `pos/servicio/`; en esta última carpeta, también `cobro_parcial.go` y `validacion_fiscal.go` |
| Qué cuenta lo admite y su comisión | `backend/internal/pagos/dominio/`: `entidades.go`, `comision.go`, `comision_informada.go`; `pagos/servicio/servicio.go` y `pagos/adaptadores/sqlite/repositorio.go`; el aviso, en `backend/cmd/server/avisos_comision.go` |
| Si se factura | `backend/internal/fiscal/dominio/politica.go` y, para los controles, `conciliacion.go` y `nota_credito.go` del mismo lugar; las consultas `conciliacion.go`, `sin_factura.go` y `nota_credito.go` de `fiscal/adaptadores/sqlite/`; y `factura_venta.go`, en `pos/dominio/` |
| La devolución | `devolucion.go`, en `pos/dominio/` y en `pos/servicio/`; `devoluciones.go`, en `pos/adaptadores/sqlite/` |
| La deuda | En `backend/internal/contabilidad/`: `clientes.go` y `cobro_integrado.go`, de `dominio/`; `clientes.go` y `cobro_previa.go`, de `servicio/`. Y `backend/internal/pos/adaptadores/contabilidad/adaptador.go` |
| El cierre y los informes | `cierres.go` y `movimientos.go` en `contabilidad/adaptadores/sqlite/`; `informe.go` en `pos/adaptadores/sqlite/`; `informes.go` en `compras_ia/adaptadores/herramientas/`; `salud.go` en `contabilidad/dominio/`; `rentabilidad.go` e `informe_vista.go` en `pos/dominio/` |
| Lo impreso | `backend/internal/hardware/dominio/`: `ticket.go`, `cierre.go`, `cobro_cc.go` |
| Reconocer un pago ya anotado | `backend/internal/pagos/adaptadores/sqlite/`: `cobros_recibidos.go`, `pagos_anotados.go`, `cobros_sugerencias.go` |
| Recuperar una copia | `backend/cmd/server/restaurarbackup_fiscal.go` |
| La pantalla | `frontend/src/lib/listaMedios.ts`, un panel en `components/cobro/`, `tramosCobro.ts`, y los nombres en Hoy, Informes, Comisiones, Devoluciones y Comprobantes |
| La tecla | Una acción `medio_…`, con la receta [Atajo](atajo.md) |

Para no confiar en esta lista, buscala de nuevo: desde la raíz, `grep -rln '"QR"\|MedioQR' backend --include=*.go` y
`grep -rln "'QR'" backend frontend/src`. La mayoría de lo que aparece decide algo según el medio. Después repetí la
búsqueda con `EFECTIVO`, `FIADO`, `MedioEfectivo` y `MedioFiado`: hay consultas que dicen «todo lo que no es efectivo
ni fiado» y no nombran el QR.

## Ejemplo para imitar

- **Camino A en una venta:** Point, commit `b71aecef`: `cobro_point.go`,
  `backend/internal/pagos/adaptadores/mercadopago/point.go`, `backend/internal/pagos/adaptadores/falso/point.go` y
  `docs/decisiones/0034-mp-point-orders.md`.
- **Camino A en una deuda:** el QR, commit `4a4a9a53` y `docs/decisiones/0128-cobro-de-cuenta-con-qr.md`.
- **Camino B:** no hay. Los cinco medios están desde el principio, así que nadie hizo todavía este recorrido.

## Qué se olvida siempre

- **Las dos puertas del cobro.** Una venta se cierra por `CobrarTicket` o por la confirmación de un cobro integrado.
  Lo que se agrega en una falta en la otra.
- **Una factura por cada pago digital.** Si el medio no entra en la lista de los digitales de `politica.go`, se cobra
  y no se factura. Ninguna pantalla de cobro lo muestra.
- **Lo impreso no avisa.** Un medio que el ticket o el cierre no conocen sale con su nombre interno, en mayúsculas.
- **Un informe que filtra por medio** lo deja afuera sin error: el total no cierra con la suma de las partes.
- **El arqueo.** Solo el efectivo cuenta para el cajón. Un medio nuevo no tiene que sumar ahí.
- **Un pago externo es de una sola venta.** El identificador del pago va en la columna que ya es única.
- **La tarjeta a mano, los lotes y las cuotas** tienen reglas propias: decidí si rigen para el nuevo.
- **Los intentos abiertos** frenan el cierre, recuperar una copia y cambiar la cuenta. Uno que no se puede cerrar
  traba el día.

## Cómo comprobarlo

Desde `backend/` (varios minutos):

```bash
go test ./migrations ./internal/pos/... ./internal/pagos/... ./internal/fiscal/...
go test ./internal/contabilidad/... ./internal/hardware/... ./cmd/server
```

Los impresos nuevos llevan su archivo de referencia en `testdata/escpos/`. En la pantalla, `make test-frontend` y
`make test-e2e` entero.

Las pruebas que valen son las del recorrido completo: cobrarlo solo, en dos medios, cancelarlo, que llegue tarde,
devolverlo, facturarlo y cerrar la caja. La lista de casos está en [cobro mixto](../flujos/cobro-mixto.md).
