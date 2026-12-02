# Análisis — T-PC1-08 Frontend base, WebSocket y decisión de interfaz

## Tarea (del plan)
> Esqueleto Svelte en `frontend/` con Vitest y Playwright, WebSocket, sesión por dispositivo, empaquetado Tauri y modo kiosco para comparar. Se suman al `Makefile` las pruebas y el lint del frontend. **[Persona]** medir RAM en la PC del local (RNF-02) y verificar que lleguen todas las teclas de la sección 5 en las dos opciones (RNF-16).
>
> *Acepta:* `docs/decisiones/0001-interfaz-pc.md` con los números medidos, la tabla de teclas verificadas (CP-46) y la opción elegida.

Marcas: [Persona] (medición de RAM y verificación de teclas en la PC del local) / [Bloquea: pendiente 9] → resuelto en forma aproximada por el Dueño (todo en uno táctil, CPU de entrada, 8 GB RAM, HDD; ver `ESTADO.md`). Los números reales siguen siendo [Persona].

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RNF-02 | En la PC real, caja abierta y ticket de 50 ítems: backend ≤ 100 MB RSS; interfaz medida igual; se elige la de menor consumo que cumpla RNF-01 y capture todos los atajos; backend + interfaz ≤ 50 % de la RAM libre con el SO en reposo. Resultado en ADR 0001. | Total: preparar las dos opciones, el método de medición y el ADR; los números los mide el Dueño. Ver hueco 1 (la caja con 50 ítems todavía no existe). |
| RNF-16 | Todas las teclas de la sección 5 se capturan en la interfaz elegida (incluidas `F3`, `F6`, `F7`, `F11`, `Alt+E`, `Alt+T`, `Alt+V`) sin menús ni diálogos del navegador o del escritorio. "Se verifica en T-PC1-08". | Total: bloqueo de atajos del navegador/WebView + página o modo de verificación de teclas + tabla en el ADR. |
| Sección 5 (último párrafo) | Se bloquean `F5`, `Ctrl+R`, `F12` y los atajos propios del navegador o del escritorio. `F4` y `F12` eliminados por "pantalla fija en kiosco". | Total en cuanto a bloqueo/captura. El mapa `config/atajos.json`, modos e indicador son de T-PC1-11. |
| RNF-01 | Escaneo y agregado < 300 ms. | Solo como condición de la elección (RNF-02 la cita). No hay escaneo real todavía: ver hueco 1. |
| RNF-04 | "Token por dispositivo para PWA y visor"; backend solo en `127.0.0.1` en PC-1; nunca secretos en logs. | Parte "sesión por dispositivo" para el dispositivo `CAJA` («Caja PC»). Visor (PC-5) y PWA (AND-1) fuera. El token de sesión es secreto: hash en `dispositivo.token_hash`, nunca en logs (ADR 0005 dejó pendiente agregar `sesion` a las claves sensibles si el token viaja con ese nombre). |
| S5 / 10.1 | Svelte + Vite + Tailwind; Tauri o navegador en kiosco; backend expone todo por HTTP + WebSocket; estructura `frontend/src/{components,views,teclado,stores}`, `frontend/src-tauri/` solo si 0001 elige Tauri. | Esqueleto de carpetas y build; `src-tauri/` existe durante la comparación (ver hueco 9 sobre si queda o se borra). |
| 10.2 riesgos | Tauri/WebKitGTK consume más de lo esperado → medir; kiosco se queda con atajos (`F7` caret browsing, `F11`, `F3`, `F6`, `Alt+E`/`Alt+F`) → Tauri o reasignar en `atajos.json`. | Total: es exactamente la comparación de esta tarea. |
| 13.5 | Instalación: login automático y caja a pantalla completa según ADR 0001. | Solo la decisión; los scripts de instalación son de T-PC1-26. |
| RN-21 / RF-46 | Acciones sensibles auditadas con dispositivo; "Cambio de configuración, feature flags o usuarios" con PIN y auditoría. | Solo si el alta/emparejamiento del dispositivo se considera cambio de configuración (hueco 3). Además, desde esta tarea el `dispositivo_id` de la auditoría sale de la sesión y no del «Caja PC» fijo. |
| CLAUDE.md Comandos | `make dev` (backend + frontend), `make test` (Go + Vitest), `make test-e2e` (Playwright), `make lint` (+ eslint), `make build` (binario + frontend en `dist/`). | Total. |

