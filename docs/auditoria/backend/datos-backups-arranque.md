# Auditoría backend: datos y outbox (K), backups y arranque (M), caminos de falla (N)

- Base: `frontend/desde-cero`, commit `ecad1889` más los cambios sin commitear. 2026-12-26.
- Método: lectura de `shared`, `migrations`, `backups`, `cmd/server` (arranque, apagado, restaurar, actualizar), los manejadores del outbox y los scripts. Una prueba propia en una copia temporal. Pruebas puntuales: `shared/outbox`, `shared/db` y `backups/...` en verde; `cmd/server` (restaurar, actualizar, arranque) en verde; `migrations` con una falla (DAT-01). No se corrieron las suites completas.
- Rutas relativas a `backend/`, salvo las que empiezan con `scripts/` o `docs/`.

No encontré nada crítico ni alto en estos tres temas.

## Hallazgos

### BAK-01 — La copia previa a una actualización se cifra con la frase tipeada, sin compararla con la cargada
- Gravedad: Medio
- Módulo y archivos: `cmd/server/actualizacion.go:86` (lee la frase una sola vez) y `:169` (`backups.Crear` deriva una clave nueva con lo tipeado, `internal/backups/paquete.go:96-104`).
- Regla que rompe: RF-74, RNF-04 y RNF-11 (la frase del Dueño abre los backups). ADR 0063 guarda la clave derivada justamente para no depender de lo que se tipea cada vez.
- Qué pasa: el Dueño actualiza y se equivoca en una letra de la frase. No sale ningún error. La actualización sigue y dice que terminó bien. La copia queda en la lista de copias y en la cola de Drive, pero la frase de verdad no la abre. Si días después hace falta `volver-atras.sh`, o restaurar esa copia, no se puede. La vuelta atrás automática de los 60 s sí anda, porque usa lo tipeado que sigue en memoria.
- Cómo se comprobó: prueba propia en una copia temporal. `crear-backup` carga la frase F; `actualizar-guardia` con «F+x» responde `AUTORIZADO` y `LISTO`; `backups.Restaurar` de esa copia con F da «la frase no abre el backup».
- Por qué no es falso: en el camino no hay ninguna comparación. ADR 0063 punto 7 y ADR 0027 dicen que el comando «sigue pidiendo» la frase, pero no dicen que se acepte una distinta.
- Arreglo sugerido: si hay frase cargada, compararla (`cifrado.ClaveFrase.Coincide`, `internal/shared/cifrado/clave_frase.go:49`) y volver a pedirla si no coincide. Sin frase cargada, pedirla dos veces, como `crear-backup`.
- Esfuerzo: S

### FALLA-01 — El apagado cierra la base antes de parar dos seguidores de cobros de cuenta
- Gravedad: Bajo
- Módulo y archivos: `cmd/server/main.go:828-831` (arrancan `seguirTransferenciasCC` y `seguirCobrosCC`) y `:869-875` (el apagado ordenado no llama a `pararEsperasCC` ni a `pararCobrosCC` antes de `cerrarBase()`; solo se paran por `defer`).
- Regla que rompe: el orden de apagado que declara el propio código (comentario de la línea 868) y ADR 0083 punto 3.
- Qué pasa: esos dos seguidores pueden seguir consultando Mercado Pago mientras la base se cierra. Si justo llega una respuesta, falla el guardado y queda un error en el registro. No se pierde plata: el intento sigue abierto y se consulta de nuevo al prender.
- Cómo se comprobó: lectura. El contexto de los dos es `WithoutCancel`, así que no se enteran del apagado hasta el `defer`.
- Arreglo sugerido: llamarlos junto a `pararSeguidor()`.
- Esfuerzo: S

### DAT-01 — La prueba del esquema falla: `producto` tiene una columna que no conoce
- Gravedad: Bajo (no afecta al programa, pero `make test` queda en rojo)
- Módulo y archivos: `migrations/catalogo_test.go:167`; la columna `vence_el` la agrega `migrations/0127_producto_vence_el.sql` (commit `3c271a92`).
- Regla que rompe: CLAUDE.md, «`make test` … tiene que pasar antes de cerrar una tarea».
- Qué pasa: la prueba espera 32 columnas en `producto` y hay 33.
- Cómo se comprobó: `go test ./migrations/` → `--- FAIL: TestCatalogo_Columnas`, «producto tiene 33 columnas …; quiero 32». Es la única falla del paquete.
- Arreglo sugerido: sumar `vence_el` a la lista de columnas esperadas, con su número de migración.
- Esfuerzo: S

