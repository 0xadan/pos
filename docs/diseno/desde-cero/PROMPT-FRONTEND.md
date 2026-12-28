# Programar el frontend nuevo del POS (rediseño «desde cero», aprobado el 2026-12-23)

Vas a rehacer la parte visual de `frontend/` para que quede igual al lienzo «POS desde cero», que ya aprobé completo, y a programar en el backend las funciones nuevas que ese lienzo dibuja y todavía no existen. El resultado tiene que ser la app completa, como el lienzo final.

## Qué manda

Leé esto antes de tocar nada, en este orden:

1. `../pos-rediseno/desde-cero/SISTEMA.md`: colores, letra, tamaños, piezas y reglas (incluida la sección «Después de la crítica formal»).
2. `../pos-rediseno/desde-cero/RF-PANTALLA.md`: qué pantalla cubre cada requisito.
3. `../pos-rediseno/desde-cero/FUNCIONES-NUEVAS.md`: la tabla de arriba dice qué funciones marcadas «NUEVO» ya existen en el backend y cuáles no.
4. `docs/tareas/BACKEND-PENDIENTE.md`: contratos que el backend ya tiene y la pantalla todavía no usa.
5. Las láminas: `../pos-rediseno/desde-cero/project/<Lámina>.dc.html` (el HTML exacto, con medidas y colores) y su captura `../pos-rediseno/desde-cero/preview/<Lámina>-1920.png`. Prefijos: `S1`–`S4` sistema, `C-` caja, `K-` cobro, `Z-` turnos y cierres, `P-` productos, ofertas y etiquetas, `Q-` compras, `L-` clientes, `I-` informes, cobros y facturas, `H-` configuración, asistente y primer arranque, `F-` lo que faltaba. Las `A-` son la dirección elegida, solo de referencia.

Este diseño reemplaza a los anteriores. No uses los estilos «Mostrador» ni «Almacén», `docs/diseno/GUIA-*.md`, `docs/diseno/bocetos/`, `docs/diseno/almacen/`, los otros lienzos de `../pos-rediseno/`, ni la skill `pos:diseno-mostrador` o el agente `pos:disenador`. Si una memoria o un documento viejo habla de esos estilos, vale este prompt.

## Cómo se hace

- **Se edita, no se borra todo.** `frontend/src/lib`, `stores` y `teclado` (lógica, API, modos de teclado, lector, pesables) y sus pruebas se quedan. De cada componente se conserva el `<script>` que sirva y se rehacen el marcado y los estilos siguiendo la lámina. Donde la estructura cambió (el cobro, «Deshacer una venta», pago digital confirmado, «Cambios sin guardar») el componente se escribe de nuevo y reusa la lógica.
- **Primero la base:** tokens en `frontend/src/app.css` y las piezas comunes de `S1`–`S4` (botón, campo, tabla, aviso, ventana, menú lateral, estado, PIN). Las piezas viejas se reemplazan, no se parchean.
- **Después por zonas, en este orden:** caja (`C-`), cobro (`K-`), turnos y cierres (`Z-`), productos (`P-`), compras (`Q-`), clientes (`L-`), informes y facturas (`I-`), configuración y primer arranque (`H-`, `F-`). Una zona no empieza hasta que la anterior esté comparada contra el lienzo. Lo viejo de cada zona se borra al cerrarla.
- **Tamaños:** las láminas de 1920 están dibujadas a 1536×864 con `zoom: 1.25`. En el código no uses `zoom`: multiplicá cada medida por 1,25 (un botón de 32 px en la lámina son 40 px reales). Tiene que verse bien también a 1366 y 1024.
- **Lo que no va a la pantalla:** los textos violetas en cursiva con «Nota de diseño · no va en la pantalla» son aclaraciones mías; describen otros estados (vacío, error) que sí hay que programar, sin mostrar la nota.
- **Funciones «NUEVO»: van todas.** La app tiene que quedar completa, igual al lienzo. Las que la tabla de `FUNCIONES-NUEVAS.md` marca como existentes solo se conectan. Las que no existen (N1, N2, N3, N5, N6, N8, N9, N10, N11, N12, N13, N14 y N17; la N16 está descartada) se hacen así: **primero el backend, después la pantalla.** Ver la sección «Backend de las funciones nuevas».
- **Contratos ya hechos:** al llegar a cada pantalla, conectá lo que `BACKEND-PENDIENTE.md` marca «Backend hecho; falta conectar la pantalla» y actualizá esa línea.
- **Teclas:** las reales son las de `config/atajos.json`. No inventes teclas ni las escribas en los botones: se ven al mantener Alt y en la ayuda `H`.
- **Reglas del proyecto:** `CLAUDE.md` entero sigue valiendo (RN-15, ADR 0028, mensajes en rioplatense, nada de editar el documento maestro, sin librerías nuevas, solo Inter, sin blur ni sombras pesadas).

