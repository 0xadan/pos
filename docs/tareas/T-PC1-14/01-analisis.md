# Análisis — T-PC1-14 Tickets en espera

> Producido por `analista-requisitos` (solo lectura).

## Tarea (del plan)
> **T-PC1-14 Tickets en espera.** `F3` y `Q`, persistidos en SQLite (`RF-02`).
> *Acepta:* `CP-30` y el escenario `@PC-1` "Pausar y retomar un ticket" de `HU-03`.

Marcas: ninguna (`[Persona]` ni `[Bloquea]`). Etapa: `PC-1`.

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| **RF-02** | Pausar y retomar múltiples tickets en espera, persistidos en SQLite (sobreviven a un corte de luz). | **Total:** enviar el ticket `EnCurso` a espera (`F3`), listar múltiples tickets `Pausada` (`Q`) y retomar uno devolviéndolo a `EnCurso`, persistido en `venta` / `item_venta`. |
| **RF-05** | Operar sin internet; el ticket en curso se guarda en SQLite en cada cambio. | **Parte espera/offline:** pausar y retomar operan 100% locales sin internet (`RNF-03`, `RNF-14`) y persisten de inmediato cada transición en SQLite. |
| **RF-20** | No se puede vender sin turno abierto; los tickets en espera sobreviven al Cierre Z y pasan al turno siguiente, con aviso en el cierre. | **Turno abierto + compatibilidad entre turnos:** `F3` y `Q` exigen turno `ABIERTO` (`ExigirTurnoAbierto`). La consulta de `Q` **no** filtra por `turno_id`, dejando lista la persistencia entre turnos (el aviso en Cierre Z y `CP-45` son de `T-PC1-18`). |
| **RF-27** | Atajos compatibles con StarPOS (sección 5) y tres modos (Escaneo, Búsqueda, Modal); mapa configurable. | **Teclas `F3` (`enviar_espera`) y `Q` (`ver_espera`):** conectarlas desde `config/atajos.json` en `ModoEscaneo` y habilitarlas en `ACCIONES_IMPLEMENTADAS` / ayuda `H`. En `Búsqueda` y `Modal`, `Q` escribe letra y `F3` no opera el ticket. |
| **RF-31** | Sonidos diferenciados ante error. | **Error en modal / pausa:** reproducir `audio.error()` si entra una lectura del lector con el modal `Q` abierto (`RN-15`) o ante un error operativo (ej. `F3` sin ítems). |
| **RF-68** | Contador de unidades del ticket y último ítem destacado en grande. | **Al retomar:** el ticket retomado desde `Q` restaura sus ítems, totales, contador de unidades y último ítem destacado. |
| **RN-15** | Modos de teclado y lector: en Escaneo letras son comandos; en Búsqueda y Modal no; lecturas en "demás modales" se ignoran con sonido y `"Cerrá esta ventana antes de escanear."`. | **Modo `Modal` en `Q`:** al abrir la lista de tickets en espera el indicador pasa a `MODAL`, las letras no disparan comandos de caja, `Esc`/`Alt+V` cierran y una lectura del lector se ignora con sonido y aviso. |
| **RN-21 / RF-46** | Acciones sensibles que piden PIN del Dueño y/o van a `LOG_AUDITORIA`. | **Sin PIN ni auditoría nueva:** la tabla de `RN-21` no incluye pausar (`F3`) ni retomar (`Q`); no requieren PIN ni entrada obligatoria en `LOG_AUDITORIA`. |
| **Sección 5** | Atajos: `Q` (Ver tickets en espera), `F3` (Enviar ticket a espera), `Alt+V` / `Esc` (Volver / cancelar modal). | Conectar `Q` y `F3` en `Escaneo`, navegación dentro de `Q` y cierre con `Esc`/`Alt+V`. |
| **Sección 7.2** | Modelo `VENTA` (`estado`, `numero_ticket`, `turno_id`, `usuario_id`, `dispositivo_id`, `fecha_hora`, totales) e `ITEM_VENTA`. | Uso del esquema existente (`0006_ventas.sql`) sin borrar filas. |
| **Sección 7.4** | Máquina de estados de `VENTA`: `EnCurso --> Pausada: F3`, `Pausada --> EnCurso: Q y retomar`. | **Transiciones `EnCurso <-> Pausada`:** aplicar `EvPausar` y `EvRetomar` (`pos/dominio/estados.go`) en SQLite respetando la unicidad de `EnCurso` por dispositivo. |
| **Sección 11** | Pantalla `Tickets en espera | Lista y retomar | PC-1`. | Modal/vista de lista y retoma activada por `Q` dentro de la caja (`CajaPC.svelte`). |
| **RNF-01, 03, 07, 08, 09, 12, 14, 15, 16** | Latencia `< 300 ms` / SQLite `< 10 ms`, offline, módulo `pos` hexagonal sin cruzar fronteras, máquinas de estados explícitas, dinero en centavos sin `float`, `synchronous=FULL`, fechas UTC / `America/Argentina/Buenos_Aires`, captura de `F3`/`Q`. | Aplican a backend `pos` y UI de espera (importes `*_centavos`, fechas UTC guardadas en SQLite y mostradas en hora de Buenos Aires). |

