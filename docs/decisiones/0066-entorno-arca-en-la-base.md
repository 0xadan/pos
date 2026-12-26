# 0066 — Entorno de ARCA guardado en la base

- Estado: aceptada (2026-12-15, Dueño delegado)
- Tarea: T-PC6-16
- Requisitos: RF-09, RF-10, RF-11, RF-74, RN-02, RN-16; ADR 0037, 0038, 0039, 0045, 0049

## Contexto
`POS_ARCA` elige a qué ARCA habla el POS: `homologacion`, `produccion` o `falso`. Nada en la base registra con qué modo se emitieron sus comprobantes. El tope anual suma por CUIT sin mirar el punto de venta (RF-11, RN-02), así que un CAE de homologación cuenta como facturado en producción. El ADR 0049 dejó eso como riesgo abierto y el runbook de producción lo cubría con un chequeo a mano (`SELECT COUNT(*) FROM comprobante_fiscal`). Una persona puede olvidar el chequeo o hacerlo sobre la base equivocada.

Hace falta que la base recuerde su entorno y que el arranque lo compare con `POS_ARCA`. No se cambia el comportamiento de emisión ni la transacción de la venta.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Columna de entorno en cada `comprobante_fiscal` | Cada CAE dice con qué ARCA salió | Edita el esquema de una tabla de registro; las filas viejas no tienen valor; no cubre eventos pendientes sin comprobante todavía |
| B. Solo el chequeo a mano del runbook | Sin código nuevo | Depende de que alguien lo haga; no frena nada al arrancar |
| C. Tabla de una fila con el entorno, que se fija al arrancar mientras la base es virgen y se compara con `POS_ARCA` después | Una sola fila de configuración; no toca los comprobantes; frena antes de que el worker corra | Una base virgen puede cambiar de modo sin límite; base vieja sin registro necesita una regla aparte |
| D. Rechazar cualquier cambio de `POS_ARCA` sobre una base con datos, sin registro | Simple | Una base nueva no puede arrancar con otro modo aunque nunca haya emitido nada |

## Decisión
Opción C.

1. **Tabla `entorno_arca`** (migración `0048`): una sola fila (`id = 1`), con `entorno` (`homologacion`, `produccion` o `falso`) y `actualizado_en` (UTC). Es configuración que se fija sola, no tabla de registro. La migración no toca `comprobante_fiscal` ni `outbox`.
2. **Base virgen** (regla ampliada en la ronda 1 de revisión de T-PC6-16). Una base es virgen si no tiene ninguna de estas cosas:
   - filas en `comprobante_fiscal`;
   - eventos de `outbox` no `PROCESADO` de `VentaConfirmada`, `VentaFacturacionPedida`, `CobroCCFacturacionPedida`, `CobroRecibidoFacturacionPedida` o `ComprobanteEmisionPedida`. `VentaConfirmada` cuenta entero, con o sin `politica`, porque el repartidor publica `VentaFacturacionPedida` al procesarlo;
   - `cobro_recibido` en `Recibido` o `ARevisar` (ADR 0047, 0033);
   - `intento_cobro` abierto (`Creado`, `EsperandoPago` o `Timeout`).
3. **Regla al arrancar** (función pura `DecidirEntornoARCA`, con el `guardado` que hay en la base, si es virgen y el `actual` de `POS_ARCA`):
   - virgen: arranca y registra `actual` si difiere (cualquier modo, guardado o no);
   - no virgen y `guardado = actual`: arranca sin escribir;
   - no virgen, `guardado` vacío (base vieja) y `actual = produccion`: **no arranca**;
   - no virgen, `guardado` vacío y `actual` `homologacion` o `falso`: arranca y registra `actual`;
   - no virgen y `guardado ≠ actual`: **no arranca**.
