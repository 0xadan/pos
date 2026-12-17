# Plan de pantalla: T-PC4-08 Notas para el turno siguiente (parte b, modo frontend)

El backend está cerrado e integrado (`02-plan.md`). Esta parte programa solo la pantalla sobre la API que ya existe, sin tocar Go. Se compara contra los 16 dibujos de Almacén del mismo nombre (`../pos-rediseno/almacen/project/<Nombre>.dc.html`, render en `almacen/render/`), que el Dueño aprobó el 2026-12-15 (`diseno.md`) y siguen el estilo Almacén (ADR 0076, `docs/diseno/GUIA-ALMACEN.md`).

## Alcance
- Escenario `@PC-4` HU-06 «Nota para el turno siguiente», RF-91 y CP-72, en la parte que se ve en pantalla. Nada más.
- **Sin teclas nuevas.** `config/atajos.json` y la ayuda `H` no cambian. «Notas» se abre solo desde «Caja y cierres» → Turno, desde «Ver las N» o desde el botón «N notas».
- **Fuera de esta tarea:**
  - el aviso de salud (T-PC4-04) y «! $X vencidos» del cliente (T-PC4-07), que todavía no están programados en `main`;
  - el tablero RF-46;
  - editar o desmarcar notas (análisis, hueco 4).

## Contrato que se consume (`02-plan.md`, `contabilidad/adaptadores/http/notas_turno.go`)
- `GET /api/notas-turno?estado=pendientes|hechas` responde `{notas:[{id, texto, creada_por, creada_en, hecha, hecha_por, hecha_en}]}`. Las pendientes vienen de la más vieja a la más nueva y las hechas de la más nueva a la más vieja.
- `POST /api/notas-turno {texto}` responde 201 con la nota. Si el texto está vacío o pasa de 200, responde 400 `datos_invalidos`.
- `POST /api/notas-turno/{id}/hecha` responde 200 con la nota. Si no existe, 404 `no_existe`; si ya estaba hecha, 409 `nota_ya_hecha`.
- `POST /api/caja/turno/apertura` responde `{turno, notas_pendientes}`. `GET /api/caja/turno` no cambia.
- Las tres rutas están permitidas al Cajero y no piden PIN. Todo va a `127.0.0.1`, así que funciona sin internet.

## Comportamiento (decisiones de `diseno.md` y del Dueño, 2026-12-15)
- **Banda.** Va en el lugar del aviso de una línea, bajo el campo de código, con la familia azul (`info-fondo`, `info-borde`, `info-texto` y la «i» en `foco`). Lleva:
  - el texto de la nota más vieja en negrita, cortado con «…»;
  - «Dueño · ayer 21:05»;
  - los botones «Hecha», «Ver las N» (solo si hay más de una) y ✕ («Cerrar aviso»).
  - Ningún botón toma el foco (`tabindex=-1` y `mousedown` con `preventDefault`), así que el lector sigue escribiendo en Código.
  - La nota no cuenta como `aviso` para `accionCaja`: Esc no la cierra y no cambia ninguna tecla.
- **Prioridad.** Se agrega el tipo `nota` al final de `PRIORIDAD_AVISOS`. Cualquier aviso de la caja que ya existe (QR, código, impresora, tope, reimpresión, informativo) la tapa mientras está a la vista. T-PC4-04 agregará `salud` después de `nota`.
- **Botón azul «N notas»** en la cabecera, a la izquierda de «N sin facturar», con `aria-label` «N notas pendientes. Ver notas». Aparece en lugar de la banda en dos casos: hay cliente asignado (`venta.cliente`) o la nota se cerró con ✕. Nunca se ven la banda y el botón a la vez.
- **✕.** Esconde la banda hasta el próximo turno. Se guarda en `localStorage` con la clave `pos.notas.cerradas.turno=<id>`, así sobrevive a una recarga, igual que el recordatorio de tope.
- **«Hecha».** Se pide con `POST …/hecha` y se pasa a la siguiente sin confirmación; con la última, la banda desaparece.
  - Si el 409 o el 404 indican que ya la marcó otra pantalla, se toma como hecha y se vuelve a cargar la lista.
  - Cualquier otro error muestra un aviso rojo de una línea en la banda, «No se pudo marcar la nota.», con ✕. Es la decisión 6 del Dueño y no tiene dibujo.
