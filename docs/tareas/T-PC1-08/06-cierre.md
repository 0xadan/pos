# Cierre — T-PC1-08

Estado: **cerrada salvo la parte (c) [Persona]**. No se tilda en el plan hasta que el Dueño haga la medición y apruebe. Commit base: `8849bc9`.

## Qué se hizo
- **Parte (a):** sesión por dispositivo (cookie `pos_sesion`, token guardado solo como hash, emparejar con PIN del Dueño y auditoría). Las rutas de la API exigen sesión. WebSocket `/ws` con difusor, cierre ordenado al apagar y reconexión. Interfaz Svelte 5 embebida en el binario (`make build`), con CSP y sin recursos externos. Esqueleto del frontend con pantallas Emparejar e Inicio, indicador de conexión, Vitest y Playwright.
- **Parte (b):** bloqueo de teclas y gestos en la página (`frontend/src/teclado/`), pantallas de prueba de memoria (ticket simulado de 50 ítems) y de teclas (83 teclas de CP-46). Ventana Tauri (`frontend/src-tauri/`), script de kiosco, script de medición de RAM (`scripts/interfaz/medir-ram.sh`) y paquete para pendrive (`make paquete-medicion`). ADR 0001 como propuesta, con método y tablas en blanco; ADR 0010 aceptada.
- **Versiones:** CLAUDE.md y AGENTS.md ya tienen Svelte 5.59.2, Vite 8.4.0, Tailwind 4.3.5, TypeScript 6.0.3, Tauri 2.13.0 (`tauri` 2.13.0, `tauri-build` 2.8.0) y `coder/websocket` v1.8.15, igual que los manifiestos. `docs/decisiones/README.md` marca 0001 como propuesta y 0010 como aceptada. Se corrió `generar.py`: 0 adaptadores cambiados.
- **Documentación:** entrada en CHANGELOG (sección Agregado). Ayuda `H` y `config/atajos.json` sin cambios: la tarea no agrega teclas de caja. Documento maestro sin cambios.
- **Verificación (05-verificacion.md):** `make test` (Go 2070 pruebas, Vitest 498), `make lint`, `make test-e2e` (Playwright 10/10), `make build` y trazabilidad 3/3 (RNF-02, RNF-16, CP-46) en verde. Revisión en dos rondas (alcance, datos, caja, seguridad): aprobada.

## Qué quedó fuera
- Medición de RAM en la PC del local (RNF-02) y verificación de teclas en kiosco y Tauri (RNF-16, CP-46): [Persona], parte (c).
- Elección de la opción (Tauri o kiosco) y completar los números del ADR 0001. Si gana el kiosco, se borra `frontend/src-tauri/` y se ajusta CLAUDE.md (líneas de Tauri).
- Teclas del escritorio Cinnamon (`Alt+F4`, `Alt+Tab`, `Super`, teclado en pantalla): se resuelven en T-PC1-26. `Tab` queda abierta; `AltGr` se revisa en T-PC1-11 y AND-1.
- Compilación de Tauri (`make build-tauri`) en Mint o Ubuntu 24.04: no verificada todavía.
- Caja real (ventas, ayuda `H`, atajos de caja): tareas siguientes.

