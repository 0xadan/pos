# Verificación — T-PC1-06

Commit base: `46c6d701e21b7b64ae7fb92cb6705c4899112e1a` · Verificado sobre: `working tree sobre HEAD 46c6d701e21b7b64ae7fb92cb6705c4899112e1a` · Fecha: 2026-12-01

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ 19 paquetes con pruebas en verde, 0 fallas (`go test -count=1 -v ./...`: 348 pruebas top-level / 349 `PASS`) |
| `make lint` | ✅ `go vet ./...`, `go tool staticcheck ./...` y `CGO_ENABLED=0 go build ./...` sin errores (`gofmt -l backend/`: 0 archivos pendientes) |
| `make test-e2e` | N/A — aún no existe `frontend/` (arranca en `T-PC1-08`) |
| `python3 scripts/agentes/guardarrailes.py --base 46c6d701e21b7b64ae7fb92cb6705c4899112e1a` | ✅ `guardarraíles: 39 archivos · 0 errores · 0 avisos` |
| `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-06` | ✅ `Cubiertos: 2/2` (`RF-49` en 9 archivos, `CP-12` en 5 archivos) |
| `git diff 46c6d701e21b7b64ae7fb92cb6705c4899112e1a -- docs/analisis-funcional.md backend/migrations/0001_inicial.sql backend/migrations/0002_catalogo.sql` | ✅ Sin cambios (archivos intactos; además `TestMigracion0003_ImportacionMapeo` verifica los sha256 de `0001` y `0002`) |

### Resumen de `git status --short`
- Modificados (14): `backend/cmd/server/catalogo_test.go`, `backend/cmd/server/main.go`, `backend/internal/catalogo/adaptadores/http/rutas.go`, `backend/internal/catalogo/dominio/codigo_barra.go`, `backend/internal/catalogo/dominio/codigo_barra_test.go`, `backend/internal/catalogo/dominio/errores.go`, `backend/internal/catalogo/dominio/producto.go`, `backend/internal/catalogo/dominio/producto_test.go`, `backend/internal/catalogo/dominio/rubro.go`, `backend/internal/catalogo/dominio/rubro_test.go`, `backend/internal/catalogo/servicio/productos.go`, `backend/internal/catalogo/servicio/servicio.go`, `backend/internal/shared/dinero/dinero.go`, `backend/migrations/esquema_test.go`.
- Nuevos sin trackear: `backend/internal/catalogo/adaptadores/http/importador.go`, `backend/internal/catalogo/adaptadores/http/importador_test.go`, `backend/internal/catalogo/adaptadores/sqlite/importador.go`, `backend/internal/catalogo/dominio/importador.go`, `backend/internal/catalogo/dominio/importador_test.go`, `backend/internal/catalogo/servicio/config.go`, `backend/internal/catalogo/servicio/config_test.go`, `backend/internal/catalogo/servicio/importador.go`, `backend/internal/catalogo/servicio/importador_test.go`, `backend/internal/shared/dinero/parseo.go`, `backend/internal/shared/dinero/parseo_test.go`, `backend/migrations/0003_importador_mapeo.sql`, `backend/migrations/importador_test.go`, `config/importador_starpos.json`, `docs/tareas/T-PC1-06/`, `testdata/starpos/`.

## Definición de terminado

### Requisitos
- [x] Cumple la descripción de la tarea y su criterio *Acepta*. — Evidencia: `TestImportarStarPOS_ArchivosReales_CP12` y `TestAPI_ImportarStarPOS_FlujoCompleto_CP12` importan `testdata/starpos/ARTICULOS.csv` y `testdata/starpos/ARTICULOS1.csv` con acentos íntegros (`"Azúcar"`), descarte de genéricos (`Ver1356`→`04`, `HU123467`→`05`, `01`, `02`), renumeración `4000+`, reporte de duplicados/errores y resumen exportable.
- [x] Escenarios Gherkin de la etapa en curso cumplidos (y solo esos). — Evidencia: `@PC-1 HU-05` cubierto en `TestDecodificarYDetectarCSV_CP12`, `TestPlanificarImportacion_EquivalenciasYCodigos_CP12`, `TestImportarStarPOS_CSVWindows1252PuntoYComa_HU05` y `TestAPI_ImportarStarPOS_FlujoCompleto_CP12`; `revisor-alcance` aprobó sin adelantar funciones de etapas posteriores (`04-revision.md`).
- [x] Cada RF/CP de la tarea tiene al menos una prueba que cita su ID (`trazabilidad.py --tarea`). — Evidencia: `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-06` → `Cubiertos: 2/2` (`RF-49`, `CP-12`).

