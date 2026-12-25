# 0001 — Interfaz de la PC: Tauri 2 o Chromium en kiosco

- Estado: **aceptada** (2026-12-01): el Dueño confirmó **Tauri 2** sin medición comparativa previa; `kiosco.sh` y las herramientas de diagnóstico quedan disponibles como plan B opcional si surgiera un problema al instalar en T-PC1-26
- Tarea: T-PC1-08
- Requisitos: RNF-02, RNF-16, RNF-01 (como dato), CP-46, sección 5 (último párrafo), 10.1, 10.2, 13.5

## Decisión
**Tauri 2** (`frontend/src-tauri/`). El Dueño decidió el 2026-12-01 usar Tauri 2 directamente sin hacer la medición comparativa formal en la PC del local, priorizando que ande liviano y arranque rápido en una PC de entrada con HDD y 8 GB, y que sea una ventana propia sin barra ni atajos del navegador. El Dueño puede seguir una guía paso a paso para instalar.
- A favor: ventana propia sin menús ni pestañas; no existen los atajos reservados de Chromium; en teoría menos RAM (WebKitGTK).
- En contra, aceptado: hay que compilar el `.deb` en Mint o Ubuntu 24.04 con Rust y `webkit2gtk-4.1`; no hay Keyboard Lock; WebKitGTK está menos probado con `F3`, `F6`, `F7` en Linux; la persistencia de la cookie tras reiniciar se verifica al instalar; las actualizaciones dependen del paquete `webkit2gtk` del sistema.

**Plan B opcional:** `scripts/interfaz/kiosco.sh`, `scripts/interfaz/medir-ram.sh` y las pantallas `#/prueba-ram` / `#/prueba-teclas` se conservan en el repo sin borrar. Si al instalar en la PC del local (T-PC1-26) apareciera algún problema con WebKitGTK (RAM, alguna tecla de la sección 5 o persistencia de la cookie), se puede diagnosticar con esas herramientas o pasar a Chromium en kiosco.

## Contexto
La caja corre en una PC todo en uno con pantalla táctil, procesador de entrada, 8 GB de RAM y disco HDD (pendiente 9, datos aproximados del Dueño). Hay dos formas de mostrar la interfaz (Svelte, servida por el propio backend en `http://127.0.0.1:7070/`):

- **Tauri 2:** una ventana propia (WebKitGTK) a pantalla completa y sin decoraciones.
- **Chromium en kiosco:** el navegador en `--kiosk --app=…` con un perfil propio.

RNF-02 pide medir en la PC real, con la caja abierta y un ticket de 50 ítems: backend ≤ 100 MB de RSS y backend + interfaz ≤ 50 % de la RAM libre con el sistema en reposo; se elige la de **menor consumo** que cumpla RNF-01 y capture todos los atajos (RNF-16, CP-46). Riesgos de 10.2: WebKitGTK puede consumir más de lo esperado, y el kiosco puede quedarse con `F7`, `F11`, `F3`, `F6`, `Alt+E`/`Alt+F`.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Tauri 2 (`frontend/src-tauri/`) | Ventana propia, sin barra ni menús del navegador; atajos del navegador inexistentes | WebKitGTK en Mint; hay que compilar el `.deb`/AppImage en Mint (o Ubuntu 24.04) con Rust; `navigator.keyboard.lock()` no existe; persistencia de la cookie a verificar |
| B. Chromium en kiosco (`scripts/interfaz/kiosco.sh`) | Sin compilar nada más; Keyboard Lock en pantalla completa; DevTools para diagnosticar | El navegador se reserva algunos atajos; varios procesos; actualizaciones de Chromium fuera de nuestro control |

En las dos, la ventana abre `http://127.0.0.1:7070/`: mismo origen que la API y el WebSocket, sin ampliar `ProtegerOrigen` (ADR 0003/0006). La sesión es la cookie `pos_sesion` (ADR 0010).