- **Modal «Notas»** (`MarcoModal` de 760×620):
  - chips «Pendientes · N» y «Hechas»;
  - tarjetas con el texto entero y quién y cuándo la dejó;
  - las pendientes llevan «Hecha» (botón secundario de 56 px) y las hechas la insignia «✓ Ana · hoy 8:12»;
  - la lista se desplaza adentro y el pie dice «+ Nueva nota»;
  - vacía: «No hay notas pendientes.»;
  - error: «No se pudieron cargar las notas.» + «Reintentar».
- **Modal «Nueva nota»** (640×460, encima de la lista):
  - área de texto con foco y contador «n / 200», contado en caracteres (code points, igual que `utf8.RuneCountInString`);
  - a los 200 no entra más;
  - «Dejar nota» queda apagado si el texto, sin espacios en los bordes, está vacío;
  - si no se guarda, muestra «No se pudo guardar la nota.», el texto queda y se reintenta con el mismo botón;
  - al guardar vuelve a «Pendientes» y recarga.
- **Menú.** Ítem «Notas» en el grupo Turno, con la nota «N pendientes» (el campo `nota` de `MenuCaja`, en ámbar). Sin pendientes va sin contador. Está habilitado con y sin turno, porque la nota se deja al cerrar (análisis, hueco 3).
- **Fechas.** «hoy H:MM», «ayer H:MM», «D/M H:MM» o «D/M/AAAA H:MM» si es de otro año, siempre en hora de Buenos Aires. El texto se muestra como se escribió (decisión 5).
- **Modal y teclado.** Se agrega una bandera nueva `notas` en `lib/modalesCaja.ts`: `bloqueo: 'modal'` y `tipo: 'ignorar'`, así una lectura del lector se ignora con sonido de error (RN-15). Esc cierra primero «Nueva nota» y después «Notas», y el foco vuelve a Código.

### Decisiones del Dueño delegado (motivo A: la opción conservadora)
1. **La banda muestra solo las pendientes creadas antes de la apertura del turno** (`creada_en < turno.apertura`). Una nota que se deja durante el turno es para el siguiente: va a la lista y al contador del menú, pero no a la banda. Sale de RF-91 «aviso al abrir el turno».
2. **Con el turno ya abierto al cargar la caja,** o al reconectar, se piden las pendientes con `GET …?estado=pendientes` y se aplica la regla 1. La banda vuelve salvo que se haya cerrado con ✕ en ese turno.
3. **En «Nueva nota», Enter equivale a «Dejar nota»** (si está habilitado) y no inserta saltos de línea. La banda es de una línea, y así se mantiene «Enter confirma» como en los demás modales.

## Cuándo se recarga
- **Al abrir el turno (F o menú «Fondo fijo»):** se usan las `notas_pendientes` de la respuesta, sin un GET extra.
- **Al montar la caja con turno abierto y al volver la conexión** (igual que `turno.cargar`): `GET` de pendientes.
- **Al abrir el modal:** `GET` de pendientes. Al elegir «Hechas»: `GET …?estado=hechas`.
- **Tras guardar una nota o marcarla hecha:** se quita de la lista local y se recargan las pendientes. No hay sondeo periódico.

