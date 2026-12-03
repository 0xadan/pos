# Análisis — T-PC1-10 Caja I: ticket y escaneo

## Tarea (del plan)
> Ticket con ítems, orden de búsqueda de códigos (`RN-20`), `N*`, agrupación no consecutiva (`RF-60`), contador de unidades y último ítem destacado (`RF-68`), `Supr` y `↑`/`↓`, ticket en curso guardado en cada cambio (`RF-05`), sonidos (`RF-31`), "Crear producto ahora" con alta mínima (`RF-01`).
>
> *Viene de T-PC1-09 (ADR 0011):* rechazar ventas sin turno abierto con `ExigirTurnoAbierto` (`RF-20`); conectar el adaptador real de `VentasRecientes` para Más usados (`RF-63`) con sus filtros (ventas `Confirmada`/`DevueltaParcial`; ítems `PRODUCTO`/`GENERICO`/`PESABLE` no devueltos por completo; sin `AJUSTE`/`SENA`/`ENVASE`) y sus pruebas.
>
> *Acepta:* `CP-01` y `CP-02`; un corte con un ticket en curso lo recupera al reiniciar.

Marcas: ninguna (sin `[Persona]` ni `[Bloquea]`).

Precondiciones verificadas en el repositorio: `T-PC1-01` a `T-PC1-09` tildadas en `docs/PLAN_IMPLEMENTACION.md`.

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| **RF-01** | Registrar ventas por lector, búsqueda por nombre/código y panel de botones rápidos. | **Solo ticket y alta por código / "Crear producto ahora":** crear y editar el ticket en curso (`VENTA` en estado `EnCurso`), agregar productos por código (`CODIGO_BARRA` y `PRODUCTO.referencia`) y flujo de alta mínima "Crear producto ahora" ante código inexistente. Búsqueda (`A`/`M`/`B`) va en `T-PC1-13` y panel lateral en `T-PC1-12`. |
| **RF-05** | Operar sin internet; el ticket en curso se guarda en SQLite en cada cambio. | **Parte persistencia de ticket en curso y operación offline:** cada alta de ítem, agrupación, incremento/decremento o `Supr` persiste en SQLite en el acto y se recupera automáticamente tras un corte o reinicio sin requerir red (`RNF-03`). Cobros offline y encolado en `T-PC1-16` / `PC-2` / `PC-3`. |
| **RF-20** | No se puede vender sin turno abierto (la caja ofrece `F`); apertura, movimientos y cierres. | **Parte guarda en `pos` (viene de `T-PC1-09` / ADR 0011):** el módulo `pos` exige turno abierto mediante `contabilidad.Servicio.ExigirTurnoAbierto` al crear o modificar un ticket y asocia `VENTA.turno_id` al turno `ABIERTO`; la vista sin turno sigue ofreciendo `F`. |
| **RF-27** | Atajos de teclado compatibles con StarPOS y tres modos (Escaneo, Búsqueda, Modal); mapa configurable. | **Solo teclas y comportamiento mínimo de esta vista:** campo de código que solo acepta dígitos, `*`, `,` y `.`, multiplicador `N*`, `Enter` para agregar, `↑`/`↓` para seleccionar línea, `Supr` para restar/borrar, y `Esc`/`Alt+V` para cancelar el modal "Crear producto ahora" (sin disparar atajos al tipear en el modal). Modos formales con indicador, `config/atajos.json`, ayuda `H` y detección por velocidad del lector quedan para `T-PC1-11`. |
| **RF-28 / RF-29 / RF-59** | Genéricos de precio libre `01`–`09` con importe directo y botones en panel lateral. | **Dependiente del Hueco #1:** el modelo `ITEM_VENTA` y el filtro de `VentasRecientes` ya contemplan `GENERICO`; en UI/flujo de caja, definir si `01`–`09` + `Enter` con importe se habilita acá (para `CP-01`) o queda completo en `T-PC1-12`. Botones rápidos de genéricos siempre van en `T-PC1-12`. |
| **RF-31** | Sonidos diferenciados: código inexistente y pago aprobado. | **Solo sonido de código inexistente / error:** reproducir sonido local diferenciado al fallar la búsqueda de código (`CP-02`, `RN-20`). El sonido de pago aprobado es de `T-PC1-16` / `PC-2`. |
| **RF-34** | Múltiples códigos por producto, con precio de pack opcional (`CODIGO_BARRA.unidades_por_pack`, `precio_pack_centavos`). | **Lectura de códigos con pack al escanear:** `T-PC1-05` (`codigo_barra.go`) dejó diferido a `T-PC1-10` el uso de `unidades_por_pack` y el cálculo cuando `precio_pack_centavos` es nulo o informado (ver Hueco #2). |
| **RF-46 / RN-21** | Registro de auditoría de acciones sensibles desde `PC-1`; borrar un ítem del ticket en curso (`Supr`) queda en `LOG_AUDITORIA` sin PIN. | **Auditoría obligatoria de `Supr`:** cada uso de `Supr` sobre una línea del ticket en curso registra entrada en `LOG_AUDITORIA` (en la misma transacción SQLite) con usuario, dispositivo y detalle; acción registrada en `cmd/server/inicio.go`. |
| **RF-60** | Agrupar escaneos del mismo producto en una sola línea con cantidad aunque no sean consecutivos, con igual precio unitario y oferta (no agrupa genéricos, pesables ni líneas con descuento propio). | **Total en lo aplicable a `PC-1`:** agrupar líneas `PRODUCTO` con mismo `producto_id`, mismo `precio_unitario_centavos` y misma oferta (`NULL` en `PC-1`), respetando el flag `agrupar_escaneos` (`10.5`). |
| **RF-63** | Más usados (16 productos de los últimos 7 días, recalculado al abrir; relleno con genéricos y pesables); panel lateral derecho. | **Solo conexión del adaptador real de `VentasRecientes` (viene de `T-PC1-09` / ADR 0011):** reemplazar `SinVentas{}` en `cmd/server` por la consulta real a `venta` + `item_venta` en `contabilidad/adaptadores/sqlite` con todos sus filtros (ventas `Confirmada` o `DevueltaParcial`; ventana móvil `[desde, hasta)`; ítems `PRODUCTO`/`GENERICO`/`PESABLE` con `devuelto_milesimas < cantidad_milesimas`; excluye `AJUSTE`/`SENA`/`ENVASE`) y ajustar `TestVentasRecientes_PendienteT_PC1_10`. UI del panel lateral y recuadro de pesables van en `T-PC1-12`. |
| **RF-68** | Contador de unidades del ticket y último ítem destacado en grande. | **Total:** mostrar el contador total de unidades del ticket y el último ítem destacado en grande (en dominio contemplar ya la regla de `HU-18`: cada línea `PESABLE`/`GENERICO` cuenta como `1`). |
| **RN-05** | Stock opcional apagado hasta `PC-6`. | No validar ni descontar stock al agregar ítems (`stock_control_global = false`). |
| **RN-15** | Modos de teclado y destino de lectura del lector. | **Solo comportamiento mínimo del modal "Crear producto ahora":** mientras está abierto no toca el ticket y las teclas escritas van a sus campos. La detección de ráfaga del lector (`lector_umbral_ms`) y todas las reglas de destino quedan en `T-PC1-11`. |
| **RN-17** | Margen estimado; distinguir costo real de estimado. | Al crear cada `ITEM_VENTA`, congelar `costo_unitario_centavos` y `costo_estimado` según `PRODUCTO.costo_real` / `costo_centavos`. |
| **RN-20** | Orden de búsqueda de códigos: 1) lector (etiqueta balanza desde PC-4 o `CODIGO_BARRA`); 2) tecleado: `01`–`09` genérico, `100`–`399` PLU, resto en `CODIGO_BARRA` y luego `PRODUCTO.referencia`; 3) sin coincidencia: sonido + "Crear producto ahora" sin limpiar ticket. | **Total salvo prefijo de balanza (`PC-4`) y distinción ráfaga vs tecleado (`T-PC1-11`):** buscar solo productos activos (`activo = 1`, `deleted_at IS NULL`) en `CODIGO_BARRA` y luego `PRODUCTO.referencia`, reservando `01`–`09` y `100`–`399` (según Hueco #1/#7); ante ausencia total, sonido + "Crear producto ahora" conservando el ticket. |
| **Sección 5** | Atajos de caja: `N*`, `Supr`, `↑`/`↓`, `Esc`/`Alt+V`. | Implementar esas acciones y restringir el campo de código a números, `*`, `,` y `.`. |
| **Sección 7.2** | Modelo de datos: `VENTA`, `ITEM_VENTA`, `LOG_AUDITORIA`, `CAJA_TURNO`, `PRODUCTO`, `CODIGO_BARRA`. Registros son de solo agregado (nunca se borran). | Crear migración para `venta` e `item_venta` (con `created_at` y triggers `sin_delete`, sin FKs a tablas futuras `cliente`/`oferta`), congelando `descripcion`, `rubro_id`, precios y costos en `item_venta`. |
| **Sección 7.4** | Ciclo de vida de la `Venta`. | `CHECK` de `venta.estado` y máquina de estados en dominio con los 7 estados de `7.4` (para habilitar pruebas reales de `VentasRecientes` con `Confirmada`/`DevueltaParcial`), pero exponiendo operativamente solo creación y edición en `EnCurso`. |
| **Sección 10.1 / 10.5** | Módulo `internal/pos`, frontend en `views/CajaPC.svelte` + `components/` + `teclado/` + `stores/`; `features.json` (`agrupar_escaneos`). | Construir módulo `pos` hexagonal y usar `flags.Features.AgruparEscaneos`. |
| **Sección 11** | Pantalla "Caja": campo de código, ticket, totales y unidades, avisos. | Evolucionar `CajaPC.svelte` manteniendo la vista de apertura (`Sin turno` → `F`) y agregando la operación del ticket con turno abierto (preservando `data-testid="resumen-turno"` que verifica `caja-apertura.spec.ts`). |
| **RNF-01, RNF-02, RNF-03, RNF-04, RNF-07, RNF-08, RNF-10, RNF-12, RNF-14, RNF-15, RNF-16** | Latencia `< 300 ms` al escanear / `< 10 ms` SQLite, RAM Tauri, offline, `127.0.0.1` + sesión por dispositivo, 10 módulos sin cruzar fronteras, hexagonal, flags, dinero en centavos y cantidades en milésimas sin `float`, SQLite WAL `FULL`, UTC en base / Buenos Aires en pantalla, captura de teclas. | Aplican en todo el flujo de ticket, escaneo, alta rápida y consulta `VentasRecientes`. |

### Escenarios de la etapa en curso
- **`@PC-1` HU-01 "Multiplicador, genérico de precio libre y agrupación no consecutiva"** — **Parcial** (o total si el Hueco #1 incluye `01`–`09` por importe en `T-PC1-10`): `T-PC1-10` cumple y verifica `3*`, agregado de producto por código, agrupación no consecutiva en una sola línea `x4` y latencia `< 300 ms` por acción (`RNF-01`). El paso del genérico `02` + `$1500` ("Pan $1.500") corresponde a `T-PC1-12` salvo decisión contraria en el Hueco #1.
- **`@PC-1` HU-01 "Código inexistente"** — **Parcial**: `T-PC1-10` cumple la alerta sonora (`RF-31`), la oferta de "Crear producto ahora" sin limpiar el ticket y el modal con campo de código sin alterar el ticket; la verificación formal de ráfaga del lector dentro del modal (`"Y si en el alta escaneo el mismo código, llena el campo código y no se suma al ticket"`) se completa en `T-PC1-11` (`CP-38`).
- **`@PC-1` HU-18 "Contador de unidades"** — **Parcial en UI / Total en lógica de dominio**: el contador de unidades y el último ítem destacado en grande se implementan y prueban con productos normales en UI y con casos de pesables (`PESABLE` cuenta `1` unidad) en pruebas de dominio de `pos`; el escenario E2E mixto con pesables (`"Jamón cocido 0,250 kg"`) se cierra en `T-PC1-12`.

### Casos de prueba del criterio *Acepta*
- **CP-01** — `3*` + EAN + (otro ítem o genérico `02`, según Hueco #1) + mismo EAN → línea agrupada `x4` (aunque los escaneos no sean consecutivos); `< 300 ms` por acción.
- **CP-02** — Código inexistente → sonido de alerta y oferta de "Crear producto ahora" sin borrar el ticket (y creación mínima usable en el momento).
- **Criterio propio del *Acepta* (RF-05)** — Un corte/reinicio del backend y/o recarga de la interfaz con un ticket `EnCurso` lo recupera íntegro con todos sus ítems, cantidades y total.
- **Criterios heredados de T-PC1-09 (ADR 0011)**:
  - **RF-20 (`ExigirTurnoAbierto`)** — Intentar crear o modificar una venta sin turno `ABIERTO` es rechazado (`409 sin_turno`).
  - **RF-63 (`VentasRecientes` real)** — Con `item_venta` existente, `cmd/server` cablea el adaptador SQLite real (no `SinVentas{}`); `TestVentasRecientes_PendienteT_PC1_10` actualizado pasa; pruebas de integración cubren ventana `[desde, hasta)`, estados `Confirmada`/`DevueltaParcial`, tipos `PRODUCTO`/`GENERICO`/`PESABLE` y exclusión de ítems devueltos por completo.

### Reglas de `CLAUDE.md` que aplican
- **Dinero en centavos `int64` y cantidades en milésimas**: importes en `dinero.Centavos` (`INTEGER`), cantidades en `dinero.Milesimas` (`1 unidad = 1000`, `INTEGER`), nada de `float` en backend ni en frontend (`parsearCentavos` / aritmética entera).
- **Arquitectura hexagonal**: `backend/internal/pos` dividido en `dominio`, `servicio` y `adaptadores/{sqlite,http}`; el dominio no importa infraestructura ni adaptadores; `contabilidad` sigue sin importar `catalogo` ni `pos`.
- **API completa (JSON + HTTP)**: toda operación de ticket y alta mínima expuesta por API bajo `ProtegerOrigen` y `sesion.Exigir`, reutilizable en `AND-1`.
- **Migraciones y solo agregado**: nueva migración `0006_*.sql` sin tocar `0001`–`0005`; `venta` e `item_venta` con `created_at` y triggers `sin_delete`; fechas en UTC (`2006-01-02T15:04:05.000Z`), mostradas en `America/Argentina/Buenos_Aires`.
- **Auditoría `RN-21`**: `Supr` sobre ítems del ticket en curso queda en `LOG_AUDITORIA` (sin PIN), con acción registrada en `cmd/server/inicio.go`.
- **Offline primero (`RNF-03`)**: escaneo, alta mínima de producto y guardado del ticket funcionan sin internet.
- **Pruebas y trazabilidad**: Go tabla + integración con SQLite temporal, Vitest y Playwright (`make test-e2e`).

## Fuera de alcance (y quién lo hace)
- Modos formales Escaneo / Búsqueda / Modal con indicador, `config/atajos.json`, ayuda `H`, detección por velocidad del lector (`RN-15` completo, `CP-25`, `CP-37`, `CP-38`) → **`T-PC1-11`**.
- Panel lateral derecho (Más usados + categorías), `Alt+1`…`Alt+5`, botones de genéricos `01`–`09` (y genéricos si se difieren en Hueco #1), pesables `100`–`399` y recuadro gramos ↔ importe (`HU-02`, `CP-40`) → **`T-PC1-12`**.
- Búsqueda `A`/`M`/`B` y consultor `V` → **`T-PC1-13`**.
- Tickets en espera `F3`/`Q` (`Pausada`, `CP-30`) → **`T-PC1-14`**.
- Clientes y cuenta corriente (`W`, `Alt+W`) → **`T-PC1-15`**.
- Cobro (`Espacio`, efectivo/fiado, `F11`, `Confirmada` + outbox, sonido pago aprobado) → **`T-PC1-16`**.
- Impresora TM-T20, cajón (`G`) y reimpresión (`P`) → **`T-PC1-17`**.
- Movimientos/cierres (`T-PC1-18`), ajustes/devoluciones (`T-PC1-19`), pantalla productos/API EAN (`T-PC1-20`), compras/consultas/medios Manual/config/backup/instalación (`T-PC1-21`..`T-PC1-27`) y etapas `PC-2`..`AND-3`.

## Dependencias
- Usa `T-PC1-02` (`shared/dinero`), `T-PC1-03` (`shared/db`, `shared/auditoria`, `shared/reloj`), `T-PC1-04` (`shared/usuarios`), `T-PC1-05` (`0002_catalogo.sql`, `catalogo`), `T-PC1-08` (`shared/sesion`, `shared/flags`, `frontend/`), `T-PC1-09` (`0005_caja_turno.sql`, `contabilidad`, ADR 0011, `CajaPC.svelte`, `caja-apertura.spec.ts`).
- Deja preparado el módulo `pos` y la caja para `T-PC1-11`..`T-PC1-19`.

## Huecos y preguntas

### 1. Preguntas bloqueantes (para el Dueño, antes de planificar F2)
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | **Frontera de `CP-01` y genérico `02` (`T-PC1-10` vs `T-PC1-12`)** | **a)** Soportar ya teclear `01`–`09` + `Enter` con importe mínimo en `T-PC1-10` (cerrando `CP-01` literal). **b)** Dejar `01`–`09` enteros para `T-PC1-12` y probar agrupación no consecutiva con otro producto normal acá. | **a)** para cerrar `CP-01` literal ya; o **b)** para mantener el alcance más chico. | **sí** |
| 2 | **Códigos de barras con pack (`RF-34`, `unidades_por_pack > 1`)** | **a)** Sin `precio_pack_centavos`: suma `unidades_por_pack` al precio unitario; con `precio_pack_centavos`: agrega 1 línea de pack exacta al centavo (definir si cuenta como `unidades_por_pack` o `1` en el contador `RF-68`). **b)** Expandir siempre en `unidades_por_pack` dividiendo y redondeando. | **a)** con contador = `unidades_por_pack` (evita errores de centavos como `6 × round(5000/6) = $4.998 ≠ $5.000`). | **sí** |
| 3 | **Campos y comportamiento de "Crear producto ahora" (`RF-01`, `CP-02`)** | **a)** Modal con Código (precargado), Nombre, Precio de venta (`> $0`), Categoría (`"General"` preseleccionada) + Marca/Costo opcionales; al guardar crea producto + código y lo agrega automáticamente al ticket (respetando `N*`). **b)** Solo Código, Nombre y Precio de venta (`> $0`, categoría `"General"` oculta), agregando al ticket. **c)** Igual que a), pero sin agregar automáticamente al ticket. | **a)** | **sí** |

