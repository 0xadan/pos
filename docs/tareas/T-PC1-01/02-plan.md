# Plan — T-PC1-01 Repositorio y esqueleto

Estado: **aprobado** (2026-11-29)

## Resumen
Esqueleto del proyecto: un binario Go que escucha solo en `127.0.0.1` y responde `GET /salud` con `{"estado":"ok","version":"…"}`; logs en UTC que nunca escriben secretos; rutas configurables; dev y pruebas no tocan `/var/lib/pos`.

## Archivos
| Archivo | Para qué |
| :--- | :--- |
| `backend/go.mod`, `go.sum` | módulo `pos/backend`, Go 1.27.4, `tool` staticcheck |
| `backend/cmd/server/main.go` | `run(ctx, getenv, stderr, listo)`; config → logger → flags → servidor; apagado ordenado (10 s) |
| `backend/internal/shared/config/` | carga tipada de `POS_*`, defaults y validación |
| `backend/internal/shared/registro/` | `slog` texto/JSON, UTC, filtro de secretos, tipo `Secreto` |
| `backend/internal/shared/servidor/` | mux con `/salud`, `Escuchar` solo loopback, `http.Server` con timeouts |
| `backend/internal/shared/flags/` | carga estricta de `features.json` |
| `backend/internal/{shared,pos,catalogo,ofertas,pagos,fiscal,hardware,contabilidad,compras_ia,backups}/doc.go` | RNF-07, sin lógica |
| `config/features.json` | copia de 10.5 |
| `testdata/README.md`, `docs/decisiones/README.md`, `docs/decisiones/0003-estructura-backend.md` | carpetas y ADR (0001 y 0002 quedan reservados) |
| `Makefile`, `.gitignore`, `CHANGELOG.md` | |
| `CLAUDE.md` (+ `make agentes`) | versiones de Go y staticcheck |

`backend/migrations/` y `scripts/` de instalación llegan con sus tareas (`scripts/` ya existe).

## Diseño
- Variables: `POS_DIR_DATOS` (default `config.DirDatosProduccion` = `/var/lib/pos`, absoluta), `POS_DIR_CONFIG`, `POS_DIR_SECRETOS` (derivadas, anulables), `POS_DIRECCION` (default `127.0.0.1:7070`, host exactamente `127.0.0.1`), `POS_LOG_FORMATO` (`json`|`texto`), `POS_LOG_NIVEL`. No se crean carpetas.
- Logs a stderr: `ReplaceAttr` pasa la hora a UTC y redacta claves con segmento sensible (token, clave, secreto, secret, password, contrasena, pin, frase, cert, certificado, privada, authorization, apikey, api_key). El filtro no limpia el texto del mensaje.
- Servidor: `ReadHeaderTimeout` 5s, `ReadTimeout` 15s, `IdleTimeout` 60s, `ErrorLog` por slog.
- Flags: `DisallowUnknownFields`, campo faltante = error, sin `float`, validación solo de tipos y rangos evidentes; se lee `$POS_DIR_CONFIG/features.json`, si falta no arranca.
- Makefile: `.DEFAULT_GOAL := help`, `include scripts/agentes/Makefile.agentes`; `dev` (con `./.dev-data` y `./config`), `test`, `test-e2e` (aviso: llega en T-PC1-08), `lint` (vet + staticcheck + gofmt), `fmt`, `build` (`CGO_ENABLED=0`, `dist/pos-server`).
- `.gitignore`: `dist/`, `.dev-data/`, bases SQLite, `.env*`, claves y certificados, `node_modules/`.
- Sin puertos, migraciones, estados, outbox ni frontend.

## Plan de pruebas
| Prueba | Cubre |
| :--- | :--- |
| `TestCargarDefaults`, `TestCargarAnulaciones`, `TestValoresInvalidos` | 10.1 rutas configurables |
| `TestDireccionSoloLoopback`, `TestEscucharSoloLoopback` | RNF-04 |
| `TestFiltroSecretos` (texto y JSON, grupos, `With`, `Secreto`) | RNF-04 |
| `TestHoraUTC` | RNF-15 |
| `TestSalud` (GET 200, POST 405) | Acepta |
| `TestFeaturesRepo`, `TestFeaturesInvalido` | 10.5 |
| `TestRunArrancaYApaga`, `TestRunConfigInvalida` | Acepta, RNF-04 |

Cuidados con `guardarrailes.py`: no escribir `/var/lib/pos` literal en pruebas; marcar `guardarrailes:permitir` en el caso `0.0.0.0` y en los logs de prueba del filtro; cada `_test.go` cita un ID.

Ajustes de qa-pruebas:
- Pruebas nuevas: `TestModulosRNF07` (los 10 módulos con `doc.go`, ni uno más), `TestRunSinFeatures`, `TestRunNoCreaCarpetas`.
- Cada `_test.go` cita un ID real (RNF-04/07/15 y el de feature flags); `trazabilidad.py` da 0/0 para esta tarea, así que F5 lista los IDs a mano.
- Bordes: direcciones rechazadas (`localhost`, `::1`, `127.0.0.2`, `:7070`, sin puerto, puerto fuera de rango) y `127.0.0.1:0` aceptada; filtro con mayúsculas, grupo sensible (mirando `groups`), `LogValuer`, `Secreto` con `%v/%+v/%#v/json`, sin falsos positivos; hora UTC con `Record` fijo; `/salud` con `Content-Type`, 405 con `Allow`, HEAD 200, 404; variable vacía = no definida; ruta relativa rechazada (el Makefile pasa rutas absolutas); features campo por campo contra 10.5, decimal, negativo, JSON truncado.
- No se validan enumeraciones ni orden de `monotributo_alerta_pct` (el documento no los define).
- Marcar `guardarrailes:permitir` en toda línea de prueba con `0.0.0.0` o `:7070`.

## Verificación
`make test`, `make lint`, `make agentes-check`, `make guardarrailes BASE=99d9e80`. Manual: `make dev` + `curl -i 127.0.0.1:7070/salud`; `POS_DIRECCION=0.0.0.0:7070` no arranca; `make build`.
[Persona]: no.

## Decisiones
ADR 0003 (estructura interna, `POS_*`, módulo `pos/backend`). Dependencia: solo `honnef.co/go/tools` como herramienta. Sin propuestas al documento maestro.

## Revisores previstos
revisor-alcance, revisor-seguridad, verificador.

## Fuera de alcance
Base/outbox/auditoría (03), dinero (02), cripto/PIN (04), frontend/e2e (08), `atajos.json` (11), instalación (26).
