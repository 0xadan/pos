# Verificación — T-PC4-03 (parte a, backend)

Commit base: `157d58b` · Verificado sobre: HEAD `9241821` + working tree (T-DIS-01 sin commitear, no tocado) · Fecha: 2026-12-12

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go: 89 paquetes ok, 0 fallas (incl. `backups/*`, `cmd/server`). Vitest: 83 archivos, 2993 pruebas, 0 fallas |
| `make lint` | ✅ go vet, staticcheck, eslint 0 errores, svelte-check 755 archivos, 0 errores, 0 avisos |
| `make test-e2e` | no corrido (pedido del Dueño: parte (a) no toca la caja; puerto 7171 compartido) |
| `guardarrailes.py --base 157d58b` | ✅ 73 archivos, 0 errores, 1 aviso |
| `trazabilidad.py --tarea T-PC4-03` | ✅ 3/3: RF-25, CP-19, HU-06 |

Aviso: `backend/internal/backups/servicio/ayudas_test.go` no cita IDs (RF/CP/HU).
Caveat: Vitest y svelte-check corrieron con los archivos sin commitear de T-DIS-01 en `frontend/src`. Pasaron; no son de esta tarea.

## Definición de terminado
**Requisitos y pruebas**
- ✅ Backend (dominio, servicio, adaptadores falso/google/http/sqlite); RF-25, CP-19, HU-06 citados (3/3).
- ✅ Dominio de tabla y adaptador falso/`httptest`; sin Drive ni ARCA reales.
- ⏳ Pantalla, lista y Reintentar, y `make test-e2e`: parte (b).

**Reglas**
- ✅ Importes en centavos; el único `float64` es el azar del jitter (`subida.go:95`).
- ✅ Idempotencia: ID guardado antes de subir; confirmación por tamaño y sha256. Sin internet: PENDIENTE y reintento.
- ✅ Z llama al gancho `crearBackup` (`contabilidad/servicio/cierres.go:235`).
- ✅ RN-21: conectar y desconectar piden PIN y auditan (`conexion.go:35-53`).
- ✅ Secretos cifrados (AAD `drive.*`) y redactados (`TestSecretos_NuncaEnLogsNiAPI`).
- ✅ Tablas de solo agregado (triggers en `0033`, `0034`); backend en `127.0.0.1`.

**Documentación**
- ⏳ ADR 0051: no existe. Parte (b). Debe cubrir el PIN de Conectar válido hasta ~30 min y el backup CREADO con Drive desconectada que no se reencola (diferido).
- ⏳ `CHANGELOG.md`: sin entrada de T-PC4-03. Parte (b).
- ⏳ `CLAUDE.md`: sin cambios de Drive. Parte (b).
- ⏳ `persona.md`: no existe. Parte (b).
- N/A Atajos y `H` (a) no agrega teclas. ✅ Maestro sin cambios (diff vacío).
- ⚠ `03-implementacion.md` dice que la ronda 1 editó la 0033; el commit `1db97a7` agrega `0034_backup_id_inmutable.sql`. Corregir el texto.

## Criterio *Acepta* manual (al cerrar (b))
1. Crear proyecto y cliente TV en Google Cloud (`persona.md`, pendiente).
2. Configuración → Backup en Drive: client_id/secret, PIN, código en google.com/device.
3. Z con internet: «Subido» en «POS Backups». Z sin internet: «Pendiente», y «Subido» al volver la red.
4. Bajar el archivo de Drive y restaurarlo con `restaurar-backup`.

## [Persona] pendiente
- App de Google Cloud y cliente TV; conectar con cuenta real; Z con y sin internet; bajar y restaurar.

## Veredicto
**NO LISTO** para cerrar T-PC4-03 completa. Faltan: parte (b) (pantalla, ayudas), `make test-e2e`, ADR 0051, `persona.md`, `CHANGELOG`, `CLAUDE.md`, corrección del registro y cita de IDs en `ayudas_test.go`, y el [Persona].
Parte (a), por sí sola: **verde**.

---

## Parte (b) — pantalla

Verificado sobre HEAD `c9902188` (rama `tarea/T-PC4-03`, base `main` `03963a7`) · Fecha: 2026-12-17.

| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go: 105 paquetes `ok`, 0 `FAIL`. Vitest: 129 archivos, 3784 pruebas, 0 fallas. Kit de agentes (unittest): 71 OK |
| `make lint` | ✅ `go vet` (normal y `-tags e2e`), staticcheck (ambos), build sin CGO; eslint 0 errores; svelte-check 948 archivos, 0 errores, 0 avisos |
| `make test-e2e` (completo, 1.ª corrida) | ❌ 485 pruebas en 3 partes: 458 pasadas, 3 fallas, 2 omitidas, 22 sin informe (ver detalle) |
| Reintentos por spec (1 vez c/u) | ✅ `modales-diseno-d` 7/7; `transferencia-automatica` 7/7; `cobro-qr-serie` 1/1; `cobro-qr` + `cobros-recibidos-facturacion` 17/17 |
| `configuracion-backup-drive.spec.ts` (1.ª corrida) | ✅ 4 pasadas, 0 fallas; 1 omitida (capturas, requiere `CAPTURAS_BACKUP`) |
| `guardarrailes.py --base main` | ✅ 23 archivos, 0 errores, 0 avisos |
| `trazabilidad.py --tarea T-PC4-03` | ✅ 3/3: RF-25, CP-19, HU-06. RN-07 la citan las pruebas de backups y de contabilidad; la spec e2e cita RF-25 RN-07 CP-19 @PC-4 HU-06 |

**Detalle e2e (1.ª corrida, `$TMPDIR/t-e2e.log`):**
- Parte 1/3: 195 pasadas.
- Parte 2/3 (130): 111 pasadas, 1 omitida (`caracterizacion-latencia`, solo con `POS_LATENCIA=1`). El informe corta en la #112; las #113 a #130 no quedaron informadas. Falla: `cobro-qr-serie` «serieQR_CP05_CP21» con «Target page, context or browser has been closed» (causa no diagnosticada).
- Parte 3/3 (160): 152 pasadas, 2 fallas, 1 omitida (capturas), 5 sin correr (`transferencia-automatica` #148 a #152, por el modo serie tras la falla #147).
- Fallas de parte 3: `modales-diseno-d` «Etiquetas: lectura suma…» (esperaba 2 casillas, vio 1); `transferencia-automatica` «una tarjeta preseleccionada» (esperaba 1 tarjeta, 0 en 30 s).
- Reintentos: todas pasan al repetir solo esa spec. Se tratan como intermitencia. Ninguna se corrigió (no hay cambios de código en esta verificación).

**Definición de terminado (parte b):**
- ✅ `@PC-4` «Backup del Cierre Z en Drive»: `frontend/e2e/configuracion-backup-drive.spec.ts` (4 pasadas, `POS_DRIVE=falso`) más Vitest de `backupDrive` y `backupsApi`.
- ✅ Sin teclas nuevas: `git diff main...HEAD` no toca `config/atajos.json` ni los componentes de ayuda `H`. Solo cambia `frontend/e2e/ayudas.ts` (helper de pruebas).
- ✅ Maestro sin tocar: `git diff main...HEAD -- docs/analisis-funcional.md` vacío.
- ✅ `CHANGELOG.md`: entrada «T-PC4-03 (parte b)» en «Sin publicar / Agregado».
- ✅ Sin fallas de guardarraíles ni de lint.
- ⚠ Comparación contra los 11 dibujos: la captura requiere `CAPTURAS_BACKUP` y no se corrió aquí. `docs/tareas/T-PC4-03/04b-comparacion.md` existe sin commitear y no se evaluó en esta F5.
- ⏳ [Persona] pendiente: cliente TV de Google Cloud y conexión con cuenta real (`persona.md`).

**Veredicto parte (b):** LISTO PARA CERRAR la parte (b), con la deuda de la 1.ª corrida e2e (3 specs intermitentes sin diagnosticar, parte 2 sin informe completo). Ningún reintento falló.

- Complemento (orquestador, 2026-12-17): `make test-e2e SPEC="e2e/gestion-marco.spec.ts"` (spec tocada por el menú de 13 secciones) → 6 pasadas. Las 3 fallas de la 1.ª corrida completa son de specs que esta tarea no toca (`modales-diseno-d`, `transferencia-automatica`, `cobro-qr-serie`), pasan al reintento y coinciden con la intermitencia de 3 partes en paralelo ya anotada en `docs/ideas.md`.
