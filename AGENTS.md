<!-- GENERADO por scripts/agentes/generar.py desde CLAUDE.md y .agents/. No editar a mano: editá las fuentes y regenerá. -->
# AGENTS.md — POS a medida

Instrucciones para **cualquier agente de código** (Codex, Antigravity, Cursor, Gemini CLI, Copilot, OpenCode…). Claude Code lee `CLAUDE.md` y el plugin `pos`. Las reglas son las mismas: la sección "Reglas del proyecto" de abajo es copia exacta de `CLAUDE.md`.

## Cómo se trabaja en este repositorio

1. **Una tarea del plan por sesión**, con el protocolo de `.agents/ORQUESTADOR.md` (leelo completo antes de empezar). Fases: contexto → análisis → plan (🛑 aprobación) → pruebas primero → implementación → revisión → verificación → documentación → cierre (🛑 aprobación).
2. **Comandos** (flujos). Cada uno está en `.agents/flujos/<nombre>.md`; también como skill `pos-<nombre>`:

| Flujo | Para qué | Antigravity | Codex | Claude Code |
| :--- | :--- | :--- | :--- | :--- |
| `tarea` | Trabaja una tarea completa del plan (T-PC1-05, T-PC2-03…) con el protocolo multiagente | `/pos-tarea` | `$pos-tarea` | `/pos:tarea` |
| `siguiente` | Muestra cuál es la próxima tarea del plan, si está bloqueada o necesita al Dueño, el avance de la etapa y si hay alguna tarea a medio hacer; ofrece arrancarla | `/pos-siguiente` | `$pos-siguiente` | `/pos:siguiente` |
| `retomar` | Retoma una tarea que quedó a medias (en esta u otra herramienta o agente) leyendo su registro en docs/tareas/<ID>/ESTADO.md y continúa desde el próximo paso | `/pos-retomar` | `$pos-retomar` | `/pos:retomar` |
| `analizar` | Solo la fase de análisis de una tarea | `/pos-analizar` | `$pos-analizar` | `/pos:analizar` |
| `planificar` | Fases de contexto, análisis y plan de una tarea, terminando en la parada de aprobación del plan | `/pos-planificar` | `$pos-planificar` | `/pos:planificar` |
| `implementar` | Implementa una tarea con el plan ya aprobado, con pruebas primero, y la lleva por revisión y verificación hasta la parada de cierre | `/pos-implementar` | `$pos-implementar` | `/pos:implementar` |
| `revisar` | Revisión multiagente de los cambios (de una tarea, del working tree o de un rango git) con los revisores especialistas que correspondan según la matriz | `/pos-revisar` | `$pos-revisar` | `/pos:revisar` |
| `verificar` | Verificación de la definición de terminado de una tarea | `/pos-verificar` | `$pos-verificar` | `/pos:verificar` |
| `cerrar` | Cierra una tarea verificada | `/pos-cerrar` | `$pos-cerrar` | `/pos:cerrar` |
| `corregir` | Corrige un error encontrado (en la caja, en una prueba o en el piloto) reproduciéndolo primero con una prueba que falla, sin ampliar el alcance, con revisión y verificación | `/pos-corregir` | `$pos-corregir` | `/pos:corregir` |
| `migracion` | Crea una migración SQL nueva y segura (numerada, solo hacia adelante, con tablas y columnas del modelo 7.2, índices únicos y protección de tablas de solo agregado) con su prueba de integración | `/pos-migracion` | `$pos-migracion` | `/pos:migracion` |
| `decision` | Registra una decisión técnica como ADR numerado en docs/decisiones/ (contexto, opciones, decisión, consecuencias) y actualiza CLAUDE.md si la decisión lo cambia | `/pos-decision` | `$pos-decision` | `/pos:decision` |
| `proponer-cambio` | Redacta una propuesta de cambio al documento maestro (docs/analisis-funcional.md) en docs/propuestas/ con el texto actual, el texto propuesto, el motivo y el impacto, y espera la aprobación del Dueño sin editar el documento | `/pos-proponer-cambio` | `$pos-proponer-cambio` | `/pos:proponer-cambio` |
| `persona` | Prepara la guía paso a paso para la parte [Persona] de una tarea, lo que solo puede hacer el Dueño (medir RAM, imprimir en la TM-T20 real, transferencias reales, instalar en la PC del local, restaurar en otra PC), y registra el resultado que informa | `/pos-persona` | `$pos-persona` | `/pos:persona` |
| `trazabilidad` | Informe de trazabilidad | `/pos-trazabilidad` | `$pos-trazabilidad` | `/pos:trazabilidad` |
| `estado` | Tablero del proyecto | `/pos-estado` | `$pos-estado` | `/pos:estado` |
| `cierre-etapa` | Verifica si una etapa (PC-1…PC-6, AND-1…AND-3) cumple su criterio de cierre de la sección 9 del documento maestro antes de empezar la siguiente | `/pos-cierre-etapa` | `$pos-cierre-etapa` | `/pos:cierre-etapa` |

   En Gemini CLI: `/pos:<nombre>`. En cualquier otra herramienta: pedí "seguí `.agents/flujos/<nombre>.md` con <argumento>".
