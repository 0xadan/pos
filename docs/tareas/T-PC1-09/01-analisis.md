# Análisis — T-PC1-09 Turno de caja: apertura

## Tarea (del plan)
> `CAJA_TURNO`, fondo fijo con `F`, no se vende sin turno abierto, recálculo de Más usados al abrir (`RF-20` parte apertura, `RF-63` parte cálculo).
>
> *Acepta:* sin turno la caja ofrece `F`; la apertura queda auditada; Más usados se recalcula solo al abrir.

Marcas: ninguna.

Precondiciones verificadas: `T-PC1-01` a `T-PC1-08` tildadas (`T-PC1-08` cerrada con ADR 0001 y ADR 0010).

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| **RF-20** | Apertura (fondo fijo), movimientos, pago a proveedores, arqueo ciego y cierre discriminado por medio y cuenta. No se puede vender sin turno abierto (la caja ofrece `F`). Tickets en espera sobreviven al Cierre Z. | **Solo parte apertura y guarda:** entidad/tabla `CAJA_TURNO`, abrir turno con fondo fijo (`F` en pantalla + API), consultar turno abierto, impedir ventas sin turno abierto (en pantalla de caja y contrato backend para `pos`). Movimientos y cierres quedan para `T-PC1-18`. |
| **RF-63** | Panel lateral derecho con pestañas: **Más usados** (16 productos de los últimos 7 días, recalculado solo al abrir la caja; si hay menos de 16 con ventas, se completa con genéricos y luego pesables por PLU) y pestañas por categoría; recuadro gramos ↔ importe; `Alt+1`…`Alt+5`. | **Solo parte cálculo y persistencia al abrir:** calcular los `mas_usados.cantidad` (16) productos de los últimos `mas_usados.dias` (7) días al abrir el turno, completar hasta 16 con `PRECIO_LIBRE` (genéricos) y luego `PESABLE` por PLU, guardar/fijar el resultado para el turno abierto (sin recalcular durante el turno) y exponerlo por API. El panel lateral visual, pestañas y recuadro de pesable son de `T-PC1-12`. |
| **RF-28** | Genéricos `01`–`09` y referencia a que la pestaña **Más usados** es la de `RF-63`. | Solo consistencia con el completado con genéricos en `RF-63`. |
| **RF-35** / **7.2 nota** | Señas y envases retornables (`SENA` / `ENVASE`) no afectan estadísticas de venta ni ranking. | Excluir ítems `SENA`, `ENVASE` y `AJUSTE` del cálculo de Más usados si ya se consulta `ITEM_VENTA`. |
| **RF-46** | Registro de auditoría de acciones sensibles desde `PC-1`. | Auditar la apertura de caja en `LOG_AUDITORIA` en la misma transacción. |
| **RF-59** | Genéricos iniciales `01`–`06` (`07`–`09` libres). | Ya sembrados en `0002_catalogo.sql`; actúan como base de completado de Más usados cuando hay menos de 16 productos vendidos. |
| **RF-61** | Migración opcional desde StarPOS con historial de ventas que alimenta Más usados. | Solo compatibilidad: que el cálculo de Más usados tome las ventas de `VENTA`/`ITEM_VENTA` dentro de la ventana temporal configurada (la migración desde PostgreSQL es `T-PC1-27`). |
| **RN-21** | Acciones sensibles registradas en `LOG_AUDITORIA` con usuario, autorizante, dispositivo y detalle; algunas piden PIN del Dueño. | La apertura queda auditada (exigido por *Acepta* de `T-PC1-09`), aunque la tabla de `RN-21` omitió listarla explícitamente (ver Hueco #3). Sin PIN recomendado, como `X`/`Z`/`R`/`Alt+I`/`Y`. |
| **RN-22** | Efectivo esperado en el arqueo = fondo fijo + ventas efectivo − ... | El turno abierto inicializa su base de efectivo esperado con `fondo_fijo_centavos`. |
| **Sección 5** | Atajo `F` ("Fondo fijo (apertura)"), `Esc` / `Alt+V` ("Volver a ventas / cancelar modal"). | Atajo `F` cuando la caja está sin turno abierto, y `Esc` para cancelar el modal de fondo fijo. (`config/atajos.json`, modos formales y detector de lector llegan en `T-PC1-11`). |
| **Sección 7.2** | `CAJA_TURNO`, `VENTA`, `ITEM_VENTA` (no `VENTA_ITEM`), `LOG_AUDITORIA`, `USUARIO`, `DISPOSITIVO`. | Esquema `CAJA_TURNO` (`id`, `usuario_id`, `dispositivo_id`, `estado`, `fondo_fijo_centavos`, `esperado_efectivo_centavos`, `contado_efectivo_centavos`, `diferencia_centavos`, `apertura`, `cierre`). Persistencia de Más usados (no tiene tabla en 7.2) y definición de lectura sobre `VENTA`/`ITEM_VENTA` (ver Hueco #7 y #8). |
| **Sección 10.1** | Módulo `contabilidad` ("Turnos, arqueo, retiros, fiado, mermas, analítica"). | Implementación hexagonal en `backend/internal/contabilidad`. |
| **Sección 10.5** | `config/features.json` → `"mas_usados": { "cantidad": 16, "dias": 7 }`. | Leer `features.MasUsados.Cantidad` y `features.MasUsados.Dias` ya cargados en `shared/flags` (no hardcodear 16 ni 7). |
| **Sección 11** | Pantallas "Caja" y "Caja: apertura, movimientos y cierres". | Vista inicial de caja sin turno ofreciendo `F` + modal de fondo fijo + vista de turno abierto mínima hasta `T-PC1-10`. |
| **RNF-01, RNF-03, RNF-04, RNF-07, RNF-08, RNF-10, RNF-12, RNF-14, RNF-15, RNF-16** | Rendimiento (< 10 ms SQLite), offline, 127.0.0.1 + sesión por dispositivo, 10 módulos, hexagonal, flags, dinero en centavos `INTEGER`, SQLite WAL + `FULL`, UTC en base / Buenos Aires al mostrar, captura de teclas. | Aplican en todo el flujo de apertura y consulta de Más usados. |

### Escenarios de la etapa en curso
- No hay ningún escenario Gherkin `@PC-1` en `docs/analisis-funcional.md` dedicado exclusivamente a la apertura de caja, el bloqueo por falta de turno o el cálculo de Más usados.
- Escenarios `@PC-1` relacionados indirectamente (requieren el turno abierto que deja esta tarea, pero se implementan en tareas posteriores):
  - `@PC-1` `HU-18` "Ingreso de valores" (`Dado un turno abierto con fondo fijo $20.000`) → `T-PC1-18`.
  - `@PC-1` `HU-01` / `HU-02` / `HU-04` (caja abierta para vender) → `T-PC1-10`, `T-PC1-12`, `T-PC1-16`.

### Casos de prueba del criterio *Acepta*
No hay ningún `CP-XX` específico en la sección 8.1 para apertura de turno o cálculo de Más usados; se cubren:
- Criterio *Acepta* propio de `T-PC1-09`:
  1. Sin turno abierto, la caja ofrece `F` y no permite vender.
  2. Al abrir con `F` y fondo fijo, crea `CAJA_TURNO` en estado `ABIERTO` y registra la entrada correspondiente en `LOG_AUDITORIA` en la misma transacción.
  3. Más usados se recalcula solo al abrir el turno (toma los últimos `dias` días, completa hasta `cantidad` con genéricos y luego pesables por PLU, y nuevas ventas durante el turno abierto no alteran la lista hasta la próxima apertura).
- Relacionados indirectamente:
  - `CP-46` ("Atajos capturados"): la tecla `F` ya fue verificada en `T-PC1-08`; aquí recibe su acción de caja.
  - `CP-01`, `CP-02`, `CP-15`: usan como precondición "Caja abierta" / "Turno abierto" (se ejecutan en `T-PC1-10` y `T-PC1-18`).

### Reglas de `CLAUDE.md` que aplican
- **Dinero en centavos `int64`**: `fondo_fijo_centavos` y `esperado_efectivo_centavos` como `dinero.Centavos` (`INTEGER` en SQLite); prohibido usar `float` para importes (también en el parseo de input del frontend, sin `parseFloat * 100`).
- **Arquitectura hexagonal**: dominio en `backend/internal/contabilidad/dominio` sin importar infraestructura ni adaptadores; puertos en `servicio`; adaptadores `sqlite` y `http`; cableado en `backend/cmd/server`.
- **API completa**: toda función disponible en la PC expuesta por API JSON (reutilizable en `AND-1`), protegida por `ProtegerOrigen` y `sesion.Exigir` (el `dispositivo_id` sale de `sesion.DispositivoDe(ctx)`).
- **Solo agregado y migraciones**: migración SQL nueva `0005_*.sql` sin editar `0001`–`0004`; `CAJA_TURNO` y `LOG_AUDITORIA` protegidas con triggers contra borrado y reemplazo; fechas en UTC (`2006-01-02T15:04:05.000Z`).
- **Auditoría `RN-21`**: apertura en `LOG_AUDITORIA` con usuario, dispositivo y detalle; acción registrada en `cmd/server/inicio.go`.
- **Offline primero (`RNF-03`)**: apertura y consulta sin red ni recursos externos.
- **Pruebas y trazabilidad**: pruebas de tabla Go con `reloj.Falso`, integración con SQLite temporal, Vitest y Playwright (porque toca la caja), todas citando `// RF-20`, `// RF-63`, `// RN-21`, `// RN-22`.

## Fuera de alcance (y quién lo hace)
- Retiro `R`, ingreso `Alt+I`, pago a proveedores `Y`, arqueo ciego `F2`, Cierre `X` y Cierre `Z`, reimpresión de cierres `F6`, tickets internos de `11.1`, paso de tickets en espera al turno siguiente (`RF-20` parte movimientos y cierres, `RF-50`, `RF-69`, `CP-15`, `CP-45`) → **`T-PC1-18`**.
- Ticket en curso, escaneo, orden de búsqueda de códigos `RN-20`, multiplicador `N*`, agrupación `RF-60`, contador `RF-68`, `Supr`, `↑`/`↓`, "Crear producto ahora" `RF-01` (`CP-01`, `CP-02`) → **`T-PC1-10`**.
- Modos formales Escaneo / Búsqueda / Modal con indicador, `config/atajos.json`, ayuda `H` con teclas futuras deshabilitadas, detección de lector por ráfaga y reglas `RN-15` (`CP-25`, `CP-37`, `CP-38`) → **`T-PC1-11`**.
- Panel lateral derecho visual con botones (nombre, precio/kg, precio/100 g, PLU, foto), pestañas por categoría, `Alt+1`…`Alt+5`, recuadro de pesable gramos ↔ importe y genéricos `01`–`09` (`RF-63` parte UI, `HU-02`, `CP-40`) → **`T-PC1-12`**.
- Devoluciones, anulaciones y líneas `AJUSTE`/`SENA`/`ENVASE` (`RF-33`, `RF-35`) → **`T-PC1-19`**.
- Impresión en Epson TM-T20 (la apertura no imprime ticket en `11.1`) → **`T-PC1-17`**.
- Migración de ventas históricas de StarPOS para alimentar Más usados (`RF-61`) → **`T-PC1-27`**.
- Recordatorio de recategorización al abrir la caja (`HU-21` `@PC-3`) → **`T-PC3-09`**.
- Usuarios Cajero, cambio de operador `U` y avisos de salud/backup al abrir la caja (`RF-26`, `RF-32`, `RF-75`, `HU-19` `@PC-4`) → **`T-PC4-02`**, **`T-PC4-04`**.

## Dependencias
- **Tareas previas y estado actual del repositorio:**
  - `T-PC1-01` / `T-PC1-02`: `shared/config`, `shared/dinero` (`Centavos`, `MaxImporteCentavos`, `ParsearCentavos`, formatos), `shared/flags` (ya carga `features.MasUsados{Cantidad: 16, Dias: 7}` desde `config/features.json`), `shared/servidor`.
  - `T-PC1-03` / `T-PC1-04`: `0001_inicial.sql` (`usuario`, `dispositivo` con «Caja PC», `log_auditoria`), `shared/db`, `shared/reloj`, `shared/auditoria`, `shared/usuarios`.
  - `T-PC1-05` / `T-PC1-06`: `0002_catalogo.sql` (`producto` con genéricos `01`–`06` sembrados y soporte para `07`–`09` y `PESABLE` con `plu` `100`–`399`), `catalogo`.
  - `T-PC1-08`: `shared/sesion` (`Exigir`, `DispositivoDe`), `shared/tiemporeal`, `frontend/src/` (`App.svelte`, `Inicio.svelte`, `teclado/{bloqueo,instalar,teclasVerificar}.ts`, `lib/{api,ws}.ts`, `stores/{sesion,conexion,ruta}.svelte.ts`). Nota: `frontend/e2e/ayudas.ts` (`abrirEmparejada`) hoy espera el texto `'La caja llega en la próxima versión'` en `Inicio.svelte`.
  - **Lo que aún no existe en el repo:** `backend/internal/contabilidad` y `backend/internal/pos` solo tienen `doc.go`; en `backend/migrations/` (`0001`–`0004`) no existen todavía `caja_turno`, `venta` ni `item_venta` (ni ninguna tabla de más usados); no existe `config/atajos.json`.
- **Lo que deja preparado para:**
  - `T-PC1-10` (Caja I): turno abierto obligatorio para crear/operar ventas y vista de caja conectada al estado del turno.
  - `T-PC1-11` (Modos y atajos): acción `F` de apertura integrada al mapa configurable.
  - `T-PC1-12` (Panel lateral): endpoint/datos ya calculados y persistidos de los Más usados del turno abierto.
  - `T-PC1-18` (Movimientos y cierres): tabla `caja_turno`, turno abierto, `fondo_fijo_centavos` y punto de partida de `esperado_efectivo_centavos`.
  - `T-PC1-27`, `T-PC3-09`, `T-PC4-02`, `T-PC4-04`: lectura de ventas migradas y eventos/avisos al abrir caja.

## Huecos y preguntas

### 1. Preguntas bloqueantes (para el Dueño)
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | **¿Qué tipos de productos entran en los 16 de "Más usados" (`RF-63`)?** El texto dice "16 productos de los últimos 7 días" y luego "se completa con los genéricos y luego con los pesables por PLU", y describe botones con precio/kg y PLU. | a) **Todos los productos activos** (`NORMAL`, `PRECIO_LIBRE` genéricos y `PESABLE` por kilo) que tengan ventas en los últimos 7 días.<br>b) **Solo genéricos (`PRECIO_LIBRE`) y pesables (`PESABLE`)**, excluyendo `NORMAL` (los `NORMAL` se pasan por lector). | Definir con el Dueño; si `NORMAL` entra, artículos muy vendidos como gaseosas desplazarán a fiambres/verduras de los 16 botones. | **sí** |
| 2 | **¿Cómo se ordena el ranking de "Más usados" (`RF-63`)?** | a) Por **cantidad de ventas (tickets) distintas** donde apareció el producto (`COUNT(DISTINCT venta_id)`).<br>b) Por **cantidad de líneas agregadas** (`COUNT(*)`).<br>c) Por **suma de `cantidad_milesimas`** (mezcla unidades `1000` con gramos de pesables). | **a)** (`COUNT(DISTINCT venta_id)`), porque compara de forma justa cuántas veces piden un producto por unidad y uno por peso. | **sí** |