### 2. Preguntas funcionales no bloqueantes (confirmaciones para Parada 1)
- **#4 Multiplicador `N*`:** en `NORMAL` aceptar solo enteros positivos (`1`..`1000`), limpiar con `Esc` y después de agregar o cancelar.
- **#5 Orden visual y destacado:** línea conserva posición (o se destaca), recuadro grande muestra el último ítem tocado y `↑`/`↓` queda sobre esa línea.
- **#6 `Supr` sobre la última unidad del ticket:** queda la venta `EnCurso` vacía (`0` ítems, `$0`), no se cancela (cancelación es `F11` en `T-PC1-16`), y `Supr` queda auditado.
- **#7 Códigos reservados `01`–`09` / `100`–`399` si se elige 1b:** aviso corto de próxima versión sin ofrecer "Crear producto ahora".

### 3. Decisiones técnicas internas (para el arquitecto en F2)
- `0006_ventas.sql` (`STRICT`, `sin_delete`, sin FKs a tablas futuras, 7 estados de `7.4`).
- Solo agregado en `item_venta` con `Supr` (sin `DELETE` físico; `cantidad_milesimas = 0` / marca lógica solo mientras `EnCurso`).
- Recuperación de ticket `EnCurso` por `(turno_id, dispositivo_id)` y asignación de `numero_ticket`.
- Alta mínima atómica en `catalogo` (producto + código de barras en una transacción) manteniendo fronteras de módulo.
- Adaptador real SQLite de `VentasRecientes` en `contabilidad` + actualización de `TestVentasRecientes_PendienteT_PC1_10`.
- Compatibilidad con `caja-apertura.spec.ts` (`data-testid="resumen-turno"`).
- Puerto de audio local (Web Audio API + falso para tests).
- Congelado de `costo_unitario_centavos` / `costo_estimado` (`RN-17`).

## Riesgos
- Desbordar alcance hacia `T-PC1-11` o `T-PC1-12`.
- Romper `caja-apertura.spec.ts` (`T-PC1-09`).
- Violación de "solo agregado" en `item_venta` al hacer `Supr`.
- Errores de centavos en packs (`RF-34`) o `float` en frontend.
- Olvidar adaptador real de `VentasRecientes` o auditoría de `Supr`.