3. **Roles / subagentes** (`.agents/roles/`). Si tu herramienta tiene subagentes, delegá en ellos; si no, trabajá en modo secuencial (anunciando `▶ Rol: <rol>` y leyendo su archivo):

| Rol | Edita | Qué hace |
| :--- | :--- | :--- |
| `analista-requisitos` | solo lectura | Analiza una tarea del plan contra el documento maestro y devuelve los RF/RN/CP/HU y escenarios Gherkin en alcance, lo que queda fuera, las reglas de CLAUDE.md que aplican y los huecos que hay que preguntar |
| `arquitecto` | solo lectura | Diseña el plan técnico de una tarea respetando la arquitectura hexagonal del POS (módulos, puertos y adaptadores real/falso, migraciones SQLite, outbox, máquinas de estados) y lista archivos, riesgos, ADR y revisores |
| `dev-backend` | edita | Implementa en Go (backend/) lo mínimo necesario para poner en verde las pruebas del plan aprobado, con arquitectura hexagonal, net/http estándar, SQLite modernc, outbox idempotente, dinero en centavos y logs sin secretos |
| `dev-frontend` | edita | Implementa en frontend/ (Svelte 5 con runas, TypeScript, Vite, Tailwind 4) la caja y las pantallas, los modos de teclado Escaneo/Búsqueda/Modal, la detección del lector y el consumo de la API y el WebSocket, poniendo en verde las pruebas Vitest y Playwright |
| `documentador` | edita | Actualiza la documentación de una tarea terminada (entrada en CHANGELOG.md, ayuda de atajos y config/atajos.json si hay teclas nuevas, ADR en docs/decisiones, propuestas de cambio al documento maestro en docs/propuestas, versiones del stack en CLAUDE.md cuando corresponde) y redacta el mensaje de commit |
| `investigador-apis` | solo lectura | Verifica en la documentación oficial vigente cómo funcionan los sistemas externos y librerías (ARCA WSAA/WSFEv1, Mercado Pago Orders y Payments, Epson ESC/POS, SQLite/modernc, Svelte 5, Tauri, Playwright, Google Drive, Open Food Facts) y devuelve un resumen con fuentes |
| `orquestador` | edita | Conduce una tarea del plan de punta a punta (contexto, análisis, plan, pruebas, implementación, revisión, verificación, documentación y cierre) delegando en los roles especialistas y parando para la aprobación del plan y del cierre |
| `qa-pruebas` | edita | Diseña el plan de pruebas trazado a RF/CP/escenarios y escribe las pruebas automáticas (Go de tabla e integración con SQLite temporal y adaptadores falsos, golden files ESC/POS, Vitest, Playwright) que deben fallar antes de implementar |
| `revisor-alcance` | solo lectura | Verifica que el diff haga exactamente lo que pide la tarea del plan y su análisis, sin adelantar funciones de etapas posteriores, que cada escenario Gherkin y CP de la etapa en curso tenga prueba, que no se haya editado el documento maestro y que los nombres coincidan con el documento |
| `revisor-caja` | solo lectura | Revisa la experiencia de caja del POS (modos de teclado Escaneo/Búsqueda/Modal, detección del lector por velocidad y destino de cada lectura RN-15, config/atajos.json y ayuda H con teclas de etapas posteriores deshabilitadas, captura de teclas RNF-16, sonidos, último ítem destacado, velocidad < 300 ms, offline, mensajes en rioplatense) |
| `revisor-datos` | solo lectura | Revisa la capa de datos del POS (SQLite WAL con PRAGMAs, una conexión de escritura y pool de lectura, migraciones numeradas solo hacia adelante, transacciones, outbox en la misma transacción, tablas de registro de solo agregado, índices únicos de uso único y de productos activos, fechas UTC) |
| `revisor-dinero` | solo lectura | Revisa que todo importe, cantidad y porcentaje respete las reglas de dinero del POS (centavos int64, milésimas, puntos básicos, redondeo mitad lejos de cero solo en shared/dinero, precios calculados hacia arriba, prorrateo exacto RN-08, pesables RN-06, formato $1.250,50) |
| `revisor-fiscal` | solo lectura | Revisa la facturación electrónica ARCA del POS (Factura C y NC C multi-CUIT, una factura por cada pago digital RN-04, CUIT de la cuenta que cobró RN-16, validaciones al abrir el cobro, CondicionIVAReceptorId, cola por CUIT+PV, número guardado antes de FECAESolicitar y FECompConsultar antes de reintentar, estados del comprobante, topes de Monotributo) |
| `revisor-pagos` | solo lectura | Revisa cobros y pagos del POS (máquina de estados del intento de cobro, external_reference venta-{id}-{intento}, X-Idempotency-Key UUID por intento, consultar antes de reintentar, pago de uso único, outbox al menos una vez con manejadores idempotentes, pagos mixtos, modo Manual RF-77, fiado y cuenta corriente) |
| `revisor-seguridad` | solo lectura | Revisa seguridad del POS (secretos nunca en repo ni logs, cifrado AES-256-GCM con la clave de datos, Argon2id para PIN y frase del Dueño, permisos 0600, PIN y auditoría según RN-21, LOG_AUDITORIA de solo agregado, API que nunca devuelve secretos, backend en 127.0.0.1, tokens por dispositivo) |
| `verificador` | solo lectura | Corre la verificación final de una tarea (make test, make lint, make test-e2e cuando toca la caja, guardarraíles, trazabilidad) y recorre la definición de terminado del documento maestro y de CLAUDE.md, dejando evidencia en 05-verificacion.md |

