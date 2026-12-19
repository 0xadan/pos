<!-- GENERADO por scripts/agentes/generar.py desde CLAUDE.md y .agents/. No editar a mano: editá las fuentes y regenerá. -->
# AGENTS.md — POS a medida

Instrucciones para **cualquier agente de código** (Antigravity, Cursor, Copilot, OpenCode…). Claude Code lee `CLAUDE.md` y el plugin `pos`. Las reglas son las mismas: la sección "Reglas del proyecto" de abajo es copia exacta de `CLAUDE.md`.

## Cómo se trabaja en este repositorio

1. **Una tarea del plan por sesión**, siguiendo `.agents/ORQUESTADOR.md` (contexto → análisis → plan 🛑 → pruebas primero → implementación → revisión → verificación → documentación → cierre 🛑).
2. **Flujos** (`.agents/flujos/<nombre>.md`; en Antigravity `/pos-<nombre>`, Claude `/pos:<nombre>`): `tarea`, `siguiente`, `retomar`, `analizar`, `planificar`, `implementar`, `revisar`, `verificar`, `cerrar`, `corregir`, `migracion`, `decision`, `proponer-cambio`, `persona`, `trazabilidad`, `estado`, `cierre-etapa`, `aprobar`, `autonomia`, `autonomo`, `disenar`.
3. **Roles** (`.agents/roles/<rol>.md`; delegar en subagentes si hay, si no modo secuencial `▶ Rol: <rol>`):
   - Editan (de a uno): `dev-backend`, `dev-frontend`, `disenador`, `documentador`, `orquestador`, `qa-pruebas`.
   - Solo lectura: `analista-requisitos`, `arquitecto`, `auditor-etapa`, `cajero-simulado`, `investigador-apis`, `revisor-alcance`, `revisor-caja`, `revisor-datos`, `revisor-dinero`, `revisor-fiscal`, `revisor-pagos`, `revisor-pruebas`, `revisor-rendimiento`, `revisor-seguridad`, `verificador`.
4. **Skills de dominio** (`.agents/skills/<skill>/SKILL.md`; leer solo las que apliquen a la tarea): `arca-wsfev1`, `backend-go`, `dinero-centavos`, `diseno-mostrador`, `documentacion-cambios`, `escpos-tm-t20`, `frontend-svelte`, `hexagonal-puertos`, `importador-starpos`, `maquinas-estados`, `mercadopago-orders`, `outbox-idempotente`, `seguridad-secretos`, `sqlite-migraciones`, `teclado-lector`, `trazabilidad-gherkin`.
5. **Registro** en `docs/tareas/<ID>/` (`ESTADO.md` es el traspaso entre agentes y herramientas).
6. **Scripts**: `python3 scripts/agentes/guardarrailes.py --base <commit-base>`, `trazabilidad.py --tarea <ID>`, `estado.py`.
7. **Nunca**: editar `docs/analisis-funcional.md` (proponer en `docs/propuestas/`), ampliar alcance, saltear paradas, `git push` sin pedido, secretos en repo/logs.

---

## Reglas del proyecto (copia de `CLAUDE.md`)

<!-- inicio CLAUDE.md -->
# CLAUDE.md — POS a medida (reemplazo de StarPOS)

Sistema de punto de venta para un almacén, verdulería y fiambrería en Argentina. Corre en una PC con Linux Mint. Primero se construye la **versión PC completa** (etapas PC-1 a PC-6) y después la **fase Android como PWA** (AND-1 a AND-3).

## Documentos que mandan

- `docs/analisis-funcional.md`: documento maestro (v3.17). Es la fuente de verdad de requisitos (`RF-XX`), reglas (`RN-XX`), casos de uso y pruebas (`CP-XX`).
- `docs/PLAN_IMPLEMENTACION.md`: lista de tareas en orden. **Trabajar una tarea por sesión.**
- `docs/decisiones/`: decisiones técnicas registradas (`0001-interfaz-pc.md`, …). Si una decisión cambia algo de este archivo, se actualiza este archivo.
- `CHANGELOG.md`: anotar cada cambio visible.

Antes de programar una tarea: leer su entrada en el plan y las secciones del documento maestro que cita. Si algo no está en el documento, **preguntar**; no inventar requisitos ni ampliar el alcance. **No editar el documento maestro por cuenta propia**: si hace falta un cambio, proponerlo y esperar la aprobación del Dueño.

Los escenarios Gherkin llevan la etiqueta de su etapa (`@PC-1`, `@PC-4`…). Una tarea cumple solo los escenarios de la etapa en curso; las teclas de etapas posteriores se muestran deshabilitadas en la ayuda `H`.

## Stack (versiones fijas)

Las versiones exactas se anotan acá: Go y staticcheck en T-PC1-01; las demás librerías, al incorporar cada una (con aprobación del Dueño). No se cambian sin una decisión en `docs/decisiones/`.

