# Backend: A. Dinero y B. Venta y caja (2026-12-26)

Árbol de trabajo de `frontend/desde-cero` sobre `ecad1889`, con los cambios sin commitear. Solo lectura.

## Resumen

El dinero está bien. En venta y caja hay un hallazgo medio y ninguno crítico ni alto.

Pruebas puntuales corridas en una copia temporal, todas en verde: `shared/dinero` (entero), `pos/dominio` (`-run 'Devol|Prorrat|Ajuste|Venta|Cobro'`) y `pos/servicio` (`-run 'Devol|Partes|Espera|Permiso|Ajuste'`, unos 6 minutos).

## Seguimiento de la auditoría del 2026-12-22 (`shared/dinero` y `pos`)

| Id | Estado | Evidencia |
| :-- | :-- | :-- |
| M3 (devolución repetida) | Corregido | `clave_solicitud` única (migración 0067), obligatoria en la API (`pos/adaptadores/http/devoluciones.go:276` y `:369`) y revisada otra vez dentro de la transacción (`pos/servicio/devolucion.go`, `devolucionRepetida`). Pruebas en verde. Límite aceptado en ADR 0084: al reiniciar la aplicación la pantalla pierde la clave |
| M5 (venta solo con ítems a $0 y recargo) | Corregido | `pos/dominio/devolucion.go:127-134`: el ajuste va entero al primer ítem. Informes y rentabilidad usan la misma función |
| M4 (reintegro a otra cuenta) | Corregido (leído en ADR 0084 §2; la lógica vive en `contabilidad`, se vio solo la llamada a `RepartirDevolucion`) | `contabilidad/servicio/clientes.go:1123-1133` |
| M1, B6, B7, B8 (cobros Point/QR) | ADR 0084 §1 dice que se corrigieron; no lo verifiqué (tema C) | — |
| B11 (informe de un año en memoria) | No revisado | — |

## Hallazgos

### POS-01 — Alta rápida dentro de un grupo con oferta: la primera unidad se cobra a precio normal
- Gravedad: Medio
- Módulo y archivos: `backend/internal/pos/servicio/ticket.go:917-985` (`CrearProductoRapidoYAgregar`)
- Regla que rompe: RN-18 («si un producto escaneado tiene una oferta vigente, se aplica») y ADR 0134 (la oferta de grupo vale para sus productos, también los que se suman)
- Qué pasa: hay un grupo «Gaseosas» a $1.000 con oferta de grupo a $800. El Dueño escanea un código nuevo y lo da de alta desde la caja dentro del grupo. La línea entra a $1.000. El segundo escaneo del mismo producto crea otra línea a $800. Total: $1.800 en vez de $1.600. La primera línea no se corrige sola. Con una oferta por cantidad de grupo, esa unidad tampoco cuenta para juntar (`lineasConOferta` exige `OfertaID`).
- Causa: es el único camino que agrega un producto sin `ofertasDelTicket`, `ConOferta` ni `aplicarOfertas`. Los otros cinco sí (`ticket.go:152, 443, 508, 768, 888`).
- Alcance: solo con el Dueño operando (`catalogo/servicio/productos.go:654` no deja que un Cajero asigne grupo). La pantalla sí manda el grupo (`frontend/src/lib/ticket.ts:544`).
- Cómo se comprobó: prueba de Go en una copia temporal. Salida: `tras alta rápida: total=100000 oferta_linea=<nil>`; `tras 2do escaneo: total=180000`, con líneas a 100000 y a 80000.
- Por qué no es falso: los triggers de ADR 0134 suman el producto a `oferta_item` en la misma transacción (el segundo escaneo lo prueba). Nada recalcula después la línea ya cargada.
- Arreglo sugerido: en ese camino, leer las ofertas del ticket, aplicar `ConOferta` al producto recién creado y llamar a `aplicarOfertas`, como en `AgregarProductoPorID`. Sumar la prueba.
- Esfuerzo: S

## Revisado y bien