## Backend de las funciones nuevas

- Corre en un carril aparte, en paralelo con la base y las primeras zonas del frontend, para que cada pantalla encuentre su contrato listo cuando le toque. Si una pantalla llega antes que su backend, se programa contra el contrato escrito y se conecta al cerrarlo.
- Cada función sigue el protocolo del proyecto: contrato escrito (método, cuerpo, respuesta, errores) en `docs/tareas/BACKEND-PENDIENTE.md`, pruebas escritas junto con el código, migración numerada si hace falta (`scripts/agentes/reservar.py`), ADR si hay una decisión técnica, y revisores según lo que toque (dinero, datos, pagos, fiscal, seguridad).
- Si una función cambia una regla o un requisito del documento maestro, primero va la propuesta en `docs/propuestas/` (`/pos:proponer-cambio`). Las propuestas de estas funciones te las delego: decidilas vos, aplicalas y dejame la lista al final. No edites el maestro sin su propuesta.
- Respetá las reglas que no se rompen de `CLAUDE.md`: centavos, idempotencia, auditoría y PIN, tablas de solo agregado, offline. La N17 (deshacer un pago marcado pagado) choca con un candado de la base: resolvela con un movimiento nuevo que lo revierta, no borrando ni editando el registro.
- La N13 (diagnóstico en pantalla) reusa lo que ya hace `pos-server diagnostico`; la N8 (importador de StarPOS por pantalla) reusa el importador existente (skill `pos:importador-starpos`).
- Skills: `pos:backend-go`, `pos:hexagonal-puertos`, `pos:sqlite-migraciones`, `pos:dinero-centavos`, `pos:seguridad-secretos`. Agentes: `pos:analista-requisitos`, `pos:arquitecto`, `pos:dev-backend`, `pos:qa-pruebas` y los revisores.
- Lo que el lienzo dejó afuera a propósito sigue afuera: el cartel «Fiestas», las teclas «−» y «+» del renglón, los diseños guardados de WhatsApp y el color por rubro.

## Skills y agentes

- `pos:frontend-svelte` y `pos:teclado-lector` antes de escribir componentes o tocar el teclado.
- `impeccable` (leer `reference/craft-floor.md` antes de editar interfaz; `polish` al cerrar cada zona).
- Agentes: `pos:dev-frontend` para programar, `pos:qa-pruebas` para adaptar Vitest y Playwright, `pos:revisor-caja`, `pos:revisor-alcance` y `pos:verificador` en el cierre final.
- Podés repartir pantallas de una misma zona entre varios agentes en paralelo, siempre después de tener la base común hecha. Pediles `git rebase main` al arrancar si usan worktrees.

## Verificación

Las suites se corren **una sola vez, al final de todo**, no por cambio ni por zona. Decisión mía, para no frenar el trabajo.

- Mientras se trabaja: nada de `make test`, `make test-frontend`, `make lint` ni `make test-e2e`. Lo único permitido es lo que tarda segundos: que compile (`go build ./...`, `svelte-check` del archivo tocado) y, en el backend, las pruebas del paquete que se está escribiendo (`go test ./internal/<módulo>/...`).
- Al cerrar cada zona: solo la comparación lado a lado de sus pantallas contra las capturas del lienzo (Playwright a 1920×1080 contra `make dev`). Es mirar, no correr suites.
- Las pruebas que se sabe que van a romperse por un texto o un botón cambiado se adaptan en el momento, junto con la pantalla, aunque no se corran. No se borran ni se saltean.
- Al final de todo, una vez: `make test`, `make lint` y `make test-e2e`. Lo que falle se corrige y se vuelve a correr solo lo que falló, hasta que quede todo en verde. Recién ahí se da por terminado.
- Los agentes `pos:verificador` y `pos:revisor-*` se usan en ese cierre final, no en cada zona.

## Forma de trabajo

- Antes de programar, escribí el plan (tareas por zona y por función nueva del backend, en el formato de `docs/PLAN_IMPLEMENTACION.md`) y mostrámelo. Es la única parada: con el plan aprobado seguí sin preguntarme, decidiendo vos lo menor y anotándolo.
- Un commit por zona y uno por función de backend, con el formato del proyecto, y `CHANGELOG.md` al día. Trabajá en una rama `frontend/desde-cero`; el `git push` lo hago yo.
- Si el lienzo y el backend se contradicen, gana el backend: programá lo que el backend permite y avisame al final en una lista.
- Si a una pantalla de la app no le encontrás lámina, no la inventes: buscala en `RF-PANTALLA.md`; si no está, dejala como está y sumala a la lista final.
- No me pidas pruebas a mano. Al terminar cada zona decime qué quedó hecho, qué quedó distinto al lienzo y por qué.

Empezá por leer los documentos, medir qué componentes hay en `frontend/src/components` y `views`, y traerme el plan.
