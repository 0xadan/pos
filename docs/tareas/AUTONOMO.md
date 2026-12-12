# Modo autónomo — control y bitácora

Lo lee el flujo `autonomo` (`/pos:autonomo`) al empezar cada iteración del loop. El Dueño lo puede editar en cualquier momento.

| Campo | Valor |
| :--- | :--- |
| Estado | ACTIVO |
| Límite | T-PC3-10 |

- **Estado:** `ACTIVO` sigue; `PARAR` termina el loop al empezar la próxima iteración (la tarea en curso termina su fase y queda registrada). El loop pone `TERMINADO` al llegar al límite o al frenar: para la próxima corrida, volvé a poner `ACTIVO`.
- **Cómo se lanza:** `scripts/agentes/autonomo.sh <límite>` (recomendado: una sesión nueva por iteración) o `/loop /pos:autonomo <límite>` dentro de una sesión.
- **Límite:** ID de la última tarea a hacer (ej. `T-PC3-05`). Si está vacío, vale el argumento del `/loop`.

## Para el Dueño
- **T-PC2-07 (opcional, cuando tengas credenciales reales a mano):** cobrar un mixto real (QR + efectivo) y confirmar una transferencia a mano para ver que después queda "A revisar · vinculado a la venta N". No bloquea nada: la tarea no tiene marca `[Persona]` y quedó cerrada. Pasos en `docs/tareas/T-PC2-07/06-cierre.md`.

- **T-PC2-08 (opcional):** corrida real de 50 cobros QR con tu token de Mercado Pago; guía y consulta SQL en `docs/tareas/T-PC2-08/persona.md`. PC-2 no se marca terminada sin tu OK.

- **Cierre de PC-2:** lo aprobó el Dueño delegado; falta tu OK. Pendiente tuyo para la validación final: ver `docs/tareas/CIERRE-PC-2.md`.

- **T-PC3-06 — [Persona] recomendado antes de producción:** con `POS_IMPRESORA` real, vender con transferencia y cliente identificado, imprimir la factura en la TM-T20II y escanearla con el celular. Tiene que llevar a la página de ARCA. Si el símbolo no entra, la impresora lo omite sin error.
- **T-PC3-06 — propuesta tuya para la factura del cobro de cuenta (`Alt+W`, CP-47):** hoy no sale factura y no tiene tarea. Hace falta decidir si debe salir, con qué concepto y a nombre de quién. Después se arma la propuesta en `docs/propuestas/`.
- **T-PC3-07 — aprobar o no la propuesta 0032** (`docs/propuestas/0032-nota-credito-en-11-1-y-7-2.md`): NC impresa en 11.1, `devolucion_nc` en 7.2 y la aclaración de RN-01 y RF-86 del ajuste de fiado. No bloquea nada; el maestro no se editó.
- **T-PC3-08 — aprobar o no la propuesta 0033** (`docs/propuestas/0033-rn21-contingencia-fiscal.md`): suma a RN-21 Reenviar, Descartar y Destrabar con PIN y auditoría y aclara 7.4. El código ya lo hace; el maestro no se editó.
- **T-PC3-10 — corrida real en homologación [Persona]:** con tu certificado de homologación exclusivo del subcomando y un PV de prueba que la caja no use, corré `pos-server homologacion` en una sola invocación (incluido `--condicion-invalida`). Guion, chequeos y lo que tenés que devolver en `docs/tareas/T-PC3-10/persona.md`. No bloquea nada más: la tarea queda `cerrada salvo [Persona]`.
- **T-PC3-10 — certificados de producción y paso a producción [Persona]:** certificado de producción, PV exclusivo del POS, topes y `POS_ARCA=produccion`, con la primera factura de prueba chica y una semana con 0 incidentes. Todo en `docs/runbooks/produccion-arca.md`.
- **T-PC3-10 — base limpia obligatoria antes de producción:** la base del local no puede tener ni un comprobante de homologación. El tope suma por CUIT sin mirar el PV, así que un CAE de prueba contaría como facturado de verdad y podría reimprimirse. Chequeos (paso 1 del runbook): `comprobante_fiscal` y eventos de facturación sin procesar en el outbox, los dos en 0. No hay alternativa con un PV nuevo.

## Decisiones del Dueño real (2026-12-12)
- **Límite subido a T-PC3-10: el autónomo llega hasta el cierre de PC-3** (T-PC3-07, 08, 09, 11 y 10, en el orden del plan) y hace el `cierre-etapa` de PC-3 con sus correcciones y el tag `etapa-pc-3`. **Se frena ahí: no empezar PC-4.** El Dueño hace después el rediseño del frontend.
- T-PC3-10 reemplaza lo que dice el punto de 2026-12-11 sobre el límite: se hace **todo lo automatizable** (100 comprobantes con cortes de red simulados contra un WSFE falso, guion para correr contra homologación real, lista de pasos para los certificados de producción) y cierra como `cerrada salvo [Persona]`, sin tildar. Nunca usar ARCA de producción ni credenciales reales. Lo pendiente va a "Para el Dueño".

