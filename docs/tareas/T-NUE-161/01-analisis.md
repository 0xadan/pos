# Análisis — T-NUE-161 Sorteo con cupones

## Tarea (del plan, línea 454)
> Sorteo con nombre, premio y números por monto; cupón impreso por el outbox, cupones gratis con tope diario, ganador con PIN y una sola vez, premio retirado como consumo interno, enlace de WhatsApp validado.
> *Acepta:* CP-138 a CP-142, CP-148, CP-149. Independiente de T-NUE-157 a 160.

Marcas: [Persona] probar el cupón en la TM-T20 (ver al final). Antes de anunciar un sorteo, el Dueño consulta la parte legal. Sin [Bloquea].

## En alcance
| ID | Qué pide (resumen) | Parte |
| :--- | :--- | :--- |
| RF-100 | Sorteo (datos, premio, fechas, monto, tope, plazo, enlace opcional), uno en marcha, un cupón por venta, cupón gratis, ganador, retiro, costo y "cuánto vender de más" (redondeo hacia arriba) | total |
| RN-32 | Números, unicidad, outbox, reimpresión, devoluciones, sin datos personales, tope gratis, ganador, retiro, suspensión, QR | total |
| RN-21 | `SORTEO_CAMBIADO`, `SORTEO_GANADOR` (PIN, Dueño), `SORTEO_PREMIO_RETIRADO` (sin PIN), `SORTEO_CUPON_GRATIS` (PIN solo pasado el tope), `SORTEO_CUPON_REIMPRESO` (PIN); todas auditadas | total |
| RN-30 | El encargado no arma sorteos | total (403) |
| 7.2 | `SORTEO`, `_PREMIO`, `_NUMERO` (UNIQUE sorteo+número), `_ANULACION`, `_RESULTADO`, `_RETIRO`; las 4 últimas, solo agregado | total |
| 10.5 | `sorteos`, `sorteo_gratis_por_dia` (10) | solo estas dos |
| RF-95 | Venta sin sistema no da números; celular con sistema sí | parte sorteo |
| RF-51 | Retiro = consumo interno, motivo «Premio de sorteo» | reutiliza |

Gherkin: no encontré escenarios etiquetados para el sorteo; se traza por CP.

### CP
- 138: cada $10.000, tope 5: $9.999,99 / $35.000 / $80.000 → 0 / 3 / 5.
- 139: $35.000, devuelve $10.000 → 2; el tercero anulado no gana.
- 140: impresora apagada → venta y números existen; sale después, una sola vez.
- 141: elegir dos veces o pedido repetido → un ganador.
- 142: vence el plazo → se puede elegir otro; el primero queda registrado.
- 148: $25.000 efectivo + $15.000 fiado → 2.  149: tope 10, el 11 pide PIN.

### Reglas de CLAUDE.md
Centavos int64 (división entera); redondeo solo en `shared/dinero`; números en la transacción de la venta e impresión por outbox idempotente; `clave_solicitud` en gratis, reimpresión, ganador, retiro; solo agregado; offline; mouse además de teclas; fechas UTC / Buenos Aires; láminas primero.

## Qué se reutiliza (mirada rápida)
- Confirmación de venta: `pos/servicio/cobro.go:574` y `cobro_parcial.go:390` asignan números; `contingencia.go:641` no.
- Outbox: patrón `repartidor.go` + manejador de ticket en `hardware/servicio`. No copiar `VentanaTicket` (120 s): el cupón no vence (CP-140).
- QR: `rsc.io/qr` y `Linea.QR` de ESC/POS ya existen. Sin dependencias nuevas.
- Azar: `crypto/rand` (ya en uso).
- Consumo interno: `contabilidad/servicio/mermas.go` `RegistrarMerma` abre su transacción: hace falta una variante EnTx.
- `shared/whatsapp` es solo `wa.me`: no sirve para validar el enlace del grupo (validador nuevo, chico).
- Permisos: `shared/permisos`; el Cajero hoy no entra a Ofertas (ni ruta ni menú): ver hueco 1.

## Fuera de alcance
- Ofertas (T-NUE-157 a 160); datos del participante (RN-32 los prohíbe: no hay nombre ni teléfono que cuidar); conexión con WhatsApp; anunciar ganador; controlar compras partidas; números en ventas sin sistema.

## Dependencias
Ninguna con 157-160. Toca los mismos archivos de confirmación y devolución: integrar después. Migraciones desde el número libre que dejen las anteriores.

