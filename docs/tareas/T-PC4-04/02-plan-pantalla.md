# Plan de la pantalla — T-PC4-04 Resumen diario y avisos de salud (modo frontend)

Estado: **aprobado (Dueño delegado, 2026-12-17)** · Riesgo: normal · Diseño: aprobado por el Dueño (2026-12-15, `diseno.md`; sus decisiones mandan).
Comparación: dibujos de `../pos-rediseno/almacen/project/` del mismo nombre (`make lienzo LIENZO=../pos-rediseno/almacen PANTALLAS="…"`).
Fuera de alcance: `CierreZCerradoDrive`, `…NoCreado`, `…SinFrase*`, `…Copia`, `CierreZSinFrase` (T-PC6-14) y `CajaAvisoTrasNotas` (T-PC4-08).
El diseño (caja y cierre) ya lo aprobó el Dueño; el plan y el cierre de esta tarea de código los aprueba el Dueño delegado contra ese diseño (§12.3). Sin teclas nuevas, sin cambios en `atajos.json` ni en la ayuda `H`.

## Decisiones del plan
| # | Decisión |
| :--- | :--- |
| 1 | La previa del Z trae sus avisos de `GET /api/salud/avisos` (el mismo cálculo del backend que el campo `avisos` de la previa) para no tocar `lib/cajaApi.ts` (zona `caja`). Si falla, no se muestra la línea (como `contarEspera`). |
| 2 | El resultado del Z **no muestra avisos** (decisión 5 del Dueño y `CierreZCerrado`: solo «Turno cerrado», «Cierre Z Nº {turnoId} · {textoDiferenciaLienzo}» y el pie). El campo `avisos` de `cierre-z` no se usa. |
| 3 | El Z queda abierto **sin tocar la zona**: `ModalDeclaracion` pasa a un paso `cerrado` y llama a `onCerrado(r)` recién con «Listo», la ✕, Esc (`volver()` devuelve `true` tras llamar `onCerrado`) o Enter (`confirmar()`). `ops.alCerrarZ` (recargar el turno, aviso de tickets en espera) no cambia. |
| 4 | «Abrir WhatsApp» es un `<a href={url_whatsapp} target="_blank" rel="noopener">` con aspecto de botón negro (mismo patrón que deudores, `caja-clientes.spec.ts`); cargando o con error se dibuja apagado (`aria-disabled`, sin `href`). |
| 5 | «Copiar» usa `navigator.clipboard.writeText`; bien → «✓ Copiado» (secundario verde claro) 2 s y vuelve. Si falla no cambia (sin texto nuevo: el diseño no lo dibuja). |
| 6 | Banda: el aviso de salud **no compite** en la prioridad de `avisosCaja.ts` ni suma al contador de ocultos: se dibuja solo si no hay otro candidato (decisión 4 del Dueño). |
| 7 | ✕ de la banda: descarte en `localStorage` con clave por `turnoId` (patrón `claveDescarteRecordatorio` del tope): vuelve en el próximo turno. |
| 8 | `TextoBackupResumen` (renglón «Backup:» del resumen y `backup.texto` del Z) **no se toca**: lo comparte T-PC6-14, que tiene sus propios textos aprobados. T-PC6-14 no cambió ningún texto de los avisos (sigue «…faltó la frase del Dueño» en `AvisoBackup`). |

## Tanda 1 — Backend: textos (sin zona)
- `backend/internal/contabilidad/dominio/salud.go`:
  - `AvisoBackup`: «El último backup no se pudo crear.», «Falta cargar la frase del backup.» (`SIN_FRASE`), «El último backup no se subió a Drive.».
  - `AvisoDisco`: «Queda poco espacio en el disco (7,5 % libre).». `AvisoCertificado`: «… vence en N días.», «… vence en 1 día.», «… vence hoy.», «… está vencido.».
  - `AvisoPendienteCAE`: «Hay N facturas trabadas hace más de 24 h.» / «Hay 1 factura trabada hace más de 24 h.». Códigos y `datos` sin cambios.
  - `TextoResumen`: CUIT con guiones (función pura nueva `cuitConGuiones`: 11 dígitos → `27-30000002-4`; otro largo, tal cual) y «Diferencia de caja: Faltan $300» / «Sobran $150» / «Sin diferencia» (mismo texto que `textoDiferenciaLienzo` del frontend; importe en valor absoluto con `dinero.FormatearPantalla`).
