# Plan — T-PC4-04 Resumen diario y avisos de salud (modo backend)

Estado: **borrador**

Riesgo: **normal** (solo lectura: no toca cálculo de dinero, estados, outbox, migraciones ni secretos; agrega un campo a la respuesta del Z).

## Resumen (lo que ve el Dueño)
- La API devuelve los avisos de salud (backup que no se subió o no se creó, disco casi lleno, certificado ARCA por vencer o vencido, comprobantes sin CAE hace más de 24 h). Los mismos avisos vienen en la previa y en la respuesta del Cierre Z.
- Después del Z, una ruta arma el resumen del turno (ventas por medio, diferencia de caja, % de tope por CUIT, estado del backup) con el texto y el enlace `wa.me` listo para abrir.
- Todo sale de la base y del disco local: anda sin internet. No audita ni pide PIN. El impreso del Z no cambia.

## Decisiones sobre los huecos del análisis
| # | Decisión |
| :--- | :--- |
| 1 | Disco casi lleno: libre (`Bavail`) < **10 %** de la partición de `POS_DIR_DATOS`. Umbral en `config/salud.json` → `disco_libre_min_pb: 1000` (puntos básicos, 1 a 5000). Sin archivo: 1000. Inválido: no arranca (como `cobros_recibidos.json`). No se suma a Configuración (fuera de alcance). |
| 2 | Certificado: se reusa `fiscal/dominio.EstadoCertificado` y `DiasAlertaCertificado` = 30 (ya existe, RF-09). `POR_VENCER` = advertencia, `VENCIDO` = grave. Solo CUIT activos con certificado. Sin config nueva. |
| 3 | Backup: se mira **el último** backup registrado. `FALLIDO` o `SIN_FRASE` → `BACKUP_NO_CREADO` (grave). `BACKUP_NO_SUBIDO` (texto del escenario) si la subida está en `ERROR`, o `PENDIENTE` con `intentos ≥ 1`, o la conexión Drive está en `REAUTORIZAR` con la subida sin terminar (`PENDIENTE`/`SUBIENDO`/`ERROR`). Sin aviso: `PENDIENTE` con 0 intentos, `SUBIENDO` (con conexión bien), `SUBIDO` o sin cola (Drive sin conectar). |
| 4 | `PendienteCAE`: solo los comprobantes de `fiscal.Pendientes()` con `Alerta` (≥ 24 h, `AlertaPendienteCAE`); un aviso con la cantidad. |
| 5 | Z: campo `avisos` en la respuesta de `cierre-z/previa` y de `cierre-z`. En el Z se calculan **después del commit y antes de `crearBackup`**, así el aviso de backup habla del Z anterior (el del Z actual todavía no existe). El aviso del Z va **solo en el campo `avisos`** de la respuesta; **el impreso del Z no cambia** (sin golden nuevos). |
| 6 | `https://wa.me/?text=<texto>` sin teléfono, texto con `url.QueryEscape` y `+` → `%20`. Importes con `dinero.FormatearPantalla`; % con 1 decimal truncado (8050 pb → «80,5 %»). Sin datos de clientes ni secretos. |
| 7 | Resumen del **turno** (un Z). Ruta por `turno_id`: sirve para el recién cerrado y para reenviar uno viejo. |
| 8 | Todos los CUIT de `ResumenTopes()` (mismo % que Configuración → CUITs, sin recalcular). Sin tope: «sin tope cargado». |
| 9 | Ruta propia `GET /api/salud/avisos`. Códigos estables. |

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/internal/contabilidad/dominio/salud.go` | nuevo | `Aviso{Codigo, Nivel, Texto, Datos}`, códigos y niveles, `ConfigSalud` (validación), funciones puras: reglas de cada aviso, `TextoResumen`, `EnlaceWhatsApp`, `%` desde pb |
| `backend/internal/contabilidad/dominio/salud_test.go` | nuevo | pruebas de tabla |
| `backend/internal/contabilidad/servicio/salud.go` | nuevo | puertos `Disco`, `FuenteBackups`, `FuenteFiscal`; `Avisos(ctx)`; `ResumenDiario(ctx, turnoID)`; `CargarConfigSalud` |
| `backend/internal/contabilidad/servicio/salud_test.go` | nuevo | integración con SQLite temporal y falsos |
| `backend/internal/contabilidad/servicio/cierres.go` | modif. | `PreviaCierre.Avisos` / `ResultadoCierreZ.Avisos` (post-commit, antes del backup) |
| `backend/internal/contabilidad/dominio/cierre.go` | modif. | campo `Avisos []Aviso` en `PreviaCierre` y `ResultadoCierreZ` |
| `backend/internal/contabilidad/servicio/servicio.go` | modif. | inyección `ConSalud(...)` (igual que `crearBackup`); sin salud = `avisos: []` |
| `backend/internal/contabilidad/adaptadores/disco/statfs_linux.go` | nuevo | adaptador real `syscall.Statfs` (`Bavail*Bsize`, `Blocks*Bsize`) |
| `backend/internal/contabilidad/adaptadores/falso/disco.go` | nuevo | `DiscoFalso{Libre, Total, Err}` |
| `backend/internal/contabilidad/adaptadores/http/salud.go` | nuevo | `GET /api/salud/avisos`, `GET /api/caja/cierres/{id}/resumen-diario` |
| `backend/internal/contabilidad/adaptadores/http/salud_test.go` | nuevo | contrato HTTP |
| `backend/internal/contabilidad/adaptadores/http/caja.go`, `rutas.go` | modif. | `avisos` en previa y Z; registrar rutas |
| `backend/cmd/server/salud.go` | nuevo | adaptadores de `FuenteBackups` (sobre `backups/servicio.Listar`) y `FuenteFiscal` (sobre `ListarFiscal`, `Pendientes`, `ResumenTopes`); carga de `salud.json` |
| `backend/cmd/server/main.go` | modif. | cableado |
| `backend/cmd/server/salud_test.go` | nuevo | arranque con `salud.json` inválido; ruta montada |
| `config/salud.json` | nuevo | `{"disco_libre_min_pb": 1000}` |
| `CHANGELOG.md`, `docs/tareas/FRONTEND-PENDIENTE.md` | modif. | F6/F7 |

## Diseño
- Módulos: el agregado vive en `contabilidad` (Z y caja). `contabilidad` **no importa** `fiscal` ni `backups`: los lee por puertos chicos que implementa `cmd/server/salud.go` (como hoy `crearBackup`).
- Puertos:
  - `Disco.Espacio(ruta) (libre, total uint64, err)` — real `statfs_linux.go`, falso en `adaptadores/falso`. En `make dev`/e2e se usa el real (es local, no sale a la red).
  - `FuenteBackups.Ultimo(ctx) (*EstadoBackup, error)` y `DeTurno(ctx, turnoID)` — `EstadoBackup{TurnoID, Estado, EstadoSubida (vacío = sin cola), Intentos (de `Backup.Subida.Intentos`), Reautorizar (`Conexion.Estado == REAUTORIZAR`)}`; el adaptador lee `Listar` y `Estado` de `backups/servicio`. `DeTurno` filtra `Listar(100)`; más viejo = «sin dato».
  - `FuenteFiscal.Certificados(ctx)` (CUIT, razón social, vence), `PendientesCAE(ctx) (int, error)`, `Topes(ctx)` (CUIT, razón social, `*PorcentajePB`).
- Una fuente que falla se omite del resultado y se registra con `slog` (solo código y fuente, nunca rutas de secretos ni tokens); la ruta responde 200 igual. En el Z un fallo de avisos **nunca** hace fallar el cierre.
- Datos: **sin migración** (nada se guarda).
- Estados (7.4): ninguna transición; solo lee `backup`, `backup_subida`, comprobantes `PendienteCAE`.
- Outbox: ninguno. Auditoría/PIN: ninguno (consultas, no acciones RN-21).
- Dinero: ventas por medio y diferencia en `int64` centavos tal como salen de `ResumenTurno`/`CierreTurno`; % en puntos básicos; sin `float`.
- Frontend: diferido.
- Carriles: sin números a reservar (ni migración, ni ADR, ni propuesta). Zona caliente: `caja` (respuesta del Z).

## Contrato de la API
Todas bajo `sesion.Exigir` y `ProtegerOrigen`; errores `{"error":{"codigo","mensaje"}}`; fechas UTC `2006-01-02T15:04:05.000Z`. Sin PIN.

`Aviso` = `{ "codigo": string, "nivel": "advertencia"|"grave", "texto": string, "datos": object }`

| Código | Nivel | Texto | `datos` |
| :--- | :--- | :--- | :--- |
| `BACKUP_NO_SUBIDO` | advertencia | «El último backup no se subió a Drive.» | `{ "turno_id" }` |
| `BACKUP_NO_CREADO` | grave | «El último backup no se pudo crear.» / «Falta cargar la frase del backup.» (`SIN_FRASE`) | `{ "turno_id", "estado" }` |
| `DISCO_CASI_LLENO` | advertencia | «Queda poco espacio en el disco (7,5 % libre).» | `{ "libre_pb", "libre_bytes", "total_bytes" }` |
| `CERTIFICADO_POR_VENCER` | advertencia | «El certificado de ARCA de <razón social> vence en N días.» (también «vence en 1 día.» y «vence hoy.») | `{ "cuit", "vence", "dias" }` |
| `CERTIFICADO_VENCIDO` | grave | «El certificado de ARCA de <razón social> está vencido.» | `{ "cuit", "vence" }` |
| `PENDIENTE_CAE` | advertencia | «Hay N facturas trabadas hace más de 24 h.» (con 1: «Hay 1 factura trabada hace más de 24 h.») | `{ "cantidad" }` |

Orden: graves primero, después por código.

| Ruta | Pide | Devuelve | Errores | PIN / permiso |
| :--- | :--- | :--- | :--- | :--- |
| `GET /api/salud/avisos` | — | `{ "avisos": [Aviso] }` (vacío = `[]`) | `401` sesión (existente); `500 interno` «No se pudieron revisar los avisos. Probá de nuevo.» | sesión |
| `POST /api/caja/turno/cierre-z/previa` | igual que hoy | igual que hoy + `"avisos": [Aviso]` | sin cambios | sin cambios |
| `POST /api/caja/turno/cierre-z` | igual que hoy | igual que hoy + `"avisos": [Aviso]` (calculados antes del backup de este Z) | sin cambios | sin cambios |
| `GET /api/caja/cierres/{id}/resumen-diario` | `id` = `turno_id` | ver abajo | `400 id_invalido` «Ese cierre no es válido.»; `404 no_existe` (mensaje existente de `ErrCierreNoExiste`) si no existe o sigue abierto; `500` | sesión |

Respuesta del resumen:
```json
{ "turno_id": 12, "cierre": "…Z",
  "ventas_por_medio": [{ "medio": "EFECTIVO", "monto_centavos": 12000000 }],
  "diferencia_centavos": -50000,
  "topes": [{ "cuit": "20…", "razon_social": "…", "porcentaje_pb": 8050 }],   // null = sin tope
  "backup": { "estado": "SUBIDO|PENDIENTE|NO_SUBIDO|LOCAL|NO_CREADO|SIN_FRASE|SIN_DATO", "texto": "Subido a Drive" },
  "texto": "Resumen del cierre Z del 14/12/2026 21:05\n…",
  "url_whatsapp": "https://wa.me/?text=…" }
