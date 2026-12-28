---
name: maquinas-estados
description: Las cuatro máquinas de estados explícitas del POS (venta, intento de cobro, comprobante fiscal y cobro recibido, documento maestro 7.4) como tablas de transición en Go, con actualización controlada en SQLite, invariantes y pruebas exhaustivas de transiciones válidas e inválidas. Usala al tocar estados de ventas, cobros, comprobantes o cobros recibidos.
---

# Máquinas de estados (documento maestro 7.4)

**No se agregan estados ni transiciones sin actualizar el diagrama del documento maestro con aprobación del Dueño.** El estado fiscal vive en cada comprobante, no en la venta.

## Venta
| Desde | Evento | Hacia |
| :--- | :--- | :--- |
| (nueva) | escaneo o genérico | `EnCurso` |
| `EnCurso` | `F3` | `Pausada` |
| `Pausada` | `Q` y retomar | `EnCurso` |
| `Pausada` | descartar (motivo) | `Cancelada` |
| (nueva) | deshacer un descarte: copia de la cancelada, que sigue siendo final (ADR 0106) | `Pausada` |
| `EnCurso` | `F11` (motivo si tiene ítems) | `Cancelada` |
| `EnCurso` | cobro QR/Point/Transferencia **integrados** | `EsperandoPago` |
| `EsperandoPago` | intento vencido, cancelado, rechazado o sin respuesta, sin tramos aprobados (pasa a Manual) | `EnCurso` |
| `EsperandoPago` | se devuelven las partes ya cobradas (`devolucion_tramo`, PIN; ADR 0094) | `EnCurso` |
| `EsperandoPago` | tramo aprobado y saldo pendiente (ADR 0035) | `EsperandoPago` (no confirma) |
| `EsperandoPago` | la suma de tramos aprobados cubre el total (uso único) | `Confirmada` |
| `EnCurso` | efectivo, fiado o medios en modo Manual | `Confirmada` |
| `Confirmada` | devolución parcial | `DevueltaParcial` |
| `DevueltaParcial` | otra devolución parcial | `DevueltaParcial` |
| `Confirmada` | devolución total | `Anulada` |
| `DevueltaParcial` | se devuelve el resto | `Anulada` |

Invariantes:
- `Confirmada` es el único punto de no retorno: venta + pagos + intento + evento del outbox en **una** transacción.
- Con un cobro abierto (`EsperandoPago`) el backend **rechaza** agregar o quitar ítems.
- Mixto (ADR 0035): con un tramo `Aprobado` la venta no se edita ni se cancela (`cobro_parcial`), salvo que antes se devuelvan esas partes (ADR 0094: el intento sigue `Aprobado`, pero deja de contar para la venta). Un `Timeout` con `pasado_manual` bloquea la venta hasta resolverse (`intento_sin_resolver`). Todos los `PAGO` y un solo evento de outbox se guardan en la transacción que confirma; ningún tramo confirma antes.
- No se devuelve una venta con un comprobante `PendienteCAE` ni `RechazadaARCA`, con una NC `PendienteCAE` o con facturación en curso que crearía un comprobante (ADR 0044). Con pago digital, tampoco si falta el PV del CUIT (decisión 18). `RechazadaARCA` se levanta con Reenviar o Descartar (PIN y auditoría, ADR 0045); un incidente se destraba con PIN (ADR 0045).
- `EsperandoPago` es solo de los cobros integrados: los medios en modo Manual confirman directo desde `EnCurso`.

## Intento de cobro (QR, Point, Transferencia integrada)
El cobro de una deuda con QR recorre los mismos estados en `intento_cobro_cc` (ADR 0128).
| Desde | Evento | Hacia |
| :--- | :--- | :--- |
| (nuevo) | — | `Creado` |
| `Creado` | orden creada / enviada a la terminal | `EsperandoPago` |
| `Creado` | MP rechaza la orden | `Rechazado` |
| `Creado` | sin respuesta al crear | `Timeout` |
| `EsperandoPago` | `processed` / terminal aprueba / transferencia elegida | `Aprobado` |
| `EsperandoPago` | pago rechazado | `Rechazado` |
| `EsperandoPago` | `expiration_time` | `Vencido` |
| `EsperandoPago` | cambio de medio (cancelar por API y consultar) | `Cancelado` |
| `EsperandoPago` | sin respuesta | `Timeout` |
| `EsperandoPago` | pasar a Manual (QR, Point) | `Timeout` con `respuesta_json.pasado_manual = true` (ADR 0035) |
| `Timeout` | `Consultar` confirma (`processed`) | `Aprobado`, por D6, vínculo o D1 (nunca directo a `Cancelado`, RN-14) |
| `Timeout` | Point pasado a Manual: cancelar y consultar en la primera vuelta del poller, sin aprobación | `Cancelado` |
| `Timeout` (sin `pasado_manual`) | `Consultar` sin aprobación → carga manual | `Cancelado` |