## Archivos
| Archivo | Qué |
| :--- | :--- |
| `frontend/src/lib/notasTurnoApi.ts` (+ test) | Cliente de las 3 rutas con el `api` común; tipo `NotaTurno` en camelCase. |
| `frontend/src/lib/notasTurno.ts` (+ test) | Lógica pura: `cuandoNota`, `pieNota` («Dueño · ayer 21:05», «✓ Ana · hoy 8:12»), `largoNota` y `recortarAlTope(200)`, `puedeDejar`, `notasDeLaBanda(pendientes, apertura)`, `presentacion({banda, cerradaConX, conCliente}) → 'banda' \| 'boton' \| null`, textos «Ver las N», «N notas», «N pendientes», y `claveCierre(turnoId)`. |
| `frontend/src/stores/notasTurno.svelte.ts` | Estado de pendientes y hechas (carga, error), `cargar`, `alAbrirTurno(lista)`, `marcar`, `crear` y la ✕ en `localStorage`. |
| `frontend/src/lib/turno.ts`, `stores/turno.svelte.ts` (+ tests) | `abrir` devuelve también `notasPendientes`. Sus pruebas se ajustan y el desvío se anota. |
| `frontend/src/stores/operacionesCaja.svelte.ts` | `confirmarFondo` pasa las notas al store (una línea). |
| `frontend/src/lib/avisosCaja.ts` (+ test) | Tipo `nota`, último en la prioridad. |
| `frontend/src/lib/modalesCaja.ts`, `stores/modalesCaja.svelte.ts` (+ tests) | Bandera `notas`, `abrirNotas` y `cerrarNotas`. Hay que ajustar las listas exactas de banderas, como en T-PC4-02. |
| `frontend/src/components/caja/AvisoNota.svelte` | La banda (CajaNota, CajaNotasVarias, CajaNotaLarga, CajaNotaMarcada) y el aviso rojo al marcar. |
| `frontend/src/components/caja/CajaAvisos.svelte` | Candidato `nota` y montaje de `AvisoNota`. |
| `frontend/src/components/caja/BotonNotas.svelte`, `CajaCabecera.svelte` | El botón azul con la forma de `IndicadorFacturacion`, puesto a su izquierda. |
| `frontend/src/components/caja/ModalNotas.svelte`, `ModalNotaNueva.svelte` | Lista con chips y alta, sobre `MarcoModal`. |
| `frontend/src/views/CajaPC.svelte` | Ítem «Notas» en Turno, carga inicial y montaje de los dos modales. |
| `frontend/e2e/notas-turno.spec.ts` | Flujo CP-72 y casos de borde (ver Pruebas). |
| `frontend/e2e/notas-diseno.spec.ts` | Capturas de los 16 estados. Solo corre con `CAPTURAS_DIR`, como `operador-diseno.spec.ts`. |
| `frontend/e2e/ayudas.ts` | `cerrarTurnoPorAPI` compartido, tomado de `caja-cierre.spec.ts`. |
| `CHANGELOG.md`, `docs/tareas/FRONTEND-PENDIENTE.md` | Entrada visible; al cierre se quita la de T-PC4-08. |

## Pruebas (escritas para fallar antes de implementar)
- **Vitest `notasTurno.test.ts`** (`// RF-91 CP-72`), pruebas de tabla:
  - `cuandoNota` para hoy, ayer, otro día y otro año, desde UTC y en la medianoche de Buenos Aires;
  - contador con acentos y emoji en code points, recorte a 200 y `puedeDejar` con espacios;
  - `notasDeLaBanda` antes y después de la apertura;
  - `presentacion` en las 8 combinaciones, para comprobar que banda y botón nunca salen juntos;
  - textos en singular y plural.