### 2. Dudas no bloqueantes y confirmaciones

#### 2.a Confirmaciones funcionales para el Dueño (Parada 1)
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 3 | **Auditoría vs PIN en la apertura (`RN-21` vs *Acepta*):** la tabla de `RN-21` no incluye "Apertura de caja (`F`)", pero el *Acepta* exige "la apertura queda auditada". | a) **Sin PIN y auditada** (igual que `R`, `Alt+I`, `Y`, `X`, `Z` en `RN-21`, y compatible con Cajero en `PC-4`).<br>b) **Con PIN del Dueño y auditada**. | **a)** (y dejar propuesta menor en `docs/propuestas/` para sumar la fila a `RN-21`). | no |
| 4 | **¿Se permite abrir turno con fondo fijo `$0` y cómo arranca el campo?** | a) Permitir `>= $0` (hasta `$100.000.000`), campo inicialmente vacío para evitar abrir con `$0` por un `Enter` accidental; acepta `,` y `.`.<br>b) Exigir `> $0`.<br>c) Campo precargado con `0`. | **a)**. | no |
| 5 | **¿Qué muestra la pantalla de caja en `T-PC1-09` (antes de `T-PC1-10`)?** | a) Sin turno: pantalla de caja bloqueada con aviso "Sin turno abierto" + botón táctil "Abrir turno (`F`)" + atajo `F`; modal de fondo fijo (`Enter` confirma, `Esc` cancela). Con turno abierto: resumen del turno (fondo fijo, apertura, operador) y aviso de que el ticket llega en la próxima versión; conservar enlaces a `#/prueba-ram` y `#/prueba-teclas`.<br>b) Abrir el modal de fondo fijo automáticamente apenas carga sin turno. | **a)** (cumple literalmente *"sin turno la caja ofrece `F`"*). | no |
| 6 | **Reglas de ventana, estados y desempate en "Más usados" (`RF-63`, `RF-35`):** | a) Ventas `Confirmada` o `DevueltaParcial` (ítems no devueltos por completo de tipo `PRODUCTO`/`GENERICO`/`PESABLE` cuyo producto sigue `activo = 1`; excluye `AJUSTE`, `SENA`, `ENVASE`, `EnCurso`, `Pausada`, `Cancelada`, `Anulada`); ventana móvil `apertura - dias*24h`; desempate por fecha más reciente e `id` ascendente; completado por `codigo_generico` ascendente y luego `plu` ascendente (si hay < 16 en total, devuelve los disponibles).<br>b) Ventana por días calendario desde `00:00` en `America/Argentina/Buenos_Aires`. | **a)** (o **b)** si se prefiere corte a medianoche local; sin diferencia material en pruebas de 7 días). | no |