```
`backup.estado` sigue la misma regla que el aviso: `NO_SUBIDO` = `ERROR`, `PENDIENTE` con intentos ≥ 1, o `REAUTORIZAR` con subida sin terminar; `PENDIENTE` = `PENDIENTE` con 0 intentos o `SUBIENDO`; `LOCAL` = creado sin cola de Drive. El texto lista medios con la etiqueta del impreso del Z, «Diferencia de caja: Faltan $300» / «Sobran $150» / «Sin diferencia» (importe absoluto), un renglón por CUIT (con guiones: 27-30000002-4) y el renglón del backup. Fecha en hora de Buenos Aires.
- Eventos de WebSocket: ninguno.

## Pantalla diferida (solo en modo backend)
- Aviso al abrir la caja (banda con los avisos de `GET /api/salud/avisos`), lista en la previa y el resultado del Z, sección «Salud del sistema» y botón «Enviar resumen» tras el Z y en F6 (abre `url_whatsapp`).
- Teclas: ninguna nueva.
- Falta probar en pantalla: `@PC-4` HU-19 «Aviso de backup fallido» (ver el aviso al abrir la caja y en el Z) y «Resumen diario por WhatsApp» (el botón abre `wa.me`), con Playwright (`POS_DRIVE=falso`).

Entrada para `docs/tareas/FRONTEND-PENDIENTE.md`:
```
## T-PC4-04 — Resumen diario y avisos de salud
- Pantalla o sección: banda de avisos en la caja (al abrir el turno), lista de avisos en la previa y el resultado del Cierre Z, botón «Enviar resumen» tras el Z y en la lista de cierres (F6).
- Rutas: `GET /api/salud/avisos`, `POST /api/caja/turno/cierre-z/previa` y `POST /api/caja/turno/cierre-z` (campo `avisos`), `GET /api/caja/cierres/{id}/resumen-diario`.
- Teclas: ninguna.
- Falta probar en pantalla: `@PC-4` HU-19 «Aviso de backup fallido» y «Resumen diario por WhatsApp» (Playwright, `POS_DRIVE=falso`).
- Notas para el diseño: dos niveles (advertencia, grave); sin avisos no se muestra nada; el resumen se abre en `wa.me` sin teléfono y se puede copiar el texto.
```

## Plan de pruebas
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestAvisoBackup` (FALLIDO, SIN_FRASE, ERROR, PENDIENTE 0 intentos sin aviso, PENDIENTE ≥ 1 intento con aviso, REAUTORIZAR con subida sin terminar con aviso, SUBIENDO, SUBIDO, sin cola, sin backups; y el `backup.estado` del resumen con la misma tabla) | tabla | RF-75, CP-19, @PC-4 HU-19 «Aviso de backup fallido» | `contabilidad/dominio/salud_test.go` |
| `TestAvisoDisco` (umbral exacto 1000 pb sin aviso, 999 con aviso, total 0) | tabla | RF-75 hueco 1 | idem |
| `TestAvisoCertificado` (31, 30, 0 días, vencido, sin cert, CUIT inactivo) | tabla | RF-75 hueco 2 | idem |
| `TestConfigSalud` (sin archivo, válido, fuera de rango, campo desconocido) | tabla | hueco 1 | idem |
| `TestTextoResumen` / `TestEnlaceWhatsApp` (`%20`, `&`, `\n`, ñ; sin tope; diferencia +/−/0; 80 %) | tabla | RF-58, CP-09, @PC-4 HU-19 «Resumen diario por WhatsApp» | idem |
| `TestAvisos_FuenteQueFallaSeOmite` | integración | RF-75 | `contabilidad/servicio/salud_test.go` |
| `TestAvisos_PendienteCAEMas24h` (23 h no, 24 h sí) | integración | RF-75, RN-19 | idem |
| `TestCerrarZ_AvisoDelBackupAnterior` (Z1 con subida ERROR → Z2 trae `BACKUP_NO_SUBIDO`; Z1 PENDIENTE con intentos fallidos → Z2 trae aviso; Z1 PENDIENTE 0 intentos → sin aviso) | integración | RF-75, CP-19, @PC-4 «…figura en el próximo Cierre Z» | idem |
| `TestCerrarZ_FalloDeAvisosNoFrenaCierre` | integración | RF-20, RF-75 | idem |
| `TestResumenDiario_TurnoCerrado` (medios, diferencia, topes, backup) y `_TurnoAbierto404` | integración | RF-58, CP-19 | idem |
| `TestRutaAvisos`, `TestRutaResumenDiario` (200, 400, 404, sin sesión 401), `TestCierreZ_RespuestaConAvisos` | integración HTTP | contrato | `contabilidad/adaptadores/http/salud_test.go` |
| `TestArranque_SaludJSONInvalido` | integración | hueco 1 | `cmd/server/salud_test.go` |
| Los golden del Z no cambian | golden existente | decisión 5 | `testdata/escpos/` |