- **Backend:** Go 1.27.4 (fijada en `go.mod`), un solo binario (`backend/cmd/server`). Análisis estático: staticcheck 2026.2.2 (`honnef.co/go/tools` v0.8.2), como `tool` en `go.mod`.
  - HTTP: `net/http` de la biblioteca estándar (patrones de ruta con método), sin framework.
  - SQLite: `modernc.org/sqlite` v1.63.0 (sin CGO), con `modernc.org/libc` v1.80.1 fijada (es la que exige sqlite v1.63.0). WAL, una conexión de escritura y un pool de lectura (`docs/decisiones/0005-base-outbox-auditoria.md`).
  - Migraciones: SQL numeradas en `backend/migrations/`, embebidas con `embed` y aplicadas por un runner propio al arrancar.
  - Logs: `log/slog` con un filtro que nunca escribe secretos.
  - Cripto: `crypto/aes` + `crypto/cipher` (GCM) y `golang.org/x/crypto` v0.59.0 (`argon2`, Argon2id; ver `docs/decisiones/0006-secretos-pin-primer-arranque.md`).
  - Terminal: `golang.org/x/term` v0.48.0 (lectura del PIN sin eco en `pos-server dueno-pin`; ver `docs/decisiones/0006-secretos-pin-primer-arranque.md`).
  - WebSocket: `github.com/coder/websocket` v1.8.15 (`/ws`; sesión por dispositivo con cookie `pos_sesion`, interfaz embebida en el binario; ver `docs/decisiones/0010-sesion-ws-frontend.md`).
  - Códigos de barras (RF-12): Open Food Facts (mundo, API v2) con `net/http`, sin dependencias nuevas; `User-Agent` genérico `POS-Almacen/<versión>`; timeout 3 s. Variable `POS_EAN`: `openfoodfacts` (por defecto), `falso` o `apagado` (ver `docs/decisiones/0021-ean-aumento-etiquetas.md`).
  - Cuentas de cobro con Mercado Pago (RF-07): `net/http` sin SDK, contra `https://api.mercadopago.com`; token por cuenta cifrado con AES-256-GCM y AAD `pagos.mp_token:cuenta=<id>`. Variable `POS_MP`: `mercadopago` (por defecto) o `falso` (ver `docs/decisiones/0029-cuentas-cobro-mercado-pago.md`).
  - Cobro con QR (RF-08): órdenes de la API de Orders con `config.qr.mode: static` (QR impreso en la caja), sin librería de QR, y un poller por cuenta que consulta cada 2 s solo mientras la cuenta tiene un intento abierto, con espera ante 429 (ver `docs/decisiones/0030-intento-cobro-qr-estatico.md` y `0031-poller-por-cuenta-429.md`).
  - Cobro con tarjeta en Mercado Pago Point (RF-53, RN-14): puerto `TerminalTarjeta` sobre Orders (`type: "point"`, `GET /terminals/v1/list`, `Consultar` obligatorio antes de reintentar, y `TerminalPoint` falso cuando `POS_MP=falso`), compartiendo el poller por cuenta cada 2 s y el control 429 (ver `docs/decisiones/0034-mp-point-orders.md`).
  - Transferencias automáticas al CVU (RF-08, RN-03): `GET /v1/payments/search` (sin SDK), filtros defensivos y monto exacto, dentro del mismo poller por cuenta (ver `docs/decisiones/0002-deteccion-transferencias.md` y `0032-transferencias-automaticas.md`).
  - Cobros recibidos sin venta (RF-80, RN-23): poller periódico por cuenta con `ver_cobros` activo sobre `GET /v1/payments/search` cada 30–60 s (`config/cobros_recibidos.json`), compartiendo espera ante 429 y candado por cuenta con el poller de caja (ver `docs/decisiones/0033-cobros-recibidos.md`).
  - ARCA, autenticación WSAA (RF-09): `net/http` sin SDK; firma CMS propia con la biblioteca estándar (sin dependencias nuevas); TA por CUIT cifrado con AES-256-GCM y AAD `fiscal.ta:cuit=<c>:servicio=wsfe`; certificado y clave con AAD `fiscal.cert:cuit=<c>` y `fiscal.clave:cuit=<c>`. Variable `POS_ARCA`: `homologacion` (por defecto), `produccion` o `falso`; cualquier otro valor corta el arranque (ver `docs/decisiones/0037-arca-wsaa-certificados.md`). El arranque compara `POS_ARCA` con el entorno guardado en la base (`entorno_arca`) y no arranca si no coincide (ADR 0066). El instalador lo fija en `pos.service` (`Environment=POS_ARCA=…`): lo pregunta sin unidad previa (Enter = `homologacion`), nunca elige `produccion` solo y lo conserva al reinstalar y al actualizar (T-PC6-17).
  - ARCA, WSFEv1 (RF-10, RN-11): `net/http` sin SDK, SOAP 1.1 propio con `encoding/xml`; URLs `https://wswhomo.afip.gov.ar/wsfev1/service.asmx` (homologación) o `https://servicios1.afip.gov.ar/wsfev1/service.asmx` (producción), según `POS_ARCA`. Incierto por defecto y `R` siempre rechazo (ver `docs/decisiones/0038-arca-wsfev1-cliente.md`). Plazos (ADR 0043): `FECAESolicitar` 8 s (`wsfe.PlazoSolicitarCAE`); `Emitir` completo 9 s (`fiscal/servicio.PlazoEmision`), que incluye el TA de WSAA; vencido con número guardado = incierto y se consulta con `FECompConsultar` antes de reintentar.
  - Rentabilidad neta y mapa de productos (RF-22, RN-26, ADR 0055): sin dependencias nuevas ni consultas nuevas a Mercado Pago; la comisión real sale de `fee_details` de `GET /v1/payments/search`; umbrales del mapa en `config/rentabilidad.json` (se lee al arrancar; uno inválido usa los valores por defecto y queda en el registro, igual que `combos.json` y `salud.json`; ADR 0075).
  - Backup a Google Drive (RF-25, RN-07, ADR 0051): `net/http` sin SDK; device flow con scope `drive.file` y cliente OAuth tipo «TVs and Limited Input devices», contra `https://oauth2.googleapis.com` (`/device/code`, `/token`, `/revoke`) y `https://www.googleapis.com` (API v3 y subida resumable en trozos de 8 MiB). Secretos (`client_id`, `client_secret`, `refresh_token`) cifrados con AES-256-GCM y AAD `drive.client_id`, `drive.client_secret` y `drive.refresh_token`. Variable `POS_DRIVE`: `google` (por defecto) o `falso`; cualquier otro valor corta el arranque.
  - Asistente IA de consultas (RF-82, RN-24, ADR 0058/0059): Interactions stateless (`store:false`) con function calling sobre un catálogo cerrado de 16 funciones (12 de lectura y 4 de borrador, ADR 0073), modelo `gemini-3.5-flash-lite`, 6 pasos, 90 s y cupo diario (`config/ia.json`, 30 por defecto); solo para el Dueño verificado; necesita las llaves `ia_module_enabled` y `asistente_enabled`, apagadas por defecto. La clave de la IA se carga por terminal (`pos-server llm-clave`) o desde Configuración › Asistente e IA con el PIN del Dueño (ADR 0079).
  - Carteles PDF (RF-16, ADR 0061): escritor PDF 1.4 propio en `shared/pdf` con la biblioteca estándar (Helvetica base-14, WinAnsi), sin dependencias nuevas. Carteles de ofertas como imagen (ADR 0068): PNG de 1 bit con `image/png` y `compress/zlib` (`FlateDecode`) de la biblioteca estándar, sin dependencias nuevas.
  - Listas de corredores con IA (RF-17, ADR 0067): PDF directo a Gemini (`type: "document"`, ≤ 10 MiB; JPG/PNG como `image`), cotizaciones separadas de costos reales (RN-17) y comparación por costo unitario; sin dependencias nuevas.