- Pruebas a ajustar: `contabilidad/dominio/salud_test.go` (líneas ~92–94, ~190, ~265–267, certificados; casos nuevos de `cuitConGuiones` y singular «1 factura trabada»), `contabilidad/servicio/salud_test.go` (~162), `contabilidad/adaptadores/http/salud_test.go` (~110). `cmd/server/frase_backup_test.go` no cambia (decisión 8).
- `frontend/e2e/servidor.sh`: `salud.json` de la copia temporal con `{"disco_libre_min_pb": 1}` (como el `sed` de `features.json`), para que el disco de la PC de desarrollo no agregue un aviso.
- Verificar (sin código nuevo) que con `<POS_DIR_DATOS>/backups` sin permiso de escritura el Z cierra y deja el backup `FALLIDO` (lo usa la e2e de la tanda 3).
- Docs: tabla de textos del «Contrato de la API» en `02-plan.md`; `CHANGELOG.md`.
- Pruebas: `go test ./internal/contabilidad/... ./cmd/server/...`.

## Tanda 2 — Lib, componentes, Z y lista de cierres (sin zona `caja`)
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `src/lib/saludApi.ts` | nuevo | `Aviso {codigo, nivel, texto, datos}`, `ResumenDiario {turnoId, cierre, texto, urlWhatsapp, …}`; `avisos()` y `resumenDiario(turnoId)` (valida id > 0; `404 no_existe` y `400 id_invalido` pasan el mensaje del backend). Descarta avisos con `nivel` desconocido. |
| `src/lib/salud.ts` | nuevo | puro: `avisosParaCaja` (saca `PENDIENTE_CAE`, conserva el orden de la API), `principal`, `textoVerLos(n)` («Ver los N»), `claveDescarteSalud(turnoId)`, ícono por nivel («!» / «✕»). |
| `src/components/salud/LineaAviso.svelte` | nuevo | una línea: ámbar «!» o rojo «✕», texto, «Ver los N» opcional y ✕ opcional (en modal, sin ✕). Solo visual. |
| `src/components/salud/ModalAvisos.svelte` | nuevo | `AvisosLista` / `AvisosListaZ`: 640×460, sin pie, una fila por aviso; ✕ y Esc cierran. Se abre encima del que lo llama. |
| `src/components/salud/ModalResumen.svelte` | nuevo | `Resumen`/`ResumenCopiado`/`ResumenError`: 640×600, `texto` en recuadro de dato; cargando y error con los dos botones apagados; error = panel «No se pudo armar el resumen» + «Reintentar». |
| `src/components/ModalDeclaracion.svelte` | modif. | previa del Z: `LineaAviso` con el primero de la lista y «Ver los N» → `ModalAvisos` (el cierre no crece); paso `cerrado` 760×520 con círculo verde «✓», «Listo» y «Enviar resumen» → `ModalResumen` (decisión 3). Esc/Enter con un modal hijo abierto: Esc lo cierra; Enter no hace nada. |
| `src/components/ModalReimprimirCierre.svelte` | modif. | título «Cierres»; «Enviar resumen» secundario a la izquierda de «Reimprimir» en cada fila → `ModalResumen`; `volver()` cierra el hijo primero; `confirmar()` no reimprime con el hijo abierto. |
- Tokens y marco: `MarcoModal`, colores de aviso/error/éxito de `app.css` (Almacén, `GUIA-ALMACEN.md` 2.3, 3.5, 3.8, 3.9, 3.10); nada de colores sueltos.
- Vitest: `lib/saludApi.test.ts` (mapeo, `[]`, nivel inválido, 404/400, id inválido sin pedir), `lib/salud.test.ts` (filtro `PENDIENTE_CAE` y que no cuenta en «Ver los N», 1 aviso sin «Ver los», orden, clave de descarte). Citan RF-75, RF-58.
- E2E (solo estas): `caja-cierre.spec.ts` (el Z queda en «Turno cerrado»; «Listo», Esc y ✕ vuelven a la caja sin turno; título «Cierres»), `modales-diseno-c.spec.ts`, `caja-diseno-estados.spec.ts`, `ajustes-devoluciones.spec.ts` y `TITULO_REIMPRIMIR_CIERRE` de `ayudas.ts` → «Cierres».
- Aislamiento e2e: la semilla trae un certificado que vence en 29 días, así que **todo** backend e2e tiene el aviso `CERTIFICADO_POR_VENCER`. `emparejar`/`abrirEmparejada` de `ayudas.ts` instalan por defecto `page.route('**/api/salud/avisos')` → `{avisos: []}`; las specs de salud lo desactivan (`{ saludReal: true }`) o lo reemplazan. Igual en el guion de `make capturas-diseno`.
- Spec nueva `e2e/salud.spec.ts`, escenario «Resumen diario por WhatsApp» (@PC-4 HU-19, RF-58, CP-09, backend real, `POS_DRIVE=falso`): venta en efectivo → Z → «Turno cerrado» → «Enviar resumen» → el recuadro trae «Ventas por medio», «Diferencia de caja: …», el CUIT con guiones («20-30000001-1», de la semilla), «Backup:»; `href` de «Abrir WhatsApp» empieza con `https://wa.me/?text=` y su `text` decodificado es igual al recuadro (no se hace clic: nunca sale a la red). «Copiar» con permiso de portapapeles → «✓ Copiado». Desde F6 «Cierres» → «Enviar resumen» del mismo turno abre el mismo texto. Error: `page.route` 500 en `resumen-diario` → panel + «Reintentar» (sin la ruta) → carga.
- Pruebas de la tanda: `make test-frontend` + `make test-e2e SPEC="e2e/salud.spec.ts e2e/caja-cierre.spec.ts e2e/modales-diseno-c.spec.ts e2e/caja-diseno-estados.spec.ts e2e/ajustes-devoluciones.spec.ts"`.
- Capturas (1366×768, `e2e/salud-diseno.spec.ts`, avisos con `page.route`): `CierreZAvisos` (no creado + disco + facturas trabadas), `AvisosListaZ`, `CierreZCerrado`, `CierresEnviarResumen`, `Resumen`, `ResumenCopiado`, `ResumenError`.

