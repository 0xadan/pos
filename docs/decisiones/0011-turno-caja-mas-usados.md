# 0011 — Turno de caja (apertura) y Más usados fijo al abrir

- Estado: aceptada (2026-12-02)
- Tarea: T-PC1-09
- Requisitos: RF-20 (parte apertura), RF-63 (parte cálculo), RF-28, RF-59, RN-21, RF-46, RNF-03, RNF-04, RNF-07, RNF-08, RNF-12, RNF-15, documento maestro 7.2 (`CAJA_TURNO`), 10.5 (`mas_usados`), criterios *Acepta* A1 a A3 de T-PC1-09

## Contexto
T-PC1-09 abre el turno de caja. El documento maestro da la tabla `CAJA_TURNO` y las reglas, pero no dice:
1. Dónde se guarda la lista de Más usados que se calcula al abrir, si no tiene tabla en 7.2.
2. Cómo se garantiza un solo turno abierto y que una apertura concurrente no pise a la otra.
3. Qué columnas quedan vacías hasta el cierre, y de dónde sale `created_at`.
4. Cómo se conectan las ventas (todavía no existen en el esquema) sin romper el cálculo de hoy.
5. Qué rutas y qué acción de auditoría usa la apertura.

Este ADR fija esas decisiones. Lo que el Dueño aprobó en la Parada 1 y el cambio al documento maestro van en la propuesta 0003.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Columna `mas_usados` (JSON) en `caja_turno` | Una sola tabla | Una lista dentro de una celda: no se puede validar con FK ni traer el nombre vigente por producto; cambia el registro de turno |
| B. Tabla auxiliar `caja_turno_mas_usado (turno_id, posicion, producto_id)` solo agregado | FK a producto; snapshot exacto por turno; se trae el nombre y el precio de hoy al leerla | Una tabla más (7.2 no la lista) |
| C. Recalcular Más usados en cada consulta | Sin tabla nueva | Viola "se recalcula solo al abrir" (A3); el resultado cambia con las ventas |

## Decisión
1. **Más usados fijo (opción B).** Tabla `caja_turno_mas_usado (turno_id, posicion, producto_id, created_at)` `STRICT, WITHOUT ROWID`, `PRIMARY KEY (turno_id, posicion)`, `UNIQUE (turno_id, producto_id)`, FKs a `caja_turno` y `producto`. Se escribe en la misma transacción de la apertura y no se actualiza ni se borra. Guarda solo el producto: nombre, tipo y precio se leen del catálogo vigente al mostrarla.
   - **`WITHOUT ROWID`:** sin rowid, un `REPLACE` no puede esquivar el trigger `caja_turno_mas_usado_sin_reemplazo` apuntando a la fila por rowid. Con rowid lo esquivaba.
   - El trigger `BEFORE INSERT` frena también un choque por `(turno_id, posicion)` o `(turno_id, producto_id)`, así que un `REPLACE` no borra filas en silencio.
2. **Ranking y elegibles** (confirmados por el Dueño): ranking por cantidad de tickets distintos donde aparece el producto, `COUNT(DISTINCT venta_id)`; desempate por venta más reciente y luego `producto_id`. Elegibles: activos `PRECIO_LIBRE`, `PESABLE` y `NORMAL` sin filas en `codigo_barra` (opción C). Relleno hasta `mas_usados.cantidad` (16): genéricos por `codigo_generico` y después pesables por `plu`, sin repetir. El dominio vuelve a filtrar lo que el adaptador ya prefiltró en SQL.
3. **Ventana móvil** `[apertura − dias×24 h, apertura)` con `dias` de `mas_usados` (7, es decir 168 h), en UTC. Se toma desde el reloj del turno, no desde la hora de cada consulta.
4. **Un solo turno abierto, en dos capas.**
   - Índice único parcial `caja_turno_un_abierto (estado) WHERE estado = 'ABIERTO'` (respaldo).
   - Trigger `caja_turno_sin_reemplazo BEFORE INSERT`: frena un `id` repetido **y** un segundo `ABIERTO` con el `RAISE(ABORT, 'caja_turno: ya hay un turno ABIERTO')`. El mensaje es la constante `msgYaHayAbierto` del adaptador `sqlite`, que lo traduce a `dominio.ErrTurnoAbierto` (409 `turno_abierto`). Así un choque nunca llega como 500.
   - El trigger no depende de `recursive_triggers`. La conexión de la app lo tiene en `ON` (`shared/db/base.go`), pero sin él un `INSERT OR REPLACE` con id nuevo borraba el turno abierto al chocar con el índice. La prueba `TestEsquema_ReemplazoBloqueadoSinRecursiveTriggers` corre con la conexión sin `recursive_triggers`.
   - La apertura corre en `EnTransaccion` con `_txlock=immediate` (escritura con bloqueo al empezar).
