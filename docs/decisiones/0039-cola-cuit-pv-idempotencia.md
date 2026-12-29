# 0039 — ARCA: cola por CUIT + PV e idempotencia de la emisión (candado en memoria, red en la base)

- Estado: aceptada (2026-12-11). Pendiente de confirmar en T-PC3-10 (homologación real): los supuestos de `FECompConsultar` marcados en Consecuencias. Cómo se destraba una serie bloqueada por un incidente: resuelto por ADR 0045 (PIN y auditoría; T-PC3-08).
- Tarea: T-PC3-03
- Requisitos: RN-04 (solo como restricción de datos), RN-10, RN-11, RN-19, RNF-04, CP-24

## Contexto
ARCA numera en forma secuencial por CUIT, punto de venta y tipo de comprobante. Si la respuesta de `FECAESolicitar` se pierde, no se sabe si ARCA emitió: reenviar a ciegas duplica la numeración o deja un hueco (RN-10, CP-24). Hay que decidir cómo se serializa la emisión, dónde se guarda el número antes de enviar, qué se consulta antes de reintentar y qué pasa con los rechazos y los incidentes.

T-PC3-03 implementa el emisor y la tabla `comprobante_fiscal` (migración 0019). T-PC3-04 crea los comprobantes desde la venta. T-PC3-08 atiende rechazos, descartes y reintentos manuales.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Candado en memoria por serie (CUIT + PV + tipo), número y fecha guardados en transacción propia antes de enviar, consulta antes de reintentar, y la base como red (índices únicos) | Sin infraestructura nueva; cubre CP-24 con cortes y reinicios; una serie no bloquea a las demás | El candado es de un solo proceso: depende de que haya una sola instancia del backend |
| B. Cola en la base (tabla de trabajos con bloqueo de fila) | Funciona con varios procesos | Otra cola además del outbox; más piezas para revisar en una tarea de riesgo alto |
| C. Confiar en el outbox FIFO global | Sin código nuevo | Un incierto frena todos los CUIT; no cumple "una cola por CUIT + PV" (RN-10) |

## Decisión
**Opción A**, con estas reglas:

1. **Candado por serie.** `Emitir` toma un candado en memoria por CUIT + PV + tipo. Una serie se emite de a un comprobante; series distintas van en paralelo. Orden fijo de candados: serie, y después el TA de WSAA. ARCA nunca se llama dentro de una transacción.
2. **La base es la red de seguridad.** La garantía de "a lo sumo un número en vuelo por serie" la dan los índices de la migración 0019, no la memoria:
   - `UNIQUE(cuit, punto_venta, tipo_cbte, numero)`: un número nunca se repite en una serie.
   - Índice único parcial `comprobante_fiscal_en_vuelo` sobre `(cuit, punto_venta, tipo_cbte)` con `WHERE numero IS NOT NULL AND cae IS NULL AND estado = 'PendienteCAE'`: dos emisores sobre la misma base no pueden tener dos números en vuelo en la misma serie. Lo prueba `DosEmisoresMismaBase`.
   - Instancia única: `cmd/server` escucha en `127.0.0.1` con puerto fijo, así que un segundo proceso no arranca. Esto es operativo; la garantía de datos sigue siendo la base.
3. **Número y fecha antes de enviar.** Se calcula `UltimoAutorizado + 1` y se guardan `numero` y `fecha_cbte` en una transacción propia, antes de `FECAESolicitar`. La fecha se congela ahí (RN-19): un reenvío usa la misma fecha (única excepción: enmienda del 2026-12-29).
4. **Consulta antes de reintentar.** Con número guardado, primero se llama a `FECompConsultar` y se decide con `DecidirTrasConsulta`:
   - ARCA ya lo tiene con el mismo contenido (monto, documento, fecha y tipo): se adopta su CAE.
   - ARCA lo tiene con otro contenido: `CONFLICTO_CAE`, no se adopta.
   - No existe y el último autorizado es N−1: se reenvía el **mismo** número.
   - Cualquier otro caso (no existe y el último es N o más, o la consulta falla): incierto. Se conserva el número y se reintenta. No hay código `NUMERO_AJENO`: se eliminó en la revisión de F4 por no tener uso.
5. **Rechazo `R`.**
   - Si hubo envío previo (`intentos > 0`, o el número ya estaba guardado al entrar a `Emitir`), se consulta antes de liberar, con las mismas ramas del punto 4. Solo un "no existe y el último es N−1" libera.
   - Sin envío previo, el rechazo es firme: el comprobante pasa a `RechazadaARCA` y libera `numero` y `fecha_cbte` en el mismo UPDATE. Lo impiden un trigger y un CHECK (`RechazadaARCA` exige número nulo).
   - Sin reintento automático. El XML de la respuesta queda en `response_xml`; el mensaje de ARCA no va a logs ni a `ultimo_error`.
   - `PendienteCAE → RechazadaARCA` es la **única** transición de 7.4 que T-PC3-03 adelanta. Corregir y volver a `PendienteCAE`, descartar y reintentar son de T-PC3-08.
6. **Incidentes bloquean la serie.** `CONFLICTO_CAE` y `PV_CAMBIADO` terminan el evento del outbox con un código fijo en `ultimo_error`. El comprobante queda `PendienteCAE` con su número, y la serie no emite más hasta que una persona la resuelva. Es lo conservador: evita duplicar o saltear números. No se escribe en `LOG_AUDITORIA` (RN-21 no lo lista; sumarlo exige propuesta). El `slog` lleva solo el código.
   - **[PENDIENTE DEL DUEÑO: cómo se destraba una serie bloqueada.]** Se propone en T-PC3-08 (RF-75). Hasta entonces, la serie queda parada.