- **Frontend:** Svelte 5 (runas) + TypeScript + Vite + Tailwind CSS 4, en `frontend/`, con `pnpm` y Node LTS. Se usa en la PC con Tauri 2 (`docs/decisiones/0001-interfaz-pc.md`; Chromium en kiosco queda como plan B opcional) y, más adelante, como PWA.
  - Versiones exactas (`pnpm-lock.yaml` versionado, `pnpm install --frozen-lockfile`): Node 26.14.0 (solo para compilar; `devEngines`), pnpm 12.25.1, svelte 5.59.2, vite 8.4.0, `@sveltejs/vite-plugin-svelte` 7.3.2, tailwindcss y `@tailwindcss/vite` 4.3.5, typescript 6.0.3 (no 7: incompatible con svelte-check y typescript-eslint), vitest 5.1.2, `@playwright/test` 1.65.2, svelte-check 4.7.9, eslint 10.16.0 + `@eslint/js` 10.0.1, typescript-eslint 8.74.0, eslint-plugin-svelte 3.24.1, svelte-eslint-parser 1.13.0, globals 17.15.0, `@types/node` 26.6.11, `@fontsource-variable/inter` 5.3.2 (letra Inter, OFL; solo el woff2 latin, `@font-face` propio en `app.css`, sin descargas en tiempo de ejecución; ADR 0076), Liberation Sans y Serif 2.1.5 (OFL; solo los `.ttf` de los carteles en `frontend/src/components/carteles/letras/`, cargados con `FontFace` y como data URL dentro del SVG; ADR 0068).
  - Tauri (ADR 0001): `@tauri-apps/cli` 2.13.0; crates `tauri` 2.13.0 y `tauri-build` 2.8.0 (`rust-version` 1.92, `Cargo.lock` versionado), en `frontend/src-tauri/`.
  - El build de Vite va embebido en el binario (`make build`): la PC del local no necesita Node.
