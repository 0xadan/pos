# Revisión — T-PC6-15

Revisores: alcance, datos, pagos, dinero, fiscal, pruebas

## Ronda 1 (sobre 1c14dd1): 0 bloqueantes, 0 importantes
| # | Sev. | Revisor | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- | :--- |
| 1 | MENOR (tratado como corrección: dato fiscal) | fiscal | Sin tope (valor 0), el primer cobro sin receptor y un reintento con DNI daba 200 y el DNI se perdía (RN-09, ADR 0041) | Corregido: da `clave_repetida` si hay comprobante. Prueba `TestCobroCC_ReceptorAgregadoSinTope` |
| 2 | MENOR | alcance, dinero | La clave solo admite ASCII visible y el contrato no lo decía | Corregido en plan y ADR 0062 |
| 3 | MENOR | alcance | Faltaba una línea en blanco en `FRONTEND-PENDIENTE.md` | Corregido |
| 4 | MENOR | pruebas | `EsMismoCobroCC` sin prueba de tabla | Corregido: `TestEsMismoCobroCC` |
| 5 | MENOR | pruebas | `facturable` sin valor exacto en las pruebas | Corregido |
| 6 | MENOR | pagos, datos, dinero | El documento del receptor se compara sin normalizar | Sin cambio: se guarda tal como llega, así que un reintento igual coincide |
| 7 | MENOR | dinero | Un reintento digital con `efectivo_recibido` da `clave_repetida` y no `datos_invalidos` | Sin cambio: no mueve plata |
| 8 | Duda | datos | ¿El PIN correcto deja auditoría en cada reintento? | No: `RequierePIN` solo audita rechazos |

Mutaciones (revisor-pruebas): 6, 0 vivas. No mutó la migración; `pago_clave_solicitud_test.go` prueba el trigger y, con el trigger afuera, el índice único.

Fuera de la tarea: `motores_test.py` fallaba dentro de un carril también en `605c659`. Se le dio un `TMPDIR` propio a la prueba; el freno no se tocó.

## Ronda 2 (sobre 574fc71): 0 bloqueantes, 0 importantes
- fiscal: el arreglo del hallazgo 1 cierra el caso y no toca el reintento idéntico; la prueba falla si se revierte. Menor: `sinTope` usa la configuración del momento del reintento (el tope no cambia con el proceso en marcha): sin cambio.

Revisores: alcance, datos, pagos, dinero, fiscal, pruebas

## Pantalla (modo frontend, 2026-12-18)
Revisores: alcance, caja, pagos, seguridad, pruebas

Ronda 1 (sobre cd586c04): 0 bloqueantes, 1 importante.
| # | Sev. | Revisor | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- | :--- |
| 1 | IMPORTANTE | pruebas | Mutación viva: borrar el pendiente ante 429 o `pin_*` al revisar no la mataba ninguna prueba | Corregido: 3 pruebas (`429`, `pin_requerido`, `pin_incorrecto` al revisar dejan «incierto» con el pendiente) |
| 2 | MENOR | alcance | `FRONTEND-PENDIENTE.md` seguía con la condición de cierre abierta y sin el riesgo del Cierre Z | Corregido |
| 3 | MENOR | caja | La ficha no ignoraba el Enter de una ráfaga del lector (RN-15) | Corregido: `esDeRafaga` en `ModalCobroCuenta` |
| 4 | MENOR | pagos, alcance | `clasificarError` ignoraba `primerEnvio`; una validación local tras un incierto borraba la clave | Corregido: tras un incierto sigue incierto |
| 5 | MENOR | pagos, seguridad | Clave en memoria no atada al cliente; ✕ en «Revisando»; pendiente sin vencimiento; sin tope de largo en `nombre`/`nota` | Sin cambio: sin duplicado posible (el servidor no vio esa clave o es idempotente); anotado |
| 6 | MENOR | alcance | e2e de `onCobrado` roto y de rechazo + recarga solo en Vitest | Sin cambio: cubierto en Vitest |

La e2e entera encontró un error real que ningún revisor vio: con un Cajero y medio digital, la ventanita del PIN no recibía el Enter porque el modal seguía «cobrando» y la caja frenaba el teclado. Corregido (`enviandoRed`, con 2 pruebas) y `operador-cajero` quedó en verde.

Mutaciones (revisor-pruebas): 6, 1 viva (la del hallazgo 1, ya cubierta).

Revisores: alcance, caja, pagos, seguridad, pruebas