4. **Skills de dominio** (`.agents/skills/<skill>/SKILL.md`, formato Agent Skills). Leé las que apliquen antes de programar:

| Skill | Tema |
| :--- | :--- |
| `arca-wsfev1` | Facturación electrónica ARCA para monotributistas del POS |
| `backend-go` | Convenciones del backend Go del POS |
| `dinero-centavos` | Reglas y patrones de dinero del POS |
| `documentacion-cambios` | Cómo documentar en el POS |
| `escpos-tm-t20` | Impresión en la Epson TM-T20 por USB con ESC/POS crudo sobre /dev/epson-pos |
| `frontend-svelte` | Convenciones del frontend del POS |
| `hexagonal-puertos` | Arquitectura hexagonal del POS |
| `importador-starpos` | Importador del catálogo de StarPOS desde CSV |
| `maquinas-estados` | Las tres máquinas de estados explícitas del POS (venta, intento de cobro y comprobante fiscal, documento maestro 7.4) como tablas de transición en Go, con actualización controlada en SQLite, invariantes y pruebas exhaustivas de transiciones válidas e inválidas |
| `mercadopago-orders` | Integración de Mercado Pago del POS |
| `outbox-idempotente` | Patrón Transactional Outbox del POS |
| `seguridad-secretos` | Seguridad del POS |
| `sqlite-migraciones` | Cómo usar SQLite en el POS |
| `teclado-lector` | Modos de teclado de la caja (Escaneo, Búsqueda, Modal), mapa de atajos de config/atajos.json basado en StarPOS, ayuda H con teclas de etapas posteriores deshabilitadas, detección del lector de códigos por velocidad de ráfaga, destino de cada lectura según RN-15, orden de búsqueda de códigos RN-20 y captura de teclas sin que el navegador las robe (RNF-16) |
| `trazabilidad-gherkin` | Cómo trazar requisitos a pruebas en el POS |