- **Comunicación:** HTTP JSON + WebSocket. Toda función disponible en la PC tiene que estar expuesta por API, porque la fase Android reutiliza el mismo backend.

## Comandos

- `make dev`: backend + frontend en modo desarrollo con adaptadores falsos (incluidos `POS_EAN=falso`, `POS_MP=falso` y `POS_DRIVE=falso`: en desarrollo y en e2e no se consulta Open Food Facts, Mercado Pago ni Google Drive). Para probar con un token real de Mercado Pago, el backend se levanta sin `POS_MP` (ver `docs/tareas/T-PC2-02/05-verificacion.md`).
- `make test`: pruebas unitarias y de integración (Go + Vitest + pruebas del kit de agentes). Tiene que pasar antes de cerrar una tarea. Las de Go usan temporales en memoria (`scripts/agentes/tmp-rapido.sh`; `POS_TMP_DISCO=1` los deja en disco).
- `make test-frontend`: solo Vitest, eslint y svelte-check. En las tandas de pantalla reemplaza a `make test`, que junto con `make lint` se corre una vez, al cierre de la tarea (decisión del Dueño, 2026-12-17; `.agents/ORQUESTADOR.md` F3). En el cierre de una pantalla la e2e es la de las specs afectadas (`scripts/agentes/specs_afectadas.py <commit-base> <ID>`, o la suite entera si dice `TODAS`); la suite entera la corren el CI en cada `main` integrado (un CI en rojo lo corrige el primer carril que lo ve) y el cierre de etapa (decisión del Dueño, 2026-12-17).
- `make test-e2e`: flujos de caja con Playwright (más lentos). Tiene que pasar antes de cerrar una tarea que toque la caja. Reparte las specs en 3 partes en paralelo, cada una con su backend y su puerto desde `127.0.0.1:7171` (`E2E_PARTES=N`; en CI, de a una); `make test-e2e SPEC="e2e/<archivo>.spec.ts"` corre solo esas specs. Nunca corren dos a la vez: un candado compartido entre worktrees (`scripts/agentes/candado.sh`) hace esperar a la segunda (igual con `make dev`). Cada corrida de Playwright (cada parte, y `make capturas-diseno`) tiene un tope de 30 min (`globalTimeout`; `POS_E2E_TOPE_MIN` lo cambia, 0 = sin tope): una prueba colgada falla en vez de trabar el candado.
- `make lint`: `go vet`, `staticcheck`, `eslint`, `svelte-check`.
- `make build`: binario + frontend compilado en `dist/`.
- `make autonomo` (`scripts/agentes/paralelo.sh [<límite>] [--carriles N] [--tag-dueno] [--fondo]`): la corrida autónoma, con 1 a 4 carriles en worktrees y una cola compartida (`cola.py`) que respeta orden, dependencias y regla de oro (`.agents/ORQUESTADOR.md` §11). Cada carril usa Claude Code o Antigravity (`motores`, `scripts/agentes/motores.sh`); lo de riesgo alto y los cierres, solo Claude. Nivel de autonomía (1 a 4), límite, modo, carriles y motores salen de `.agents/config/autonomia.json` (`/pos:autonomia`, `make autonomia`; §12). `make autonomo-estado` y `make autonomo-parar` para seguirla o frenarla; `/pos:aprobar` para los planes y preguntas que esperan al Dueño. Números de migración, ADR y propuesta se reservan con `scripts/agentes/reservar.py`.
- **Backend primero** (decisión del Dueño, 2026-12-14): mientras `autonomia.json` diga `modo: backend`, cada tarea cierra su parte de Go y API con el contrato escrito en `02-plan.md`, queda `cerrada salvo [Frontend]` y anota su pantalla en `docs/tareas/FRONTEND-PENDIENTE.md`. Las pantallas se hacen cuando el Dueño lo diga y siempre en este orden: `modo: diseno` (el diseñador las dibuja en estilo Mostrador), aprobación con `/pos:disenar` (caja, cobro, ofertas y cierre, solo el Dueño; las secundarias, también el Dueño delegado) y recién entonces `modo: frontend`, que solo programa lo aprobado (`.agents/ORQUESTADOR.md` §12.3). El cierre de etapa pone el tag `backend-pc-N`.

Antes de la primera prueba del frontend: `make frontend-deps` (y una vez `pnpm exec playwright install chromium` en `frontend/`). `make dev` corre el backend en `127.0.0.1:7070` y Vite en `http://127.0.0.1:5173/`; `make test` suma Vitest y `scripts/interfaz/medir-ram_test.sh`; `make lint` suma eslint y svelte-check. Para medir la interfaz en la PC del local: `make paquete-medicion` (y `make build-tauri` en Mint).

## Arquitectura (hexagonal)