### Escenarios de la etapa en curso
- No hay escenarios Gherkin `@PC-1` que esta tarea cumpla por sí sola. Los de HU-01 sobre atajos, modos y lector (RF-27, RN-15) son de T-PC1-10/11; esta tarea solo garantiza que las teclas **lleguen** a la página.

### Casos de prueba del criterio *Acepta*
- CP-46 "Atajos capturados" — con la interfaz elegida, todas las teclas de la sección 5 llegan a la caja sin abrir menús ni diálogos del navegador o del escritorio. Verificación [Persona] en la PC del local, en las dos opciones; resultado como tabla en ADR 0001. Parte automatizable: Vitest/Playwright sobre el manejador que hace `preventDefault` de las teclas de la lista (no prueba los atajos del escritorio ni del navegador en kiosco).

### Reglas de CLAUDE.md que aplican
- Stack: Svelte 5 (runas) + TS + Vite + Tailwind 4, `pnpm`, Node LTS; **versiones fijas anotadas en CLAUDE.md con aprobación del Dueño** al incorporar cada librería (incluye `github.com/coder/websocket`, Tauri 2 y su toolchain, Vitest, Playwright, eslint).
- Comunicación HTTP JSON + WebSocket; toda función expuesta por API (PWA futura).
- Red: backend solo en `127.0.0.1`; `ProtegerOrigen` (ADR 0003/0006) exige Host y Origin exactos → afecta al servidor de desarrollo de Vite, a Tauri y al upgrade del WebSocket (hueco 6).
- Secretos: token de sesión nunca en repo ni logs; solo su hash en la base.
- Auditoría RN-21 con dispositivo correcto.
- Offline primero: el frontend no puede depender de recursos de internet (CDN, fuentes web).
- Teclado RN-15: el mapa vive en `config/atajos.json` (lo crea T-PC1-11); modos y lector en `frontend/src/teclado/`.
- Pruebas automáticas sin hardware ni servicios reales; Playwright sin depender de internet en `make test-e2e` (los navegadores de Playwright se descargan una vez).
- Decisiones: ADR 0001 (reservado en `docs/decisiones/README.md`); si cambia el stack de CLAUDE.md (línea "Tauri 2 o navegador en kiosco"), actualizar CLAUDE.md y correr `scripts/agentes/generar.py`.
- CHANGELOG.

## Fuera de alcance (y quién lo hace)
- Pantalla de caja, ticket, escaneo, sonidos → T-PC1-10.
- Modos Escaneo/Búsqueda/Modal, indicador, `config/atajos.json`, ayuda `H`, detección del lector (RF-27, RN-15) → T-PC1-11.
- `Alt+1`…`Alt+5`, panel lateral → T-PC1-12 (sí entran en la verificación de captura, hueco 4).
- Turno de caja que usa `dispositivo_id` → T-PC1-09.
- Eventos de negocio por WebSocket: poller MP → T-PC2-04; visor cliente `/visor-cliente` (RF-52) y token del dispositivo `VISOR` → T-PC5-05; PWA y token `PWA`, Tailscale → AND-1.
- Usuarios Cajero, cambio de usuario `U`, bloqueo por PIN fallidos → PC-4.
- Scripts de instalación, `systemd`, arranque de la interfaz en el login → T-PC1-26.
- Pantallas de Importador, Proveedores y carga de la clave de IA (deuda anotada en ADR 0008/0009 "para cuando exista frontend") → no están en esta tarea; hueco 11.
- Formato de dinero en TypeScript con los vectores de `testdata/dinero/formato.json` → cuando el frontend muestre importes (T-PC1-10).

