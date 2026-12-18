# Verificación — T-PC6-05
Commit base: `5b4bf5e3dc68adbb364bbb5120800b172356e2a1` · Verificado sobre: working tree de `eb462b7` · Fecha: 2026-12-16
## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ exit 0. Go: 101 paquetes `ok`, 0 fallas. Vitest: 122 archivos, 3669 pruebas, 0 fallas. Python (kit): 71 OK |
| `make lint` | ✅ exit 0. `go build`, eslint, svelte-check: 924 archivos, 0 errores, 0 avisos |
| `make test-e2e` | no aplica (modo backend). Rutas nuevas; las existentes solo suman `nota_vencimiento` (`git diff` sobre `rutas.go`, `permisos/rutas.go`, `sqlite/productos.go`, `http/productos.go`: solo agregados) |
| `guardarrailes.py --base 5b4bf…` | ✅ 30 archivos · 0 errores · 0 avisos |
| `trazabilidad.py --tarea T-PC6-05` | ✅ 3/3: RF-36 (5 archivos), RF-45 (6), HU-15 (3) |
| Contrato vs código | ✅ `GET /api/productos/desactualizados` (`rutas.go:59`, Vedadas) y `PUT /api/productos/{id}/nota-vencimiento` (`rutas.go:61`, Permitidas) coinciden con `02-plan.md`. `FRONTEND-PENDIENTE.md` línea 199 ✅ |
## Definición de terminado
Requisitos
- [x] *Acepta* (precio desactualizado de HU-15): `desactualizados_test.go` (servicio y HTTP), `dominio/desactualizado_test.go`, `configuracion/http_test.go`.
- [x] Gherkin: no hay escenarios propios de la tarea en `01-analisis.md`; nada de otras etapas.
- [x] RF/CP con ID en prueba: trazabilidad 3/3.
Pruebas
- [x] Dominio de tabla: `dominio/desactualizado_test.go`, `dominio/producto_test.go`.
- [x] Adaptador falso: N/A (sin sistemas externos).
- [ ] Revisión de pruebas sin mutantes sobrevivientes: no verificado acá; ver `04-revision.md`.
- [x] `make test` y `make lint` en verde; [x] e2e no aplica (modo backend).
- [x] Sin ARCA, MP ni impresora real en pruebas.
Reglas
- [x] Centavos: la tarea no suma importes (solo lee `precio_venta_centavos`).
- [x] Idempotencia / outbox: N/A. Sin internet: N/A, la alerta es local.
- [x] RN-21: lista solo Dueño (403 al Cajero, `TestHTTP_Permisos_Desactualizados`). La nota no pide PIN, según `ESTADO.md`; sin auditoría (no lo marca el análisis; ver `revisor-seguridad`).
- [x] Solo agregado: se suma una columna a `producto`, sin borrar nada.
- [x] Secretos: N/A. Backend en `127.0.0.1`: sin cambio de listener.
- [x] `guardarrailes.py` sin errores.
Documentación
- [x] Atajos `H`: N/A (sin teclas nuevas). [x] ADR: ninguno (`02-plan.md`). [x] Maestro sin cambios en el diff.
- [ ] `CHANGELOG.md` con la entrada: línea 7 presente en el working tree, falta el commit del documentador.
- [ ] Registro completo: `06-cierre.md` con «Aprobación» en `<pendiente>` (lo cierra el orquestador).
## Criterio *Acepta* — prueba manual para el Dueño
Sin pantalla aún (modo backend). Levantar con `make dev` y usar la cookie `pos_sesion` de Dueño.
1. `GET /api/productos/desactualizados?limite=5`: debería ver `200` con `total`, `dias` y la lista del más viejo al más nuevo.
2. `PUT /api/configuracion/flags` con `precio_desactualizado_dias: 1` y su PIN, y repetir el paso 1: debería ver más productos.
3. Con sesión de Cajero, el mismo `GET`: debería ver `403 sin_permiso`.
4. `PUT /api/productos/{id}/nota-vencimiento` con `{"nota_vencimiento":"Vence 20/1"}`: debería ver `200` con la nota; con `null`, sin nota.
5. Nota de 121 letras: debería ver `400` con «La nota de vencimiento puede tener hasta 120 letras.».
## [Persona] pendiente
- (ninguno)
## Veredicto
**LISTO PARA CERRAR** condicionado a los dos puntos `[ ]` (CHANGELOG commiteado y `06-cierre.md`, ambos del orquestador o documentador). Sin fallas de código.

## Pantalla (2026-12-18)
- `make test` verde (Go, 5196 Vitest, 77 Python, instalación); `make lint` verde (eslint, svelte-check 0 errores).
- `make test-e2e` (suite entera, TODAS): 229 pasaron, 6 fallaron. Tres eran de esta tarea y se corrigieron (barra de Gestión sin «Control» en `ayudas.ts`, botón «Guardar nota» contra `/^Guardar/` del Cajero, regex del vacío y lectura de flags). Las otras tres (`productos-etiquetas`, `publicar`, `rentabilidad`) pasaron al repetirlas solas. Después: 9 specs afectadas 56/56 y `productos-etiquetas` + `publicar` 14/14.
- Tras la última ronda (insignia en la miga): `make test-frontend` 5196 Vitest, eslint y svelte-check en verde; e2e `productos-nota-vencimiento`, `panel-control`, `operador-cajero`, `configuracion`, `gestion-marco` 35/35.
