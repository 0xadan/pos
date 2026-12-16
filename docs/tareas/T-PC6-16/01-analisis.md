# T-PC6-16 — Análisis

## En alcance (backend)
- **RF-09, RF-10, RF-11** (PC-3, ya cerrados): esta tarea no cambia su comportamiento; cierra el riesgo abierto del ADR 0049 (comprobantes de homologación contados en el tope de producción, RN-02).
- La base **recuerda el entorno de ARCA** (`POS_ARCA`: `homologacion`, `produccion`, `falso`) con el que se emitieron sus comprobantes, en una tabla nueva (migración nueva). No se edita ninguna fila de `comprobante_fiscal` (solo agregado).
- **Al arrancar** el servidor (después de abrir y migrar la base, antes de workers y del puerto), si el entorno guardado no coincide con `POS_ARCA`, **no arranca** y el registro dice qué hacer.
- `docs/runbooks/produccion-arca.md`, paso 1: al día con el chequeo automático.

## Criterio *Acepta* → casos
| # | Caso | Resultado |
| :--- | :--- | :--- |
| A1 | Base con comprobantes emitidos en `homologacion` o `falso`, arranque con `produccion` | No arranca; mensaje con qué hacer (paso 1 del runbook) |
| A2 | Base sin comprobantes ni eventos de facturación pendientes, en `produccion` (o cualquier modo) | Arranca |
| A3 | Base con eventos de facturación sin procesar (`VentaFacturacionPedida`, `CobroCCFacturacionPedida`, `CobroRecibidoFacturacionPedida`, `ComprobanteEmisionPedida`) de `homologacion`/`falso`, en `produccion` | No arranca |
| A4 | Base de `produccion` con comprobantes, en `homologacion` (o `falso`) | No arranca |
| A5 | Runbook, paso 1 | Explica el freno automático; los dos `SELECT` quedan como chequeo previo |

## Escenarios Gherkin / CP
- No hay escenario `@PC-6` ni CP que nombre esta regla (es un riesgo de ADR 0049). Las pruebas citan RF-09/RF-10/RF-11 y `T-PC6-16`.

## Pantalla diferida
- Ninguna: no hay pantalla ni API nueva. No va entrada en `FRONTEND-PENDIENTE.md` (se anota «sin pantalla»).

## Reglas de CLAUDE.md que aplican
- Migraciones numeradas, solo hacia adelante; tablas de registro de solo agregado (no se tocan).
- Fechas en UTC. Mensajes en rioplatense, sin jerga. Logs sin secretos.
- Pruebas: nunca ARCA real (`POS_ARCA` real solo como texto; las pruebas de `cmd/server` con transporte solo-loopback, ADR 0049).

## Huecos y decisión (Dueño delegado, la más conservadora)
1. **¿Cuándo se fija el entorno?** El maestro no lo dice. Decisión: mientras la base esté **virgen** (sin `comprobante_fiscal` y sin eventos de facturación sin procesar), cada arranque guarda el `POS_ARCA` vigente (se puede cambiar libremente). Con la base no virgen, el guardado manda. Como `POS_ARCA` no cambia durante la vida del proceso, el valor guardado es el del arranque en que se emitió el primer comprobante. No toca la transacción de la venta ni la emisión.
2. **Base vieja (de antes de la migración) con comprobantes y sin registro:** entorno desconocido. Con `produccion` no arranca (no se puede probar que sean de producción; es lo que ya exige el runbook). Con `homologacion` o `falso` arranca y adopta ese modo.
3. **`homologacion` ↔ `falso`:** la tarea dice «no arranca si no coincide»: se aplica igual (coincidencia exacta). Un CAE falso mezclado con uno de homologación tampoco sirve.
4. **Base restaurada de un backup** (RF-74): trae su propio registro; el chequeo corre en el próximo arranque.
5. El subcomando `pos-server homologacion` usa su base propia y no cambia.

## Fuera de alcance
- Columna de entorno por comprobante (idea de ADR 0049): no hace falta con la regla de arriba.
- Instalador que fija `POS_ARCA` (T-PC6-17).
