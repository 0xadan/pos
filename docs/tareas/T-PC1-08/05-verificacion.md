# Verificación — T-PC1-08

Commit base: `8849bc9` · Verificado sobre: working tree (sin commitear) · Fecha: 2026-12-01

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | OK. Go: 38 paquetes `ok`, 0 FAIL, 2070 pruebas (`go test -json`, con `-count=1`). Vitest: 8 archivos, 498 pruebas. `medir-ram_test.sh`: 9 casos ok. |
| `make lint` | OK. `go vet` (con y sin `-tags e2e`), `staticcheck` (ídem), `go build` con CGO=0, `eslint`, `svelte-check`: 477 archivos, 0 errores, 0 avisos. |
| `make test-e2e` | OK. Go `-tags e2e` (E2ESemilla) ok; Playwright 10/10 (conexión, emparejar x3, offline, prueba-ram, teclas x4). |
| `guardarrailes.py --base 8849bc9` | OK. 165 archivos, 0 errores, 3 avisos (falsos positivos, ver abajo). |
| `trazabilidad.py --tarea T-PC1-08` | OK. Cubiertos 3/3: RNF-02, RNF-16, CP-46. |

### Falsos positivos de guardarraíles (3 avisos)
- `backend/cmd/server/duenopin.go:70` y `:92` (el pedido decía 71/93; el script informa 70/92): `logger.Error("dueno-pin: ...", "error", err)` y `fmt.Fprintln(stderr, txtNoSeGuardo)`. Mencionan "pin" en el texto, pero solo se loguea el error y un mensaje fijo, nunca el PIN.
- `backend/internal/shared/sesion/http_test.go:224`: es la prueba que verifica que el token y su hash NO están en el log (`t.Error(...)`). Menciona "token" porque lo busca.

## Definición de terminado
### Requisitos
- [x] Descripción y *Acepta*: esqueleto Svelte con Vitest/Playwright, WebSocket, sesión por dispositivo, Tauri (`frontend/src-tauri/`), kiosco (`scripts/interfaz/kiosco.sh`), Makefile con test/lint del frontend. PARCIAL: el *Acepta* pide números medidos y elección en el ADR, que dependen de [Persona] (ver abajo).
- [x] Gherkin de la etapa: tarea de infraestructura, sin escenarios `@PC-1` propios; CP-46 cubierto por pruebas.
- [x] RF/CP con prueba que cita su ID: trazabilidad 3/3 (RNF-02, RNF-16, CP-46).
### Pruebas
- [x] Dominio de tabla: Go 2070 / Vitest 498 en verde.
- [x] Adaptadores falsos: N/A (no toca ARCA/MP/impresora/LLM/Drive); el WS y la sesión se prueban con servidor real de prueba; `medir-ram` con `/proc` falso.
- [x] `make test`, `make lint`, `make test-e2e` en verde (arriba).
- [x] Sin ARCA producción, MP real ni impresora real: no hay referencias a esos sistemas en lo nuevo.
### Reglas
- [x] Centavos/redondeo: N/A (no hay importes; el ticket simulado es total fijo).
- [x] Idempotencia/outbox: N/A.
- [x] Offline: spec `offline.spec.ts` (solo mismo origen, sin recursos externos).
- [x] RN-21: emparejar es acción con PIN + auditoría (decisión del Dueño); cubierto en `emparejar.spec.ts` y `backend/internal/shared/sesion`.
- [x] Secretos: prueba de que token y hash no están en logs (`sesion/http_test.go`); revisor-seguridad APROBADO en ronda 2. Nota: Chromium kiosco guarda la cookie sin llavero (`--password-store=basic`), documentado en ADR 0001/0010.
- [x] Tablas de solo agregado: sin cambios sobre ellas.
- [x] Backend en 127.0.0.1: `make dev`/`dev-backend` en 127.0.0.1:7070; `ProtegerOrigen` no se amplió.
- [x] `guardarrailes.py`: 0 errores.
### Documentación
- [x] Ayuda `H`: N/A aún (la caja no existe). La lista de teclas vive en `teclasVerificar.ts` (83 teclas).
- [ ] `CHANGELOG.md`: SIN entrada de T-PC1-08 (`grep` no encuentra). Se hace en F6; debe mencionar `make dev` y la sesión por dispositivo.
- [x] ADR: `docs/decisiones/0001-interfaz-pc.md` (propuesta, sin mediciones) y `0010-sesion-ws-frontend.md`. `CLAUDE.md` se ajusta al decidir la opción.
- [x] Documento maestro sin cambios (`git diff 8849bc9 -- docs/analisis-funcional.md` vacío).
- [x] Registro `docs/tareas/T-PC1-08/` con 01 a 05 (este archivo es el 05).

## Criterio *Acepta* — prueba manual para el Dueño
Pendiente [Persona], en la PC del local (todo en uno táctil, 8 GB, HDD):
1. `make paquete-medicion` y llevar `dist/pos-medicion/` a la PC (seguir el `LEEME.txt`). Si hace falta Tauri: `make build-tauri` en Mint o Ubuntu 24.04 (Rust y webkit2gtk-4.1).
2. RAM: con la sesión recién iniciada y sin otras apps, `scripts/interfaz/medir-ram.sh reposo`.
3. Kiosco: arrancar el backend y `scripts/interfaz/kiosco.sh`; emparejar con el PIN del Dueño; abrir `#/prueba-ram`, apretar `+` hasta 50 ítems, esperar 1 minuto y correr `scripts/interfaz/medir-ram.sh kiosco`.
4. Tauri: cerrar el kiosco, abrir la ventana Tauri, repetir el paso 3 con `scripts/interfaz/medir-ram.sh tauri`.
5. Teclas: en cada opción, abrir `#/prueba-teclas`, tocar cada tecla de la lista (sección 5 y las del navegador) y anotar si llega sin abrir nada. Probar también gestos táctiles y los atajos del escritorio (`Alt+F4`, `Alt+Tab`, `Super`; esos quedan para T-PC1-26). Que F5 y Ctrl+R no recarguen y que el clic derecho no abra menú.
6. Copiar las filas de `~/pos-medicion/filas.md` y la tabla de teclas al ADR 0001; elegir la opción de menor total que cumpla.

Debería ver: backend RSS <= 100 MB; total (backend + interfaz) <= 50 % de la RAM libre en reposo; todas las teclas de la lista con "llega". Si alguna no llega, se reasigna en `config/atajos.json` con aprobación del Dueño.

## [Persona] pendiente
- Medir RAM en la PC real (RNF-02), kiosco y Tauri.
- Verificar teclas de la sección 5 en las dos opciones (RNF-16, CP-46).
- Completar `docs/decisiones/0001-interfaz-pc.md` con números, tabla de teclas y opción elegida (después se actualiza `CLAUDE.md`).

## Veredicto
**LISTO PARA CERRAR en la parte automática (a/b); la tarea NO se tilda** hasta completar la parte (c) [Persona] (el *Acepta* exige el ADR con números y la opción elegida). Antes del commit falta la entrada de `CHANGELOG.md` (F6). Sin fallas de pruebas ni lint.