- Módulos en `backend/internal/`: `shared`, `pos`, `catalogo`, `ofertas`, `pagos`, `fiscal`, `hardware`, `contabilidad`, `compras_ia`, `backups`.
- El dominio no importa adaptadores. Cada sistema externo es un **puerto** (interfaz) con un adaptador real y uno falso: impresora, cajón, balanza, ARCA, Mercado Pago, terminal de tarjeta, API de códigos, LLM, Google Drive.
- Los efectos posteriores a confirmar una venta (facturar, imprimir, auditar) van por el **outbox**: el evento se guarda en la misma transacción que la venta y lo procesan dos workers, uno por carril (ADR 0074): `CarrilCaja` (por defecto: cajón, impresos y lo que no sale a la red) y `CarrilFiscal` (emisión en ARCA); de a uno dentro de cada carril. El outbox entrega **al menos una vez**: cada manejador tiene que ser idempotente. Nunca llamar a ARCA o a la impresora dentro de la transacción de la venta.
- Hay cuatro máquinas de estados explícitas (documento maestro 7.4): **venta**, **intento de cobro**, **comprobante fiscal** y **cobro recibido** (RN-23, propuesta 0017). El estado fiscal vive en cada comprobante, no en la venta. No agregar estados sin actualizar el diagrama (con aprobación).
- Los modos de teclado y la detección del lector viven en el frontend (`frontend/src/teclado/`); el backend valida las reglas igual (por ejemplo, rechaza agregar ítems a una venta con un cobro abierto).

## Reglas que no se rompen

- **Dinero en centavos `int64`**, cantidades en milésimas y porcentajes en puntos básicos. Nada de `float` para importes. El redondeo (al centavo, **mitad lejos de cero**) vive solo en `shared/dinero`. El redondeo de precios calculados (costo + margen, aumento por %) es siempre hacia arriba al múltiplo (RF-40, propuesta 0002); los cobros no se redondean. El costo estimado de RN-17 (`dinero.CostoEstimado`) también redondea hacia arriba (ADR 0055).
- **Una factura por cada pago digital** (RN-04): una venta mixta puede tener varios comprobantes; el efectivo y el fiado no se facturan salvo con `C`.
- **Validaciones fiscales al abrir el cobro**, con el cliente presente: cuenta cuyo CUIT tenga los rubros del ticket (`CUIT_RUBRO`), DNI desde el tope de RN-09 (**igual o superior**), condición IVA. El worker fiscal solo verifica. Detalle en ADR 0041.
- **Idempotencia** en toda operación externa:
  - ARCA: guardar el número antes de `FECAESolicitar` y consultar `FECompConsultar` antes de reintentar.
  - Mercado Pago: cada orden es un `INTENTO_COBRO`; `external_reference = venta-{id}-{intento}` (MP la exige única por orden) y `X-Idempotency-Key` = UUID del intento. **Nunca usar el id de venta como clave**: si una orden vence, el próximo intento lleva clave y referencia nuevas.
  - Terminales: `Consultar` por intento antes de reintentar.
  - Cobro de cuenta (`Alt+W`, ADR 0062): `clave_solicitud` por cobro sin resolver, única en `pago`; repetirla devuelve el primer cobro y con otros datos da 409. Obligatoria: sin ella, 400 «Falta la clave de la solicitud.».

  Nunca reintentar un cobro a ciegas.
