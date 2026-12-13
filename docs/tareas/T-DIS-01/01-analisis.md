# Análisis — T-DIS-01 Partir los archivos grandes de la caja

## Tarea (del plan)
> Partir `CajaPC.svelte`, `ModalCobro.svelte` y `ModalConsultarVentas.svelte` en componentes y sacar la lógica a `lib/` y `stores/` con Vitest, **sin cambiar lo que se ve ni el comportamiento** (ADR 0028; ideas H9 y H11). Primer paso del rediseño: ningún diseño se aplica antes.
> *Acepta:* mismas pruebas Vitest y `make test-e2e` en verde **sin tocar los guiones**; ningún archivo de los tres con más de ~600 líneas de script; capturas antes/después (`make capturas-diseno`) idénticas.

Marcas: ninguna [Persona] ni [Bloquea]. No hay RF/RN nuevos: es refactor. No toca el documento maestro.

## En alcance (reglas que el refactor no puede romper)
| ID | Qué exige | Dónde se juega |
| :--- | :--- | :--- |
| ADR 0028 | Capa visual separada de la lógica (`teclado/`, `stores/`, `lib/`); todo con control gráfico | Motivo de la tarea |
| RN-15 / ADR 0013 | Modos Escaneo/Búsqueda/Modal; destino del lector por modo; protección de ráfaga que abrió un modal | `alLeer`, `tipoModal`, `modoDe`, `instalarLector` |
| RNF-16 | Foco siempre en Código (o Buscar); teclas capturadas | `$effect` de foco, `enfocarCampo` |
| RNF-01 | Escaneo < 300 ms; PC lenta | cola de lecturas, reactividad |
| H9 / H11 (ideas.md) | Partir los tres archivos con Vitest; hasta entonces no sumar script | Condición cumplida con esta tarea |
| CLAUDE.md | Centavos `int64`, idempotencia (QR/Point/ARCA), RN-04, RN-21 | Se **mueven**, no se reescriben |

Escenarios Gherkin: ninguno nuevo; valen todos los `@PC-1`…`@PC-3` ya cubiertos por e2e (219 `test(` en 41 specs). Etapa: Rediseño (entre PC-3 y PC-4).

## Qué hay hoy mezclado (medido en el commit base 1c8e6bc)
`CajaPC.svelte`: script 1871 líneas + plantilla ~850 (2729 en total). `ModalCobro`: script 1102 + plantilla ~910. `ModalConsultarVentas`: script 614 + plantilla ~465 (ya casi cumple; basta bajar ~20–100 líneas).

**CajaPC.svelte** (≈110 `$state`, ≈25 `$derived`, 12 `$effect`, ≈95 funciones):
| Bloque | Líneas aprox. | Notas |
| :--- | :--- | :--- |
| Estado de modales (≈30 banderas) y su derivación `modalAbierto`, `tipoModal`, `modalAbiertoSinConsultor`, cadenas de `alLeer`, `cancelarModalActivo`, `confirmarModalActivo` | 118–320, 515–620, 1694–1736 | **La misma lista de modales está copiada en 5 sitios con diferencias sutiles** (p. ej. `modalAbierto` incluye `reabriendoCobro`; `modalAbiertoSinConsultor` no; `alLeer` agrupa por modo). Es el mayor riesgo. |
| Atajos y modos (RN-15) | 319–350, 1772–1870 | `alTeclear` arma 35 campos de contexto y despacha con 60 `else if`. `accionCaja` ya es puro y tiene 1621 líneas de prueba; el despacho no. |
| Lector | 546–620, 375, 418–440 | `alLeer` decide destino con efectos (audio, aviso, cola serial `colaLecturas`). |
| Escaneo/entrada, multiplicador, genérico, pesable, alta rápida | 786–1000, 1743–1770 | Estado de formularios locales (≈25 `$state`). |
| Búsqueda A/M/B y consultor V | 621–750 | Delegan en `stores/busqueda`; queda pegamento. |
| Turno/fondo, espera (Q), cliente (W, Alt+W), cancelar ticket, factura C | 750–1115, 1508–1560 | Pegamento con modales. |
| Cobro: apertura, confirmación, QR/Transferencia/Point, aviso de pago, reapertura parcial, tramo restante | 1116–1507 | 6 `$effect` con `untrack` y marcas de dedupe (`marcaCobro`, `cobroVisto`); lógica más delicada. |
| Modales de caja (retiro, ingreso, Z, X, ajuste, cajón, informe, etiquetas, seña/envase) | 1560–1693 | Abrir/cerrar casi idénticos. |
| WebSocket / carga inicial | 190–200, 381–470 | `onMount` + 4 `$effect` (reconexión, Configuración, features). El WS vive en `stores/conexion`. |
| Impresión | 1165 y `impresora` store | Solo aviso y `P`. Poca lógica propia. |
| Plantilla | 1873–2729 | Cabecera, avisos, ticket (~400), pie y panel lateral, apertura (`sin_turno`), 20 bloques `{#if modal}` (~290). |