## Método
- **Pantalla de prueba `#/prueba-ram`:** ticket simulado de 50 ítems con la conexión en vivo abierta (hueco 1a). La caja real todavía no existe: **la medición se repite con la caja real en T-PC1-26**. La tecla `+` agrega un ítem y muestra el tiempo hasta pintar (dato orientativo de RNF-01, no criterio).
- **RAM (`scripts/interfaz/medir-ram.sh`, hueco 8a):** lee `/proc/<pid>/smaps_rollup` (sin `smem`).
  - `reposo`: `MemTotal` y `MemAvailable` recién iniciada la sesión, sin otras aplicaciones ("RAM libre en reposo" = `MemAvailable`).
  - `kiosco` / `tauri`: RSS y PSS del backend; PSS **sumado** del proceso raíz de la interfaz y todos sus descendientes; total = RSS del backend + PSS de la interfaz; % contra `MemAvailable` del reposo. Los PID se pasan con `POS_PID_BACKEND` / `POS_PID_INTERFAZ` o el script los busca (`pos-server`; `kiosco.pid` que guarda `kiosco.sh` o el Chromium raíz; `pos-caja`).
  - MB = kB / 1024 redondeado; % con un decimal. Las filas quedan en `~/pos-medicion/filas.md` para copiarlas acá.
- **Teclas (`#/prueba-teclas`, CP-46):** la lista sale de `frontend/src/teclado/teclasVerificar.ts` (sección 5 completa con las teclas de los modales, `Alt+1`…`Alt+5` del panel y las que usaría el navegador): 83 teclas, la pantalla muestra "Faltan N de 83". Cada tecla se tilda al llegar a la página; se anota si alguna no llega o si abre algo del navegador o del escritorio. Los gestos se tildan a mano (hueco 5a). El encabezado muestra el indicador de conexión.
- **Paquete:** `make paquete-medicion` arma `dist/pos-medicion/` (binario con la interfaz, `config/`, scripts, `.deb`/AppImage de Tauri si se compiló con `make build-tauri`) con un `LEEME.txt` con los pasos.
- **Bloqueo en la página (las dos opciones):** `frontend/src/teclado/instalar.ts` cancela en captura `F1`–`F12` (con o sin modificadores, incluido `Shift+F10`), `Alt` (sola y con cualquier tecla), `Meta`, `Ctrl` salvo `C/V/X/A/Z/Y` y `←/→/Inicio/Fin/Retroceso/Supr` (así caen `Ctrl+Tab`, `Ctrl+0`…`9`, `Ctrl+L/T/N/U`, `Ctrl+=`…), `Ctrl+Shift` con cualquier tecla salvo flechas, `Inicio`, `Fin` y `V` (así caen `Ctrl+Shift+I/J/C`, `Ctrl+Shift+Supr`, `Ctrl+Shift+Retroceso`, `Ctrl+Shift+A`…), menú contextual, arrastrar, gestos y `Ctrl`+rueda; pide Keyboard Lock si existe.
- **Fuera del alcance de esta tarea:**
  - Los atajos del escritorio Cinnamon (`Alt+F4`, `Alt+Tab`, `Super`, `Ctrl+Alt+…`) y el teclado en pantalla **no** se pueden bloquear desde la página: se resuelven en **T-PC1-26** (configuración del escritorio y de la sesión del kiosco). En esta medición solo se anota qué pasa.
  - `Tab` queda **abierta** (se deja pasar: mueve el foco; a confirmar en T-PC1-11 con los modos de teclado). `Ctrl+=` (zoom en teclado de EE. UU.) se bloquea por la regla de `Ctrl` pero no figura en la lista: si el teclado del local es de EE. UU., se suma.
  - `AltGr` (`AltGraph`) se deja pasar porque escribe `@`, `#`… en el teclado latinoamericano y el español. En otros teclados (EE. UU. internacional en la PC, teclados de Android en la fase PWA) algunos navegadores mandan `AltGr` como `Ctrl+Alt` o con `altKey = true`: esos caracteres quedarían bloqueados por la regla de `Alt`. Se revisa al definir los modos de teclado (T-PC1-11) y en AND-1.