4. **Mientras la base es virgen**, cada arranque fija el `POS_ARCA` vigente y se puede cambiar libremente. `POS_ARCA` no cambia durante la vida del proceso, así que el valor guardado es el del arranque que emitió (o dejó pendiente) el primer comprobante.
5. **Coincidencia exacta**: `homologacion` y `falso` no se toleran entre sí. Un CAE de `falso` mezclado con uno de homologación tampoco sirve.
6. **Base vieja** (sin registro, con datos): en `produccion` **no arranca y no tiene salida**; hoy no hay bases de producción, así que no se pierde nada. En `homologacion` o `falso` arranca y adopta ese modo, aunque sus comprobantes fueran del otro. Es inocuo: esa base nunca llega a producción. El mensaje «de una versión anterior» asume que no hay bases viejas en producción; si alguna aparece, hay que revisar esta regla.
7. **Dónde corre**: en el arranque, después de abrir y migrar la base y antes del outbox, de los workers y del puerto. Si no arranca, el registro dice `no arranca` con el motivo y el paso del runbook. Todo es una transacción de escritura: ante un error no escribe nada. No consulta ARCA y no toca la emisión ni la transacción de la venta. Desde la auditoría 2026-12-25 (M173), `scripts/instalar.sh` corre la misma regla antes de cambiar el modo (`pos-server revisar-modo-arca`, solo lectura, también con el servicio prendido): si el arranque la rechazaría, corta sin tocar la unidad. El arranque sigue siendo la última red.
8. **Restauración de backup** (RF-74) y vuelta atrás: el backup trae su propio registro, y el chequeo corre en el próximo arranque. Desde la auditoría 2026-12-25 (I37) corre además antes de instalar la copia, sobre la copia ya descifrada: si es de otro modo no se toca nada y se avisa. `scripts/restaurar.sh` le pasa al comando el `POS_ARCA` de `pos.service` y el aviso trae el comando para cambiarlo (nunca para sacar de producción una PC). «Recuperar una copia» de la pantalla ya lo hacía (ADR 0087). `restaurar-backup` corrido a mano sin `POS_ARCA` no conoce el modo del servicio: ahí sigue mandando el arranque.
9. **Mensajes** en rioplatense, con el motivo y lo que hay que hacer: uno para «comprobantes de prueba y producción», otro para «comprobantes de producción con otro POS_ARCA» y otro para «homologación ↔ falso».

## Límites (aceptados)
- **Datos de prueba sin rastro fiscal no frenan.** Las ventas en efectivo o fiado de prueba que no se facturaron, y los cobros recibidos de prueba marcados «No es venta» (`NoEsVenta`, que se pueden reabrir a `ARevisar`), no son comprobantes, eventos ni cobros pendientes. En producción se podrían facturar a mano con `C`, `Alt+W` o «Facturar». Por eso el runbook sigue pidiendo una instalación nueva. Ampliar el freno a esos datos es alcance nuevo (ver `docs/ideas.md`).
- **Una base de producción virgen arrancada en `falso`** registra `falso`. Si después factura algo, queda atada a `falso` y no pasa a producción. Es lo que se quiere: en el local `falso` no sirve.
- **No mira el CUIT ni el punto de venta.** La regla es por base y por modo.

## Consecuencias
- Cierra el riesgo abierto del ADR 0049 (ver nota al pie de ese ADR).
- Sin estados nuevos, sin dependencias nuevas, sin pantalla, sin API ni WebSocket.
- `pos-server homologacion` no cambia: usa su base propia y no abre la del local.
- `docs/runbooks/produccion-arca.md`, paso 1: el arranque frena solo; los dos `SELECT` quedan como chequeo previo.
- `CLAUDE.md`: una oración en el bullet de ARCA/WSAA sobre la comparación con `entorno_arca`.
- Estado del código: la regla de la sección 2 completa (comprobantes, cinco eventos de facturación, cobros recibidos pendientes e `intento_cobro` abierto) está implementada desde la ronda 1 de revisión de T-PC6-16 (commit `fcca652`).

## Cómo se revierte
Quitar la llamada a `verificarEntornoARCA` en `run()` (`backend/cmd/server/arca.go`). La tabla queda vacía y no afecta a nada. Quitar la oración de `CLAUDE.md` y regenerar los adaptadores. Borrar la tabla exige una migración nueva que la elimine: las migraciones aplicadas no se editan.
