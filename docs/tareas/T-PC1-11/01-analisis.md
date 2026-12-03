# Análisis — T-PC1-11 Caja II: modos de teclado y lector

> Producido por `analista-requisitos` (solo lectura) y guardado por el orquestador.

## Tarea (del plan)
> Modos Escaneo/Búsqueda/Modal con indicador, `config/atajos.json`, ayuda `H`, detección del lector por velocidad y destino de cada lectura según RN-15 (RF-27).
> *Acepta:* CP-25, CP-37 y CP-38 (pruebas de Vitest y Playwright).

Marcas: ninguna (sin [Persona] ni [Bloquea]).

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-27 (PC-1) | Atajos compatibles con StarPOS (sección 5); tres modos; mapa configurable. | Total en lo estructural: máquina de modos, indicador siempre visible, `config/atajos.json` leído por la caja, ayuda `H`. Las acciones de cada tecla las conecta su tarea; hasta entonces se ven deshabilitadas en `H`. La edición del mapa desde la interfaz es de T-PC1-24. |
| RN-15 | En Escaneo las letras son comandos; en Búsqueda y Modal, no. Lectura = ráfaga a menos de `lector_umbral_ms` (50 ms) terminada en `Enter`. Destino: Escaneo/Búsqueda → ticket (la búsqueda queda abierta); modal con campo de código → llena ese campo; cobro, pesable y demás modales → se ignora con sonido de error y aviso. | Total en el frontend para los modales que existen hoy (fondo fijo, genérico, "Crear producto ahora"), la ayuda `H` y el armazón de Búsqueda. Los modales futuros se suman con su tarea. |
| RN-20 | La lectura del lector busca solo en `CODIGO_BARRA`; lo tecleado interpreta `01`–`09`, `100`–`399` y referencia. | Solo la distinción de origen: una ráfaga se manda como `'lector'` (el backend ya lo soporta, `ClasificarCodigo`). |
| RF-31 | Sonido de error. | Reutilizar `audio.error()` en lecturas ignoradas. |
| RNF-16 | Captura de teclas. | Sin cambios en `teclado/bloqueo.ts` e `instalar.ts`; ninguna tecla del mapa puede depender de algo que el bloqueo cancele sin propagar. |
| RNF-01 | Escaneo < 300 ms. | La detección no agrega demora. |
| Sección 5 | Mapa completo, modos, teclas eliminadas y bloqueadas. | Contenido de `atajos.json` y de la ayuda, más `Alt+1`…`Alt+5` (RF-63). |
| 10.5 | `lector_umbral_ms: 50`. | La caja tiene que leerlo (el backend lo carga en `flags.Features.LectorUmbralMs` pero no lo expone). |
| 11 | "Indicador de modo de teclado". | En la pantalla de caja. |

### Escenarios @PC-1
- HU-01 "Letras en modo Búsqueda no disparan comandos": parcial (resultados → T-PC1-13; `R`/`E` → T-PC1-18/19).
- HU-01 "El lector no cambia el total durante el cobro": parcial (modal de cobro → T-PC1-16); se verifica con los modales existentes.
- HU-01 "Código inexistente", segunda mitad (lectura en el alta llena el código): se completa acá (CP-38).
- HU-01 "Multiplicador, genérico…": regresión; `3*` + ráfaga sigue dando x4.

### CP del *Acepta*
- CP-25: `M` abierto, escribir "Rexona" no dispara `R` ni `E`. Vitest + Playwright.
- CP-37: modal de cobro abierto, la lectura se ignora con alerta, el total no cambia. Vitest (incluido tipo `cobro`) + Playwright con modal existente.
- CP-38: "Crear producto ahora" abierto, la lectura llena Código, el ticket no cambia. Vitest + Playwright.

## Reglas de CLAUDE.md que aplican
Teclado RN-15; mapa en `config/atajos.json`; modos y detección en `frontend/src/teclado/`; toda función de la PC por API; valores por defecto en `config/` y vigentes en `/var/lib/pos/config/` (`POS_DIR_CONFIG`); offline; pruebas que citan IDs; ayuda `H` y `CHANGELOG`; mensajes en rioplatense. No aplican: dinero, idempotencia externa, RN-21, 11.1.

## Qué existe hoy (commit 0c38327)
- `teclado/caja.ts`: `accionCaja(tecla, ctx)` puro, teclas escritas a mano, sin modos formales ni mapa.
- `views/CajaPC.svelte`: `svelte:window onkeydown`, un booleano `modalAbierto`; `enviarCodigoActual()` manda siempre `origen 'teclado'` y descarta el código si hay un envío en curso; sin indicador de modo.
- `ModalProductoRapido.svelte`: foco inicial en Nombre; hoy una ráfaga cae en Nombre y su `Enter` confirma. `Enter` sobre el `<select>` confirma.
- `ModalGenericoImporte.svelte`, `ModalFondoFijo.svelte`: sin campo de código; hoy una ráfaga escribe en el importe y confirma (riesgo real de total alterado).
- `teclado/teclasVerificar.ts`: lista de las teclas de la sección 5; sirve de referencia para `atajos.json`.
- `lib/audio.ts` (`error()`, `ok()`), `lib/ticket.ts` (`OrigenCodigo` ya definido).
- Backend: ningún endpoint expone flags ni atajos. No existe `config/atajos.json`.
- Trazabilidad: CP-25, CP-37, CP-38 sin pruebas.