## Dependencias
- Usa: T-PC1-01 (Makefile, config, `slog` con filtro), T-PC1-03 (tabla `dispositivo` con `token_hash` único y fila «Caja PC» sembrada con token NULL; auditoría con `DispositivoID`), T-PC1-04 (`ProtegerOrigen`, PIN del Dueño), T-PC1-05/07 (rutas de API que hoy "actúan como el Dueño en «Caja PC»", criterio 21 de T-PC1-05: esta tarea es la que reemplaza ese supuesto).
- Deja preparado para: T-PC1-09 (dispositivo de la sesión para `CAJA_TURNO`), T-PC1-10/11 (esqueleto, `teclado/`, Playwright de caja), T-PC1-26 (instalación según ADR 0001), T-PC2-04 y T-PC5-05 (canal WebSocket).

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | RNF-02 pide medir "con la caja abierta y un ticket de 50 ítems" y cumplir RNF-01, pero la caja no existe hasta T-PC1-10/12. ¿Con qué se mide ahora? | a) Pantalla de prueba con 50 ítems simulados (mismo stack, Tailwind, WebSocket abierto) y se re-mide en T-PC1-26 al instalar. b) Postergar la decisión hasta después de T-PC1-12 (la tarea queda abierta). c) Medir solo la interfaz vacía. | a, dejando anotado en el ADR que la medición es con ticket simulado y que T-PC1-26 la repite con la caja real. | **sí** |
| 2 | "Sesión por dispositivo": el documento solo dice "token por dispositivo para PWA y visor" (RNF-04) y la tabla `DISPOSITIVO`. ¿Cómo obtiene su token la Caja PC? | a) Emparejamiento una sola vez con el PIN del Dueño desde la interfaz; el token queda guardado en la interfaz. b) El instalador / un comando `pos-server` genera el token y lo deja en un archivo que lee la interfaz al abrir. c) Sin token para la caja: todo pedido desde `127.0.0.1` es «Caja PC». | a (sirve igual para visor y PWA después; c no distingue dispositivos y deja el criterio 21 de T-PC1-05 como está). | **sí** |
| 3 | ¿Dar de alta / emparejar un dispositivo cuenta como "cambio de configuración" de RN-21 (PIN + auditoría)? | a) Sí, PIN y auditoría. b) Solo auditoría. c) Ninguna. | a | sí (va con 2) |
| 4 | ¿Qué lista de teclas exacta se verifica para CP-46? La sección 5 no incluye `Alt+1`…`Alt+5` (RF-63) ni las teclas bloqueadas. | a) Tabla de la sección 5 completa, incluidas las de adentro de modales (`1`–`5`, `F5`–`F8`, `J`, `P`, `Enter`, `Esc`, `Supr`, `↑`/`↓`, `Alt+S`) + `Alt+1`…`Alt+5` + bloqueadas (`F5`, `Ctrl+R`, `F12`, `F7`, `Alt` solo, `Ctrl+W/Q/P/F/+/-`, clic derecho). b) Solo la tabla de la sección 5. | a | no |
| 5 | La PC es **táctil**. El documento no dice nada de gestos. ¿Se verifican también en CP-46? | a) Sí: pellizcar para zoom, deslizar para volver atrás, toque largo (menú contextual) y que no aparezca el teclado en pantalla del escritorio. b) No, solo teclado. | a, como filas extra de la tabla (sin cambiar el documento maestro). | no |
| 6 | `ProtegerOrigen` exige `Origin` = `http://127.0.0.1:<puerto>`. En desarrollo Vite corre en otro puerto y Tauri carga desde `tauri://localhost`. ¿Cómo se sirve la interfaz? | a) En las dos opciones la ventana abre `http://127.0.0.1:<puerto>/` y el backend sirve el frontend compilado (mismo origen; Tauri solo es la ventana). b) Ampliar `ProtegerOrigen` con una lista de orígenes permitidos (requiere ADR). | a (decisión técnica del arquitecto; se anota porque toca ADR 0003). En desarrollo, el proxy de Vite debe reescribir Origin. | no (para el Dueño) |
| 7 | ¿Qué navegador se usa para el modo kiosco? | a) Chromium (`--kiosk`, API Keyboard Lock). b) Firefox (viene con Mint, `--kiosk`). c) Los dos. | a; c duplica la verificación [Persona]. Lo confirma el investigador de APIs. | no |
| 8 | ¿Cómo se mide la RAM de la interfaz? Chromium y WebKitGTK usan varios procesos. | a) Suma de PSS de todos los procesos de la interfaz (`smem`), y RSS del backend; "RAM libre en reposo" = `MemAvailable` tras el login sin otras apps. b) Suma de RSS (cuenta de más la memoria compartida). | a, con un script en `scripts/` que el Dueño corre y pega en el ADR. | no |
| 9 | Si las dos cumplen, RNF-02 dice "la de menor consumo". ¿Se considera también el tiempo de arranque (disco HDD)? ¿Y qué pasa con `src-tauri/` si gana el kiosco? | a) Solo consumo, el arranque se anota como dato; `src-tauri/` se borra si no gana. b) Consumo + arranque como desempate. | a (no inventa criterio); borrar `src-tauri/` según 10.1 "solo si la decisión 0001 elige Tauri". | no |
| 10 | ¿Qué viaja por el WebSocket en PC-1? No hay eventos de negocio hasta PC-2. | a) Canal con autenticación de sesión, latido y reconexión, y un indicador "sin conexión con el sistema" en la interfaz. b) Solo el canal, sin indicador. | a; el texto del aviso lo aprueba el Dueño en la parada 1. | no |
| 11 | La deuda de pantallas (Importador, Proveedores, clave de IA) quedó "para cuando exista frontend". ¿Va acá? | a) No; proponer agregarla al plan en otra tarea. b) Sí, acá. | a (amplía el alcance). | no |
| 12 | ¿Las rutas de API actuales pasan a exigir la sesión? | a) Sí, todas salvo `/salud` y el emparejamiento; se ajustan pruebas y `make dev`. b) Solo las nuevas. | a; si no, sigue habiendo rutas que "actúan como el Dueño" sin saber el dispositivo. | no (depende de 2) |
| 13 | ¿Cómo se lleva cada opción a la PC del local para medir, si la instalación es T-PC1-26? | a) Paquete portable (binario + `dist/` + script de arranque kiosco; AppImage o `.deb` de Tauri) en un pendrive. b) Clonar y compilar en la PC del local. | a | no |
| 14 | Datos de la PC para el ADR: modelo exacto, resolución de pantalla, versión de Linux Mint. | El Dueño los anota al medir. | — | no |
| 15 | Versiones a fijar (Node LTS, pnpm, Svelte, Vite, Tailwind, TS, Vitest, Playwright, eslint, Tauri 2 + Rust, `coder/websocket`). | El plan las propone; el Dueño las aprueba en la parada 1. | — | sí, en la parada 1 |

## Riesgos
- La tarea no se puede cerrar sin la parte [Persona]: el *Acepta* exige números medidos y la opción elegida. Conviene separar en (a) esqueleto + sesión + WebSocket + Makefile y (b) medición y ADR 0001, como en tareas anteriores.
- Compilar Tauri para Mint desde otra distribución puede fallar por la versión de `webkit2gtk-4.1`; preferir AppImage o compilar en Mint.
- Atajos del escritorio Cinnamon (y del teclado en pantalla con la pantalla táctil) no se pueden bloquear desde la página: se resuelven con configuración del sistema en T-PC1-26 o reasignando en `atajos.json` (10.2).
- HDD: arranque en frío lento del navegador o WebView y fsync con `synchronous=FULL`; no es criterio de RNF-02, pero conviene anotarlo.
- Playwright necesita descargar navegadores (una vez, con internet); `make test-e2e` debe correr después sin red.
- Con CPU de entrada, RNF-01 (< 300 ms) en la pantalla simulada puede dar distinto a la caja real; por eso se re-mide en T-PC1-26 (hueco 1).