## Comprobante fiscal
| Desde | Evento | Hacia |
| :--- | :--- | :--- |
| (nuevo) | pago a facturar (RN-01) | `PendienteCAE` |
| `PendienteCAE` | CAE obtenido o recuperado con `FECompConsultar` | `FacturadaCAE` |
| `PendienteCAE` | rechazo firme de ARCA (`R`) sin envío previo sin consultar; libera número y fecha (ADR 0039) | `RechazadaARCA` |
| `PendienteCAE` | destrabe con PIN y motivo, tras la tabla de ADR 0045 (incidente resuelto a mano, o vencido) | `RechazadaARCA` (libera el número) |
| `PendienteCAE` | destrabe: ARCA ya tiene el CAE del mismo contenido (ADR 0045) | `FacturadaCAE` |
| `RechazadaARCA` | corregir receptor y reenviar (PIN, auditado; una factura, solo el Dueño; una NC se reenvía sin corregir y también puede un Cajero; ADR 0045) | `PendienteCAE` |
| `RechazadaARCA` | el Dueño decide no facturar (PIN y motivo, auditado; solo facturas tipo 11; ADR 0045) | `Descartado` |
| `FacturadaCAE` | NC parcial | `ConNCParcial` |
| `ConNCParcial` | otra NC parcial | `ConNCParcial` |
| `FacturadaCAE` | NC total | `AnuladaConNC` |
| `ConNCParcial` | NC por el resto | `AnuladaConNC` |

Las NC (tipo 13) recorren la misma tabla: `PendienteCAE → FacturadaCAE | RechazadaARCA`. La factura solo cambia de estado con el CAE de la NC, en la misma transacción (`AplicarNC`, ADR 0044), y la suma de sus NC con CAE decide `ConNCParcial` o `AnuladaConNC` (trigger 0025). Una NC `RechazadaARCA` libera su saldo reservado, no se descarta (solo se reenvía, ADR 0045).

## Cobro recibido (RN-23, propuesta 0017)
| Desde | Evento | Hacia |
| :--- | :--- | :--- |
| (nuevo) | entra una transferencia al CVU o un envío de otra cuenta de Mercado Pago, sin venta | `Recibido` |
| (nuevo) | entra otro ingreso, o un pago devuelto en parte | `ARevisar` |
| `Recibido` | pedido en el Cierre Z (ADR 0114) o «Facturar» a mano (PIN del Dueño, ADR 0111) | `AFacturar` |
| `Recibido` | no cumple RN-23 | `ARevisar` |
| `Recibido` | vínculo 1:1 con un `PAGO` manual (`pago_id` + `pago.id_externo`, ADR 0035, RN-23.3) | `ARevisar` (visible como «vinculado a la venta N») |
| `Recibido` | transferencia integrada con el mismo `id_externo` (solo anota `pago_id`) | sin cambio (`Recibido`) |
| `Recibido` | «No es venta»: Dueño o Cajero, sin PIN y auditado; si es candidato de un pago que espera elección, PIN del Dueño (ADR 0084) | `NoEsVenta` |
| `ARevisar` | «Facturar» a mano, solo el Dueño con PIN (ADR 0111) | `AFacturar` |
| `ARevisar` | «No es venta», igual que desde `Recibido` | `NoEsVenta` |
| `NoEsVenta` | volver a revisar (Dueño o Cajero) | `ARevisar` |

`AFacturar` es **final** (ADR 0047): no hay transición de salida. La transición a `AFacturar` ocurre en la misma transacción que crea el comprobante tipo 11, nunca al encolar. Un cobro con `pago_id` no nulo (ADR 0035) no pasa a `AFacturar` ni a mano ni automático; un cobro ya en `AFacturar` sin `pago_id` sí puede vincularse a una venta, y conserva su estado (ADR 0047). `NoEsVenta` sí se permite desde `Recibido` y `ARevisar`.

Esta tabla resume lo principal: antes de tocar estos estados, leé el diagrama completo de 7.4 (la facturación automática sale en el Cierre Z, ADR 0114).

## Patrón en Go
```go
type EstadoVenta string
const (
	VentaEnCurso EstadoVenta = "EnCurso"
	// …
)
type EventoVenta string

var transicionesVenta = map[EstadoVenta]map[EventoVenta]EstadoVenta{
	VentaEnCurso: {EvPausar: VentaPausada, EvCancelar: VentaCancelada, EvConfirmarDirecto: VentaConfirmada},
	// …
}

func (e EstadoVenta) Aplicar(ev EventoVenta) (EstadoVenta, error) {
	if hacia, ok := transicionesVenta[e][ev]; ok {
		return hacia, nil
	}
	return e, fmt.Errorf("%w: %s → %s", ErrTransicionInvalida, e, ev)
}
```
- Venta y cobro recibido tienen tabla en Go y se cambian con `Aplicar`; el intento, con `CambiarA`. El comprobante no tiene tabla en Go: lo controlan el trigger `comprobante_fiscal_transicion` y los `UPDATE … WHERE estado`.
- Persistencia: `UPDATE … SET estado = :hacia WHERE id = :id AND estado = :desde` y verificar 1 fila.
- Guardas (motivo obligatorio, PIN) se validan antes de `Aplicar`, en el servicio.

## Pruebas
- Tabla con **todas** las combinaciones (estado × evento): las válidas llegan al destino del diagrama; las demás devuelven `ErrTransicionInvalida`.
- Una prueba que compara la tabla de Go con la tabla de este archivo (o con un JSON en `testdata/estados/`) para detectar estados agregados sin aprobación.
