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
