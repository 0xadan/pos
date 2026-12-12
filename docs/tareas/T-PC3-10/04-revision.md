# Revisión — T-PC3-10 (ronda 1)

Revisores: alcance, fiscal, seguridad, datos y pruebas (11 mutantes, 4 vivos), sobre `0f4edc8..71b7e03`. `make test` (Go + Vitest 1978/1978 + scripts) y `make lint` en verde antes de corregir.

| # | Rev. | Sev. | Hallazgo | Resolución |
| :-- | :-- | :-- | :-- | :-- |
| 1 | fiscal/datos/alcance | BLOQUEANTE | `--condicion-invalida` vuelve a sembrar con contadores en 0: repite `id_externo` (UNIQUE), la cuenta y los montos, así que el paso 10245 se corta siempre. La prueba toleraba el error | Corrección backend: reusar la cuenta, seguir los contadores y exigir `err == nil` en la prueba |
| 2 | datos | IMPORTANTE | `SembrarHomologacion` quita el trigger `comprobante_fiscal_nc_alta` sin guarda propia contra una base con datos reales; `BorrarCredenciales` es un UPDATE sin WHERE | Corrección backend: guarda dentro de la transacción y prueba |
| 3 | fiscal | IMPORTANTE | Con `--conservar` y fallas, el mensaje dice que conservó la base y el defer la borra | Corrección backend: se conserva aunque haya fallas |
| 4 | seguridad | IMPORTANTE | `leerCredencial` no verifica los permisos de la clave privada | Corrección backend: `VerificarArchivoPrivado` |
| 5 | seguridad | IMPORTANTE | El chequeo de `pos.db` en `--dir` no protege nada real | Corrección backend: rechazar `*.db` ajenos |
| 6 | fiscal | IMPORTANTE | Runbook: el orden de los pasos pierde el certificado (base limpia después de cargarlo) | Corrección docs: reordenar |
| 7 | fiscal | IMPORTANTE | Runbook: tipo de PV de RI («RECE») en lugar de «Factura Electrónica - Monotributo - Web Services» | Corrección docs |
| 8 | fiscal | IMPORTANTE | Runbook: habla de un solo CUIT; RN-16 factura por CUIT de cada cuenta | Corrección docs: repetir por cada CUIT emisor |
| 9 | fiscal | MENOR | Base limpia: falta revisar el outbox de facturación y `cobro_recibido` en `AFacturar` | Corrección docs |
| 10 | fiscal | MENOR | El runbook pide ver URL que el log no imprime | Log de URL + runbook |
| 11 | fiscal/seguridad | MENOR | Rutas `/home/arod` fijas; falta `chmod 600` | Corrección docs |
| 12 | seguridad | MENOR | Sin prueba de que un error de WSAA con token no salga por stdout/stderr | Prueba nueva |
| 13 | seguridad | MENOR | El transporte solo-loopback no cubre transportes propios | Sin cambio: las pruebas usan puertos falsos (riesgo bajo) |
| 14 | datos | MENOR | Todos los cobros sembrados comparten `fecha_pago` | Sin cambio (base de homologación; empareja por monto) |
| 16 | pruebas | IMPORTANTE | Mutante `verificarUnicidad` `n > 1000` vivo: ninguna prueba arma dos CAE para el mismo pago/cobro (CP-24) | Corrección backend: casos con `pago_id` y `cobro_recibido_id` repetidos |
| 17 | pruebas | IMPORTANTE | Mutante `vistos` (mismo número en dos comprobantes) vivo | Corrección backend: caso dedicado |
| 18 | pruebas | MENOR | Mutantes vivos en `f.monto != e.Monto` y suma por CUIT (redundantes con la biyección por monto) | Caso o comentario de redundancia |
| 19 | pruebas | MENOR | `servicio` ~83 s y `cmd/server` ~38 s en `make test` | Sin cambio: `make test` total sigue en verde |
| 15 | alcance | MENOR | Desvíos del plan sin marcar (CP-23 por `Llamada.CondicionIVA`; sin caso «dos CAE por un pago»); 06-cierre desactualizado; trazabilidad 0/0 | Corrección docs: sección de trazabilidad y desvíos en 03/06 |

Corrección de la ronda 1: todos los BLOQUEANTE/IMPORTANTE y los MENORES 9–12, 15–18 aplicados. Pruebas nuevas: `TestSiembraHomologacion_DosVecesNoRepite`, `TestSiembraHomologacion_RechazaBaseConVentas`, `TestHomologacion_CondicionInvalidaConFalsos`, `TestHomologacion_ConservarConFallas`, `TestHomologacion_FallasSinConservarLimpia`, `TestHomologacion_ClaveConPermisosDeMas`, `TestHomologacion_DirConBaseAjena`, `TestHomologacion_ErrorDeWSAAConTokenNoSale` (sí salía: se agregó `redactarSecretos`), `TestHomologacion_MuestraLasURL` y 5 casos nuevos en `TestVerificarSeries_DetectaFallas` (los 4 mutantes vivos ahora mueren). Nota: el WSFE falso no rechaza con 10245; las pruebas del subcomando usan un envoltorio que rechaza condiciones distintas de 5 (el paso real se prueba en homologación, [Persona]).

## Ronda 2 (sobre 77b0c6e)
- fiscal/datos: APROBADO. Dos MENORES del runbook: se quitó el chequeo redundante de `AFacturar` (ADR 0047: nace junto con su factura) y el registro ahora pide siempre `modo=produccion` y las dos URL.
- seguridad: APROBADO. Dos MENORES aceptados sin cambio: `redactarSecretos` no cubre `"token":"…"` corto con comillas ni XML escapado (los valores reales de WSAA tienen más de 60 caracteres y los tapa la regla de blobs largos), y los textos `FALLA:` de stdout salen de verificadores propios sin secretos. Anotado en `docs/ideas.md`.
- pruebas: APROBADO. 9 mutantes (los 4 vivos de la ronda 1 y 5 sobre los arreglos), 0 vivos.
- `make test` (Vitest 1978/1978, Go ok) y `make lint` en verde sobre 77b0c6e. 0 bloqueantes y 0 importantes abiertos.