5. **Columnas de cierre en `NULL` mientras está `ABIERTO`.** `esperado_efectivo_centavos`, `contado_efectivo_centavos`, `diferencia_centavos` y `cierre` quedan nulos. `CHECK`: `ABIERTO` ⇒ las cuatro nulas; `CERRADO` ⇒ `cierre` no nulo; `contado` y `diferencia` nulos o no nulos juntos. Las calcula el cierre (RN-22, T-PC1-18). Triggers: `CERRADO` es final; las columnas de apertura (`usuario_id`, `dispositivo_id`, `fondo_fijo_centavos`, `apertura`, `created_at`) no cambian.
6. **`created_at` = `apertura`.** Columna extra fuera de 7.2, pedida por el plan de la tarea. Es el mismo instante que `apertura` (hora del reloj en UTC, truncada a milisegundos); no es una fecha distinta.
7. **Lectura compuesta: `db.Base.EnLectura(ctx, fn)`** (`shared/db/transaccion.go`). Corre `fn` en una transacción del pool de lectura, con rollback siempre. `MasUsados` lee turno y lista en la misma instantánea de WAL, así un cierre más una apertura en el medio no mezclan dos turnos. Queda disponible para otras lecturas compuestas (T-PC1-18).
8. **Puerto `VentasRecientes`** (`servicio/servicio.go`):
   ```go
   type VentasRecientes interface {
       Listar(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) ([]dominio.VentaProducto, error)
   }
   ```
   - **Contrato:** una fila por línea de venta con su fecha, en `[desde, hasta)`, sin agrupar. El conteo de tickets distintos y el desempate son del dominio.
   - **`SinVentas{}`** (`adaptadores/sqlite/ventas.go`) devuelve `nil, nil`. `cmd/server` lo cablea mientras no exista `item_venta`.
   - **Control:** `TestVentasRecientes_PendienteT_PC1_10` falla si aparece la tabla `item_venta` y sigue cableado `SinVentas`. Obliga a conectar la consulta real en T-PC1-10 (con sus filtros: ventas `Confirmada`/`DevueltaParcial`; ítems `PRODUCTO`/`GENERICO`/`PESABLE` no devueltos por completo; sin `AJUSTE`/`SENA`/`ENVASE`).
   - El adaptador `falso` (`adaptadores/falso/ventas.go`) implementa el mismo contrato con `[desde, hasta)` para las pruebas.
9. **Actor y PIN.** El dispositivo sale de `sesion.DispositivoDe(ctx)`; si falta, error interno (500), no 4xx. El usuario es el Dueño activo con PIN; si no lo hay, `409 falta_dueno`. **Sin PIN del Dueño para la apertura** (decisión tomada en la Parada 1; ver propuesta 0003 para la fila de RN-21).
10. **Rutas** (`adaptadores/http/rutas.go`), con `ProtegerOrigen` y `sesion.Exigir`:
    - `GET /api/caja/turno` → `{"turno": null | {…}}`.
    - `POST /api/caja/turno/apertura` `{"fondo_fijo_centavos": N}` → `201 {"turno": …}`. El campo es obligatorio: JSON roto, vacío, `null`, `{}`, texto, decimales, exponentes, campos desconocidos y cuerpos por encima de `servidor.MaxCuerpo` dan `400 datos_invalidos` con el mismo mensaje.
    - `GET /api/caja/turno/mas-usados` → `{"turno_id", "productos": […]}`; `409 sin_turno` si no hay turno.
    - Fechas en `2006-01-02T15:04:05.000Z`.
11. **Acción de auditoría `TURNO_ABIERTO`** (`servicio.AccionTurnoAbierto`, `servicio.Acciones()` registrada en `cmd/server/inicio.go`). Entidad `caja_turno`, `entidad_id` = id del turno, usuario Dueño, dispositivo de la sesión, `autorizado_por` nulo, `detalle_json` `{"fondo_fijo_centavos": n, "mas_usados": k}`. Se escribe en la misma transacción que el turno y el snapshot: si falla la auditoría, no queda turno.
12. **Orden de `AbrirTurno`:** dispositivo → Dueño con PIN → validar fondo (0 a 10.000.000.000 centavos) → sin turno abierto → insertar turno → candidatos y ventas → snapshot → auditoría. Si el fondo es inválido o ya hay turno, `VentasRecientes` no se llama.
13. **Configuración.** `mas_usados.cantidad` y `mas_usados.dias` vienen de `shared/flags`; si son `≤ 0`, `Nuevo` falla y el servidor no arranca (el mensaje nombra `mas_usados`).

## Consecuencias
- La lista de Más usados queda fijada al abrir y se recalcula solo en la siguiente apertura. Antes de T-PC1-10 sale solo con genéricos y pesables (`SinVentas`).
- El cierre (T-PC1-18) escribe las cuatro columnas de cierre y pasa el turno a `CERRADO`; la tabla no admite otra cosa.
- T-PC1-10 tiene que conectar el `VentasRecientes` real y rechazar ventas sin turno con `ExigirTurnoAbierto`.
- Cambios en `CLAUDE.md`: ninguno. Las versiones del stack no cambian, las reglas de dinero, fechas, idempotencia y secretos siguen igual.
- Las tablas nuevas son de solo agregado: no se borran ni se reemplazan (CLAUDE.md, RN-21).

## Cómo se revierte
Las migraciones son solo hacia adelante (CLAUDE.md). La vuelta atrás de una actualización restaura el backup previo (RF-74); no se edita la `0005` ni se borran filas de `caja_turno` ni de `caja_turno_mas_usado`. Un cambio de esta decisión (por ejemplo, guardar Más usados de otra forma) va en un ADR nuevo que reemplace este y en una migración `0006`.