## Qué falta
1. `config/atajos.json` (sección 5 + `Alt+1…5`): tecla, acción, contexto, disponibilidad.
2. Carga del mapa y `lector_umbral_ms` por API, con validación.
3. Máquina de modos, con tipo de modal activo (`campo_codigo` | `ignorar`).
4. `caja.ts` resolviendo desde el mapa, sin cambiar el comportamiento de T-PC1-09/10.
5. Detector de ráfagas puro (tiempos inyectables) y destino RN-15, limpiando los caracteres que la ráfaga dejó en el campo con foco.
6. Indicador de modo.
7. Ayuda `H` generada desde el mapa.
8. Armazón de Búsqueda (hueco 1).
9. Vitest y Playwright de CP-25/37/38 y regresión de CP-01/02 simulando lector y humano.
10. `CHANGELOG`; posible ADR.

## Fuera de alcance
Resultados `A`/`M`/`B` y `V` → T-PC1-13. Panel lateral, `Alt+1…5`, pesable → T-PC1-12. `Q`/`F3` → T-PC1-14. `W`, `Alt+W` → T-PC1-15. Cobro y sus teclas, CP-37 con cobro real, rechazo en backend → T-PC1-16. `P` → T-PC1-17. `R`, `Y`, `Alt+I`, `F2`, `X`, `Z`, `F6` → T-PC1-18. `E`, `D`, `G`, `F11` → T-PC1-19. Edición de producto → T-PC1-20. Compras → T-PC1-21. Edición de `atajos.json` → T-PC1-24. `C` (PC-3), `U` (PC-4), `Alt+S` (PC-6), balanza (PC-4), `K` (futuro).

## Dependencias
Usa T-PC1-08/09/10. Deja preparado: cada modal nuevo declara su tipo y cada tarea marca sus teclas disponibles. T-PC1-16 debe sumar el E2E de CP-37 con cobro real; T-PC1-13 completa CP-25 con resultados.

## Huecos y preguntas
| # | Pregunta | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- |
| 1 | CP-25 exige "`M` abierto" y la Búsqueda es de T-PC1-13. | a) `A`/`M`/`B` abren el modo Búsqueda con su campo y un texto "Los resultados llegan en una próxima versión". (b: solo Vitest; c: pasar CP-25 a T-PC1-13.) | **Sí** |
| 2 | CP-37 exige el modal de cobro (T-PC1-16). | a) Vitest con tipo `cobro` + Playwright con genérico/fondo fijo; T-PC1-16 suma el E2E real. (b: cobro mínimo; c: pasar CP-37.) | **Sí** |
| 3 | ¿Cómo llegan mapa y umbral a la caja? | Backend lee `POS_DIR_CONFIG` y expone API de solo lectura. | No |
| 4 | ¿Teclas reasignables? | Solo comandos; dígitos, `*`, `,`, `.`, `Enter`, `Esc` fijos. | No |
| 5 | ¿`atajos.json` inválido? | El backend no arranca, con mensaje claro (como `features.json`). | No |
| 6 | ¿Cómo se ven teclas no disponibles? | Deshabilitadas con la etapa si es otra, "Próximamente" si es PC-1. | No |
| 7 | ¿Tocar una no disponible en Escaneo? | Aviso "Todavía no está disponible." | No |
| 8 | ¿Texto de lectura ignorada fuera del cobro? | Cobro: "Terminá el cobro antes de escanear"; resto: "Cerrá esta ventana antes de escanear." | No |
| 9 | ¿Largo mínimo de ráfaga? | 4 caracteres. | No |
| 10 | ¿Ráfaga con dígitos a medias? | La lectura reemplaza lo tecleado; `N*` se mantiene. | No |
| 11 | ¿Ráfaga mientras `enviando`? | Encolar y procesar en orden. | No |
| 12 | ¿Lectura en el alta? | Reemplaza Código, no toca otros campos, foco vuelve donde estaba, no confirma. | No |
| 13 | ¿`Enter` sobre el `<select>`? | Mantener (confirma). | No |
| 14 | ¿Lectura sin turno? | Sonido de error y "Abrí la caja con F antes de escanear." | No |
| 15 | ¿Ayuda `H`? | Modal; cierra con `Esc`, `Alt+V` o `H`; agrupada por modo, con eliminadas y bloqueadas. Pie: "H Ayuda". | No |
| 16 | ¿Indicador? | En el encabezado junto a la conexión: ESCANEO / BÚSQUEDA / MODAL, con color. | No |
| 17 | ¿Mayúsculas? | Mismo comando. | No |
| 18 | ¿Lectura con letras (Code 128)? | Aceptar el riesgo y documentarlo (no demorar comandos). | No |

## Riesgos
- El primer carácter de una ráfaga cae en el campo con foco antes de detectarla: hay que deshacerlo.
- Regresión de T-PC1-09/10 al pasar al mapa.
- E2E que "escriben rápido" pueden pasar a `lector` (no interpreta `01`–`09` ni referencias).
- Pruebas sensibles al tiempo: lector 5–10 ms, humano ≥ 120 ms; en Vitest, tiempos inyectados.
- WebKitGTK: confiar en `event.timeStamp`; conviene probar con el lector real (opcional).
- El armazón de Búsqueda no busca; no se crea ningún cobro.
