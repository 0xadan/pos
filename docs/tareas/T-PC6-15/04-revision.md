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