- **Un pago externo, una venta**: `UNIQUE` sobre el ID externo del pago; en tarjeta Manual, `UNIQUE(cuenta, lote, cupón)`.
- **ARCA**: todo `FECAESolicitar` lleva `CondicionIVAReceptorId` (5 = Consumidor Final por defecto). Una cola por CUIT + Punto de Venta + tipo de comprobante (ADR 0039). El CUIT emisor es el dueño de la cuenta que cobró (RN-16).
- **Emisión ARCA** (ADR 0039): un número en vuelo por CUIT + PV + tipo (índice único en la base); número y fecha guardados antes de `FECAESolicitar`; rechazo libera el número solo sin envío previo sin consultar; un incidente bloquea su serie hasta resolverlo a mano. Contingencia (ADR 0045): destrabar, reenviar un rechazado y descartar una factura piden PIN y quedan auditados; una NC rechazada se reenvía y no se descarta; más de 5 días = «Vencido» derivado que traba la serie.
- **Facturación por pago** (ADR 0040): cada pago digital (Transferencia, QR, Tarjeta) genera su Factura C por su monto y con el CUIT de su cuenta; `C` factura efectivo y fiado en un comprobante aparte (receptor 99/0/5, una `C` por venta); el cobro de cuenta (`Alt+W`) se imputa FIFO en `imputacion_cc` y solo se factura lo imputado a cargos no facturados (receptor del cobro de cuenta: ADR 0042). Los eventos `VentaFacturacionPedida` y `CobroCCFacturacionPedida` facturan; un `VentaConfirmada` sin `politica` no factura nunca. La devolución de venta facturada emite la Nota de Crédito C (ADR 0044).
- **Facturación de cobros recibidos** (ADR 0047, 0048): cada cobro de Mercado Pago sin venta que cumple RN-23 sale como Factura C a Consumidor Final por su monto y con el CUIT de su cuenta, por un tercer evento (`CobroRecibidoFacturacionPedida`); `AFacturar` es final, pausar no factura nada y la NC de un cobro pide PIN.
- **Nota de Crédito** (ADR 0044): la NC nace en la transacción de la devolución (reserva de saldo por inserción, tope Σ NC ≤ monto del comprobante); `CbtesAsoc` obligatorio y mismo CUIT, PV y receptor que la factura; la factura cambia de estado solo con el CAE de la NC; no se devuelve con factura en trámite o rechazada ni con NC pendiente, y con pago digital tampoco si falta el PV del CUIT; el ajuste de un fiado devuelto se imputa a su propio cargo.
- **Receptor, rubros y tope** (ADR 0041; cobro de cuenta, ADR 0042): el receptor (DNI, CUIT o CUIL y condición IVA) se guarda en la venta al abrir el cobro y se copia al comprobante; el tope de RN-09 se congela en la venta en la primera apertura con comprobante, y el worker verifica contra ese valor. En el cobro de cuenta el receptor se guarda en `movimiento_cc` y el tope viaja en el evento; el monto que se compara es lo facturable imputado. Un CUIT sin filas en `CUIT_RUBRO` factura todos los rubros. Confirmar un rubro no habilitado deja rastro (`RUBRO_CONFIRMADO`, sin PIN), por cuenta o CUIT, nunca global. Abrir el cobro nunca consulta ARCA.
- **Pruebas automáticas** (`make test`, `make test-e2e`): nunca ARCA producción, nunca credenciales reales de Mercado Pago, nunca la impresora real, nunca la API de Open Food Facts real (se usa `POS_EAN=falso` o `httptest`), nunca Google Drive real (`POS_DRIVE=falso` o `httptest`), nunca Gemini real (`POS_LLM=falso` o `httptest`). Se usan homologación o adaptadores falsos; las pruebas de `cmd/server` corren con un transporte solo-loopback (ADR 0049). Las pruebas manuales que el plan marca **[Persona]** (impresión real en T-PC1-17, transferencias reales en T-PC2-01) las hace el Dueño, fuera de `make test`, y sus credenciales nunca entran al repositorio.
- **Secretos** (certificados, tokens, claves) nunca en el repositorio ni en logs. Se cifran (AES-256-GCM) con la **clave de datos** local (`/var/lib/pos/secretos/clave-datos`, `0600`); la **frase del Dueño** solo cifra backups (RNF-04): se carga una vez con PIN y se guarda únicamente su clave derivada, cifrada con AAD `backup.clave_frase`; el Cierre Z no la pide y restaurar sí (ADR 0063). Las rutas son configurables: en pruebas se usan carpetas temporales.
- **Auditoría**: las acciones de RN-21 quedan en `LOG_AUDITORIA` y las que lo indican piden PIN del Dueño. Las tablas de registro (ventas, pagos, comprobantes, movimientos, historial, outbox, auditoría) son de solo agregado: nunca se borran.
- **Offline primero**: efectivo, fiado, medios en modo Manual, búsqueda y cierre funcionan sin internet.
- **Teclado** (RN-15): el mapa de atajos vive en `config/atajos.json` (documento maestro sección 5). En modo Escaneo las letras son comandos; en Búsqueda y Modal no. Una lectura del lector (ráfaga a menos de `lector_umbral_ms` terminada en `Enter`):
  - en Escaneo y Búsqueda, se agrega al ticket;
  - en un modal con campo de código (alta de producto, consultor, compras), llena ese campo;
  - en el modal de cobro, el recuadro de pesable y los demás modales, se ignora con sonido de error.