### Escenarios de la etapa en curso
- **`@PC-1` HU-03 "Pausar y retomar un ticket"** — *"Dado que tengo un ticket con 4 ítems / Cuando presiono F3, atiendo otra venta y luego presiono 'Q' / Entonces veo el ticket en espera (persistido) y lo retomo con sus 4 ítems"*. Se verifica con pruebas de integración Go (servicio/HTTP sobre SQLite temporal) y E2E Playwright (pausando un ticket de 4 ítems con `F3`, atendiendo otro ticket en caja, abriendo `Q` y retomando el original con sus 4 ítems, cantidades y total intactos).
- **`@PC-1` HU-01 / RN-15 (comportamiento en modal `Q`)** — Verificar en Vitest y Playwright que con el modal de tickets en espera abierto (`MODAL`), las letras no son comandos y una ráfaga del lector se ignora con sonido de error y `"Cerrá esta ventana antes de escanear."`.

### Casos de prueba del criterio *Acepta*
- **`CP-30` — Corte de luz con tickets en espera:** *Precondición:* 2 tickets pausados. *Resultado esperado:* al reiniciar, ambos siguen en `Q`. Se verifica con prueba de integración Go (reabriendo el archivo SQLite tras pausar 2 tickets) y E2E Playwright (pausando 2 tickets con `F3`, recargando / reiniciando la sesión de caja y comprobando que ambos aparecen en `Q` y se pueden retomar).
- **Relacionados cubiertos/verificados:**
  - `CP-37` / `RN-15`: lector ignorado dentro del modal `Q` (`AVISO_MODAL`).
  - `CP-46` / `RNF-16`: `F3` y `Q` operan la caja sin interferencia del navegador.
- **Casos de prueba relacionados que pertenecen a otras tareas (fuera de `T-PC1-14`):**
  - `CP-45` (*"Tickets en espera al Cierre Z"*: aviso al cerrar y aparición en `Q` en el turno siguiente) → **`T-PC1-18`**.
  - `CP-20` (*"Cajero sin permiso"*) → **`T-PC4-02`**.

### Reglas de `CLAUDE.md` que aplican
- **Persistencia SQLite y solo agregado (`0006_ventas.sql`, `RNF-14`):** No editar `0006_ventas.sql`. Prohibido `DELETE`, `REPLACE` o `UPSERT` en `venta` e `item_venta`. Las transiciones respetan `venta_inmutable_identidad`, `venta_en_curso_dispositivo` y `item_venta_solo_curso`. Fechas en UTC (`2006-01-02T15:04:05.000Z`), mostradas en `America/Argentina/Buenos_Aires`.
- **Máquina de estados explícita (`7.4`, `RNF-08`):** Usar `EstadoVenta.Aplicar(EvPausar)` y `EstadoVenta.Aplicar(EvRetomar)` en `pos/dominio/estados.go`, con actualización condicionada al estado esperado en SQLite. No crear estados nuevos.
- **Arquitectura hexagonal (`RNF-07`, `RNF-08`):** Todo vive en `backend/internal/pos/` (`dominio` sin infraestructura; `servicio` por puertos `Repositorio` y `VerificadorTurno`; adaptadores `sqlite` y `http`). **No se usa outbox** (el outbox es para efectos posteriores a `VentaConfirmada`).
- **Toda función expuesta por API (`CLAUDE.md` Comunicación):** Pausar, listar en espera y retomar se exponen por HTTP JSON bajo `ProtegerOrigen` y `sesion.Exigir` para reutilización futura en Android (`AND-1`).
- **Teclado y modos (`RN-15`, `RNF-16`, `config/atajos.json`):** `enviar_espera` (`F3`) y `ver_espera` (`Q`) ya están en `config/atajos.json` y `atajos/catalogo.go`; sumarlas a `ACCIONES_IMPLEMENTADAS` (`frontend/src/teclado/acciones.ts`) para habilitarlas en la ayuda `H`; en el modal `Q` (`MODAL`) se bloquean comandos por letra y se ignoran lecturas del lector.
- **Dinero en centavos `int64` (`RNF-12`):** Totales e importes de los tickets en espera siempre en enteros `*_centavos` / `*_milesimas` sin `float`, formateados con `frontend/src/lib/dinero.ts`.
- **Offline primero (`RNF-03`):** Todo el flujo funciona sin conexión a internet.
- **Mensajes en español rioplatense**, cortos y sin jerga técnica.
- **Pruebas y documentación:** Go tabla + integración con SQLite temporal, Vitest y Playwright (`make test-e2e` obligatorio por tocar la caja) citando `RF-02`, `CP-30`, `HU-03`, `RN-15`, `7.4`; actualizar `CHANGELOG.md`; nunca editar `docs/analisis-funcional.md`.