### A. Dinero
- Sin `float` en importes, cantidades ni porcentajes. Los únicos `float64` son coordenadas del SVG y el azar de la espera de Drive.
- `shared/dinero`: redondeo mitad lejos de cero con producto de 128 bits y control de desborde. Lectura de textos sin `float`. Hay una prueba que prohíbe `float` en el paquete.
- Fuera de `shared/dinero` las multiplicaciones y divisiones de importes pasan por sus funciones. La única división propia vista es un umbral de comparación, no plata (`pagos/dominio/pago_anotado_candidato.go:21`, y lo dice el comentario).
- Precios calculados: aumento por %, aumento en $ (sin redondeo salvo múltiplo elegido), precio desde costo, «mismo margen» y borrador de oferta usan `RedondearPrecio` / `RedondearPrecioDeSuba` / `RespetarCosto`. Una suba no queda igual ni más baja; una baja no sube el precio; el piso es el costo. `PrecioConElMismoMargen` solo se ofrece cuando el precio sube.
- Cobros: no se redondean. La suma de los pagos tiene que dar exacta; el vuelto es una resta.
- Recargo por cuotas: por tramo, sobre su base; el `AJUSTE` es la suma exacta. Con tabla cargada, un recargo distinto se rechaza (`pos/dominio/recargos_cuotas.go`).
- Prorrateo (RN-08): truncado hacia cero, resto al ítem mayor, suma exacta.
- Pesables (RN-06): por gramos se redondea; por importe queda tal cual y los gramos son informativos. Etiqueta de balanza en enteros.
- Devolución parcial: fórmula acumulada `Acum(D+Δ) − Acum(D)`; devolver de a partes suma exacto lo cobrado.

### B. Venta y caja
- Máquina de estados: las transiciones del código coinciden con 7.4; `Cancelada` y `Anulada` finales también por trigger (`0006_ventas.sql:66`).
- Con un cobro abierto o a medio cobrar no se agregan ni quitan ítems: todo pasa por `ticketEditable`. Con un pago de MP llegado y sin cerrar, tampoco.
- Una venta en curso por dispositivo (índice único). Cobrar revalida dentro de la transacción que el ticket no cambió; un segundo envío no confirma otra venta.
- Venta, pagos, stock, auditoría y outbox en una transacción. La terminal se llama fuera.
- Tickets en espera: retomar auto-pausa el actual; descartar y Cierre Z no tocan un ticket con plata; recuperar un descarte crea otra venta, solo en 10 minutos, mismo turno y dispositivo, y repetido devuelve la misma.
- Cancelar con ítems pide motivo y se audita, sin PIN (RN-21).
- Descuento con PIN o permiso; se toma una foto del ticket antes del PIN y se compara después.
- Permisos del cajero (ADR 0087): se releen dentro de la transacción; devolución sin PIN solo hasta la mitad acumulada y nunca si anula; seña o envase sin ticket siempre por el Dueño.
- Devoluciones: estado y monto revalidados en la transacción; `devuelto_milesimas` antes del estado; oferta por cantidad, combo o cruzada se devuelve entera; stock repuesto idempotente.
- Salida de cobro mixto (ADR 0094): `UNIQUE(intento_id)`, el intento devuelto deja de contar (`pagos/adaptadores/sqlite/intentos.go:192`), y no se marca «hecha a mano» una pendiente.
- Deshacer el último renglón: la ruta sigue en la API aunque la pantalla ya no la ofrezca. Es a propósito (documento maestro, línea 403).
- Cambios sin commitear de `pos` (oferta por cantidad al buscar, fiado y agrupado leídos en cada uso): sin problemas vistos.

## Sospechas sin comprobar
- Descuento global fijo más una oferta que aparece al sumar unidades podría dejar el total en cero o negativo. Haría falta un descuento muy grande respecto del precio de la oferta. El cobro lo rechazaría; no probé qué ve el cajero.

## Observaciones (no rompen ninguna regla escrita)
- El descuento es una línea de importe fijo. Si el Dueño autoriza 10 % sobre el total y después se quitan productos (sin PIN), la misma plata pasa a ser un porcentaje mayor. Queda en la auditoría como ítem borrado. Conviene decidir si quitar un renglón anula o recalcula el descuento global.
- El descuento o recargo global se reparte también sobre las líneas de seña y envase: devolviendo ese envase desde la venta sale con el descuento, y devolviéndolo sin ticket, por el monto que se escriba.

## Para otros
- Tema H (ofertas): POS-01 toca ofertas de grupo; revisar si hay otro camino que cree líneas sin `aplicarOfertas`.
- Tema C: confirmar que M1 y B6 a B8 de la auditoría anterior quedaron corregidos.

## No revisado
- Búsqueda con 4.000 productos: no medí tiempos.
- Cálculo de dinero del frontend (lo audita el otro lado).
- `pos`: informes, rentabilidad y mapa de productos solo en lo que toca dinero; reimpresión, factura manual y aptitud de cobro (temas D y J); detalle de las ofertas que se pisan (tema H).
- Las suites completas no se corrieron.