## Seguimiento de la auditoría del 2026-12-22 (lo de `shared`, `cmd/server`, `backups` y sus scripts)

| Id | Estado | Evidencia |
| :-- | :-- | :-- |
| A1 (restaurar y volver a facturar) | Corregido, con límites escritos en ADR 0083 | `cmd/server/restaurarbackup_fiscal.go` pausa la facturación automática y detiene los `PendienteCAE` sin número, antes de instalar |
| A2 (disco lleno al restaurar) | Corregido | `internal/backups/paquete.go`: `copiarArbol` hace `Sync` y devuelve el error; `ENOSPC` no se confunde con copia dañada; lo anterior queda en `.rollback` hasta que la base nueva abre |
| A4 (orden de arranque) | Corregido | `cmd/server/main.go:228` toma el puerto primero; `:793-835` recupera el outbox y arranca workers al final |
| M7 (costo sin impuestos al Cajero) | Corregido | `internal/shared/permisos/filtro.go`: `ClavesCosto` incluye `costo_neto_centavos` y los impuestos |
| M9 (carrera del bloqueo por PIN) | Corregido | `internal/shared/usuarios/bloqueo.go`, `verificarPIN` relee el bloqueo también con PIN correcto |
| M10 (no restaura con base dañada) | Corregido | `cmd/server/restaurarbackup.go:168-236` y `internal/shared/db/danada.go` |
| M11 (copia sin cifrar tras fallar) | Corregido | `defer os.Remove` antes del `VACUUM INTO`, y `LimpiarTemporales` al arrancar |
| M12 (actualizar.sh mata al controlador) | Corregido | `scripts/actualizar.sh` manda `FIN` y espera |
| M15 (aviso mensual de restauración) | Corregido | `cmd/server/main.go:733` `ConPruebaRestauracion` |
| B1 (auditoría de configuración) | Corregido | `internal/shared/configuracion/servicio.go:306` usa `operador.ID` |
| B4 (permiso de ARCA al apagar) | Corregido | `taFiscal.Esperar()` en `main.go` |
| B9 (IDs viejos de Drive) | Corregido | `internal/backups/servicio/conexion.go`, `LimpiarIDsPendientes` |
| B14 (test de arquitectura incompleto) | No revisado | |

## Revisado y bien

**K. Datos y outbox**
- WAL y PRAGMAs: se verifican en la conexión de escritura y en las cuatro lectoras; si no coinciden, no arranca. Permisos y dueño de `pos.db`, `-wal` y `-shm`.
- Una sola conexión de escritura, transacciones `IMMEDIATE`. No vi red ni impresora dentro de una transacción en los manejadores.
- Evento en la misma transacción que el dato: `Publicar` recibe la `tx` en todos los llamadores que vi (venta, cobro parcial, cobro de cuenta, movimientos, cierres, devoluciones, cobros recibidos, Z, PLU). Rechaza payloads con claves sensibles.
- Dos carriles: cambios de estado con `WHERE id AND estado`, huérfanos recuperados al arrancar, pánico convertido en falla del evento, falla que no se pudo anotar guardada en memoria.
- Idempotencia de cada manejador:
  - `VentaConfirmada` (repartidor): publica en `Aplicar`, junto con el cierre del evento.
  - `VentaFacturacionPedida` y `CobroCCFacturacionPedida`: `yaTieneComprobante` en la misma transacción, más índices únicos.
  - `CobroRecibidoFacturacionPedida`: reevalúa en la transacción, índice `comprobante_fiscal_cobro_vigente`.
  - `ComprobanteEmisionPedida`: se apoya en `Emitir` (número guardado e índice de número en vuelo; el detalle es de la auditoría fiscal).
  - Cajón: un pulso incierto no se repite. Ticket e impresos: memoria por id de evento y ventana. Riesgo de un ticket o pulso de más tras un reinicio, aceptado en ADR 0018.
  - PLU: reescribe el archivo entero.