- **Vitest `notasTurnoApi.test.ts`:** URL, método y cuerpo de cada ruta; mapeo de `hecha_por` y `hecha_en` cuando vienen en null.
- **Vitest `avisosCaja` y `modalesCaja`:** `nota` queda tapada por los 6 tipos actuales; una lectura con `notas` abierto da `ignorar`; Esc cierra `notas`.
- **Playwright `notas-turno.spec.ts`** (`// HU-06 CP-72 @PC-4`), todo con mouse salvo F y el lector (ADR 0028), en serie:
  1. Sin turno, con el Dueño: «Caja y cierres» → «Notas» → «+ Nueva nota», escribir «Controlar vencimiento de lácteos» y «Dejar nota». La tarjeta queda en Pendientes y el menú dice «1 pendiente».
  2. Operar como un Cajero (por API, como `operador-cajero.spec.ts`) y abrir el turno con `F`. Se ve la banda con el texto y «Dueño · hoy H:MM», y el foco sigue en Código.
  3. Con la banda a la vista:
     - `escanearConLector(EAN_COCA)` agrega la Coca al ticket;
     - «Cobrar» con mouse en efectivo confirma la venta;
     - la banda sigue ahí.
  4. Un código inexistente tapa la nota y, al cerrar el aviso, la nota vuelve.
  5. «Hecha» hace desaparecer la banda. En «Notas» → «Hechas» se ve «✓ <cajero> · hoy H:MM», y `GET …?estado=hechas` devuelve `hecha_por` con el cajero y `hecha_en` no null.
  6. Hay una segunda nota sin marcar. Z por API y nuevo turno con «Fondo fijo» del menú: solo aparece la no marcada (CP-72, «vuelve a aparecer»). La ✕ deja el botón «1 nota», que abre la lista. Al recargar, la banda sigue escondida.
  7. Con cliente asignado (W o «Cliente»), la nota pasa al botón.
  8. La lectura del lector con «Notas» abierto se ignora: sonido de error y el ticket no cambia.
  9. Errores con `page.route` sobre la respuesta, tipados con `notasTurnoApi.ts`:
     - 500 al marcar → «No se pudo marcar la nota.»;
     - 500 al guardar → «No se pudo guardar la nota.» y el texto sigue;
     - 500 al listar → «No se pudieron cargar las notas.» + «Reintentar»;
     - 409 `nota_ya_hecha` → la nota sale sin error.
  10. Tope: con 205 letras pegadas quedan 200 y el contador dice «200 / 200».
  - Sin internet: todo va a la API local, y el backend ya lo prueba en `TestNotas*` y en el flujo HTTP de CP-72.
- **`notas-diseno.spec.ts`:**
  - capturas a 1366×768 (y `CajaNotasVarias1920` a 1920×1080) con el reloj fijo (`page.clock`) para «ayer 21:05» y «hoy 8:12», y datos por `page.route`;
  - nombre de cada captura igual al del artboard, para comparar contra `almacen/render/*.png`;
  - `CajaAvisoTrasNotas` y `CajaNotasConCliente` se comparan sin el aviso de salud ni «vencidos», y esa diferencia se lista para el Dueño como pendiente de T-PC4-04 y T-PC4-07;
  - `CajaNotasConAviso` es igual a `CajaNotasVarias`.

## Tandas
1. **Lógica y API** (`lib/`, stores, `avisosCaja`, `modalesCaja`, `turno`): Vitest de rojo a verde y `make test-frontend`.
2. **Caja y modales:**
   - banda, botón, menú y los dos modales;
   - `notas-turno.spec.ts` (solo esa spec, `make test-e2e SPEC=…`) y `make test-frontend`;
   - capturas y comparación lado a lado con un comparador aparte. Cada diferencia se corrige o se lista para el Dueño.
3. **F5, una sola vez:** `make test`, `make lint` y `make test-e2e` completo.

## Revisores
revisor-alcance, revisor-caja (banda no bloqueante, foco, lector y cobro), comparación de diseño, y verificador.

Seguridad no hace falta: no hay PIN, secretos ni red externa, y el texto libre se pinta como texto de Svelte, sin `{@html}`.

## Carriles y riesgos
- **Zona caliente `caja`,** tomada por esta tarea (`CajaPC.svelte`, `CajaAvisos`, `CajaCabecera`, `avisosCaja`, `modalesCaja`). No hace falta reservar migración, ADR ni propuesta.
- **T-PC4-04 y T-PC4-07 tocan después la misma banda, la cabecera y el cliente del ticket.** El tipo `nota` queda último para que `salud` entre detrás sin cambiar la prioridad. Los conflictos serían aditivos.
- **Agregar la bandera `notas` rompe pruebas de lista exacta** (`modalesCaja.test.ts` y las de referencia de T-DIS-01). Se deja opcional, como `operador`.
- **La banda resta 3,25 em a la grilla de productos,** igual que cualquier aviso que ya existe. Es lo que muestran los dibujos.
- **Alternativa descartada:** pedir `GET` de pendientes tras abrir el turno en lugar de usar `notas_pendientes`. Sería un pedido de más y no se usaría el contrato.
