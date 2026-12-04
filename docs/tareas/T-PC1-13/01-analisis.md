# Análisis: T-PC1-13 Búsqueda y consultor

> **T-PC1-13 Búsqueda y consultor.** `A`, `M`, `B` y `V` (RF-30).
> *Acepta:* buscar "yerba" y agregarlo con `Enter`; `V` muestra el precio sin sumarlo al ticket.

Sin [Persona] ni [Bloquea]. Etapa PC-1. Commit base `40f7ed8`.

## En alcance
| ID | Parte de esta tarea |
| :--- | :--- |
| RF-30 | Total: consultor `V` sin sumar al ticket. |
| RF-01 | Solo "búsqueda por nombre/código": agregar desde los resultados de `A`/`M`/`B`. |
| RF-27 | Completar el modo Búsqueda y habilitar `consultar_precio` (`V`) en la ayuda `H`. |
| RN-15 | En Búsqueda la lectura se agrega y la búsqueda queda abierta; en `V` (modal con campo de código) la lectura llena su campo y no toca el ticket. |
| RN-20 | `V` resuelve códigos: genérico `01`–`09`, PLU `100`–`399`, `CODIGO_BARRA`, `referencia`. Sin "Crear producto ahora". |
| RF-63 / RN-06 | Pesable elegido abre el recuadro existente; `V` muestra $/kg (y $/100 g en Fiambrería). |
| RF-28 / RF-29 | Genérico de precio libre elegido abre el modal de importe. |
| RF-34 | Códigos de pack. |
| RF-60 / RF-68 | Agrupación y contador, como un escaneo. |
| RNF-01 / 03 / 09 / 12 | Rapidez (~1.934 artículos), offline, buscador reutilizable en PWA, centavos y milésimas sin `float`. |

Escenario `@PC-1` HU-01 "Letras en modo Búsqueda no disparan comandos": quedó parcial en T-PC1-11; se completa con resultados. CP-25 igual.
Sin CP propio: `A`/`M` "yerba" + `Enter` agrega; `V` no cambia total ni ítems; lectura con `V` abierto llena su campo; lectura en Búsqueda con resultados se suma y la búsqueda sigue abierta.

## Reglas de CLAUDE.md
Teclado (RN-15, `config/atajos.json`), centavos con `lib/dinero.ts`, offline, función expuesta por API, hexagonal (búsqueda en `catalogo`, `pos` consume por puerto `Catalogo`), mensajes en rioplatense, pruebas que citan IDs, `H` y CHANGELOG, `make test-e2e` obligatorio. No aplican auditoría, outbox ni idempotencia externa.

## Qué ya existe
- Frontend: `PanelBusqueda.svelte` (solo el campo), `CajaPC.svelte` (`abrirBusqueda`, `alLeer`, modales de pesable, importe y alta rápida), `teclado/caja.ts` (en búsqueda solo `Esc`/volver; `Enter`/`↑`/`↓` = `ninguna`; `V` = `no_disponible`), `teclado/modos.ts` (`destinoLectura`), `teclado/acciones.ts`, `stores/ticket.svelte.ts` (multiplicador).
- Backend: `POST /api/caja/ticket/escanear` y `/productos` (este no toma precio de pack) y `/pesables`; `GET /api/caja/ticket/codigo/{codigo}` (solo `01`–`09` y `100`–`399`, exige turno). **No hay búsqueda por texto** ni índice por nombre. `referencia` solo dígitos.
- Pruebas heredadas a cambiar: `caja.test.ts:215`, `caja.test.ts:422`, `e2e/caja-modos.spec.ts:170`.
- Datos: 26 artículos con "yerba", 382 con acentos o ñ.

## Fuera de alcance
Stock `Alt+S` (PC-6), precio de oferta (PC-5), precio desactualizado (PC-6), fotos (PC-5/AND-3), editar producto (T-PC1-20), clientes `W` (T-PC1-15), ventas `Alt+T` (T-PC1-22), rechazo con cobro abierto (T-PC1-16), etiquetas de balanza en `V` (PC-4), consultor en celular (AND).

## Huecos
### Bloqueantes
1. Después de agregar con `Enter`: a) se cierra y vuelve a Escaneo *(recomendada)*; b) queda abierta con el texto; c) queda abierta y limpia el texto.
2. Alcance de `V`: a) solo por código tecleado o escaneado *(recomendada)*; b) código o nombre; c) sobre el resultado seleccionado de una búsqueda.

### Con valor por defecto (se avanza salvo que el Dueño diga otra cosa)
3. Busca mientras se escribe; `Enter` agrega el resaltado.
4. Ignora mayúsculas y acentos; todas las palabras, en cualquier orden y posición.
5. `M`: nombre y marca. `B`: `referencia`. `A`: nombre, marca, `referencia` o `CODIGO_BARRA`.
6. Códigos: exacto o prefijo, exactos primero.
7. Exactos de código primero, después alfabético; tope 50 con "Hay más resultados: escribí más".
8. Fila: nombre, marca, precio ($/kg en pesables, "precio libre" en genéricos), referencia y primer código.
9. Primera fila resaltada; `↑`/`↓`; `Enter` o clic/toque agrega; `Esc`/`Alt+V` cierran. Sin resultados, `Enter` = sonido de error y "No hay resultados"; sin alta rápida.
10. NORMAL se agrega (respeta `N*`); PESABLE abre recuadro; PRECIO_LIBRE abre modal de importe.
11. Coincidencia exacta por código de pack: se agrega como escaneado; por nombre, la unidad.
12. `N*` pendiente se conserva al abrir la búsqueda.
13. `V` funciona sin turno; la búsqueda sigue exigiendo turno.
14. En `V`, una lectura llena el campo y consulta sola; `Enter` consulta lo tecleado; el modal queda abierto; `Esc` cierra.
15. Inexistente: error "No encontramos ese código." sin alta. Genérico: "Precio libre". Pesable: $/kg (y $/100 g en Fiambrería).
16. Pack en `V`: nombre, "Pack x N: $X" y precio unitario.
17. Desde `V` no se agrega al ticket.
18. Productos dados de baja no aparecen.

## Respuestas del Dueño (2026-12-03)
1 = a. 2 = a. 3–18 = valor recomendado.

## Riesgos
- Ignorar acentos puede pedir migración o filtrado en memoria (lo decide el arquitecto; nunca editar `0002`).
- `↑`/`↓` hoy son líneas del ticket en Escaneo: en Búsqueda mueven la selección.
- Un Code 128 que empiece con `V` en Escaneo abriría el consultor (límite de ADR 0013).
- Ampliar `GET …/codigo/{codigo}` cambiaría ADR 0014: evaluar endpoint aparte.
- E2E necesita "Rexona" y "yerba" en la base de prueba.
