# Plan — T-AND2-04 Vender sin sistema

Estado: **aprobado por delegación el 2026-12-30**. Riesgo alto. Sin dependencias nuevas. Migración 0138, ADR 0149, propuesta 0178.

## Datos (migración 0138)
| Qué | Para qué |
| :--- | :--- |
| `venta.origen` (`CAJA`, `CONTINGENCIA`), `venta.clave_contingencia` (única) | Lo que ya dice 7.2. Van juntos y no cambian |
| `venta_contingencia` (`venta_id`, `huella`, `sin_comprobar`, `pasada_por`, `autorizado_por`, `pasada_en`) | Quién la pasó y la huella: la misma clave con otros datos se rechaza. Solo agregado |
| `ventas_en_celular` (una fila por celular, con el id que genera la app: la lista de ventas y avisado_en) | Lo que cada celular dice que le falta pasar. Se pisa; no es registro |

## API
| Ruta | Quién | Qué |
| :--- | :--- | :--- |
| `POST /api/celular/ventas-sin-sistema/revisar` | Dueño y Cajero | Mira el lote y no escribe: por venta, `estado` (`lista`, `ya_pasada`, `rechazada`), candidatos de cobro, precios que cambiaron, si supera el límite; y si pide PIN |
| `POST /api/celular/ventas-sin-sistema/pasar` | Dueño y Cajero con PIN | Pasa el lote en una transacción. Responde por clave. Máximo 200 ventas |
| `PUT /api/celular/ventas-sin-sistema/pendientes` | Vinculado | «Tengo N ventas por $X». No necesita operador: avisa al reconectar aunque nadie las pase |
| `GET /api/caja/ventas-en-celulares` | PC | Aviso del Cierre Z: ventas sin pasar por celular, y celulares sin conectar desde que volvió el sistema |

Venta del lote: `clave, hora, usuario_id, sin_comprobar, renglones[], total_centavos, medio, recibido_centavos, cuenta_cobro_id, marca, cuotas, lote, cupon, cliente_id, cobro_recibido_id`. Más `anuladas {cantidad, total_centavos}` del lote, solo para la auditoría.

## Backend
| Archivo | Qué |
| :--- | :--- |
| `pos/dominio/contingencia.go` | Forma del lote, sumas exactas, huella |
| `pos/servicio/contingencia.go`, `adaptadores/sqlite/contingencia.go`, `adaptadores/http/contingencia.go` | Revisar, pasar, pendientes, aviso del cierre |
| `contabilidad/servicio/clientes.go` | El cargo del fiado lleva la hora de la venta y admite cliente de baja, solo en contingencia |
| `contabilidad/.../cierres.go`, `dominio/cierre.go` | Renglón aparte: cantidad, total por medio y efectivo ya contado. También en el papel del Z |
| `pagos/dominio/cobro_recibido.go`, `adaptadores/sqlite/contingencia.go` | Candidatos, unión sola, espera que no se suelta sola, duda `venta_sin_sistema` |
| `fiscal` | Sin cambios: usa la espera que ya existe |

Orden dentro de la transacción: venta Confirmada → renglones → pago → unión o espera → stock → `VentaConfirmada` sin cajón ni impresión → auditoría del lote.

Se une sola si: un único cobro posible, posterior a la venta y hasta 12 h, misma cuenta y monto, sin devolución, y nadie más lo disputa (otro pago a mano, otra venta del lote, un ticket en espera). Si no, elige quien pasa; si no elige, espera al Dueño.

## Celular
| Archivo | Qué |
| :--- | :--- |
| `lib/ofertas/` | El motor de `pos/dominio/ofertas*.go` en TypeScript, con vectores que genera Go |
| `lib/ventaSinSistema.ts`, `lib/ventasIDB.ts` | Armar y guardar la venta en otra base (`pos-ventas`), que la baja no borra (CP-122) |
| `stores/sinSistema.svelte.ts` | Quién vende, guardar, marcar por error, avisar pendientes, revisar y pasar |
| `vistas/` | Quién vende, vender y cobrar sin sistema, ventas guardadas, pasar a la caja, pasos del Point |
| PC: `components/cierre/`, `pendientes/ElegirTransferencia.svelte` | Avisos y renglón del Cierre; texto de una venta sin cobro |

La copia suma los nombres de quienes venden (Dueño y Cajeros), sin PIN.

## Pruebas (primero), por tanda
| Tanda | Prueba | Cubre |
| :--- | :--- | :--- |
| 1 | `pos/dominio/contingencia_test.go` | Sumas, medios, huella, horas |
| 2 | `cmd/server/contingencia_test.go` | CP-109, 110, 111, 112, 118, 123; HU-24; producto y cliente de baja; stock; fecha del fiado |
| 2 | `cmd/server/contingencia_cobros_test.go` | Unión, dos candidatos, cobro que llega después, cobro ya facturado, `venta_sin_sistema`, cuenta de banco |
| 3 | `cmd/server/contingencia_cierre_test.go` | CP-121, renglón aparte, efectivo ya contado, celular sin conectar |
| 4 | Vitest de motor, venta, base y store | Vectores, CP-120, CP-122, CP-123 |
| 5 | `e2e/celular-sin-sistema.spec.ts` | HU-24, CP-109, CP-112, CP-120, CP-121 |

## Orden
Tandas 1 a 3 (backend) → láminas → tanda 4 → tanda 5 → revisión.

## Revisores
alcance, dinero, pagos, fiscal, datos, seguridad, caja, pruebas, diseñador.

## Contrato de las correcciones de F4
Pedido (`revisar` y `pasar`):
- `anuladas`: pasa a ser una lista `[{clave, hora, total_centavos}]`, hasta 1000. Vale un pedido con `ventas: []` si hay anuladas.
- Por venta: `ningun_cobro: true` si quien pasa eligió «Ninguno de estos» (`cobro_recibido_id` va en `null`), y
  `receptor: {doc_tipo, doc_nro, condicion_iva} | null` (los mismos valores que la caja: 96 DNI, 80 CUIT, 86 CUIL; sin guiones).

Respuesta de `revisar`, por venta: `cobro_seguro_id` (el cobro con que se uniría sola mirando solo la base, o `null`; el celular
descuenta además los que se pelean dos ventas del lote), `falta_receptor` y `rubro_no_habilitado`. `falta_receptor` se calcula con
el receptor que venga en el pedido. Un receptor mal escrito sale como `receptor_motivo` y no rechaza la venta al revisar; al pasar sí.

Respuesta de `pasar`: `anuladas_registradas: [clave]`, las que ya están en la auditoría, sean nuevas o de un intento anterior.
Solo esas se borran del celular.