## Decisiones del Dueño real (2026-12-11)
- Aprobadas y aplicadas al maestro (v3.5): propuestas 0029 y 0030.
- `Alt+W` sin identificar al receptor: **se hace tarea** → T-PC3-12 en el plan (corre justo después de T-PC3-05).
- (Reemplazado el 2026-12-12, ver arriba) Límite bajado a **T-PC3-09**: T-PC3-10 (homologación y producción) necesita certificados y credenciales reales del Dueño; no la hace el autónomo.
- Pendientes del Dueño (no los puede hacer el agente): dar de alta un punto de venta exclusivo del POS en ARCA; fijar `POS_ARCA=produccion` al instalar; `claude setup-token` antes del 16/12; OK final de PC-2 y corrida real de T-PC2-08.
- Rubros: no se cargan (10.6 #4 resuelto): todos los CUIT facturan todo y se alternan solo por el tope (T-PC3-09). No cargar filas en `CUIT_RUBRO`.
- Serie ARCA bloqueada: T-PC3-08 debe incluir una acción manual del Dueño (con PIN y auditoría) para destrabarla.
- Aviso de «comprobante omitido por falta de receptor»: debe llegar a pantalla antes de producción (T-PC3-08).

## Para revisar (decisiones del Dueño delegado)
- **T-PC2-07 — riesgo alto.** El Dueño delegado aprobó el plan en la 3.ª consulta (el abogado del diablo lo hizo cambiar dos veces) y el cierre. Decisiones que tomó en tu lugar (detalle en `docs/tareas/T-PC2-07/ESTADO.md` y ADR 0035):
  - **RN-23.3 al pie de la letra:** una transferencia confirmada a mano que después aparece en Mercado Pago se vincula a la venta (un solo `PAGO` con su ID) y el cobro queda **"A revisar · vinculado a la venta N"**, visible, no oculto. Con 2 o más candidatos iguales no se vincula: quedan "A revisar".
  - **Transferencia detectada en caja cuyo ingreso ya figuraba en Cobros recibidos:** queda "vinculado a la venta N" sin pedir revisión (antes quedaba como cobro sin venta; se corrigió también para el cobro simple). T-PC3-11 no debe facturar cobros ya vinculados.
  - **Venta con una parte ya cobrada no se puede cancelar ni cerrar la caja:** se cobra el resto (efectivo o a mano) y, si el cliente se fue, se devuelve desde Consultar ventas. Mirá si los textos de esos avisos te parecen largos (`04-revision.md`, fila 15).
  - **Pago que llega tarde a una venta cancelada:** queda auditado como pago sin venta, con aviso de devolverlo desde Mercado Pago.
  - **Point pasado a mano:** la terminal se libera enseguida (cancela y consulta); si Mercado Pago no responde, esa cuenta queda sin cobro integrado hasta que conteste (se puede cobrar a mano o en efectivo).
  - **Ventana para vincular (RN-03):** va desde que se abrió el cobro (menos el margen) hasta el cierre de la venta más el margen; es una lectura amplia, aceptada porque el resultado siempre queda "A revisar".
  - Menores anotados sin cambio: con dos tarjetas manuales el renglón de recargo describe las cuotas de la primera; consultas sin índice a medir en T-PC2-08 (un índice exigiría migración).
- **T-PC2-08 — riesgo alto.** Aprobada por el Dueño delegado (plan y cierre). Decidió: serie de 50 con MP falso y reloj falso; la medición pedía índice → migración `0017_indices_intento_cobro.sql` (ADR 0036) con `CAST(... AS TEXT)` en dos consultas (corrige comparar número JSON contra texto de `id_externo`). Con 10.000 filas pendientes sintéticas `cobrosSinVinculo` 108 s → 65 ms y `pagosPendientes` 83 ms quedan sobre 50 ms por devolver miles de filas: aceptado; `revisor-rendimiento` lo mide en el HDD del local al cerrar PC-2 (si molesta: paginar). Ideas anotadas en `docs/ideas.md`: 429 que no sobrevive al reinicio, transferencia duplicada, reintento con la misma `X-Idempotency-Key`.
- **Cierre de PC-2 (Dueño delegado):** H9, I1 e I2 son IMPORTANTES diferidos a `docs/ideas.md`, no corregidos (se aparta del paso 6 del flujo por decisión del delegado). Detalle en `docs/tareas/CIERRE-PC-2.md`.
- **T-PC3-01 — riesgo alto.** Plan y cierre aprobados por el Dueño delegado. Revisar: la firma CMS del WSAA no lleva `signingTime` y no se probó contra el WSAA real (se confirma en T-PC3-10); sin `POS_ARCA` el backend usa `homologacion` (en producción hay que fijar `produccion`); RF-09 parcial (el tope con vigencia va a T-PC3-09). Menores diferidos a T-PC3-02 en `docs/tareas/T-PC3-01/ESTADO.md`.
- **T-PC3-02 — riesgo alto.** Plan y cierre aprobados por el Dueño delegado. Revisar: ADR 0038 (cliente WSFEv1: incierto por defecto, R siempre rechazo, 600 no borra el TA y 601 no invalida); Id de condición IVA 5/6 y código 10245 del falso sin verificar (T-PC3-10); CP-23 real contra homologación pendiente en T-PC3-10. Menores diferidos a T-PC3-03: `ConWSFE` sin cablear, texto de ARCA en `RechazoARCA.Error()`, `http.Client` por llamada, XML en rechazo/incierto. La skill `arca-wsfev1` aún dice que Go no firma CMS (contradice ADR 0037): corregir aparte.
- **T-PC3-03 — riesgo alto.** Plan (2.ª consulta, abogado del diablo: 8 puntos) y cierre aprobados por el Dueño delegado. Revisar: (1) **PENDIENTE TUYO:** cómo se destraba una serie bloqueada por `CONFLICTO_CAE`/`PV_CAMBIADO` o por un incierto eterno (nada la libera hoy; propuesta en T-PC3-08); (2) usé la transición `PendienteCAE→RechazadaARCA` (ya en 7.4) en vez de una columna nueva; (3) usá un punto de venta exclusivo del POS, distinto del de la web de ARCA, o la numeración choca (avisar en T-PC3-10); (4) la migración 0019 se editó antes de mergear (el guardarraíl dio falso positivo; nunca estuvo en main); (5) cambio en `shared/outbox`: `Resultado.Cierre` para dejar un código fijo en `ultimo_error`; (6) sin certificado/CUIT/PV el evento reintenta cada 10 min sin tope. Menores en `04-revision.md` y ADR 0039.
- **T-PC3-04 — riesgo alto.** Plan y cierre aprobados por el Dueño delegado. Revisar (Dueño real): propuesta 0029 (`IMPUTACION_CC`); si un cobro digital imputado a SALDO_INICIAL/AJUSTE se factura (hoy no, ADR 0040 pto. 7); si una venta vaciada debe apagar la `C`; PIN de `Alt+W` Manual para Cajero queda en PC-4. T-PC3-07 debe emitir NC o bloquear la devolución de venta facturada; T-PC3-11 debe vincular el cobro para no facturar dos veces.
- **T-PC3-05 — riesgo alto.** Cierre aprobado por el Dueño delegado. Revisar: `RUBRO_CONFIRMADO` se audita sin PIN (repite al reabrir un QR); la `C` no se preselecciona por rubro; CUIT sin rubros cargados factura todo; comprobante omitido por falta de receptor solo deja Warn hasta T-PC3-08; CUIL como tipo 80 y exigencia de CUIT en condiciones 1/4/6 a confirmar en homologación (T-PC3-10).
- **T-PC3-05 — Alt+W (decisión tuya):** el cobro de cuenta `Alt+W` no valida rubros ni pide DNI desde el tope; sigue facturando a 99/0/5 (ADR 0041, fuera de alcance). Un cobro de cuenta igual o superior al tope saldría sin identificar. Decidir tarea o aceptar el riesgo.
- **T-PC3-12 — riesgo alto.** Plan (3.ª consulta) y cierre aprobados por el Dueño delegado. Decidió: el facturable imputado (no el abono) decide si pide receptor (`>=` tope; tope 0 = nunca, pero guarda si viene); receptor en `movimiento_cc` (migración 0022), nunca en el payload; `tope_centavos` en el evento (0 = apagado, ausente = evento viejo → 99/0/5); endpoint de aptitud `GET /api/clientes/{id}/aptitud-cobro-cc`; sin receptor sobre el tope no se factura (solo Warn hasta T-PC3-08). Revisar (Dueño real): propuesta 0031 (escenario @PC-3, pendiente de tu aprobación); el cobro digital de Alt+W ahora muestra resumen y se cierra con Enter; ADR 0042.
- **T-PC3-07 — riesgo alto.** Plan aprobado en la 3.ª consulta (el abogado del diablo lo hizo cambiar dos veces). Revisar:
  - **Bloqueo por `RechazadaARCA`** (decisión 5): va más allá del maestro. Una NC rechazada bloquea las devoluciones siguientes de la venta hasta T-PC3-08.
  - **Sin punto de venta o sin certificado** no se devuelve una venta con pago digital (decisión 18). Avisar en T-PC3-10; T-PC3-08 debe mostrar los eventos en espera.
  - **Evento de facturación en `ERROR`:** la devolución sale sin NC, con aviso y rastro (incluye las facturas con CAE de otros pagos de la venta).
  - **Una factura `PendienteCAE`** frena también la parte en efectivo de una venta mixta.
  - **Fiado facturado por `Alt+W` devuelto** queda sin NC (decisión 11). Un pago vinculado a un cobro recibido facturado también (T-PC3-11).
  - **Cuenta corriente (V1):** el ajuste de un fiado se imputa a su propio cargo; cambia la antigüedad de RF-86 (PC-4).
  - **`sin_nota_credito`:** el backend lo acepta solo si hay más pagos del medio que facturas. **T-PC3-09** debe restar las NC con CAE del acumulado por CUIT.
  - **Migración `0026`** (ajustes de la revisión, solo hacia adelante). Propuesta 0032 pendiente de tu aprobación.
  - **Sin cubrir en e2e:** la tarjeta «Sin nota de crédito» y un `PendienteCAE` real (cubiertos en Vitest y en servicio/HTTP). `-race` completo de `pos/servicio` y `fiscal` no terminó en plazo.
- **T-PC3-08 — riesgo alto.** Plan aprobado en la 2.ª vuelta (abogado del diablo: 5 hallazgos adoptados) y cierre por el Dueño delegado. Revisar (Dueño real):
  - **Destrabar** (ADR 0045): consulta a ARCA y usa solo transiciones existentes de 7.4. Con un conflicto (ARCA tiene ese número con otros datos) muestra las dos versiones y, con PIN, motivo y una segunda consulta, libera el número. Liberar exige 10 min desde el último envío.
  - **Más de 5 días:** sigue `PendienteCAE`, marca «Vencido» derivada, no se reenvía solo; la salida es destrabar y reenviar (toma número y fecha nuevos).
  - **Reenviar** corrige solo receptor y condición IVA; una NC rechazada solo se reenvía (no se descarta). Si cambió el punto de venta, la salida de una NC es restaurar el PV original.
  - **Limitaciones aceptadas:** al cambiar de punto de venta una factura sin número se libera y su pago queda sin factura (sin refacturar); `GET /api/fiscal/pendientes` no filtra por rol (T-PC4-02 debe limitarlo al Dueño); leer el documento completo al reenviar no se audita; los eventos en `ERROR` solo se muestran.
  - **Cambios que arrastran:** `LeerNC` excluye facturas `Descartado`; descartar la factura de un cobro recibido no se vuelve a facturar; migraciones 0027 y 0028 (solo índices).
  - **Enmascarado** de documentos en el texto de ARCA: también tapa un `0001-00001234` o una fecha (lado seguro).
  - **Pago sin factura** (roza RN-04): confirmá que aceptás que un pago digital cuya factura se descartó no se refactura, o pedí una acción «refacturar».
  - **Punto de mayor riesgo fiscal:** liberar un número con conflicto (dos pedidos, PIN, 10 min). Probarlo una vez en homologación antes de instalar (T-PC3-10).
  - Para T-PC4-02: limitar `GET /api/fiscal/pendientes` por rol y decidir si se audita la lectura del documento completo. Los omitidos dejan de listarse a los 30 días.
- **T-PC3-09 — riesgo alto.** Plan aprobado en la 2.ª vuelta (el Dueño delegado y el abogado del diablo pidieron cambios: 10 hallazgos adoptados) y cierre por el Dueño delegado. Revisar (Dueño real): **propuesta 0034** (`docs/propuestas/0034-tope-monotributo.md`; el maestro no se editó):
  - **CUIT sugerido:** se implementó «más margen» (RF-11/RN-16), pero excluye al CUIT al 100 % o más y deja al final a los que están en rojo (95 %), aunque tengan más margen en centavos. Esto se aparta del literal de 10.6 #4 («se usa hasta acercarse al tope»). Decidí vos cuál querés.
  - **El sugerido gana a una cuenta integrada de otro CUIT** en la preselección del cobro (RN-16 pide la cuenta del CUIT sugerido); solo se preselecciona si ese CUIT tiene cuenta apta.
  - **CP-09 dice 79 %** y RN-02 dice 80 %: se siguió RN-02; el CP-09 literal queda abierto hasta aprobar la 0034.
  - **Facturas en trámite** suman al nivel de alerta (lado seguro; se muestran aparte) y la **NC resta solo si su factura está dentro de la ventana** de 12 meses.
  - **Sin topes cargados** no hay alerta ni sugerido («Falta cargar el tope»): hay que cargar el tope de cada categoría (con PIN) antes de producción; el sistema no trae montos de ARCA.
  - **Migración 0030** reemplaza el índice de 0029 (ADR 0046). Menores sin cambio: `AvisoTope` fija la clave de descarte una vez; el recordatorio no aparece sin turno abierto.
  - Idea anotada en `docs/ideas.md`: nivel del tope contando la venta en curso.
- **T-PC3-11 — riesgo alto.** Plan aprobado en la 3.ª vuelta y cierre por el Dueño delegado. Revisar (Dueño real):
  - **Pausa = no sale nada**, ni lo ya encolado; reanudar no factura lo anterior (RN-23.2). `AFacturar` es estado final; la NC cambia el comprobante, no el cobro (ADR 0047/0048).
  - **Un cobro `AFacturar` sin `pago_id` se puede vincular a una venta** sin cambiar de estado; la venta no emite otra factura y su devolución emite la NC sobre la factura del cobro (P1).
  - **«Facturar automáticamente» viene apagado de fábrica**; el tope RN-09 se lee al arrancar (un cambio vale desde el próximo reinicio); el motivo de «A revisar» se recalcula con la configuración de hoy.
  - **C3 a menor (Dueño delegado):** si la NC falla por algo que no es el PIN, el modal se cierra y el error queda en un aviso fijo arriba de la tabla (idea en `docs/ideas.md`).
  - **Antes de producción:** F8 (el CUIT emisor se lee al emitir, no al recibir: no cambiar el CUIT de una cuenta con facturación activa) y F9 (sin marca visible si falta PV o certificado).
- **T-PC3-10 — riesgo alto.** Plan aprobado en la 3.ª vuelta y cierre por el Dueño delegado (`cerrada salvo [Persona]`). Revisar (Dueño real):
  - **Subcomando `pos-server homologacion` (ADR 0049):** no abre nunca la base del local, trabaja en `--dir` propio con una clave efímera, exige `POS_ARCA=homologacion` y la clave privada en 0600, y no pide PIN ni audita. `--condicion-invalida` viene apagada.
  - **Runbook de producción reordenado:** primero la base limpia, después `POS_ARCA=produccion` y recién entonces el certificado y el PV («Factura Electrónica - Monotributo - Web Services»), **por cada CUIT emisor**.
  - **La base limpia se chequea a mano** (no hay guarda en el código; idea en `docs/ideas.md`, pide migración).
  - `CLAUDE.md`/`AGENTS.md` cambian una línea (Red y Pruebas) para citar el ADR 0049.
  - El WSFE falso no rechaza con 10245: el código real de condición inválida se confirma solo en tu corrida de homologación.
- **Fuera de la tarea:** `TestServicio_PollerCobros_IntervaloYDespertar` (`pagos/servicio`) da carrera de datos con `go test -race`; ya pasaba antes de T-PC2-07. `make test` no usa `-race`. Queda para el cierre de PC-2.

## Bitácora
| Fecha | Tarea | Resultado | Commit | Pruebas | Notas |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 2026-12-11 | T-PC2-07 Aprobación manual y pagos mixtos digitales | Cerrada y mergeada a `main` | `1087323` (merge `e53ad51`) | `make test`: 58 paquetes Go + 1660 Vitest; `make lint` ok; `make test-e2e` 172/172; mutación a mano 20 + 9, todas muertas al final | Riesgo alto. Plan aprobado en la 3.ª consulta (2 vueltas de CAMBIOS por el abogado del diablo). F4: 1 bloqueante y 8 importantes corregidos en 2 rondas. Cierre aprobado por el Dueño delegado. Sigue T-PC2-08. |
| 2026-12-11 | T-PC2-08 Medición y criterio de PC-2 | Cerrada salvo [Persona] y mergeada a `main` (checkbox sin tildar) | `3854a12` (merge `f587cc2`) | `make test`: 71 paquetes Go + 1660 Vitest; `make lint` ok; `make test-e2e` 173/173; `-race` TestSerieQR ok, 0 SQLITE_BUSY | Riesgo alto. F4: 1 importante (429 al cancelar) y menores corregidos en 1 ronda. Sigue: cierre de etapa PC-2 (falta tag `etapa-pc-2`; incluir el race de `TestServicio_PollerCobros_IntervaloYDespertar`). |
| 2026-12-11 | Corrección H1 de PC-2 (T-PC2-07) | Corregida y mergeada a `main` (`corregir/pc-2-1`) | ver `git log` | `go test -race ./internal/pagos/...` ok; poller `-count=5 -race` ok; staticcheck ok | Solo cambia la prueba. Sigue H2. |
| 2026-12-11 | Corrección H2 de PC-2 (T-PC2-02/07) | Corregida y mergeada a `main` (`corregir/pc-2-2`) | ver `git log` | `make test` y `make lint` ok; mutación del tag `id_externo` mata las 2 pruebas de contrato | Constantes en `pagos/dominio` + prueba de contrato en `pos/servicio`. Sigue H12. |
| 2026-12-11 | Corrección H12 (a)–(d) de PC-2 (T-PC2-05/06/07) | Corregida y mergeada a `main` (`corregir/pc-2-3`) | ver `git log` | `make test` (71 paquetes Go + Vitest) y `make lint` ok | Riesgo alto. Revisor-pagos: 1 importante corregido. Tope 10 de cancelaciones Point y mensaje de token rechazado son decisiones mías (revisar). Sigue paso 4 (cajero + H12e). |
| 2026-12-11 | Corrección H12 (e) de PC-2 (T-PC2-06) | Corregida y mergeada a `main` (`corregir/pc-2-4`) | ver `git log` | `make test` y `make lint` ok | Sin prueba nueva: no hay arnés de componentes (solo svelte-check). Sigue paso 4: 3 importantes del cajero (consultar al Dueño delegado, motivo A). |
| 2026-12-11 | Corrección cajero 4a de PC-2 (T-PC2-06) | Corregida y mergeada a `main` (`corregir/pc-2-5`) | ver `git log` | e2e `caja-cobro` 9/9; `make test` y `make lint` ok | Solo mensaje; el test e2e esperaba mal el selector (corregido). Sigue 4b. |
| 2026-12-11 | Corrección cajero 4b de PC-2 (T-PC2-07) | Corregida y mergeada a `main` (`corregir/pc-2-6`) | ver `git log` | `go test ./internal/pos/...` y `make lint` ok | Solo prueba nueva; el código ya cumplía (ADR 0035 dec. 5 y 9). Sigue 4c. |
| 2026-12-11 | T-PC3-01 CUITs, certificados y WSAA | Cerrada y mergeada a `main` | ver `git log` | `make test`: 76 paquetes Go + 1708 Vitest; `make lint` ok; `make test-e2e` 179/179 | Riesgo alto. Plan aprobado en la 3.ª consulta. F4: 0 bloqueantes, 3 importantes corregidos en ronda 1, ronda 2 limpia. Sigue T-PC3-02. |
| 2026-12-11 | T-PC3-02 Cliente WSFEv1 en homologación | Cerrada y mergeada a `main` | ver `git log` | `make test`: 65 paquetes Go + 1708 Vitest; `make lint` ok; e2e no aplica | Riesgo alto. Plan aprobado en la 2.ª consulta (abogado del diablo: 7 cambios). F4: 2 rondas, 7 mutantes muertos. Decisión del orquestador: Resultado=R con correspondencia → siempre RechazoARCA. ConWSFE sin cablear → T-PC3-03. Sigue T-PC3-03. |
| 2026-12-11 | T-PC3-03 Cola por CUIT + PV e idempotencia | Cerrada y mergeada a `main` | ver `git log` | `make test`: 78 paquetes Go + 1708 Vitest; `make lint` ok; `-race` fiscal/outbox/migrations ok; e2e no aplica | Riesgo alto. Plan aprobado en la 2.ª consulta. F4: 3 importantes corregidos en ronda 1, ronda 2 limpia, 6/7 mutantes muertos (el 7.º con prueba). Sigue T-PC3-04. |
| 2026-12-11 | T-PC3-04 Política de facturación por pago | Cerrada y mergeada a `main` | `5573f17` (merge `8761d0b`) | `make test` y `make lint` ok; `make test-e2e` 183/183 | Riesgo alto. Plan aprobado en la 2.ª consulta (abogado del diablo). F4: 1 bloqueante y 11 importantes en ronda 1, 3 importantes en ronda 2, corregidos. Cierre aprobado por el Dueño delegado. |
| 2026-12-11 | T-PC3-05 Validaciones al abrir el cobro | Cerrada y mergeada a `main` | `78d25ca` (merge `8086a5c`) | `make test`: 79 paquetes Go + 1756 Vitest; `make lint` ok; `make test-e2e` 191/191; 5 mutantes muertos (1 equivalente) | Riesgo alto. Plan aprobado en la 3.ª consulta. F4: 1 bloqueante y 5 importantes en ronda 1, 1 importante (C3) en ronda 2, corregidos. Cierre: el Dueño delegado pidió solo actualizar 04/05 y aprobó. Sigue T-PC3-06. |
| 2026-12-11 | T-PC3-12 Receptor en el cobro de cuenta (Alt+W) | Cerrada y mergeada a `main` | ver `git log` | `make test`: 67 paquetes Go + 1779 Vitest; `make lint` ok; `make test-e2e` 193✓ y 1 roja corregida (`facturacion.spec.ts` 4/4); 8 mutantes, 2 equivalentes | Riesgo alto. F4: 0 bloqueantes/importantes, 6 menores corregidos. Sigue T-PC3-06. |
| 2026-12-12 | T-PC3-07 Nota de Crédito total y parcial | Cerrada y mergeada a `main` | ver `git log` | `make test`: 80 paquetes Go + 1858 Vitest; `make lint` ok; `make test-e2e` 205/205 (3.ª corrida; las 2 primeras fallaron por el arnés de la spec nueva); 36 mutantes, 0 vivos al final | Riesgo alto. 00:16 → 02:40 (2 h 24 min); lo más largo: F3 tanda 2 de backend (pruebas 16 min + implementación 23 min) y F5 (3 corridas e2e, 28 min). Plan aprobado en la 3.ª consulta (abogado del diablo: 2 vueltas, 6 fallas). F4: 0 bloqueantes, 8 importantes corregidos en ronda 1, ronda 2 limpia. Ajustes de la revisión en migración 0026. Sigue T-PC3-08. |
| 2026-12-12 | T-PC3-08 Estados del comprobante y contingencia | Cerrada y mergeada a `main` | ver `git log` | `make test`: 80 paquetes Go + 1896 Vitest; `make lint` ok; `make test-e2e` 208/208 (1 corrida); 38 mutantes: 3 vivos muertos con pruebas, 2 equivalentes | Riesgo alto. 02:35 → 04:50 (~2 h 15 min); lo más largo: F4 (el revisor de pruebas tardó ~50 min por la mutación) y F3 tanda 2 de backend (~10 min la implementación, ~8 min las pruebas). Plan aprobado en la 2.ª vuelta (abogado del diablo: 5 hallazgos adoptados). F4: 1 bloqueante (NC en el destrabe) y 8 importantes corregidos en ronda 1, ronda 2 limpia. La 0028 sale aparte porque el guardarraíl no deja editar la 0027 ya commiteada. Sigue T-PC3-09. |
| 2026-12-12 | T-PC3-09 Tope anual, proyección y recategorización | Cerrada y mergeada a `main` | ver `git log` | `make test`: 80 paquetes Go + 1935 Vitest; `make lint` ok; `make test-e2e` 211/211 (1.ª corrida con 1 falla de la spec, arreglada); 41 mutantes, 3 vivos muertos con pruebas | Riesgo alto. 04:37 → 05:50 (~1 h 15 min); lo más largo: F5 (e2e entero, ~7 min por corrida) y F3 tanda 2 de backend (~12 min de pruebas + implementación). Plan aprobado en la 2.ª vuelta. F4: 0 bloqueantes, 4 importantes corregidos en la ronda 1, ronda 2 limpia. La 0029 no se pudo editar (guardarraíl): la corrige la 0030. Sigue T-PC3-11. |
| 2026-12-12 | T-PC3-11 Facturación automática de cobros recibidos | Cerrada y mergeada a `main` | ver `git log` | `make test`: 80 paquetes Go + 1978 Vitest; `make lint` ok; `make test-e2e` 212/214 (spec propia ajustada al aviso nuevo y `cobro-qr-serie` intermitente, ambas verdes en 3 reintentos); 37 mutantes, 7 vivos → 5 muertos con pruebas, 2 equivalentes | Riesgo alto. 05:44 → 08:30 (~2 h 45 min, en 4 sesiones); lo más largo: F4 (dos sesiones perdieron informes de revisores; revisor-pruebas ~12 min de mutación). Plan aprobado en la 3.ª vuelta. F4: 0 bloqueantes, ~10 importantes corregidos en ronda 1; ronda 2: C3 a menor (Dueño delegado); 4 importantes de pruebas corregidos. Sigue T-PC3-10. |
| 2026-12-12 | T-PC3-10 Homologación completa y paso a producción | **Cerrada salvo [Persona]** (sin tildar), mergeada a `main` | ver `git log` | `make test`: 81 paquetes Go + 1978 Vitest; `make lint` ok; e2e no aplica (no toca la caja); prueba de 100 comprobantes con cortes ~2,6 s, cero duplicados; 20 mutantes en dos rondas, 0 vivos al final | Riesgo alto. 08:31 → ~10:15 (~1 h 45 min, en 2 sesiones); lo más largo: Parada 1 (3 vueltas, el abogado del diablo sacó 14 hallazgos) y F4 (revisor de pruebas ~11 min de mutación). F4: 1 bloqueante (`--condicion-invalida` volvía a sembrar y se cortaba siempre) y 10 importantes (guarda de la base, `--conservar`, permisos de la clave, runbook) corregidos en la ronda 1; ronda 2 limpia. Sigue el `cierre-etapa` de PC-3. |

## Iteración en curso: cierre-etapa PC-2 (2026-12-11)
- Hecho: trazabilidad PC-2 15/15; `make test` y `make lint` en verde en `main`; `auditor-etapa` → `AUDITORIA-PC-2.md` (0 bloqueantes, 4 importantes H1, H2, H9, H12, 12 menores); `cajero-simulado` → `CAJERO-PC-2.md` (0 bloqueantes, 3 importantes, 7 menores).
- Falta, en este orden (una corrección por iteración, rama `corregir/pc-2-<n>`, flujo `corregir`):
  1. ~~H1~~ HECHO (merge de `corregir/pc-2-1`). (race en `TestServicio_PollerCobros_IntervaloYDespertar`, solo la prueba; hacer que `go test -race` de ese paquete pase).
  2. ~~H2~~ HECHO (merge de `corregir/pc-2-2`). (contrato JSON de `respuesta_json` entre `pos` y `pagos`: prueba que lo ate).
  3. ~~H12~~ HECHO (a)–(d) (merge de `corregir/pc-2-3`); (e) HECHO en `corregir/pc-2-4` (`ConexionMP.svelte` avisa si falla el listado de terminales).
  4. Importantes del cajero — **decididos por el Dueño delegado (2026-12-11)**, una corrección por iteración:
     - 4a. «Efectivo recibido» `13.000`: SOLO el mensaje ("No entendí el importe. Escribilo sin puntos: 13000 o 13000,50."); `parsearCentavos` y los vectores no se tocan. Hecho en `corregir/pc-2-5` (cambio en `ModalCobro.svelte` + test e2e en `caja-cobro.spec.ts`; svelte-check y eslint ok). e2e (9/9), `make test` y `make lint` en verde; idea anotada en `docs/ideas.md`. HECHO y mergeado (4a).
     - ~~4a~~ HECHO.
     - ~~4b~~ HECHO (merge de `corregir/pc-2-6`; prueba nueva `TestPointPasadoManual_VentaVaciadaYCancelada_ProcessedTardio_D1`, pasó sin tocar código). Point «pasado a mano» + Supr/F11: NO se bloquea nada (ADR 0035 dec. 5 y 9). Solo agregar prueba de integración en `pos/servicio`: Point pasado a mano, venta vaciada y cancelada, llega `processed` tardío → D1 con auditoría y aviso, y el poller cancela la orden. Tocar código solo si falla; si exigiera estado nuevo → PARAR + propuesta. Rama `corregir/pc-2-6`.
     - ~~4c~~ HECHO (rama `corregir/pc-2-7`, botón `boton-buscar-nombre` + e2e táctil; caja-busqueda 21/21, caja-modos y teclas 22/22, lint ok). Original: Búsqueda por nombre sin teclado: botón visible «Buscar por nombre» (≥ 44 px) junto al campo Código, que abra el `PanelBusqueda` existente (`abrirBusqueda` en `CajaPC.svelte`, modo `nombre`); sin atajos nuevos; prueba e2e táctil. Escribir nombre en «Código»+Enter sin aviso → `docs/ideas.md`. Rama `corregir/pc-2-7`.
  5. ~~H9 y menores del cajero registrados en `docs/ideas.md`~~ HECHO (2026-12-11).
  6. ~~paso 6~~ HECHO (tag `etapa-pc-2`; e2e 175/175). Próxima iteración: primera tarea de PC-3 (ver plan, respetando el límite). Avance: `revisor-rendimiento` HECHO → `docs/tareas/RENDIMIENTO-PC-2.md` (0 bloqueantes; I1 `pagosPendientes` 11 ms con 20.000 pagos y I2 `cobrosSinVinculo` 9,9 ms con 10.000, ambos en el poller de 30–60 s, fuera del camino de caja; sin HDD). `make test-e2e` lanzado en segundo plano con salida en `/tmp/e2e-pc2.log` (si la sesión se cortó, relanzarlo). Falta: resultado e2e, `CIERRE-PC-2.md`, consulta al Dueño delegado (I1/I2: proponer diferir a `docs/ideas.md` o índice parcial en migración), tag `etapa-pc-2`.
  (H9: **DIFERIDO** a `docs/ideas.md` (decisión del Dueño delegado). Anotar allí la condición: la primera tarea de PC-3 que toque `ModalCobro`/`CajaPC` pone su lógica nueva en `lib/` o `stores/` con Vitest. Los menores del cajero (botones <44 px, textos, scroll 1366×768) también van a `docs/ideas.md`.)
  (Detalle del paso 6: `make test-e2e` completo en segundo plano, sin servidores en 7171/7272): `revisor-rendimiento` (sin otra carga; medir también `pagosPendientes`/`cobrosSinVinculo` en HDD), `make test-e2e`, `CIERRE-PC-2.md`, consulta al Dueño delegado y tag `etapa-pc-2`.
- Nota: `Límite` del archivo es T-PC3-10 y manda sobre el T-PC3-11 del lanzador (paso 0.2). No correr e2e mientras haya servidores ajenos en 7171/7272.

## Iteración en curso: cierre-etapa PC-3 (2026-12-12)
- Base de la auditoría: tag `etapa-pc-2` (`ea07a31`) → `main` (`ff52d3b`). Estado: 11/12 tildadas; T-PC3-10 `cerrada salvo [Persona]`. Trazabilidad PC-3: 35/35.
- Pasos: (1) `make test` + `make lint` en `main`; (2) `auditor-etapa` → `AUDITORIA-PC-3.md` y `cajero-simulado` → `CAJERO-PC-3.md`, en paralelo; (3) `make test-e2e` completo; (4) `revisor-rendimiento` sin otra carga → `RENDIMIENTO-PC-3.md`; (5) correcciones `BLOQUEANTE`/`IMPORTANTE`, una por iteración (`corregir/pc-3-<n>`); (6) `CIERRE-PC-3.md`, Dueño delegado, tag `etapa-pc-3`, `Estado` = `TERMINADO`.
- Avance:
  1. HECHO: `make test` 81 paquetes Go + 1978 Vitest; `make lint` ok (en `main` `ff52d3b`).
  2b. HECHO cajero: `CAJERO-PC-3.md` (sin commitear) — 0 bloqueantes, 2 IMPORTANTES: (C1) marcar `C` con cliente asignado le saca el cliente (`PUT /api/caja/ticket/factura` devuelve `venta.cliente = null`) y el Fiado dice «Sin cliente asignado»; (C2) ADR 0028: sin botón para `Alt+T` ni `Alt+W` en la caja.
  2. EN CURSO: `auditor-etapa` y `cajero-simulado` lanzados (escriben `AUDITORIA-PC-3.md` y `CAJERO-PC-3.md`, sin commitear). Si la sesión se cortó y los archivos no están o están incompletos, relanzarlos.
  3. HECHO: `make test-e2e` 214/214 (88+59+67, 373 s en 3 partes), con la auditoría corriendo en paralelo.

## Iteración anterior
- Última cerrada: **T-PC3-10** (`cerrada salvo [Persona]`, mergeada a `main`). **Próxima iteración: `cierre-etapa` de PC-3** (todas las tareas de PC-3 tildadas o `cerrada salvo [Persona]`, sin tag `etapa-pc-3`), con sus correcciones de una por iteración y el tag. Después, `Estado` = `TERMINADO`. No empezar PC-4.
- Hay un `git stash` («T-PC3-07: edicion de 0025…») que se puede borrar. Los worktrees de mutación `/tmp/mut-pc3-10-*` y `/tmp/mut-pc311` ya se quitaron con `git worktree remove`.

## Para revisar: T-PC3-06 (riesgo alto)
- **`url_qr` con el documento del receptor (decisión 1 del Dueño):** el enlace del QR lleva el documento del cliente en base64 (formato ARCA) y viaja dentro del texto del WhatsApp. Alternativa: sacar el enlace del texto (ADR 0043, consecuencias).
- **Timeout de ARCA (decisión del Dueño, 2026-12-11):** `FECAESolicitar` corta a los 8 s, por debajo de la espera del CAE de 10 s, porque ARCA y la impresión comparten worker. `Emitir` completo, a 9 s. Vencido con número guardado = incierto, y el próximo intento consulta `FECompConsultar` antes de reenviar. El TA de WSAA corre en segundo plano: si llega tarde, se guarda y lo usa el próximo `Emitir`; con WSAA caído, la serie puede quedar tomada hasta 15 s (ADR 0043).
- **Plazo por `Emitir`, no por venta:** con dos pagos digitales, las emisiones van en serie y el ticket puede salir unos 17 s después. Dentro de la ventana de 120 s de RN-13 (ADR 0043).
- **Concepto "Según ticket Nº N":** a ver con el contador (ADR 0043, decisión 9).
- **11.1 pide domicilio, Ingresos Brutos e inicio de actividades:** si faltan en `comercio.json`, se omite la línea y la factura sale igual. Confirmar con el contador que alcanza.
- **Factura del cobro de cuenta `Alt+W` (CP-47): hueco sin tarea.** No se imprime ni se envía. Necesita tu propuesta (ver "Para el Dueño").
- **QR sin escanear en papel real:** la prueba en la TM-T20II está pendiente; el [Persona] de "Para el Dueño" es recomendado antes de producción.
- **Vitest sin DOM:** el clic de «Reintentar» solo lo cubre el e2e (`consultar-ventas-factura.spec.ts`). Probarlo en Vitest necesita jsdom o happy-dom, que es una dependencia nueva y requiere tu decisión.
- **Menores abiertos de las revisiones (no bloquean):**
  - El texto «Entregada: —» sigue cuando no hay entrega (revisión de caja r2, menor 3).
  - Índice de `outbox` por `evento` para la consulta de emisiones (datos r2, menor 1): hoy son milisegundos; si crece, una migración hacia adelante.
  - Prueba del caso de cola sin política (pagos r2, menor 2).
  - Caso de `ConError` con `intentos = 0` y `ultimo_error` (pruebas 6).
  - Un comprobante que no es `PendienteCAE` se saltea con `continue` (pruebas 7, equivalente en la práctica).
  - Red que vence antes de salir el pedido: queda incierto con un `FECompConsultar` de más (fiscal r2, menor 2). Sin cambio, comentado en el código.
- Detalle en `docs/tareas/T-PC3-06/ESTADO.md` y `docs/tareas/T-PC3-06/04-revision*.md`.

## Resumen
- (se completa al terminar el loop)

## Bloqueadas
| Tarea | Motivo | Rama |
| :--- | :--- | :--- |