5. **Registro** de cada tarea en `docs/tareas/<ID>/` (`ESTADO.md` es el traspaso entre agentes y herramientas).
6. **Guardarraíles** antes de cerrar: `python3 scripts/agentes/guardarrailes.py --base <commit-base>`; trazabilidad: `python3 scripts/agentes/trazabilidad.py --tarea <ID>`; estado del plan: `python3 scripts/agentes/estado.py`.
7. **Nunca**: editar `docs/analisis-funcional.md` (se propone en `docs/propuestas/`), ampliar el alcance, saltear una parada, `git push` sin pedido, secretos en repo/logs.

---

## Reglas del proyecto (copia de `CLAUDE.md`)

<!-- inicio CLAUDE.md -->
# CLAUDE.md — POS a medida (reemplazo de StarPOS)

Sistema de punto de venta para un almacén, verdulería y fiambrería en Argentina. Corre en una PC con Linux Mint. Primero se construye la **versión PC completa** (etapas PC-1 a PC-6) y después la **fase Android como PWA** (AND-1 a AND-3).

## Documentos que mandan

- `docs/analisis-funcional.md`: documento maestro (v3.3). Es la fuente de verdad de requisitos (`RF-XX`), reglas (`RN-XX`), casos de uso y pruebas (`CP-XX`).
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
- **Frontend:** Svelte 5 (runas) + TypeScript + Vite + Tailwind CSS 4, en `frontend/`, con `pnpm` y Node LTS. Se usa en la PC con Tauri 2 (`docs/decisiones/0001-interfaz-pc.md`; Chromium en kiosco queda como plan B opcional) y, más adelante, como PWA.
  - Versiones exactas (`pnpm-lock.yaml` versionado, `pnpm install --frozen-lockfile`): Node 26.14.0 (solo para compilar; `devEngines`), pnpm 12.25.1, svelte 5.59.2, vite 8.4.0, `@sveltejs/vite-plugin-svelte` 7.3.2, tailwindcss y `@tailwindcss/vite` 4.3.5, typescript 6.0.3 (no 7: incompatible con svelte-check y typescript-eslint), vitest 5.1.2, `@playwright/test` 1.65.2, svelte-check 4.7.9, eslint 10.16.0 + `@eslint/js` 10.0.1, typescript-eslint 8.74.0, eslint-plugin-svelte 3.24.1, svelte-eslint-parser 1.13.0, globals 17.15.0, `@types/node` 26.6.11.
  - Tauri (ADR 0001): `@tauri-apps/cli` 2.13.0; crates `tauri` 2.13.0 y `tauri-build` 2.8.0 (`rust-version` 1.92, `Cargo.lock` versionado), en `frontend/src-tauri/`.
  - El build de Vite va embebido en el binario (`make build`): la PC del local no necesita Node.
- **Comunicación:** HTTP JSON + WebSocket. Toda función disponible en la PC tiene que estar expuesta por API, porque la fase Android reutiliza el mismo backend.

## Comandos