## Qué existe hoy y decisiones previas que sirven de base
1. **Esquema SQLite (`backend/migrations/0006_ventas.sql`, ADR 0012):**
   - `venta` ya soporta los 7 estados de `7.4` (incluido `'Pausada'`) y tiene índice `venta_estado_fecha ON venta (estado, fecha_hora)`.
   - `venta_en_curso_dispositivo` permite un único ticket `EnCurso` por `dispositivo_id` y múltiples `Pausada` (`TestVentas0006_SoloUnEnCursoPorDispositivo` ya lo verifica).
   - **Restricción clave de triggers:** `venta_inmutable_identidad` prohíbe cambiar `turno_id`, `usuario_id`, `dispositivo_id` y `created_at` en cualquier `UPDATE` de `venta`; `item_venta_solo_curso` impide modificar ítems mientras `venta.estado <> 'EnCurso'`.
2. **Dominio, servicio y repositorio `pos` (`backend/internal/pos/`):**
   - `dominio/estados.go` ya implementa `VentaEnCurso`, `VentaPausada`, `EvPausar`, `EvRetomar` y sus transiciones en `Aplicar`.
   - `dominio/ticket.go` y `servicio/ticket.go` todavía no tienen métodos para pausar, listar en espera ni retomar, y `adaptadores/http/rutas.go` no expone endpoints de espera.
   - **Brecha crítica detectada en `SuprimirItem` (`servicio/ticket.go`):** al suprimir la última línea activa de un ticket, los ítems quedan en `cantidad_milesimas = 0`, pero la fila de `venta` **permanece en `estado = 'EnCurso'` en SQLite** (`total_final_centavos = 0`, 0 ítems activos). Si luego el cajero intenta retomar un ticket `Pausada` a `EnCurso`, `venta_en_curso_dispositivo` y `venta_en_curso_unica_update` rechazarían el `UPDATE` salvo que la transacción de retoma cierre primero esa fila `EnCurso` vacía (por ejemplo, pasándola a `Cancelada` sin motivo).
3. **Teclado y frontend (`frontend/src/`, ADR 0013):**
   - `config/atajos.json`, `atajos/catalogo.go` y `testdata/teclado/catalogo.json` ya definen `ver_espera` (`Q`) y `enviar_espera` (`F3`) en `ModoEscaneo` con etapa `PC-1`.
   - `ACCIONES_IMPLEMENTADAS` (`frontend/src/teclado/acciones.ts`) no las incluye todavía, por lo que `accionCaja` devuelve `'no_disponible'` (verificado hoy en `frontend/src/teclado/caja.test.ts:481,484`, que deberá actualizarse al implementarlas).
   - `modos.ts` ya ignora lecturas del lector en `tipoModal: 'ignorar'` con `"Cerrá esta ventana antes de escanear."`.
   - **Detalle técnico de lector en `CajaPC.svelte:215`:** `alLeer` usa el `DestinoLectura` capturado en la 1ª tecla de la ráfaga. Si una lectura Code 128 arrancara con `Q` en `ESCANEO`, la 1ª tecla abriría el modal de espera y, si no se protege en `alLeer` como con `H`, enviaría la ráfaga al ticket por detrás del modal.