- Solo agregado: armé el esquema con las 128 migraciones `.sql` y las tablas de registro principales tienen trigger de `UPDATE` y de `DELETE`. Los `DELETE` del código son de configuración, cachés, borradores o secretos.
- Índices únicos: id externo del pago, claves de solicitud, intento, número fiscal, un comprobante por pago, productos activos. El de lote y cupón pasó a trigger en la migración 0119 (para no contar los anulados).
- Fechas: un formato UTC único, con `CHECK` en la base.
- Migraciones: checksum, sin huecos, no arranca con una base más nueva.

**M. Backups y arranque**
- Cifrado AES-GCM con nonce nuevo, clave de datos envuelta, `0600`, `fsync` del archivo y de la carpeta, `integrity_check` al restaurar, rutas del tar controladas.
- Drive: fuera del outbox y de la transacción del cierre; el ID se guarda antes de subir; se confirma por tamaño y sha256; las subidas cortadas se recuperan.
- El backup del Z va después del commit; si falla queda anotado.
- Restaurar desde la pantalla: dos pasos, se vuelve a controlar al confirmar y al arrancar, marca con vencimiento, vuelta atrás si se corta.
- Disco lleno: restaurar corta y deja lo anterior; una copia que falla no deja la base sin cifrar y queda anotada como fallida; el outbox guarda en memoria la falla que no pudo anotar.
- Base dañada: el comando de restaurar la reconoce, pide confirmar y la guarda aparte; una copia dañada se rechaza por `sha256` e `integrity_check`.
- Apagado: servidor, seguidores, subidor, outbox, permiso de ARCA y base, en ese orden (salvo FALLA-01).
- PC apagada varios días: cajón y tickets viejos se descartan, cobros recibidos se leen desde la última consulta, Drive reintenta.

**N. Caminos de falla**
- Errores tragados: los que vi son avisos a la pantalla, limpiezas y anotaciones que no cambian datos.
- Carreras: no encontré ninguna en outbox, difusor, seguidores ni copias (candados y marcas atómicas). `make test-race` no se corrió.
- Los clientes HTTP que miré (Mercado Pago, WSAA, WSFEv1, Drive, fuentes de códigos, Gemini) tienen plazo propio o de `context`.
- WebSocket: cola acotada, plazos de escritura y ping; publicar no bloquea.
- Pollers y subidor de Drive se cancelan y se esperan (salvo FALLA-01).

## Sospechas sin comprobar
- Si el reloj de la PC se corrige hacia atrás, los eventos pendientes con `proximo_intento` en el «futuro» esperan hasta que el reloj los alcance, y una factura podría demorarse.
- La vuelta atrás automática no pausa la facturación (ADR 0083 lo decide, porque una versión que no levanta no emite). Si la versión nueva levantara y recién después fallara dentro de los 60 s, podría emitir algo que la base restaurada no conoce.

## Observaciones (no rompen ninguna regla)
- Un evento del outbox en `ERROR` no tiene pantalla ni reintento (`outbox.Reintentar` no tiene llamadores). ADR 0044 lo acepta para facturación.
- Las copias locales no se rotan: cada Z suma una copia completa. Además el paquete se arma entero en memoria, en una PC de 4 GB. Conviene medirlo con una base de un año.
- Las goroutines de fondo (pollers, subidor, fotos) no tienen `recover`: un pánico ahí tira todo el programa y systemd lo reinicia.
- El arranque no corre `quick_check`: una base dañada en una zona poco usada se descubre recién al leerla o al hacer el backup.

## Para otros
- Fiscal: confirmar que `Emitir` sobre un comprobante que ya tiene CAE no hace nada, y revisar el plazo de la goroutine de condiciones IVA, que no se espera al apagar (`internal/fiscal/servicio/condiciones.go:91`).
- Pagos: el límite de ADR 0083 punto 1 (transferencia fuera de la ventana de RN-03 en `Alt+W`) sigue escrito como pendiente; verificar si ADR 0114 y 0122 lo cerraron.

## No revisado
- `frontend/`, `instalar.sh`, `primer-arranque.sh`, `empaquetar-release.sh` ni `mint/comun.sh` en detalle.
- `shared/auditoria`, `cifrado`, `sesion`, `usuarios` y `configuracion`: son del tema de seguridad; solo miré lo del seguimiento.
- `test-race`.