## Entrada de CHANGELOG
```markdown
- T-PC1-08: ya existe la interfaz de la PC. Abrís `http://127.0.0.1:7070/` (en la PC o en el navegador de kiosco) y aparece el esqueleto del programa, todavía sin pantallas de venta. La primera vez te pide el PIN del Dueño para emparejar esa pantalla como «Caja PC»; queda anotado en la auditoría y después no vuelve a pedirlo. A partir de ahora, la API solo responde a dispositivos emparejados: un navegador cualquiera no puede usar el programa. En la pantalla de inicio, un indicador te muestra si hay conexión en vivo con el programa, y si se corta, lo avisa y vuelve a conectar solo. Hay dos pantallas de prueba, solo para medir: una con un ticket simulado de 50 ítems (para ver cuánta memoria usa el programa) y otra para comprobar que las teclas llegan al programa. Además se agregaron scripts para medir la memoria, para abrir la caja en pantalla completa en el navegador (kiosco) y para la ventana de Tauri. Para desarrollo, `make dev` ahora levanta el programa y la interfaz juntos (entrás por `http://127.0.0.1:5173/`); `make dev-backend` levanta solo el programa.
```

## Mensaje de commit propuesto
```text
T-PC1-08: frontend base, sesión por dispositivo y WebSocket (partes a y b)

Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>
```
Nota: la primera línea tiene 74 caracteres. El hook acepta hasta 100; la guía de la skill pide 72. Si se quiere cumplir la guía: `T-PC1-08: frontend base, sesión por dispositivo y WebSocket (a y b)` (67).

## Archivos a agregar
Commit único. Excluidos a propósito: `backend/server` (binario de compilación), `testdata/starpos/VENTAS_*` (CSV de StarPOS sin versionar, fuera de esta tarea) y todo lo ignorado por `.gitignore` (`dist/`, `frontend/node_modules/`, `frontend/dist/`, `frontend/src-tauri/target/`, `frontend/src-tauri/gen/`, `frontend/test-results/`, `backend/internal/shared/web/interfaz/assets/`, `backend/internal/shared/web/interfaz/index.html`, `scripts/agentes/__pycache__/`, `.dev-data/`).

Comando (desde la raíz del repo):
```bash
git add -- .gitignore \
  AGENTS.md \
  CLAUDE.md \
  Makefile \
  backend/cmd/server/catalogo_test.go \
  backend/cmd/server/categorizacion_test.go \
  backend/cmd/server/duenopin.go \
  backend/cmd/server/ia_test.go \
  backend/cmd/server/llmclave.go \
  backend/cmd/server/logs_test.go \
  backend/cmd/server/main.go \
  backend/go.mod \
  backend/go.sum \
  backend/internal/catalogo/adaptadores/http/ayudas_test.go \
  backend/internal/catalogo/adaptadores/http/importador_test.go \
  backend/internal/catalogo/adaptadores/sqlite/repositorio.go \
  backend/internal/catalogo/servicio/ayudas_test.go \
  backend/internal/catalogo/servicio/categorizacion_test.go \
  backend/internal/catalogo/servicio/codigos_test.go \
  backend/internal/catalogo/servicio/genericos_test.go \
  backend/internal/catalogo/servicio/importador_test.go \
  backend/internal/catalogo/servicio/productos_test.go \
  backend/internal/catalogo/servicio/proveedores_test.go \
  backend/internal/catalogo/servicio/rubros_test.go \
  backend/internal/catalogo/servicio/servicio.go \
  backend/internal/compras_ia/adaptadores/http/categorizacion_test.go \
  backend/internal/compras_ia/adaptadores/http/clave_test.go \
  backend/internal/compras_ia/servicio/categorizacion_test.go \
  backend/internal/compras_ia/servicio/clave_test.go \
  backend/internal/compras_ia/servicio/servicio.go \
  backend/internal/shared/registro/registro.go \
  backend/internal/shared/registro/registro_test.go \
  docs/decisiones/README.md \
  backend/cmd/server/semilla_e2e.go \
  backend/cmd/server/semilla_e2e_test.go \
  backend/cmd/server/semilla_test.go \
  backend/cmd/server/sesion_test.go \
  backend/cmd/server/subcomandos.go \
  backend/internal/compras_ia/servicio/sesion_test.go \
  backend/internal/shared/sesion/ayudas_test.go \
  backend/internal/shared/sesion/contexto.go \
  backend/internal/shared/sesion/contexto_test.go \
  backend/internal/shared/sesion/http.go \
  backend/internal/shared/sesion/http_test.go \
  backend/internal/shared/sesion/servicio.go \
  backend/internal/shared/sesion/servicio_test.go \
  backend/internal/shared/sesion/token.go \
  backend/internal/shared/sesion/token_test.go \
  backend/internal/shared/tiemporeal/difusor.go \
  backend/internal/shared/tiemporeal/difusor_test.go \
  backend/internal/shared/tiemporeal/ws.go \
  backend/internal/shared/tiemporeal/ws_test.go \
  backend/internal/shared/web/interfaz/.gitkeep \
  backend/internal/shared/web/web.go \
  backend/internal/shared/web/web_test.go \
  docs/decisiones/0001-interfaz-pc.md \
  docs/decisiones/0010-sesion-ws-frontend.md \
  docs/tareas/T-PC1-08/01-analisis.md \
  docs/tareas/T-PC1-08/02-plan.md \
  docs/tareas/T-PC1-08/03-implementacion.md \
  docs/tareas/T-PC1-08/04-revision.md \
  docs/tareas/T-PC1-08/05-verificacion.md \
  docs/tareas/T-PC1-08/ESTADO.md \
  frontend/.node-version \
  frontend/.npmrc \
  frontend/e2e/ayudas.ts \
  frontend/e2e/conexion.spec.ts \
  frontend/e2e/emparejar.spec.ts \
  frontend/e2e/offline.spec.ts \
  frontend/e2e/prueba-ram.spec.ts \
  frontend/e2e/servidor.sh \
  frontend/e2e/teclas.spec.ts \
  frontend/eslint.config.js \
  frontend/index.html \
  frontend/package.json \
  frontend/playwright.config.ts \
  frontend/pnpm-lock.yaml \
  frontend/pnpm-workspace.yaml \
  frontend/scripts/copiar-interfaz.sh \
  frontend/src-tauri/.gitignore \
  frontend/src-tauri/Cargo.lock \
  frontend/src-tauri/Cargo.toml \
  frontend/src-tauri/build.rs \
  frontend/src-tauri/capabilities/caja.json \
  frontend/src-tauri/icons/128x128.png \
  frontend/src-tauri/icons/128x128@2x.png \
  frontend/src-tauri/icons/32x32.png \
  frontend/src-tauri/icons/icon.png \
  frontend/src-tauri/src/main.rs \
  frontend/src-tauri/tauri.conf.json \
  frontend/src/App.svelte \
  frontend/src/app.css \
  frontend/src/components/IndicadorConexion.svelte \
  frontend/src/lib/api.test.ts \
  frontend/src/lib/api.ts \
  frontend/src/lib/proxyOrigen.test.ts \
  frontend/src/lib/proxyOrigen.ts \
  frontend/src/lib/reconexion.test.ts \
  frontend/src/lib/reconexion.ts \
  frontend/src/lib/ticketSimulado.test.ts \
  frontend/src/lib/ticketSimulado.ts \
  frontend/src/lib/ws.test.ts \
  frontend/src/lib/ws.ts \
  frontend/src/main.ts \
  frontend/src/stores/conexion.svelte.ts \
  frontend/src/stores/ruta.svelte.ts \
  frontend/src/stores/sesion.svelte.ts \
  frontend/src/teclado/bloqueo.test.ts \
  frontend/src/teclado/bloqueo.ts \
  frontend/src/teclado/instalar.test.ts \
  frontend/src/teclado/instalar.ts \
  frontend/src/teclado/teclasVerificar.test.ts \
  frontend/src/teclado/teclasVerificar.ts \
  frontend/src/views/Emparejar.svelte \
  frontend/src/views/Inicio.svelte \
  frontend/src/views/PruebaRam.svelte \
  frontend/src/views/PruebaTeclas.svelte \
  frontend/svelte.config.js \
  frontend/tsconfig.json \
  frontend/vite.config.ts \
  scripts/interfaz/kiosco.sh \
  scripts/interfaz/medir-ram.sh \
  scripts/interfaz/medir-ram_test.sh \
  scripts/interfaz/paquete.sh