## Fuera de alcance (y quién lo hace)
- Cobro en efectivo/fiado, `Espacio`, cancelación de ticket con `F11` (y motivo) y evento `VentaConfirmada` en outbox → **`T-PC1-16`**.
- Asignar cliente al ticket (`W`) y mostrar deuda → **`T-PC1-15`**.
- Impresión de ticket (`P`) y cajón (`G`) → **`T-PC1-17`**.
- Aviso de tickets en espera al ejecutar el Cierre Z y pasaje explícito en el cierre (`CP-45`, `RF-20`) → **`T-PC1-18`**.
- Recargos/descuentos (`E`/`D`), devoluciones y tabla completa de PIN/auditoría `RN-21` → **`T-PC1-19`**.
- Cambio de operador con `U` manteniendo acceso a `Q` (`@PC-4` `HU-03` *"Cambiar operador sin perder el ticket"*) → **`T-PC4-02`** (`T-PC1-14` solo asegura no filtrar `Q` por `usuario_id`).
- Escenario `@PC-1` `HU-03` *"Acción sensible con PIN del Dueño"* (`D`/`G`) → **`T-PC1-17` / `T-PC1-19`**.

## Dependencias
- **Tareas previas usadas:** `T-PC1-01` (router, config), `T-PC1-02` (`shared/dinero`), `T-PC1-03` (SQLite WAL), `T-PC1-04` (Dueño con PIN), `T-PC1-08` (sesión por dispositivo, frontend Svelte/Playwright), `T-PC1-09` (turno `ABIERTO`, `ExigirTurnoAbierto`), `T-PC1-10` (`0006_ventas.sql`, módulo `pos`, `estados.go`, `CajaPC.svelte`), `T-PC1-11` (`config/atajos.json`, `teclado/{acciones,caja,modos,lectorDom}.ts`, ayuda `H`), `T-PC1-12` (líneas `PESABLE`/`GENERICO` en el mismo ticket), `T-PC1-13` (convivencia con `Búsqueda` y `Consultor`).
- **Lo que deja preparado para:**
  - `T-PC1-15` (Clientes): `venta.cliente_id` viajará en tickets pausados/retomados (cuando se asigne con `W`).
  - `T-PC1-16` (Cobro y `F11`): permitirá cobrar o cancelar con `F11` un ticket retomado desde `Q`, y rechazará `F3` si una venta está en `EsperandoPago` (en `PC-2`).
  - `T-PC1-18` (Cierre Z, `CP-45`): podrá consultar la cantidad/lista de tickets `Pausada` para avisar en el Cierre Z y seguir listándolos en `Q` al abrir el turno siguiente.
  - `T-PC4-02` (Cajero y `U`): cualquier operador autenticado verá los tickets en espera con `Q`.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | **Retomar un ticket desde `Q` cuando ya hay un ticket `EnCurso` con ítems activos (`7.4` vs `venta_en_curso_dispositivo`):** el documento no define qué pasa si el cajero empieza a atender otro cliente y luego presiona `Q` para retomar uno en espera. *(Si el `EnCurso` quedó vacío tras `Supr`, 0 ítems activos, se puede pasar automáticamente a `Cancelada` sin motivo para liberar el lugar único).* | **a)** Auto-pausar el ticket `EnCurso` actual (si tiene ítems activos) y retomar el elegido de `Q` en la misma transacción SQLite.<br>**b)** Permitir abrir `Q` para ver la lista, pero rechazar el retomar mientras haya ítems en curso (*"Ya tenés un ticket en curso. Pausalo con F3 o terminalo antes de retomar otro."*).<br>**c)** Pedir confirmación en el modal `Q` (*"Tenés un ticket en curso. ¿Pausarlo y retomar este?"*). | **a)** (evita fricción en mostrador y nunca pierde lo escaneado; si se prefiere evitar intercambios por error, **b)** es más explícita — requiere definición del Dueño). | **sí** |