## Tanda 3 — Banda en la caja (necesita la zona `caja`)
Archivos de la zona que se tocan, y solo estos:
- `src/components/caja/CajaAvisos.svelte`: prop nueva `avisosSalud` y `onVerAvisosSalud`/`onCerrarSalud`; dibuja `LineaAviso` (con ✕ y «Ver los N») en el lugar del aviso de una línea **solo si no hay otro candidato**; testid `aviso-salud`.
- `src/views/CajaPC.svelte`: crea el estado de salud, pasa las props a `CajaAvisos`, monta `ModalAvisos` y suma su caso en `cancelarModalActivo`/`confirmarModalActivo` (Esc cierra; Enter cierra).
- `src/lib/modalesCaja.ts` (+ su `.test.ts`): `avisosSalud` en `EstadoModalesCaja`, `hayModalAbierto` y `modalActivo` (modo MODAL: el lector se ignora con sonido, RN-15).
- `src/stores/modalesCaja.svelte.ts`: el booleano `avisosSalud` y abrir/cerrar.
- Nuevo, fuera de la zona: `src/stores/saludCaja.svelte.ts`: pide `GET /api/salud/avisos` cada vez que `turnoId` pasa a un turno abierto (al cargar con turno o al abrir con `F`), aplica `avisosParaCaja` y el descarte por turno; si falla, no muestra nada.
- `lib/avisosCaja.ts` no cambia (decisión 6).
- Vitest: `modalesCaja.test.ts` (Esc/Enter con la lista abierta), `saludCaja` (pide al cambiar de turno, no repite en el mismo, descarte, filtro).
- E2E en `e2e/salud.spec.ts`, escenario «Aviso de backup fallido» (@PC-4 HU-19, RF-75, CP-19). **Con los falsos actuales no hay forma por HTTP de que la subida a Drive falle**: las fallas del Drive falso (`FallarSiempre`, `SinRed`) solo se inyectan desde Go, y la subida se despierta al instante tras el Z (un borrado del `.posbkp` sería carrera). Por eso:
  - (a) Texto del escenario con `page.route` sobre `GET /api/salud/avisos` = `[BACKUP_NO_SUBIDO]` con la forma exacta del contrato: recargar con turno abierto → banda «El último backup no se subió a Drive.»; Z → la previa muestra la misma línea. La regla del backend («…figura en el próximo Cierre Z») ya la cubre `TestCerrarZ_AvisoDelBackupAnterior`.
  - (b) Backend real, sin `route`: cargar la frase (`POST /api/backups/frase` con PIN, así no depende de T-PC6-14), `chmod 0500 $POS_E2E_TMP/pos-e2e-datos/backups` (crearla si falta), Z → backup `FALLIDO`; `F` abre el turno → banda roja «El último backup no se pudo crear.» + «Ver los 2» (con el certificado de la semilla) → `ModalAvisos` con los dos; ✕ de la banda la cierra y no vuelve al recargar; nuevo turno → vuelve. `finally`: `chmod 0700`. Un `PENDIENTE_CAE` mockeado no aparece en la banda ni en «Ver los N» pero sí en la previa del Z.
  - (c) Otro aviso de la caja (código inexistente) tapa la banda y al descartarlo vuelve.