- `make dev`: backend + frontend en modo desarrollo con adaptadores falsos.
- `make test`: pruebas unitarias y de integración (Go + Vitest). Tiene que pasar antes de cerrar una tarea.
- `make test-e2e`: flujos de caja con Playwright (más lentos). Tiene que pasar antes de cerrar una tarea que toque la caja.
- `make lint`: `go vet`, `staticcheck`, `eslint`, `svelte-check`.
- `make build`: binario + frontend compilado en `dist/`.

Antes de la primera prueba del frontend: `make frontend-deps` (y una vez `pnpm exec playwright install chromium` en `frontend/`). `make dev` corre el backend en `127.0.0.1:7070` y Vite en `http://127.0.0.1:5173/`; `make test` suma Vitest y `scripts/interfaz/medir-ram_test.sh`; `make lint` suma eslint y svelte-check. Para medir la interfaz en la PC del local: `make paquete-medicion` (y `make build-tauri` en Mint).

## Arquitectura (hexagonal)

- Módulos en `backend/internal/`: `shared`, `pos`, `catalogo`, `ofertas`, `pagos`, `fiscal`, `hardware`, `contabilidad`, `compras_ia`, `backups`.
- El dominio no importa adaptadores. Cada sistema externo es un **puerto** (interfaz) con un adaptador real y uno falso: impresora, cajón, balanza, ARCA, Mercado Pago, terminal de tarjeta, API de códigos, LLM, Google Drive.
- Los efectos posteriores a confirmar una venta (facturar, imprimir, auditar) van por el **outbox**: el evento se guarda en la misma transacción que la venta y lo procesan workers. El outbox entrega **al menos una vez**: cada manejador tiene que ser idempotente. Nunca llamar a ARCA o a la impresora dentro de la transacción de la venta.
- Hay tres máquinas de estados explícitas (documento maestro 7.4): **venta**, **intento de cobro** y **comprobante fiscal**. El estado fiscal vive en cada comprobante, no en la venta. No agregar estados sin actualizar el diagrama (con aprobación).
- Los modos de teclado y la detección del lector viven en el frontend (`frontend/src/teclado/`); el backend valida las reglas igual (por ejemplo, rechaza agregar ítems a una venta con un cobro abierto).

## Reglas que no se rompen

- **Dinero en centavos `int64`**, cantidades en milésimas y porcentajes en puntos básicos. Nada de `float` para importes. El redondeo (al centavo, **mitad lejos de cero**) vive solo en `shared/dinero`. El redondeo de precios calculados (costo + margen, aumento por %) es siempre hacia arriba al múltiplo (RF-40, propuesta 0002); los cobros no se redondean.
- **Una factura por cada pago digital** (RN-04): una venta mixta puede tener varios comprobantes; el efectivo y el fiado no se facturan salvo con `C`.
- **Validaciones fiscales al abrir el cobro**, con el cliente presente: cuenta cuyo CUIT tenga los rubros del ticket (`CUIT_RUBRO`), DNI desde el tope de RN-09 (**igual o superior**), condición IVA. El worker fiscal solo verifica.
- **Idempotencia** en toda operación externa:
  - ARCA: guardar el número antes de `FECAESolicitar` y consultar `FECompConsultar` antes de reintentar.
  - Mercado Pago: cada orden es un `INTENTO_COBRO`; `external_reference = venta-{id}-{intento}` (MP la exige única por orden) y `X-Idempotency-Key` = UUID del intento. **Nunca usar el id de venta como clave**: si una orden vence, el próximo intento lleva clave y referencia nuevas.
  - Terminales: `Consultar` por intento antes de reintentar.

  Nunca reintentar un cobro a ciegas.