### Pruebas
- [x] Pruebas del dominio (de tabla). — Evidencia: `backend/internal/shared/dinero/parseo_test.go`, `backend/internal/catalogo/dominio/importador_test.go`, `producto_test.go`, `codigo_barra_test.go`.
- [x] Si toca un sistema externo: pruebas con su adaptador falso (ARCA, MP, terminal, balanza, impresora, LLM, Drive). — N/A: el importador CSV es 100% local/offline y no integra sistemas externos (usa reloj falso y SQLite temporal en `t.TempDir()`).
- [x] `make test` en verde. — Evidencia: 19 paquetes OK, 348 pruebas top-level / 349 `PASS`, 0 fallas.
- [x] `make lint` en verde. — Evidencia: `go vet`, `staticcheck`, `CGO_ENABLED=0 go build ./...` y `gofmt` sin errores.
- [x] `make test-e2e` en verde si toca la caja (desde T-PC1-08). — N/A: todavía no existe `frontend/` (arranca en `T-PC1-08`).
- [x] Ninguna prueba usa ARCA producción, credenciales reales de MP ni la impresora real. — Evidencia: `guardarrailes.py` 0 errores; pruebas corren 100% offline sobre `t.TempDir()` y CSV locales.

### Reglas
- [x] Importes en centavos `int64`; redondeo solo en `shared/dinero`; precios calculados hacia arriba (RF-40); los cobros no se redondean. — Evidencia: `backend/internal/shared/dinero/parseo.go` (`math/big.Int`, mitad lejos de cero, `MaxImporteCentavos = 10_000_000_000`), `TestSinFloat_RNF12`, `guardarrailes.py` 0 errores y aprobación de `revisor-dinero` (`04-revision.md`).
- [x] Operaciones externas idempotentes y "consultar antes de reintentar". — N/A para sistemas externos; la reimportación de CSV es idempotente mediante `importacion_mapeo` (`0003_importador_mapeo.sql`), verificado en `TestImportarStarPOS_ReimportacionYActualizacion_RF37_RN21`.
- [x] Efectos posteriores por outbox; manejadores idempotentes. — N/A: el importador no emite eventos de venta/outbox (`02-plan.md`).
- [x] Funciona sin internet si el requisito no depende de la red. — Evidencia: 100% offline, verificado en `TestRun_ImportadorStarPOS_ProtegerOrigenYConfig` y pruebas de servicio/HTTP sin red.
- [x] Acciones de RN-21 en `LOG_AUDITORIA`; PIN donde la tabla lo indica. — Evidencia: al actualizar precios/costos con `actualizar_existentes=true` escribe `HISTORIAL_PRECIO` (`IMPORTACION`) y `LOG_AUDITORIA` (`PRECIO_CAMBIADO`/`COSTO_CAMBIADO`) en la misma transacción, y revierte con `409 falta_dueno` si el Dueño no tiene PIN (`TestImportarStarPOS_ReimportacionYActualizacion_RF37_RN21`, `TestImportarStarPOS_ActualizarSinPINRollback_RN21`, `TestAPI_ImportarStarPOS_FaltaDueno_409`).
- [x] Ningún secreto en repositorio, logs, API ni registro de la tarea. — Evidencia: `guardarrailes.py` 0 errores y aprobación de `revisor-seguridad` (`04-revision.md`).
- [x] Tablas de registro de solo agregado. — Evidencia: `HISTORIAL_PRECIO` y `LOG_AUDITORIA` solo reciben `INSERT`; `0001_inicial.sql` y `0002_catalogo.sql` intactas; `0003_importador_mapeo.sql` es tabla auxiliar `STRICT` verificada por `TestMigracion0003_ImportacionMapeo` y aprobada por `revisor-datos`.
- [x] Backend en `127.0.0.1`. — Evidencia: `backend/cmd/server/main.go` mantiene bind en `127.0.0.1` y `ProtegerOrigen` verificado en `TestRun_ImportadorStarPOS_ProtegerOrigenYConfig` (bloqueo `403` ante `Host`/`Origin` ajeno).
- [x] `guardarrailes.py` sin errores. — Evidencia: `guardarraíles: 39 archivos · 0 errores · 0 avisos`.