- Capturas (`salud-diseno.spec.ts`): `CajaAvisoAdvertencia` y `CajaAvisoAdvertencia1920`, `CajaAvisoGrave`, `CajaAvisosVarios` y `CajaAvisosVarios1920`, `AvisosLista`; 1366×768 y 1920×1080 según el nombre.
- Pruebas: `make test-frontend` + `make test-e2e SPEC="e2e/salud.spec.ts e2e/salud-diseno.spec.ts"`; al cierre, `make test`, `make lint` y `make test-e2e` completos.

## Cobertura
| Escenario / CP | Prueba |
| :--- | :--- |
| @PC-4 HU-19 «Aviso de backup fallido», RF-75, CP-19 | `salud.spec.ts` (a)(b)(c); Go ya cubre la regla |
| @PC-4 HU-19 «Resumen diario por WhatsApp», RF-58, CP-09 | `salud.spec.ts` (Z y F6); `TestTextoResumen` (tanda 1) |
| Decisiones del Dueño 1–8 | tanda 1 (textos, CUIT, diferencia), `salud.test.ts` (2), `salud.spec.ts` (3, 4, 6), `caja-cierre.spec.ts` (5, 7) |

## Riesgos
- T-PC6-14 (frontend) también cambia `ModalDeclaracion.svelte` (saca la frase, muestra el backup del Z en el resultado): la segunda en integrar adapta; el paso `cerrado` deja lugar debajo del subtítulo para ese renglón.
- Cuando T-PC6-14 deje de mandar la frase, los Z de e2e quedan `SIN_FRASE`: el `route` por defecto evita que la banda aparezca en las demás specs.
- El `route` por defecto esconde los avisos reales en las demás specs: aceptado, el backend real se prueba en (b).
- Descartado: ruta de pruebas `-tags e2e` para hacer fallar el Drive falso (más backend y deja estado compartido en la partición); pedir los avisos de la previa por `cajaApi` (zona `caja`, mismo dato).

## Revisores previstos
revisor-alcance, revisor-pruebas, revisor-dinero (tanda 1: texto de la diferencia), verificador; comparación lado a lado contra cada dibujo de `almacen/` (skill `diseno-mostrador`).

## Aprobación
Plan aprobado por el Dueño delegado (2026-12-17), con estas observaciones incorporadas:
1. En (b), con backend real y sin `route`, abrir también la previa del Z del turno nuevo y comprobar la línea «El último backup no se pudo crear.».
2. `ResumenError` muestra solo el texto dibujado («No se pudo armar el resumen»); el mensaje del backend de los 400/404 no se pinta.
3. La spec del resumen afirma también el renglón «Tope anual por CUIT:».
4. Si con `backups` en `0500` el Z no deja el backup `FALLIDO` o no cierra: PARAR y preguntar, sin cambiar el backend.
