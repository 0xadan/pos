# CLAUDE.md — POS a medida (reemplazo de StarPOS)

Sistema de punto de venta para un almacén, verdulería y fiambrería en Argentina. Corre en una PC con Linux Mint. Primero se construye la **versión PC completa** (etapas PC-1 a PC-6) y después la **fase Android como PWA** (AND-1 a AND-3).

## Dónde está cada cosa

- **`docs/sistema/README.md`: cómo está hecho hoy. Leerlo antes de tocar código**, y desde ahí solo el módulo, el flujo o la receta que haga falta.
- **`docs/sistema/` se actualiza en el mismo commit que el cambio**, también al eliminar algo.
- `.claude/rules/<tema>.md`: el detalle de las reglas. Cada una se carga sola al leer o editar un archivo de su tema (tabla al final).
- `docs/analisis-funcional.md`: documento maestro (v3.67). Es la fuente de verdad de requisitos (`RF-XX`), reglas (`RN-XX`), casos de uso y pruebas (`CP-XX`).
- `docs/PLAN_IMPLEMENTACION.md`: lista de tareas en orden. **Trabajar una tarea por sesión.**
- `docs/decisiones/`: decisiones técnicas (ADR). Si una cambia algo de este archivo o de `.claude/rules/`, se actualiza ahí.
- `CHANGELOG.md`: anotar cada cambio visible.

Antes de programar una tarea: leer su entrada en el plan y las secciones del documento maestro que cita. Si algo no está en el documento, **preguntar**; no inventar requisitos ni ampliar el alcance. **No editar el documento maestro por cuenta propia**: si hace falta un cambio, proponerlo y esperar la aprobación del Dueño.

Los escenarios Gherkin llevan la etiqueta de su etapa (`@PC-1`, `@PC-4`…). Una tarea cumple solo los escenarios de la etapa en curso; las teclas de etapas posteriores se muestran deshabilitadas en la ayuda `H`.

**El código escrito a mano se edita con Edit o Write**: con `sed -i` o un guion no se cargan las reglas del tema. No vale para los generadores del repo (`generar.py`, `gofmt`).

## Stack

- **Backend:** Go, un solo binario (`backend/cmd/server`), `net/http` estándar sin framework, SQLite sin CGO, migraciones propias.
- **Frontend:** Svelte 5 (runas) + TypeScript + Vite + Tailwind CSS 4 en `frontend/`; en la PC, ventana Tauri 2. El build va embebido en el binario.
- **Comunicación:** HTTP JSON + WebSocket. Toda función de la PC está expuesta por API: la fase Android reutiliza el mismo backend.
- **Versiones fijas** en `.claude/rules/dependencias.md` (sqlite en `base-de-datos.md`; cripto y terminal en `seguridad.md`). Sumar una librería pide aprobación del Dueño; cambiar una versión, una decisión en `docs/decisiones/`.

## Comandos

- `make dev`: backend + frontend con adaptadores falsos (`127.0.0.1:7070` y `http://127.0.0.1:5173/`). Antes, una vez: `make frontend-deps`.
- `make test`: todas las pruebas unitarias y de integración. En verde antes de cerrar una tarea.
- `make test-frontend`: Vitest, eslint y svelte-check. En las tandas de pantalla reemplaza a `make test`, que junto con `make lint` se corre una vez, al cierre.
- `make test-e2e`: Playwright. En verde antes de cerrar una tarea que toque la caja; `SPEC="e2e/<archivo>.spec.ts"` corre solo esas. En el cierre de una pantalla, las de `scripts/agentes/specs_afectadas.py <commit-base> <ID>` (la suite entera si dice `TODAS`). Nunca dos a la vez.
- `make lint`: `go vet`, `staticcheck`, `eslint`, `svelte-check` y documentación al día (si falla: `python3 -B scripts/documentacion/generar.py`).
- `python3 scripts/agentes/suite.py make test`: corre cualquier suite y muestra solo resumen y fallas; la salida entera queda en un archivo.
- `make build`: binario + frontend compilado en `dist/`.

Detalle (partes en paralelo, topes, candado, CI): `.claude/rules/pruebas.md`.

## Skills por área

Antes de agregar, editar o eliminar algo, cargar las de la fila que se toca (solo esas), también para un cambio chico. Las del proyecto son `pos:<nombre>` (`.agents/skills/`); las externas están en `.claude/skills/`.