**ModalCobro.svelte**: props (30), `tramos` editables (`TramoEd`), derivados fiscales (receptor, rubros, tope, aviso pendiente), pasos (selector/medio/pin), snapshot y restauración tras ráfaga (L578–660, **copiado** en `ModalConsultarVentas` L145–180 y parecido en 5 modales más), armado y validación del tramo (`armarTramo`, `confirmar`, `pedirIntegrado`, `enviarCobro`), 5 plantillas de medio.
**ModalConsultarVentas.svelte**: filtros y lista, detalle, comprobantes (reimprimir, entrega, polling 1500 ms), formulario de devolución (validación en `confirmarDevolucion`, ~120 líneas sin prueba), PIN. Ya usa `lib/notaCredito`, `devolucionesApi`.

## Propuesta de cortes (tamaños de script estimados)
**CajaPC → ≤ ~450 de script**
1. `lib/modalesCaja.ts` (puro): tipo `ModalActivo` + `estaAbierto`, `tipoModalDe`, `destinoLecturaModal`, orden de cancelar/confirmar como **tabla única** (~150 + Vitest). Reemplaza las 5 listas. Hay que probar por tabla que da lo mismo que las listas actuales (incluida cada diferencia).
2. `stores/modalesCaja.svelte.ts`: estado de las banderas, abrir/cerrar y refs (~250).
3. `teclado/despacho.ts` (puro): acción → "orden" de la caja (`{tipo:'abrir_modal', modal}`…) (~130 + Vitest); la vista solo ejecuta.
4. `lib/lecturaCaja.ts` (puro): `decidirLectura(codigo, destino, estado)` → `{tipo:'error'|'consultor'|'etiquetas'|'rapido'|'ticket', aviso?}` (~100 + Vitest); la vista aplica audio y cola.
5. `stores/cobroCaja.svelte.ts`: pedirQR/Transferencia/Point, `accionQR`, reapertura parcial, avisos de pago, marcas de dedupe (~350 + Vitest; ya existe `stores/cobroQR` y `lib/cobroQR`).
6. `stores/escaneoCaja.svelte.ts`: entrada, multiplicador, genérico, pesable, alta rápida (~250).
7. Componentes de plantilla, sin lógica nueva: `CajaCabecera`, `CajaAvisos`, `CajaTicket` (lista, pie, panel), `CajaApertura`, `CajaModales` (los 20 bloques). Cada uno ≤ ~300 de plantilla.