## Huecos (decide el Dueño delegado; ninguno bloquea)
"Maestro": conviene propuesta. R = recomendada.
| # | Pregunta | R (otra opción) | Maestro |
| :-- | :--- | :--- | :--- |
| 1 | ¿Dónde imprime el Cajero el cupón gratis (CP-149)? | Entra a Ofertas · Sorteos viendo solo el sorteo en marcha, sin costos ni botones del Dueño (otra: acción en la caja, lámina nueva) | sí |
| 2 | Devolución en venta con fiado o tope | base = máx(0, pagado en el momento − todo lo devuelto); números = mín(los de antes, base/monto, tope). Nunca suma (otra: prorratear) | sí |
| 3 | Recargo de tarjeta, seña, envase, seña de pedido anterior | No cuentan recargo, señas ni envases; la parte ya cobrada como seña de un pedido tampoco suma dos veces | no |
| 4 | Ventas que participan | Las confirmadas entre las 00:00 de "desde" y las 23:59 de "hasta" (hora AR), con el sorteo activo en ese momento; no retroactivo | no |
| 5 | Activo pero antes de "desde" | Estado «Programado»; ocupa el lugar de "en marcha"; sin números ni gratis | sí |
| 6 | Desde cuándo se elige | Desde las 00:00 del día del sorteo, que es posterior a "hasta" | no |
| 7 | Suspendido y otro nuevo / reanudar | Se puede activar otro; reanudar exige que no haya otro en marcha | no |
| 8 | Suspendido y ya pasó "hasta" (no se reanuda) | No se puede elegir ganador; suspender no se ofrece después de "hasta" (otra: permitir sortear suspendido) | sí |
| 9 | Qué se edita con números entregados (incluye gratis) | Solo nombre y enlace (nota de la lámina). Antes, todo | sí |
| 10 | Azar y auditoría del ganador | `crypto/rand.Int` sobre la lista ordenada de válidos, en una transacción; audita cantidad en juego, gratis, anulados y número; `UNIQUE` por sorteo mientras el anterior esté vigente | no |
| 11 | Sin números válidos | Botón apagado con «No hay números para sortear» | no |
| 12 | «Vence el plazo» | Se retira hasta el fin de ese día; «Elegir otro» desde el siguiente; el número anterior queda fuera del nuevo sorteo. Retirado = no se elige otro | no |
| 13 | Devolución después de retirado | Se anulan los números igual; el retiro no se revierte | no |
| 14 | Productos del premio | Activos, con costo cargado, sin precio libre; al retirar se admite inactivo y stock negativo para no trabar | no |
| 15 | Margen "de cada $100" (RF-22) | Rentabilidad neta / ventas del mes en curso, en puntos básicos; ventas de más = costo/margen hacia arriba al peso; margen ≤0 o sin ventas: «Todavía no se puede calcular» | no |
| 16 | Flag `sorteos`: valor inicial y apagado con sorteo activo | Prendido (sin sorteo activo no hace nada); apagado: no entrega números ni gratis, conserva lo hecho | sí |
| 17 | Gratis: "día", repetidos | Día de Buenos Aires; `clave_solicitud` contra doble clic; con PIN se imprime de a uno | no |
| 18 | «Sin imprimir» y entrega | Estado por resultado del outbox; reintento sin tope; puede duplicarse solo si se corta a mitad (mismos números, no da ventaja). Si al imprimir ya no hay números válidos, no sale | no |
| 19 | Cupón si el cajero elige no imprimir ticket | El cupón sale igual, después del ticket y sin esperar CAE | no |
| 20 | Reimpresión antes del ganador | Sin PIN, Cajero incluido; imprime solo los números válidos | no |
| 21 | Más de 9999 números; tope/monto/plazo por defecto | 4 dígitos con ceros, crece si hace falta; sin valores por defecto, todos > 0 | no |
| 22 | Teclas | Las usuales de listas y diálogos (Enter, Esc); sin atajo global nuevo; anotarlas en `H` | no |

## Estados sin lámina (para el diseñador, mismo estilo)
1. Vista del Cajero del sorteo en marcha (hueco 1).
2. Detalle: Programado; Suspendido (motivo, Reanudar); Premio retirado; vencido sin retirar; ganador anulado; sin números todavía.
3. Diálogos: PIN de cupón gratis pasado el tope; PIN de reimpresión post-sorteo; Reanudar; Marcar retirado; Elegir otro ganador.
4. Formulario: editar con números entregados (campos bloqueados); errores bajo campo (textos en la nota de la lámina); «Ya hay un sorteo en marcha».
5. Margen no calculable; botón «Elegir» sin números; error de carga (texto ya en la nota).

## Riesgos
- Numeración: asignar dentro de la tx de la venta (máx+1) con UNIQUE; probar dos confirmaciones a la vez (caja y celular) y reintento de confirmación sin números dobles.
- Devolución y "venta anulada" deben anular en la misma tx (incluye devoluciones por partes pendientes: anular al registrarlas). Una NC sin devolución (RF-38) no toca números.
- Ganador y devolución concurrentes: leer válidos dentro de la tx.
- Reloj de la PC corrido: afecta elegibilidad y fecha del sorteo; usar `shared/reloj`.
- Un fallo del cupón o del sorteo no puede frenar otros eventos de caja (cajón, factura, ticket).
- El enlace se valida en el backend con esquema y host exactos (`https://chat.whatsapp.com/`, `https://whatsapp.com/channel/`).

## [Persona] (Dueño, al final)
- Imprimir en la TM-T20: cupón con compra, gratis y «REIMPRESIÓN»; mirar tamaño de los números, corte aparte del ticket y que el QR abra el grupo con el celular. Probar con impresora apagada y prendida después.
- Consulta legal antes de anunciar.