| Se toca | Del proyecto | Externa especializada |
| :--- | :--- | :--- |
| Backend Go (servicio, ruta, módulo) | `backend-go`, `hexagonal-puertos` | `golang-design-patterns` |
| Pantalla o componente | `frontend-svelte`, `diseno-pantallas`; `teclado-lector` si hay teclas | `svelte-core-bestpractices` al programar; `impeccable` al diseñar algo nuevo; `web-design-guidelines` al revisar |
| Base de datos | `sqlite-migraciones` | — |
| Plata, cobros, facturas, estados, outbox | `dinero-centavos`, `mercadopago-orders`, `arca-wsfev1`, `maquinas-estados`, `outbox-idempotente` | — |
| Impresión, importador | `escpos-tm-t20`, `importador-starpos` | — |
| PIN, permisos, secretos, rutas nuevas | `seguridad-secretos` | `security-audit`, solo si el cambio abre un acceso nuevo o toca claves (es larga) |
| Reordenar o sacar módulos | `hexagonal-puertos` | `improve-codebase-architecture` |
| Documentación | `documentacion-cambios` | Para un documento nuevo o reescrito: `technical-writing` y `reviewing-technical-prose`; `documenting-contracts` (rutas), `diagramming-processes` (flujos). Para actualizar unas líneas, ninguna |

Si una externa contradice este archivo, una regla de `.claude/rules/`, un ADR, el lienzo o una skill del proyecto, gana lo del proyecto. Una externa no autoriza a sumar dependencias, cambiar el diseño ni ampliar el alcance.

## Arquitectura (hexagonal)

- Módulos en `backend/internal/`: `shared`, `pos`, `catalogo`, `ofertas`, `pagos`, `fiscal`, `hardware`, `contabilidad`, `compras_ia`, `backups`.
- El dominio no importa adaptadores. Cada sistema externo es un **puerto** (interfaz) con un adaptador real y uno falso: impresora, cajón, balanza, ARCA, Mercado Pago, terminal de tarjeta, API de códigos, LLM, Google Drive.
- Lo que pasa después de confirmar una venta (facturar, imprimir, auditar) va por el **outbox**, guardado en la misma transacción. Entrega al menos una vez: cada manejador es idempotente. Nunca llamar a ARCA o a la impresora dentro de la transacción de la venta.
- Cuatro máquinas de estados (documento maestro 7.4): venta, intento de cobro, comprobante fiscal y cobro recibido. El estado fiscal vive en cada comprobante, no en la venta. No se agregan estados sin actualizar el diagrama, con aprobación.

## Reglas que no se rompen

Una línea cada una; el detalle y las excepciones están en `.claude/rules/`. Si se toca el tema, leer la regla entera.

**Plata**
- Dinero en centavos `int64`, cantidades en milésimas, porcentajes en puntos básicos; nada de `float`. El redondeo vive solo en `shared/dinero`; los cobros no se redondean.
- El precio y el costo de un producto cambian solo dentro de `catalogo`, con historial y propagando al grupo de precio; un camino nuevo usa `cambiarPreciosTx` dentro de `enTxConPrecios` (avisa a `ofertas`, ADR 0153).
- Un precio redondeado nunca queda por debajo del costo cargado.
- Un pago externo se usa una sola vez, en una venta o en un cobro de cuenta (`UNIQUE` sobre su ID; en tarjeta a mano, cuenta + lote + cupón).
- Toda consulta sobre pagos de la caja mira `intento_cobro` e `intento_cobro_cc`; para saber si un pago externo ya se usó, también `pago.id_externo` (`PagoExternoUsado`).

**Idempotencia**
- Toda operación externa es idempotente. Nunca reintentar a ciegas un cobro, una factura ni una devolución de plata: primero se consulta (Mercado Pago, terminal, ARCA).
- Cada intento de cobro lleva clave y referencia propias; nunca el id de venta como clave.
- Cobro de cuenta, devolución, corrección de deuda inicial y anulación de cobro llevan `clave_solicitud` única.
- ARCA: el número se guarda antes de `FECAESolicitar`, y antes de reintentar se consulta `FECompConsultar`.