#### 2.b Confirmaciones técnicas / de diseño para el arquitecto (F2)
| # | Tema | Qué debe decidir el arquitecto en `02-plan.md` | Recomendación / nota |
| :--- | :--- | :--- | :--- |
| 7 | **Esquema `VENTA` / `ITEM_VENTA` vs `T-PC1-10`** | `venta` e `item_venta` (nota: `ITEM_VENTA` en 7.2, no `VENTA_ITEM`) aún no existen en `backend/migrations/`. Definir si `0005` crea solo `caja_turno` (+ snapshot de más usados) y `contabilidad` usa un puerto de lectura de ventas con adaptador diferido/falso hasta `T-PC1-10`, o si `0005` ya crea el esquema base de `venta` e `item_venta` (difiriendo FKs de `cliente_id` a `T-PC1-15` y `oferta_id` a `PC-5`, como hizo `0002` con `producto`). | Si no se crean ahora, asegurar pruebas reales en `T-PC1-10` al conectar el adaptador SQLite y recordar que en `make dev` hasta `T-PC1-10` no habrá ventas; si se crean en `0005`, no implementar lógica ni rutas de `pos` acá. |
| 8 | **Persistencia de "Más usados" ("solo al abrir")** | El modelo 7.2 no tiene tabla para Más usados. Definir si se guarda en una tabla auxiliar ligada al turno (p. ej. `caja_turno_mas_usado (turno_id, posicion, producto_id)`) o en columna de `caja_turno`, evaluando si amerita ADR (como `0003` y `0004`). | Tabla auxiliar `caja_turno_mas_usado` con FK a `caja_turno` y `producto` permite traer nombre/precio vigente en `T-PC1-12` y preserva exactamente el snapshot fijado al abrir. |
| 9 | **Unicidad de turno abierto (`CAJA_TURNO`)** | Confirmar `UNIQUE INDEX` parcial `WHERE estado = 'ABIERTO'` (un único turno abierto en el local, compatible con `T-PC4-02` `U` que cambia operador sin abrir otro turno y con `AND-1`) + transacción `IMMEDIATE`. | Un solo turno abierto global en el local; `esperado_efectivo_centavos` inicializado igual a `fondo_fijo_centavos`. |
| 10 | **Resolución del actor en `contabilidad`** | En HTTP bajo `sesion.Exigir`, el `dispositivo_id` sale de `sesion.DispositivoDe(ctx)` y el operador en PC-1 es el Dueño (`usuario`). Definir si el servicio de apertura exige `tienePIN` (como `catalogo.actor`) o solo Dueño activo. | Mantener coherencia con `catalogo` / `usuarios` (en API emparejada siempre hay PIN; en pruebas de servicio evitar acoplamiento innecesario si la apertura no pide PIN). |
| 11 | **Compatibilidad E2E de `T-PC1-08`** | `frontend/e2e/ayudas.ts` busca el texto `'La caja llega en la próxima versión'` en `Inicio.svelte` dentro de `abrirEmparejada()`. | Coordinar en `02-plan.md` la actualización de `Inicio.svelte`/`CajaPC.svelte` y `ayudas.ts` para que `emparejar`, `conexion`, `offline`, `prueba-ram` y `teclas` sigan en verde. |
| 12 | **Contrato hexagonal en `modulos_test.go`** | Sumar `TestContabilidad_DominioSinInfraestructura` en `backend/internal/modulos_test.go` y registrar la acción de auditoría en `backend/cmd/server/inicio.go`. | Mismo patrón que `catalogo` y `compras_ia`. |

## Riesgos
- **Alcance mezclado con `T-PC1-10` o `T-PC1-12`:** adelantar endpoints de venta o el panel visual completo con pestañas/recuadro de pesable rompería la separación de tareas; debe quedar acotado a turno, bloqueo sin turno y cálculo/consulta de Más usados.
- **Romper los tests E2E de `T-PC1-08`:** cambiar `Inicio.svelte` sin actualizar `frontend/e2e/ayudas.ts` haría fallar las specs existentes.
- **Ambigüedad de `RF-63`:** si se implementa Más usados sin confirmar con el Dueño si incluye productos `NORMAL` y cómo rankea, el cálculo puede quedar al revés de lo que espera en el mostrador.
- **Cálculos con `float` en frontend:** convertir el input de fondo fijo (`$20.000` / `1500,50`) a centavos usando `Number`/`parseFloat` violaría `CLAUDE.md` ("nada de `float` para importes"); usar parseo entero por string igual que `shared/dinero/parseo.go`.
- **Concurrencia al abrir turno:** doble presión rápida de `F` o dos pestañas abiertas podrían intentar crear dos turnos `ABIERTO` simultáneos si no se protege con transacción `IMMEDIATE` e índice único parcial.