**ModalCobro → ≤ ~550**: `lib/tramosCobro.ts` (`TramoEd`, `nuevoTramo`, `armarTramo`, montos y vuelto, ~250 + Vitest; hoy se prueba `lib/cobro` pero no el armado); `lib/restauracionRafaga.ts` (genérico, compartido con ConsultarVentas y los modales que lo repiten, ~60 + Vitest); `lib/receptorFiscal.ts` o ampliar `lib/cobro` (derivados de receptor, rubros y aviso, ~150); componentes `CobroPasoSelector`, `CobroTramoEfectivo`/`Transferencia`/`QR`/`Tarjeta`/`Fiado`, `CobroPin`, `CobroReceptor`, `CobroAvisoRubro` (~100–250 de plantilla cada uno). Los métodos `export` (`elegirEfectivo`, `aplicarBillete`, `confirmar`, `mostrarAviso`) y los 10 `data-testid` se mantienen en el padre.
**ModalConsultarVentas → ≤ ~450**: `lib/devolucionForm.ts` (validación y armado del pedido, ~170 + Vitest), el snapshot de ráfaga común, y componentes `ConsultarFiltros`, `ConsultarDetalle`, `ConsultarDevolucion` (la parte de comprobantes ya es `ComprobantesVenta`).

Orden sugerido (cada paso con `make test` y e2e de su zona): caracterización → ráfaga común → ModalConsultarVentas → ModalCobro → CajaPC (primero lo puro `lib/`, después stores, al final los componentes de plantilla).

## Pruebas que protegen hoy y lo que falta
Protegen: `teclado/caja.test` (acciones), `modos.test`, `lector.test`, `lib/cobro.test`, `cobroQR.test` (lib, store y teclado), `lib/ticket.test`, `stores/*.test`, `notaCredito.test`, `devolucionesApi.test`; e2e: `caja-modos`, `teclas`, `caja-cobro`, `cobro-*`, `validacion-cobro`, `consultar-ventas*`, `nota-credito`, `caja-impresora`, `offline`, etc. **Vitest corre en `environment: 'node'`, sin DOM ni librería de componentes**: los componentes solo se prueban por Playwright.
Faltan (**agregar antes de mover**, en verde sobre el código actual, y que sigan verdes sin editarlos):
- F1. Equivalencia de modales: para cada modal, `modalAbierto`, `tipoModal`, destino de lectura y orden de cancelar/confirmar (hoy solo cubierto de forma indirecta por e2e). Se escribe contra las funciones nuevas pero con casos sacados del código viejo; mejor: e2e de caracterización que abre cada modal y manda `Esc`, `Enter` y una lectura del lector (`escanearConLector`) y verifica el aviso o la ausencia de efecto.
- F2. `alLeer`: tabla de decisiones (cobro abierto, modal ignorar, consultor, etiquetas, alta rápida confirmando, espera en vuelo, cola llena, multiplicador `3*` conservado).
- F3. Despacho de acciones: cada acción de `ACCIONES_IMPLEMENTADAS` llega a su efecto (hoy un `else if` mal movido pasa en silencio).
- F4. Dedupe de avisos del QR (`marcaCobro`, `cobroVisto`, `candidatasVistas`) con eventos repetidos; reapertura parcial.
- F5. `armarTramo`/`confirmar` de ModalCobro y `confirmarDevolucion` de ConsultarVentas como funciones puras con casos de error (mensajes y orden de validación idénticos).
- F6. Restauración tras ráfaga (snapshot) con el patrón compartido.
- F7. Foco: e2e que verifica `document.activeElement` = Código tras cerrar cada modal, tras cobrar y tras `Esc` en Búsqueda (RNF-16).