### Documentación
- [x] Atajos y ayuda `H` actualizados si hay teclas nuevas (las de etapas posteriores, deshabilitadas). — N/A: no hay teclas ni frontend en esta tarea.
- [x] `CHANGELOG.md` con la entrada de la tarea. — Completado en F6 (`documentador`): entrada `T-PC1-06` en `CHANGELOG.md` (sección «Sin publicar»).
- [x] ADR si hubo decisión técnica; `CLAUDE.md` actualizado si la decisión lo cambia (y adaptadores regenerados). — Completado en F6 (`documentador`): creado `docs/decisiones/0008-importador-starpos.md` (y actualizado el índice `docs/decisiones/README.md`). No cambia `CLAUDE.md`.
- [x] Documento maestro sin cambios (o cambio aprobado por el Dueño, en commit aparte). — Evidencia: `git diff 46c6d701e21b7b64ae7fb92cb6705c4899112e1a -- docs/analisis-funcional.md` vacío.
- [x] Registro `docs/tareas/T-PC1-06/` completo. — Evidencia: `ESTADO.md`, `01-analisis.md`, `02-plan.md`, `03-implementacion.md`, `04-revision.md` presentes (más este `05-verificacion.md`).

## Criterio *Acepta* — prueba manual para el Dueño
1. Iniciar el backend en modo desarrollo (en una terminal):
   ```bash
   make dev
   ```
   *(Si es la primera vez con la base de dev y se quiere probar `actualizar_existentes=true`, configurar el PIN del Dueño antes o en otra terminal con `make dev-pin`.)*
2. Consultar la configuración cargada del importador:
   ```bash
   curl -s http://127.0.0.1:8080/api/catalogo/importar/starpos/config | jq
   ```
   Debería ver las equivalencias (`Ver`→`04`, `HU`→`05`, `01`→`01`, `02`/`000000002`→`02`), `sumar_iva_al_costo: true`, `referencia_inicial: 4000` y `max_archivo_bytes: 10485760`.
3. Previsualizar ambos CSV reales sin escribir en la base:
   ```bash
   curl -s -F archivo=@testdata/starpos/ARTICULOS.csv http://127.0.0.1:8080/api/catalogo/importar/starpos/previsualizar | jq '.formato, .totales'
   curl -s -F archivo=@testdata/starpos/ARTICULOS1.csv http://127.0.0.1:8080/api/catalogo/importar/starpos/previsualizar | jq '.formato, .totales'
   ```
   Debería ver `separador: ";"` en `ARTICULOS.csv` y `codificacion: "Windows-1252"`, `separador: ","` en `ARTICULOS1.csv`.
4. Importar `ARTICULOS1.csv` y guardar el resumen JSON:
   ```bash
   curl -s -F archivo=@testdata/starpos/ARTICULOS1.csv http://127.0.0.1:8080/api/catalogo/importar/starpos > /tmp/resumen-starpos.json
   jq '.totales' /tmp/resumen-starpos.json
   ```
   Debería ver:
   - `descartados_genericos: 4` (incluyendo `Ver1356`→`04`), `inactivos_omitidos: 31`, `errores: 0`;
   - acentos correctos al inspeccionar: `jq '.detalle[] | select(.nombre | contains("Azúcar")) | {nombre, precio_centavos, costo_centavos}' /tmp/resumen-starpos.json`;
   - renumeraciones a partir de `4000` para choques `100–399` (`105`, `351`) y referencias inválidas (`jq '.detalle[] | select(.renumerado) | {referencia_original, referencia_final, nombre}' /tmp/resumen-starpos.json | head -n 30`).
5. Verificar idempotencia reimportando el mismo archivo:
   ```bash
   curl -s -F archivo=@testdata/starpos/ARTICULOS1.csv http://127.0.0.1:8080/api/catalogo/importar/starpos | jq '.totales'
   ```
   Debería ver `importados: 0`, `duplicados: 0` y los existentes contados en `sin_cambios` (sin duplicar `105` ni `351`).
6. Exportar el resumen a CSV:
   ```bash
   curl -s -X POST -H 'Content-Type: application/json' --data-binary @/tmp/resumen-starpos.json \
     'http://127.0.0.1:8080/api/catalogo/importar/starpos/exportar?formato=csv' -o /tmp/resumen-importacion.csv
   head -n 15 /tmp/resumen-importacion.csv
   ```
   Debería descargar un CSV UTF-8 con los totales y el detalle por fila con acentos legibles.
7. *(Opcional, con `make dev-pin` configurado)* Probar `actualizar_existentes=true` enviando `opciones='{"actualizar_existentes":true}'` sobre un CSV con un precio modificado y verificar en `GET /api/catalogo/productos/{id}/historial` el registro con `origen: "IMPORTACION"`.

## [Persona] pendiente
- (ninguno)

## Veredicto
**LISTO PARA CERRAR** (verificación F5 **APROBADA**; resta únicamente F6 `documentador` para agregar la entrada en `CHANGELOG.md` y crear `docs/decisiones/0008-importador-starpos.md` antes de la Parada 2 de cierre).