git add -- testdata/interfaz/
git add -- CHANGELOG.md docs/tareas/T-PC1-08/06-cierre.md
git diff --cached --stat
```
Antes de commitear, revisar que `git diff --cached --name-only | grep -E 'backend/server$|VENTAS_'` no devuelva nada.

Archivos modificados (tracked, 33):
- `.gitignore`
- `AGENTS.md`
- `CLAUDE.md`
- `Makefile`
- `backend/cmd/server/catalogo_test.go`
- `backend/cmd/server/categorizacion_test.go`
- `backend/cmd/server/duenopin.go`
- `backend/cmd/server/ia_test.go`
- `backend/cmd/server/llmclave.go`
- `backend/cmd/server/logs_test.go`
- `backend/cmd/server/main.go`
- `backend/go.mod`
- `backend/go.sum`
- `backend/internal/catalogo/adaptadores/http/ayudas_test.go`
- `backend/internal/catalogo/adaptadores/http/importador_test.go`
- `backend/internal/catalogo/adaptadores/sqlite/repositorio.go`
- `backend/internal/catalogo/servicio/ayudas_test.go`
- `backend/internal/catalogo/servicio/categorizacion_test.go`
- `backend/internal/catalogo/servicio/codigos_test.go`
- `backend/internal/catalogo/servicio/genericos_test.go`
- `backend/internal/catalogo/servicio/importador_test.go`
- `backend/internal/catalogo/servicio/productos_test.go`
- `backend/internal/catalogo/servicio/proveedores_test.go`
- `backend/internal/catalogo/servicio/rubros_test.go`
- `backend/internal/catalogo/servicio/servicio.go`
- `backend/internal/compras_ia/adaptadores/http/categorizacion_test.go`
- `backend/internal/compras_ia/adaptadores/http/clave_test.go`
- `backend/internal/compras_ia/servicio/categorizacion_test.go`
- `backend/internal/compras_ia/servicio/clave_test.go`
- `backend/internal/compras_ia/servicio/servicio.go`
- `backend/internal/shared/registro/registro.go`
- `backend/internal/shared/registro/registro_test.go`
- `docs/decisiones/README.md`

## Desvíos visibles para el Dueño
- En Inicio, el estado dice «Conectando…» mientras se abre la conexión en vivo.
- Textos de la pantalla Emparejar.
- `make dev` levanta backend y Vite; `make dev-backend` solo el backend.
- `make build-tauri` (ventana Tauri): solo se compila en Mint o Ubuntu 24.04.
- Inicio muestra enlaces de prueba y un botón «Empezar de nuevo».
- PruebaTeclas tiene un contador «Faltan N de 83».
- El ticket simulado de 50 ítems tiene total fijo.
- `medir-ram.sh` busca los PID solo, escribe `filas.md` y avisa si falta algo.
- Aceptado como menor: extras de `medir-ram.sh` y `kiosco.sh`.

## Pasos [Persona]
1. En la PC del local (todo en uno, 8 GB, HDD): `make paquete-medicion` y llevar `dist/pos-medicion/` según su `LEEME.txt`. Si hace falta Tauri: `make build-tauri` en Mint o Ubuntu 24.04.
2. RAM en reposo, con la sesión recién iniciada y sin otras apps: `scripts/interfaz/medir-ram.sh reposo`.
3. Kiosco: arrancar el backend y `scripts/interfaz/kiosco.sh`; emparejar con el PIN del Dueño; abrir `#/prueba-ram`, tocar `+` hasta 50 ítems, esperar 1 minuto y correr `scripts/interfaz/medir-ram.sh kiosco`.
4. Tauri: cerrar el kiosco, abrir la ventana Tauri y repetir el paso 3 con `scripts/interfaz/medir-ram.sh tauri`.
5. Teclas: en cada opción abrir `#/prueba-teclas` y tocar cada tecla de la lista; anotar si llega sin abrir nada. Probar gestos táctiles y que `F5`, `Ctrl+R` y el clic derecho no hagan nada. Anotar lo que pasa con `Alt+F4`, `Alt+Tab` y `Super` (se resuelven en T-PC1-26).
6. Copiar las filas de `~/pos-medicion/filas.md` y la tabla de teclas a `docs/decisiones/0001-interfaz-pc.md`; elegir la opción de menor total que cumpla. Si gana el kiosco, borrar `frontend/src-tauri/` y actualizar CLAUDE.md.

Criterio: backend RSS ≤ 100 MB; backend + interfaz ≤ 50 % de la RAM libre en reposo; todas las teclas con «llega». Si alguna no llega, se reasigna en `config/atajos.json` con aprobación del Dueño.

## Aprobación
- Dueño aprobó (parte a/b): sí, 2026-12-01
- Dueño aprobó (parte c, cierre de la tarea): 2026-12-01, sin medir; Tauri 2 provisorio, medición movida a T-PC1-26
- Commit: `<pendiente>`