## Riesgos
- **Reactividad Svelte 5**: `$state`/`$derived` en `.svelte.ts` solo vive bien en un singleton o en una instancia creada dentro de un componente; los `$effect` fuera de componentes necesitan `$effect.root`. Un `$derived` movido a una clase deja de ser reactivo si se desestructura. Los `$effect` con `untrack` (QR) son frágiles: moverlos enteros, sin tocar el orden de lecturas.
- **Referencias a hijos** (`modalCobroRef.confirmar()`, `bind:this`, métodos `export`): al partir la plantilla en `CajaModales` hay que reenviar las refs; si no, `Enter` deja de confirmar (silencioso).
- **Orden de eventos**: el lector escucha en `window` en captura; `alTeclear` en `window` en burbuja y el modal tiene su `onkeydown` en el diálogo. No cambiar dónde se registra cada oyente ni su orden de alta (`onMount`).
- **Foco (RNF-16)**: el `$effect` de foco depende de `modalAbierto` y `busquedaAbierta`; si se parte, `campoCodigo` debe seguir en el mismo componente que el efecto.
- **Rendimiento (RNF-01)**: más componentes y stores = más suscripciones; medir escaneo (tarea con `prueba-ram.spec.ts` y `medir-ram_test.sh`) antes/después; no pasar `$state` profundo por props a muchos hijos.
- **Textos y `data-testid`**: no renombrar ninguno (los guiones no se tocan).
- **Tailwind**: mover clases a otro archivo no las pierde, pero el escaneo de contenido de Tailwind 4 debe seguir viendo los archivos nuevos (están dentro de `src/`).
- Alcance: tentación de arreglar de paso (botones <44 px, textos de CAJERO-PC-*). Prohibido: va al diseño.

## Cómo comprobar «sin cambio visual»
No hay tomas de referencia del commit base (las de `../pos-rediseno/capturas`, 113 PNG, son del cierre de PC-3 y el código cambió después, p. ej. T-PC4-01). Procedimiento:
1. En el commit base: `make capturas-diseno CAPTURAS=/…/antes` dos veces seguidas para medir el ruido (horas, números de ticket y fechas de turno cambian entre corridas).
2. Al final: `make capturas-diseno CAPTURAS=/…/despues`.
3. Comparar PNG por PNG con ImageMagick (`compare -metric AE`) o `pixelmatch` en un script de `scripts/`, enmascarando el reloj y los números variables; criterio: 0 píxeles de diferencia fuera de las máscaras, 1366×768 y 1920×1080.
Como *Acepta* dice «idénticas», una diferencia se explica o se corrige; no se acepta «parecidas».

## Fuera de alcance
- Cualquier diseño nuevo, tokens, rediseño → tareas del rediseño que siguen a esta.
- Ideas diferidas de `docs/ideas.md` (billetes sugeridos, botones +/−, recordar cuenta, <44 px) → después del rediseño.
- Partir otras vistas (`Clientes.svelte` 836, `ModalCobroCC` 540, `lib/ticket.ts` 817) → solo si el Dueño lo pide.
- Cambios de backend, API o `config/atajos.json`.

## Dependencias
- Usa: PC-1 a PC-3 cerradas, `make capturas-diseno`, `e2e/ayudas.ts`. T-PC4-01 es el último commit.
- Deja listo para: aplicar el diseño de Claude Design sobre componentes chicos.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | «Guiones sin tocar»: ¿se pueden **agregar** pruebas nuevas (F1–F7) o solo no editar las existentes? | a) agregar, no editar b) ni agregar | a | no |
| 2 | «Capturas idénticas»: ¿pixel a pixel con máscara de reloj/números, o a ojo? | a) pixel con máscara (script nuevo en `scripts/`) b) a ojo | a | no |
| 3 | ¿El límite ~600 es solo de `<script>` y se puede dejar plantilla de ~300 por componente? | a) sí b) también plantilla | a | no |
| 4 | Los tres archivos hoy cumplen la regla de H11 «no sumar script»; ¿el límite aplica también a los componentes nuevos (p. ej. `CobroTramoTarjeta`)? | a) todo ≤ ~600 de script b) solo los tres | a | no |
| 5 | Stores nuevos: singleton (como `ticket`, `espera`) o fábrica por vista; los singletons arrastran estado entre pruebas | a) fábrica `crearX()` con singleton exportado b) solo singleton | a (consistente con `crearAudioWeb`, `crearColaSerial`) | no |
| 6 | Sin DOM en Vitest: ¿se aprueba sumar `happy-dom`/`@testing-library/svelte` para probar componentes? CLAUDE.md fija versiones y pide aprobación del Dueño | a) no, lógica pura + e2e b) sí | a | no (b sí sería bloqueante) |

Bloqueantes: ninguna.