- **Interfaz gráfica** (ADR 0028): no depender solo de atajos de teclado; toda pantalla y acción debe ser operable con controles gráficos visibles y cómodos con mouse/táctil (botones, menús, paneles, tarjetas), manteniendo los atajos y el lector como aceleradores. Mantener separada la capa visual de la lógica para aplicar el rediseño propio que el Dueño creará en Claude Design.
- **Red**: en la fase PC el backend escucha solo en `127.0.0.1`.
  - Las consultas externas son Open Food Facts por EAN, que envía solo el código (ADR 0021), y Mercado Pago (`api.mercadopago.com`) solo al conectar, verificar, listar o elegir la caja o terminal Point (`GET /terminals/v1/list`) de una cuenta de cobro (ADR 0029, ADR 0034), al crear, consultar, cancelar o devolver una orden de cobro QR o Point (`type: "point"`, ADR 0030, ADR 0034), y a `GET /v1/payments/search` mientras hay una transferencia abierta en caja (ADR 0032) o cada 30–60 s para las cuentas marcadas con `ver_cobros` en el poller de cobros recibidos (ADR 0033).
  - En caja las consultas salen cada 2 s por cuenta solo mientras esa cuenta tiene un intento abierto; ambos pollers comparten la espera ante 429 (el `Retry-After` de Mercado Pago se acota a 2–120 s; sin encabezado, 4, 8, 16 y 30 s; ADR 0031) y el candado por cuenta, sin consultar antes (ADR 0031, ADR 0033, ADR 0034).
  - ARCA (WSAA, homologación o producción según `POS_ARCA`) solo al probar la conexión de un CUIT o al pedir un TA (ADR 0037).
  - WSFEv1 (`wswhomo` o `servicios1` según `POS_ARCA`) solo al facturar, consultar un comprobante o refrescar las condiciones IVA del receptor (`FEParamGetCondicionIvaReceptor`, como máximo una vez por día y después de emitir, nunca al abrir el cobro; ADR 0038, ADR 0041).
  - Google Drive (ADR 0051) solo al conectar (pedir el código y sondear hasta que se autoriza, en `oauth2.googleapis.com`), al refrescar el access token (`oauth2.googleapis.com`), al desconectar (revocar el token, `oauth2.googleapis.com`) y, en `www.googleapis.com`, al crear la carpeta «POS Backups», subir un backup o consultar una subida; la cola sube un backup por vez y nunca dentro de la transacción del cierre.
  - El access token de Drive y el de WSFEv1 viajan en el encabezado de autorización (el de WSFEv1 va en `<Auth>` del SOAP; el `refresh_token` de Drive va en el cuerpo de `/token` y `/revoke`, como exige Google); ningún token va en la URL ni en logs.
  - Gemini (`generativelanguage.googleapis.com`) recibe la foto de un producto solo cuando se pide «Quitar fondo» (RF-56, ADR 0053); la clave va únicamente en `x-goog-api-key`. Las fotos viven en `<POS_DIR_DATOS>/fotos/` y no entran en el backup.
  - Gemini (`generativelanguage.googleapis.com`) recibe también la consulta del Dueño al asistente y los resultados de sus funciones de lectura (lista blanca de ADR 0058), solo cuando el Dueño pregunta; los costos y márgenes van en esos resultados (RN-24 no los veda). La clave va únicamente en `x-goog-api-key`.
  - Gemini también recibe la foto de una boleta solo con la acción explícita «Leer boleta» (RF-41, ADR 0057): una por vez, sin reintento, `store:false`, clave en `x-goog-api-key`, tope diario `boleta_lecturas_por_dia`. Las fotos viven en `<POS_DIR_DATOS>/boletas/` y no entran en el backup.
  - Gemini también recibe la foto de una boleta cuando el Dueño la adjunta al asistente y pide «cargala» (RF-83, ADR 0073): va solo al lector de boletas con esquema, nunca al asistente que conversa, y cuenta en el mismo tope `boleta_lecturas_por_dia`.
  - Gemini también recibe el PDF o la foto de una lista de corredor solo con la acción explícita «Leer lista» (RF-17, ADR 0067): una por vez, sin reintento, `store:false`, clave en `x-goog-api-key`, tope diario `lista_lecturas_por_dia`. Los archivos viven en `<POS_DIR_DATOS>/listas/` y no entran en el backup.
  - El subcomando `pos-server homologacion` (ADR 0049) habla con WSAA y WSFEv1 de homologación solo al correrlo a mano, con `POS_ARCA=homologacion` (incluye `FECompUltimoAutorizado`, `FECompConsultar` y `FEParamGetCondicionIvaReceptor` dentro de la corrida); nunca abre la base del local.

## Hardware