## Datos de la PC
| Dato | Valor |
| :--- | :--- |
| Modelo | Elipos 4210 (todo en uno táctil) — informado por el Dueño 2026-12-20 |
| Procesador | Intel Core i5-4210U |
| RAM | 4 GB *(actualiza la suposición previa de 8 GB; ver propuesta 0064)* |
| Disco | 128 GB SSD *(actualiza la suposición previa de HDD; ver propuesta 0064)* |
| Pantalla (resolución, táctil) | Táctil *(resolución exacta y tipo capacitivo/resistivo a confirmar; si es `1366×768` o `1024×768`)* |
| Linux Mint (versión, escritorio) | Linux Mint Xfce *(versión exacta a confirmar)* |
| Chromium (versión) | |
| WebKitGTK (versión) | |
| Fecha de la medición | |

## RAM (RNF-02)
Reposo:

| Momento | RAM total (MB) | RAM libre (MemAvailable, MB) |
| :--- | ---: | ---: |
| reposo | | |

Con `#/prueba-ram` abierta (un minuto después de abrirla):

| Opción | Backend RSS (MB) | Backend PSS (MB) | Interfaz PSS (MB) | Procesos | Total (MB) | % de la RAM libre |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| tauri | | | | | | |
| kiosco | | | | | | |

Criterios: backend RSS ≤ 100 MB; % ≤ 50 %.

## Datos orientativos (no son criterio)
| Dato | Tauri | Kiosco | Observación |
| :--- | :--- | :--- | :--- |
| Tiempo hasta pintar con `+` (RNF-01, P-4) | | | |
| Arranque en frío con HDD (hueco 9, P-6) | | | |
| Tras reiniciar la PC no pide el PIN de nuevo (cookie, P-5) | | | |

## Teclas (CP-46, RNF-16)
Una fila por tecla de `teclasVerificar.ts`. En Tauri y Kiosco: `✔` llega sin abrir nada; `✘` no llega o abre algo (detallar en Observación).

| Tecla | Tauri | Kiosco | Observación |
| :--- | :---: | :---: | :--- |
| `0` | | | |
| `1` | | | |
| `2` | | | |
| `3` | | | |
| `4` | | | |
| `5` | | | |
| `6` | | | |
| `7` | | | |
| `8` | | | |
| `9` | | | |
| `*` | | | |
| `,` | | | |
| `.` | | | |
| `Enter` | | | |
| `Espacio` | | | |
| `A` | | | |
| `M` | | | |
| `B` | | | |
| `W` | | | |
| `C` | | | |
| `G` | | | |
| `Q` | | | |
| `F3` | | | |
| `E` | | | |
| `D` | | | |
| `R` | | | |
| `Y` | | | |
| `F` | | | |
| `F2` | | | |
| `X` | | | |
| `Z` | | | |
| `F6` | | | |
| `F11` | | | |
| `Esc` | | | |
| `P` | | | |
| `V` | | | |
| `U` | | | |
| `H` | | | |
| `Supr` | | | |
| `↑` | | | |
| `↓` | | | |
| `Alt+S` | | | |
| `Alt+W` | | | |
| `Alt+E` | | | |
| `Alt+T` | | | |
| `Alt+Z` | | | |
| `Alt+V` | | | |
| `Alt+I` | | | |
| `F5` | | | |
| `F7` | | | |
| `F8` | | | |
| `J` | | | |
| `Alt+1` | | | |
| `Alt+2` | | | |
| `Alt+3` | | | |
| `Alt+4` | | | |
| `Alt+5` | | | |
| `F12` | | | |
| `Alt` | | | |
| `Ctrl+R` | | | |
| `Ctrl+W` | | | |
| `Ctrl+Q` | | | |
| `Ctrl+P` | | | |
| `Ctrl+F` | | | |
| `Ctrl++` | | | |
| `Ctrl+-` | | | |
| `Ctrl+Tab` | | | |
| `Ctrl+1` | | | |
| `Ctrl+2` | | | |
| `Ctrl+3` | | | |
| `Ctrl+4` | | | |
| `Ctrl+5` | | | |
| `Ctrl+6` | | | |
| `Ctrl+7` | | | |
| `Ctrl+8` | | | |
| `Ctrl+9` | | | |
| `Ctrl+0` | | | |
| `Ctrl+L` | | | |
| `Ctrl+T` | | | |
| `Ctrl+N` | | | |
| `Ctrl+U` | | | |
| `Ctrl+Shift+Supr` | | | |
| `Shift+F10` | | | |