## Verificación
- `make test`, `make lint`. `make test-e2e` entera: la respuesta de `cierre-z` y su previa suman un campo (ruta existente).
- Criterio manual: ninguno ([Persona] no aplica).

## Decisiones
- ADR: no hace falta (sin dependencias ni datos nuevos; `salud.json` es config local). Propuestas al maestro: ninguna. Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, verificador, revisor-dinero (contabilidad, importes del resumen), revisor-seguridad (`cmd/server`, config, `slog`), revisor-rendimiento (lecturas nuevas sobre `backup` y comprobantes).

## Fuera de alcance
- Pantallas y botón; impreso del Z con avisos; sección de `salud.json` en Configuración; RF-76 (T-PC4-05); RF-91 (T-PC4-08); resumen del día de varios turnos; teléfono del Dueño.

## Riesgos
- Agregar `avisos` al Z rompe pruebas que comparan la respuesta completa: se ajustan sin tocar golden ESC/POS.
- `DeTurno` sobre los últimos 100 backups: un Z muy viejo devuelve `SIN_DATO` (aceptado).
- Fuente que falla se omite: un aviso puede no salir; queda en el log. Descartado: fallar toda la ruta (deja al cajero sin ningún aviso).
- Descartado: calcular los avisos dentro de la transacción del Z (alargaría el lock de escritura y leería otros módulos).