7. **Errores antes de enviar o de transporte.** Un error que no es un rechazo `R` (certificado vencido, TA rechazado, ARCA no disponible, error de validación de la solicitud) deja el número guardado (si ya estaba reservado), suma un intento y la serie espera. El evento reintenta sin tope (`SinTope`) con espera creciente. Un error de configuración sin resolver deja la serie esperando; es visible recién con T-PC3-08 (RF-75).
8. **Outbox.** Evento `ComprobanteEmisionPedida` con `{comprobante_id}`. `Politica{MaxIntentos: SinTope}`. Con serie ocupada, `SeguirEn: 30 s` sin sumar intento. Rechazo, incidentes, `no_existe` y payload inválido cierran con código fijo mediante `Resultado.Cierre` (nuevo en `shared/outbox`: el trigger de la migración 0001 impide tocar un evento `PROCESADO`, así que el cierre escribe `ultimo_error` en el mismo UPDATE). Un error crudo (transporte, URL) no llega a `ultimo_error`: se convierte en `arca_incierto`. El manejador es idempotente: `Emitir` no hace nada con un comprobante que no está en `PendienteCAE`.
9. **PV exclusivo recomendado.** La numeración de ARCA es compartida con la facturación que el Dueño hace hoy en la web de ARCA. Si el POS usa el mismo punto de venta, las dos vías pelean por el mismo número y aparece `CONFLICTO_CAE` (o un incierto), nunca una duplicación silenciosa. Recomendación: un punto de venta exclusivo para el POS. Se avisa en T-PC3-10 antes del primer uso real.
10. **PV cambiado.** Antes de emitir se compara el PV vigente con el guardado; si no coincide, `PV_CAMBIADO` y no se envía nada. Un evento cerrado **no se vuelve a emitir** sola: T-PC3-04 y T-PC3-08 tienen que volver a encolar los comprobantes afectados.
11. **Alcance.** Sin CUIT, PV o certificado, el emisor no hace nada (solo actúa con eventos). `VentaConfirmada` no se conecta todavía (T-PC3-04). La condición IVA del receptor por defecto es 5 (RN-11).

## Consecuencias
- Una serie con incidente o incierto sin resolver deja de facturar hasta que una persona la destrabe. Es intencional (no dejar huecos). Antes de la primera factura real hace falta que T-PC3-08 (RF-75) muestre estas series bloqueadas; hoy no hay alerta.
- Desvíos respecto del plan v2.1: se eliminó el código `NUMERO_AJENO` (ver punto 4); `shared/outbox` gana `Resultado.Cierre` (compatible: vacío = comportamiento anterior).
- La migración 0019 no está en `main`. Se editó antes del merge por la revisión (inmutabilidad de monto, documento, condición IVA y `cbte_asociado_id` con número en vuelo o CAE; `numero` NULL→N solo en `PendienteCAE`; CHECK `RechazadaARCA ⇒ numero NULL`). El guardarraíl dio un falso positivo sobre esa edición; el detalle está en la bitácora de la tarea. Desde el merge, no se edita más.
- Supuestos sin verificar contra ARCA real (T-PC3-10): la respuesta de `FECompConsultar` a un número inexistente (¿error o "no existe"?), y el reenvío del mismo número cuando el último autorizado es N−1.
- Propuesta al documento maestro: sumar `error_codigo` a 7.2 (solo propuesta; no se usa en esta tarea). El documento maestro no se editó.
- Cambios en `CLAUDE.md`: sí, una línea en las reglas de ARCA (un número en vuelo por serie, y este ADR). Se regeneraron los adaptadores con `python3 scripts/agentes/generar.py`.
- Sin dependencias nuevas.

## Cómo se revierte
- Antes del merge de 0019: se cambia el archivo de la migración; no hay datos que deshacer.
- Después del merge: no se edita ni se borra la migración (solo hacia adelante). Si hace falta volver atrás, se restaura el backup previo (RF-74).
- Para apagar la emisión sin tocar datos: quitar el registro de `NuevoManejadorEmision(...).Registrar(cola)` en `backend/cmd/server/main.go`. Los eventos quedan en el outbox sin procesar; la tabla de comprobantes es de solo agregado y no se borra nada.

## Enmienda del 2026-12-29: número guardado con la hora adelantada
Origen: FIX-20261229-simulacion-3, M1 (T-PC6-15). Decisión del Dueño.

- Si la hora de la PC estuvo adelantada y se corrige, lo que espera en la cola a más de 10 minutos se toma como vencido y sale solo. Lo detenido por una restauración (año 9999) sigue sin salir solo.
- Un comprobante con número y fecha futura se consulta primero. Si ARCA no lo tiene, su número sigue siendo el próximo y pasaron 10 minutos del último intento, se reenvía **el mismo número** con la fecha de hoy. La migración 0133 permite solo ese cambio: fecha hacia atrás, en `PendienteCAE`, sin CAE.
- `MAS_DE_24H` (ADR 0045) avisa también de un comprobante creado más de 24 horas en el futuro.
- La fecha nueva nunca baja de la del último comprobante con CAE de la serie. Si con eso no es anterior a la guardada, se reenvía con la guardada: el reloj equivocado es el de ahora.
- Al destrabar, un último intento con hora futura se anota con la hora actual y los 10 minutos corren desde ahí.
- Límite conocido: en una serie sin comprobantes con CAE, un reloj atrasado al reenviar no se detecta y la factura puede salir con esa fecha.