| 2 | **Presionar `F3` con el ticket vacío (sin venta `EnCurso` o con 0 ítems activos tras `Supr`):** | **a)** No pausar ni ensuciar `Q` con tickets en `$0`: sonar alerta (`audio.error()`) y avisar `"No hay ítems en el ticket para enviar a espera."`.<br>**b)** Crear o pausar igual un ticket con `$0`. | **a)** | no (valor por defecto; confirmar en Parada 1) |
| 3 | **Presionar `Q` cuando no hay tickets en espera:** | **a)** Abrir el modal `"Tickets en espera"` mostrando `"No hay tickets en espera."` (cierra con `Esc` / `Alt+V`).<br>**b)** No abrir el modal y mostrar solo un aviso en la caja. | **a)** | no (valor por defecto; confirmar en Parada 1) |
| 4 | **Información, orden y navegación dentro del modal `Q` (sección 11 solo dice `"Lista y retomar"`):** | **a)** Lista navegable con `↑`/`↓`, `Enter` o clic/toque para retomar, `Esc`/`Alt+V` para cerrar; ordenada del más reciente al más antiguo; cada fila muestra `#numero_ticket`, hora (BA; fecha+hora si es de otro día), cantidad de ítems/unidades, total en `$` y resumen corto de productos (ej. primeros ítems) + vista previa de ítems de la fila resaltada.<br>**b)** Solo `#numero_ticket`, hora, unidades y total sin resumen de ítems. | **a)** | no (valor por defecto; confirmar en Parada 1) |
| 5 | **¿Se puede cancelar o borrar un ticket directamente desde `Q`?** | **a)** No: según `7.4`, `Pausada` solo transiciona a `EnCurso` (`Q y retomar`). Cancelar (`F11`) queda en `T-PC1-16` desde `EnCurso`.<br>**b)** Agregar botón "Cancelar" en `Q`. | **a)** | no (fidelidad a `7.4` y alcance) |
| 6 | **Indicador en caja cuando hay tickets en espera:** | **a)** Mostrar un indicador discreto en pantalla (ej. `"En espera: N (Q)"`) cuando `N > 0` para que el cajero recuerde que hay clientes pausados.<br>**b)** No mostrar contador, solo acceder con `Q`. | **a)** | no (valor por defecto; confirmar en Parada 1) |
| 7 | **Entrada parcial (`entradaCodigo`, `multiplicador` `N*`, `codigoInexistente`) al pausar (`F3`) o retomar (`Q`):** | **a)** Limpiar campo de código, resetear `multiplicador = 1`, limpiar `codigoInexistente`/errores y devolver foco al campo `Código` en `ESCANEO`.<br>**b)** Conservar `multiplicador` o texto sin enviar. | **a)** | no (valor por defecto; confirmar en Parada 1) |
| 8 | **Filtro de `Q` por `dispositivo_id`, `turno_id` y `usuario_id` (`0006_ventas.sql` vs `CP-45` y `HU-03` `@PC-4`):** | **a)** Listar `estado = 'Pausada' AND dispositivo_id = ?`, **sin filtrar** por `turno_id` ni `usuario_id` (mantiene inmutables `turno_id`, `usuario_id` y `dispositivo_id` según `venta_inmutable_identidad`).<br>**b)** Mostrar de todos los dispositivos y cambiar `dispositivo_id` en una nueva migración. | **a)** | no (coherente con `0006_ventas.sql` y `PC-1`) |
| 9 | **Auditoría `LOG_AUDITORIA` al pausar/retomar:** | **a)** No registrar en `LOG_AUDITORIA` (respetar la lista cerrada de `RN-21`).<br>**b)** Auditar pausa y retoma. | **a)** | no (fidelidad a `RN-21`) |

## Riesgos
- **Choque con `venta_en_curso_dispositivo` al retomar tras `Supr`:** si se vació un ticket con `Supr`, su fila sigue en `EnCurso`; si la transacción de retoma no pasa esa fila vacía a `Cancelada` primero, SQLite abortará la retoma.
- **Filtro inadvertido por `turno_id` o `usuario_id`:** filtrar `Q` por `turno_id` rompería `RF-20` / `CP-45` en `T-PC1-18`; filtrar `Q` por `usuario_id` rompería `HU-03` `@PC-4` en `T-PC4-02`.
- **Concurrencia con la cola del lector (`colaLecturas`):** si el cajero presiona `F3` o `Q` mientras una lectura recién disparada está en vuelo, podría agregarse un ítem al ticket equivocado o abrirse el modal sobre un envío pendiente; conviene bloquear `F3`/`Q` mientras `ticket.estado.enviando` o la cola están activos.
- **Código con `Q` inicial desde lector (límite ADR 0013):** una lectura que empiece con `Q` en `ESCANEO` abrirá el modal en la 1ª tecla; `CajaPC.svelte` debe ignorar esa lectura con sonido y aviso si el modal `Q` ya quedó abierto, igual que con `H`, sin enviarla al ticket.
- **Pruebas unitarias existentes de teclado:** `frontend/src/teclado/caja.test.ts` (líneas 481 y 484) espera hoy `'no_disponible'` para `'q'` y `'F3'`; deberá actualizarse al habilitar ambas acciones.