- Impresora Epson TM-T20II por USB: `POS_IMPRESORA` (ruta absoluta; por defecto `/dev/epson-pos`, regla udev sobre `/dev/usb/lp0`, o `falso` para desarrollo y pruebas), ESC/POS crudo, página de códigos PC858 para acentos y ñ (tabla propia en `hardware/dominio`; lo que no existe sale `?`). No se da de alta en CUPS. El cajón se abre con `ESC p` a través de la impresora cuando el cobro incluye efectivo, al registrar un retiro (`R`), ingreso (`Alt+I`) o pago a proveedor (`Y`) (propuesta 0009, ADR 0019), o con `G`.
- Ancho y pin del cajón en `config/impresora.json` (`columnas` 42/48, `cajon_pin` 2/5). Datos del encabezado en `config/comercio.json`; en producción, las copias vigentes están en `/var/lib/pos/config/`. Un dato faltante no imprime su línea.
- Ventana corta ante falla (RF-39, RN-13, ADR 0018): el pulso del cajón se reintenta solo si no llegó ningún byte y se descarta a los 60 s de la confirmación; el ticket se reintenta hasta 120 s desde la confirmación y después se descarta. La venta no se toca: la caja avisa y se reimprime con `Alt+P` (RF-47, propuesta 0059). Una escritura parcial no reintenta el pulso.
- Prueba de hardware: `pos-server prueba-impresora` imprime la página de prueba (encabezado, acentos, regla y corte, sin pulso); `pos-server prueba-impresora cajon` solo envía el pulso, pide el PIN del Dueño sin eco y audita `CAJON_ABIERTO` (RN-21, ADR 0018). La página de prueba no pide PIN.
- Diagnóstico de la PC (ADR 0070): `sudo -u pos pos-server diagnostico [imprimir]` revisa impresora, udev, grupos, CUPS, carpetas, reloj, disco, RAM, búsqueda, último backup, UPS y modo de ARCA con 13 renglones ✅ OK / ❌ FALLA / ⚠ AVISO; mide con una carga sintética temporal en `POS_DIR_DATOS/.diagnostico-*` (se borra); no toca nada existente ni abre la base del local; sale 0 sin ❌, 1 con ❌ y 2 si el uso o la configuración son inválidos.
- Factura impresa (RF-55, ADR 0043): tras el ticket, una Factura C por cada pago digital con CAE, cada una con su corte; sin pulso de cajón. El ticket espera el CAE hasta `EsperaCAE` = 10 s desde la confirmación (`pos/servicio`); si no llega, sale con la leyenda «Comprobante en trámite» y la factura se saca después desde `Alt+T`. La reimpresión (`Alt+P`, `Alt+T`) incluye las facturas sin espera. `entrega` (`IMPRESO`, `DIGITAL`, `RECHAZADO`): la impresión automática y `Alt+P` solo marcan `IMPRESO` si la entrega está vacía; los botones de `Alt+T` y la API sobrescriben. Dato del emisor faltante: se omite la línea.
- QR de la factura con `GS ( k` nativo (modelo 2, módulo 5, corrección M) y la URL de ARCA (`https://www.afip.gob.ar/fe/qr/?p=` + base64 del JSON v1). La TM-T20II lo soporta de forma nativa. `GS v 0` (imagen) se usa para los carteles de ofertas (ADR 0068) y para las etiquetas con modelo del Dueño (SVG revisado con lista blanca y rasterizado en la pantalla, ADR 0077); el QR de la factura sigue con `GS ( k`.
- En desarrollo, `FakeImpresora` escribe los bytes a `<POS_DIR_DATOS>/impresora-falsa.bin`; las pruebas comparan contra archivos "golden" en `testdata/escpos/`. Ninguna prueba usa la impresora real.
- Etiquetas de góndola (RF-15, ADR 0021): se imprimen con la misma `POS_IMPRESORA` en 80 mm (columnas 42/48), un corte por etiqueta, sin ventana corta; si falla, la etiqueta queda pendiente en la cola (`Alt+E`) y se reimprime. Los pesables llevan `$/kg` y `$/100 g`.
- Balanza (PC-4): lectura de etiquetas EAN-13 (formato en `config/features.json` → `balanza_ean`) y exportación de PLU a archivo para el software del fabricante (formato `generico-1` y carpeta en `config/balanza.json`; ver `docs/decisiones/0050-balanza-etiquetas-plu.md`). No hay peso en vivo por puerto serie en la fase PC.

## Pruebas

- Go: pruebas de tabla para el dominio; pruebas de integración con SQLite en un archivo temporal y adaptadores falsos.
- Frontend: Vitest para lógica (modos de teclado, detección del lector, cálculo de pesables) y Playwright para flujos de caja.
- Cada requisito que se cierra tiene al menos una prueba que cita su ID (`// RF-63`) y cubre los `CP-XX` relacionados.
- Datos de prueba de StarPOS en `testdata/starpos/` (CSV en Windows-1252, separadores `,` y `;`).

## Convenciones

- Nombres de dominio en español, iguales al documento maestro (`Venta`, `ItemVenta`, `IntentoCobro`, `Comprobante`, `CuentaCobro`). Infraestructura puede ir en inglés.
- IDs: enteros autoincrementales en SQLite; los UUID solo para claves idempotentes y tokens.
- Fechas: se guardan en UTC; se muestran y se informan a ARCA en America/Argentina/Buenos_Aires.
- Configuración: valores por defecto en `config/` del repositorio; en producción, la vigente está en `/var/lib/pos/config/`.
- Commits en español, en imperativo, con el ID de la tarea: `T-PC1-10: agrupación de escaneos`.
- Migraciones SQL numeradas en `backend/migrations/`; nunca editar una migración ya aplicada; solo hacia adelante (la vuelta atrás de una actualización restaura el backup previo, RF-74).
- Mensajes al usuario en español rioplatense, cortos y sin jerga técnica.

## Definición de terminado

Ver documento maestro, sección 12. En resumen:
- escenarios Gherkin de la etapa cumplidos y pruebas en verde;
- centavos e idempotencia respetados;
- funciona offline si corresponde;
- auditoría y PIN según RN-21;
- ayuda de atajos y `CHANGELOG` actualizados;
- cambios al documento maestro solo con aprobación.
<!-- fin CLAUDE.md -->