### Gestos y mouse (hueco 5a)
| Gesto | Tauri | Kiosco | Observación |
| :--- | :---: | :---: | :--- |
| Pellizcar (zoom) | | | |
| Deslizar desde el borde (volver atrás) | | | |
| Toque largo (menú / selección) | | | |
| Teclado en pantalla al tocar | | | |
| Clic derecho | | | |

### Atajos del escritorio (no se bloquean desde la página; T-PC1-26)
| Atajo | Tauri | Kiosco | Observación |
| :--- | :---: | :---: | :--- |
| `Alt+F4` | | | |
| `Alt+Tab` | | | |
| `Super` | | | |
| `Ctrl+Alt+…` | | | |

## Consecuencias
- La interfaz elegida para la PC es **Tauri 2** (`frontend/src-tauri/`, Tauri 2.13.0). `scripts/interfaz/kiosco.sh` y las herramientas de diagnóstico quedan disponibles como plan B opcional.
- Kiosco: `kiosco.sh` usa `--password-store=basic`, así que Chromium guarda las cookies (incluida `pos_sesion`, ADR 0010) **sin** cifrar con el llavero del escritorio. El token queda en disco protegido solo por los permisos del perfil (`POS_KIOSCO_PERFIL`, `0700`, del usuario de la caja). **Riesgo aceptado** en esta tarea: quien lea el perfil con ese usuario (o root) puede usar la sesión desde la PC, que igual solo escucha en `127.0.0.1`. Lo resuelve T-PC1-26 (usuario dedicado de la caja y endurecimiento de la sesión). Con Tauri pasa lo mismo con el almacén de WebKitGTK.
- Si una tecla de la sección 5 no llega en la opción elegida, se reasigna en `config/atajos.json` (10.2) con aprobación del Dueño.
- Cambios en `CLAUDE.md`: actualizado para nombrar Tauri 2 como interfaz elegida (ADR 0001).

## Enlaces que salen de la caja (2026-12-25, T-NUE-115, I34)
La ventana de Tauri no abre ventanas nuevas: sin un manejador, `target="_blank"` y `window.open` no hacían nada, sin aviso. Ahora:
- `on_new_window` responde siempre `Deny` y pasa la dirección a `xdg-open` como argumento, nunca por una shell, para que la abra el navegador de la PC (`frontend/src-tauri/src/enlaces.rs`).
- Lista cerrada, solo `https`, sin puerto ni usuario: `wa.me`, `web.whatsapp.com` y las cuatro bases `world.` de la familia Open Food Facts (ficha de una foto).
- Sigue sin comandos ni permisos de IPC. La ventana solo le avisa a la página: pone `window.POS_VENTANA` y, después de cada enlace, manda el evento `pos:enlace` con `abierto` (`frontend/src/lib/enlaceExterno.ts`). Si no se abrió o no contesta en 5 s, la caja avisa y no anota la entrega de la factura, no marca la oferta como publicada ni pasa al próximo saldo.
- `abierto` quiere decir que `xdg-open` no falló, no que el mensaje se haya mandado.
- `about:blank` no abre nada: el pedido al proveedor pide el enlace cuando ya lo conoce y los carteles de vidriera siguen bajando el PDF.
- **Volver a la caja:** se cierra la ventana del navegador con su botón (`Alt+Tab` y `Alt+F4` están anulados).
- **A probar en Mint [Persona]:** que haya un navegador por defecto para el usuario de la caja, que su ventana quede por delante de la caja a pantalla completa y que al cerrarla se vuelva a la caja.