- **Un pago externo, una venta**: `UNIQUE` sobre el ID externo del pago; en tarjeta Manual, `UNIQUE(cuenta, lote, cupón)`.
- **ARCA**: todo `FECAESolicitar` lleva `CondicionIVAReceptorId` (5 = Consumidor Final por defecto). Una cola por CUIT + Punto de Venta. El CUIT emisor es el dueño de la cuenta que cobró (RN-16).
- **Pruebas automáticas** (`make test`, `make test-e2e`): nunca ARCA producción, nunca credenciales reales de Mercado Pago, nunca la impresora real. Se usan homologación o adaptadores falsos. Las pruebas manuales que el plan marca **[Persona]** (impresión real en T-PC1-17, transferencias reales en T-PC2-01) las hace el Dueño, fuera de `make test`, y sus credenciales nunca entran al repositorio.
- **Secretos** (certificados, tokens, claves) nunca en el repositorio ni en logs. Se cifran (AES-256-GCM) con la **clave de datos** local (`/var/lib/pos/secretos/clave-datos`, `0600`); la **frase del Dueño** solo cifra backups (RNF-04). Las rutas son configurables: en pruebas se usan carpetas temporales.
- **Auditoría**: las acciones de RN-21 quedan en `LOG_AUDITORIA` y las que lo indican piden PIN del Dueño. Las tablas de registro (ventas, pagos, comprobantes, movimientos, historial, outbox, auditoría) son de solo agregado: nunca se borran.
- **Offline primero**: efectivo, fiado, medios en modo Manual, búsqueda y cierre funcionan sin internet.
- **Teclado** (RN-15): el mapa de atajos vive en `config/atajos.json` (documento maestro sección 5). En modo Escaneo las letras son comandos; en Búsqueda y Modal no. Una lectura del lector (ráfaga a menos de `lector_umbral_ms` terminada en `Enter`):
  - en Escaneo y Búsqueda, se agrega al ticket;
  - en un modal con campo de código (alta de producto, consultor, compras), llena ese campo;
  - en el modal de cobro, el recuadro de pesable y los demás modales, se ignora con sonido de error.
- **Red**: en la fase PC el backend escucha solo en `127.0.0.1`.

## Hardware

- Impresora Epson TM-T20II por USB: `POS_IMPRESORA` (ruta absoluta; por defecto `/dev/epson-pos`, regla udev sobre `/dev/usb/lp0`, o `falso` para desarrollo y pruebas), ESC/POS crudo, página de códigos PC858 para acentos y ñ (tabla propia en `hardware/dominio`; lo que no existe sale `?`). No se da de alta en CUPS. El cajón se abre con `ESC p` a través de la impresora cuando el cobro incluye efectivo, al registrar un retiro (`R`), ingreso (`Alt+I`) o pago a proveedor (`Y`) (propuesta 0009, ADR 0019), o con `G`.
- Ancho y pin del cajón en `config/impresora.json` (`columnas` 42/48, `cajon_pin` 2/5). Datos del encabezado en `config/comercio.json`; en producción, las copias vigentes están en `/var/lib/pos/config/`. Un dato faltante no imprime su línea.
- Ventana corta ante falla (RF-39, RN-13, ADR 0018): el pulso del cajón se reintenta solo si no llegó ningún byte y se descarta a los 60 s de la confirmación; el ticket se reintenta hasta 120 s desde la confirmación y después se descarta. La venta no se toca: la caja avisa y se reimprime con `P` (RF-47). Una escritura parcial no reintenta el pulso.
- Prueba de hardware: `pos-server prueba-impresora` imprime la página de prueba (encabezado, acentos, regla y corte, sin pulso); `pos-server prueba-impresora cajon` solo envía el pulso, pide el PIN del Dueño sin eco y audita `CAJON_ABIERTO` (RN-21, ADR 0018). La página de prueba no pide PIN.
- QR de la factura con `GS ( k` si el modelo lo soporta; si no, como imagen (`GS v 0`). La TM-T20II lo soporta de forma nativa.
- En desarrollo, `FakeImpresora` escribe los bytes a `<POS_DIR_DATOS>/impresora-falsa.bin`; las pruebas comparan contra archivos "golden" en `testdata/escpos/`. Ninguna prueba usa la impresora real.
- Balanza (PC-4): lectura de etiquetas EAN-13 (formato en `config/features.json` → `balanza_ean`) y exportación de PLU a archivo para el software del fabricante. No hay peso en vivo por puerto serie en la fase PC.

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