**Facturas**
- Una factura por cada pago digital, con el CUIT de la cuenta que cobró. El efectivo y el fiado se facturan solo a pedido.
- Lo fiscal se valida al abrir el cobro, con el cliente presente y sin consultar ARCA; el worker solo verifica.
- La suma de Notas de Crédito nunca supera el monto de la factura, y la factura cambia de estado solo con el CAE de la NC.
- Un solo número en vuelo por CUIT + Punto de Venta + tipo; un rechazo lo libera solo si no hubo un envío previo sin consultar.
- Un cobro recibido o un pago a mano con cualquier duda de duplicado no se factura solo: queda «A revisar» o espera a que el Dueño elija.
- Si un fiado está facturado se lee de `cargo_cc_facturacion`, nunca de `movimiento_cc.facturado`.
- El instalador nunca elige `produccion` solo, y el servidor no arranca si `POS_ARCA` no coincide con el entorno guardado en la base.

**PIN, secretos y registros**
- Secretos (certificados, tokens, claves) nunca en el repositorio ni en logs; se guardan cifrados (AES-256-GCM).
- El nombre de quien pagó o debe no va a logs, WebSocket ni a la IA; ningún token va en una URL ni en logs.
- La frase del Dueño no se guarda, solo su clave derivada cifrada; la clave privada de firma vive fuera del repo.
- Nunca se borran la copia previa a una actualización ni las que no subieron a Drive.
- Las acciones de RN-21 quedan en `LOG_AUDITORIA`, y las que lo indican piden PIN del Dueño.
- Las tablas de registro (ventas, pagos, comprobantes, movimientos, historial, outbox, auditoría) son de solo agregado: nunca se borran.
- En la fase PC, el backend escucha solo en `127.0.0.1`: la caja en `:7070` y los celulares en `:7071`, detrás de `tailscale serve` (ADR 0142). A internet salen solo las consultas de `.claude/rules/consultas-externas.md`.

**Caja y pantalla**
- Offline primero: efectivo, fiado, medios en modo Manual, búsqueda y cierre funcionan sin internet.
- Toda acción se puede hacer con mouse; los atajos (`config/atajos.json`) y el lector son aceleradores.
- Primero el diseño, después el código: lo que no tiene lámina en el lienzo «POS desde cero» (`docs/diseno/desde-cero/`) se dibuja y se aprueba antes (`/pos:disenar`; caja, cobro, ofertas y cierre, solo el Dueño).

**Pruebas y base**
- Ninguna prueba automática usa ARCA producción, credenciales reales, la impresora real, las fuentes de códigos, Google Drive ni Gemini reales.
- Nunca editar una migración ya aplicada; solo hacia adelante.

## Convenciones

- Nombres de dominio en español, iguales al documento maestro (`Venta`, `ItemVenta`, `IntentoCobro`, `Comprobante`, `CuentaCobro`). Infraestructura puede ir en inglés.
- Fechas en UTC en la base; se muestran y se informan a ARCA en America/Argentina/Buenos_Aires.
- Commits en español, en imperativo, con el ID de la tarea: `T-PC1-10: agrupación de escaneos`.
- Mensajes al usuario en español rioplatense, cortos y sin jerga técnica.

## Definición de terminado

Ver documento maestro, sección 12. En resumen:
- escenarios Gherkin de la etapa cumplidos y pruebas en verde;
- centavos e idempotencia respetados;
- funciona offline si corresponde;
- auditoría y PIN según RN-21;
- ayuda de atajos, `CHANGELOG` y `docs/sistema/` actualizados;
- cambios al documento maestro solo con aprobación.

## Reglas por tema (`.claude/rules/`)

Se cargan solas al leer o editar un archivo que coincide. Para planificar sin abrir código, o después de un resumen del chat, leerlas a mano.

| Archivo | Cubre |
| :--- | :--- |
| `dinero.md` | Redondeo, grupos de precio, rentabilidad |
| `cobros.md` | Idempotencia de cobros, Mercado Pago, cuenta corriente, Cierre Z |
| `arca.md` | Facturas, notas de crédito, receptor, topes, conexión con ARCA |
| `base-de-datos.md` | SQLite, migraciones, outbox, estados |
| `impresion.md` | Impresora, cajón, factura impresa, etiquetas, carteles, balanza |
| `pantalla.md` | Interfaz, diseño, teclado y lector |
| `seguridad.md` | Secretos, PIN, permisos, auditoría |
| `consultas-externas.md` | Qué sale a internet, cuándo y con qué datos; IA |
| `instalacion.md` | Copias, actualizaciones firmadas, Drive, configuración, diagnóstico |
| `pruebas.md` | Qué no toca una prueba, cómo corren las suites |
| `dependencias.md` | Versiones exactas |
