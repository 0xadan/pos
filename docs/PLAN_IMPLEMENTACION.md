# Plan de Implementación — POS a medida (para trabajar con Claude Code)

> **Plan histórico (nota del 2026-12-27, B-069).** Desde las tareas T-NUE y T-CERO este plan ya no se sigue: quedó atrás del trabajo real. Hoy el estado se sigue en `docs/tareas/` (un registro por tarea), en `CHANGELOG.md` (lo que ya puede hacer el Dueño) y en `docs/auditoria/AVANCE.md` (la auditoría y sus tandas). Las tareas tildadas acá no son la fuente de verdad. No tildar ni destildar nada desde esta nota.

Este plan parte el documento maestro (`docs/analisis-funcional.md`, v3.4) en tareas chicas, en orden de dependencias. Cada tarea entra en una sesión de Claude Code, deja el sistema funcionando y tiene un criterio de aceptación verificable.

## Cómo usar este plan

1. Elegí la primera tarea no tildada.
2. Abrí una sesión nueva de Claude Code en el repositorio y pegá:

   ```text
   Tarea T-PC1-XX del docs/PLAN_IMPLEMENTACION.md.
   Leé CLAUDE.md, la tarea y las secciones del documento maestro que cita.
   Antes de programar, mostrame un plan corto de archivos y pruebas.
   No amplíes el alcance; si falta información, preguntame.
   Si creés que hay que cambiar el documento maestro, proponé el cambio y esperá mi aprobación.
   ```

3. Revisá el plan que te propone, aprobalo y dejalo trabajar.
4. Corré `make test` y probá a mano el criterio de aceptación.
5. Tildá la tarea, hacé commit y pasá a la siguiente.

Regla de oro: **no empezar una etapa hasta cerrar el criterio de la anterior** (documento maestro, sección 9).

Marcas:
- **[Bloquea]**: no se puede empezar sin el pendiente indicado (documento maestro 10.6).

Dependencias entre etapas: cada tarea supone hechas todas las anteriores de la lista.

Al cerrar cada etapa se corre el flujo `cierre-etapa`: además de las pruebas, una auditoría del código entero (`auditor-etapa`), una jornada simulada (`cajero-simulado`) y una medición de rendimiento (`revisor-rendimiento`). Lo que encuentren se corrige antes de empezar la etapa siguiente.

**Alcance congelado (2026-12-11):** hasta la puesta en marcha no se agregan requisitos; las ideas nuevas van a `docs/ideas.md`.

Las intervenciones físicas y las operaciones con cuentas o servicios reales se dejan para una única validación al finalizar todo el proyecto. No bloquean el desarrollo, las pruebas automáticas ni el cierre de una etapa.

---

## Fase PC

### PC-1 — Fundaciones y caja

**Base técnica**

- [x] **T-PC1-01 Repositorio y esqueleto.** Estructura de carpetas (doc 10.1), módulo Go en `backend/`, router HTTP con `/salud`, carga de configuración (rutas configurables para desarrollo y pruebas), logs con `slog` y filtro de secretos, `Makefile` (`dev`, `test`, `lint`, `build`; hasta T-PC1-08 `test` y `lint` corren solo Go), `CHANGELOG.md`, `docs/decisiones/`.
  *Acepta:* `make test` y `make lint` en verde; `GET /salud` responde 200.
- [x] **T-PC1-02 Dinero y cantidades.** Tipos `Centavos`, `Milesimas` y `PuntosBasicos`; redondeo al centavo mitad lejos de cero; formato `$1.250,50`; pesables por gramos y por importe (RN-06); prorrateo de ajustes (RN-08); redondeo de precios de venta calculados hacia arriba al múltiplo (RF-40, propuesta 0002; sin redondeo de efectivo: los cobros no se redondean).
  *Acepta:* pruebas de tabla, incluidas: $12.000/kg × 250 g = $3.000; $1.000 a $12.000/kg = línea de $1.000 con 83 g; −2,5 → −3; un prorrateo siempre suma exacto; $4.980 con múltiplo $50 → $4.950.
- [x] **T-PC1-03 Base de datos, outbox y auditoría.** SQLite WAL, `PRAGMA`s (doc 10.1), una conexión de escritura y pool de lectura, migraciones numeradas, tabla `OUTBOX` y worker genérico con reintentos y espera creciente, servicio de `LOG_AUDITORIA` de solo agregado, tabla `DISPOSITIVO`.
  *Acepta:* un evento escrito en la misma transacción que un dato de prueba se entrega **al menos una vez** y, con un manejador idempotente, su efecto se observa **una sola vez** aun si el proceso se reinicia a mitad; no existe operación que borre o modifique registros de auditoría.
- [x] **T-PC1-04 Secretos, usuario Dueño y PIN.** Clave de datos local y cifrado AES-256-GCM (RNF-04); derivación con Argon2id desde la frase del Dueño (se usa en T-PC1-25); `USUARIO` con el Dueño creado en el primer arranque; PIN con Argon2id; verificación "requiere PIN" reutilizable para RN-21 (RF-26 parte PC-1).
  *Acepta:* un secreto cifrado se descifra después de reiniciar sin pedir la frase; un PIN incorrecto se rechaza y queda auditado; una prueba verifica que ningún secreto aparece en los logs.

**Catálogo y migración**

- [x] **T-PC1-05 Catálogo y proveedores.** Rubros, categorías, productos (`NORMAL`, `PRECIO_LIBRE` con código `01`–`09`, `PESABLE` con PLU y precio/kg), margen estimado, marca, códigos múltiples con pack (RF-34), historial de precio y costo (RF-37), genéricos iniciales de RF-59, ABM de proveedores (RF-66). Todo por API.
  *Acepta:* ABM por API con pruebas; cambiar un precio deja historial; no se pueden repetir referencia, código genérico ni PLU entre productos activos.
- [x] **T-PC1-06 Importador StarPOS (CSV).** Detección de separador y codificación, mapeo de columnas, descarte de códigos con letras que son genéricos (`Ver1356` → lo cubre `04`), renumeración del resto y de los choques con genéricos o PLU, duplicados, resumen (RF-49). **[Bloquea: pendiente 10]**
  *Acepta:* importa los CSV de `testdata/starpos/` con acentos correctos y cumple CP-12.
- [x] **T-PC1-07 Categorización con IA.** Puerto LLM + adaptador real + falso; clave del LLM guardada cifrada; sugerencias de rubro, categoría y marca con revisión antes de guardar (RF-62).
  *Acepta:* con el adaptador falso, nada se guarda sin confirmar; la clave nunca aparece en logs ni en la API.

**Interfaz**

- [x] **T-PC1-08 Frontend base, WebSocket y decisión de interfaz.** Esqueleto Svelte en `frontend/` con Vitest y Playwright, WebSocket, sesión por dispositivo, empaquetado Tauri y modo kiosco para comparar. Se suman al `Makefile` las pruebas y el lint del frontend. *Cierre (2026-12-01): el Dueño eligió Tauri 2 de forma definitiva (ADR 0001) sin medición comparativa previa; kiosco queda como plan B opcional.*
  *Acepta:* `docs/decisiones/0001-interfaz-pc.md` con los números medidos, la tabla de teclas verificadas (CP-46) y la opción elegida.

**Caja**

- [x] **T-PC1-09 Turno de caja: apertura.** `CAJA_TURNO`, fondo fijo con `F`, no se vende sin turno abierto, recálculo de Más usados al abrir (RF-20 parte apertura, RF-63 parte cálculo).
  *Acepta:* sin turno la caja ofrece `F`; la apertura queda auditada; Más usados se recalcula solo al abrir.
- [x] **T-PC1-10 Caja I: ticket y escaneo.** Ticket con ítems, orden de búsqueda de códigos (RN-20), `N*`, agrupación no consecutiva (RF-60), contador de unidades y último ítem destacado (RF-68), `Supr` y `↑`/`↓`, ticket en curso guardado en cada cambio (RF-05), sonidos (RF-31), "Crear producto ahora" con alta mínima (RF-01).
  *Acepta:* CP-01 y CP-02; un corte con un ticket en curso lo recupera al reiniciar.
  *Viene de T-PC1-09 (ADR 0011):* rechazar ventas sin turno abierto con `ExigirTurnoAbierto` (RF-20); conectar el adaptador real de `VentasRecientes` para Más usados (RF-63) con sus filtros (ventas `Confirmada`/`DevueltaParcial`; ítems `PRODUCTO`/`GENERICO`/`PESABLE` no devueltos por completo; sin `AJUSTE`/`SENA`/`ENVASE`) y sus pruebas.
- [x] **T-PC1-11 Caja II: modos de teclado y lector.** Modos Escaneo/Búsqueda/Modal con indicador, `config/atajos.json`, ayuda `H`, detección del lector por velocidad y destino de cada lectura según RN-15 (RF-27).
  *Acepta:* CP-25, CP-37 y CP-38 (pruebas de Vitest y Playwright).
- [x] **T-PC1-12 Caja III: genéricos, panel lateral y pesables.** Genéricos `01`–`09` con importe (RF-28, RF-29, RF-59); panel lateral con Más usados y pestañas por categoría; recuadro gramos ↔ importe; `Alt+1`…`Alt+5` (RF-63).
  *Acepta:* escenarios `@PC-1` de HU-02 y CP-40.
- [x] **T-PC1-13 Búsqueda y consultor.** `A`, `M`, `B` y `V` (RF-30).
  *Acepta:* buscar "yerba" y agregar con `Enter`; `V` muestra el precio sin sumar.
- [x] **T-PC1-14 Tickets en espera.** `F3` y `Q`, persistidos en SQLite (RF-02).
  *Acepta:* CP-30 y el escenario `@PC-1` "Pausar y retomar un ticket" de HU-03.
- [x] **T-PC1-15 Clientes y cuenta corriente.** ABM de clientes, `W` con aviso de deuda, límite, `Alt+W` cobro en efectivo como `PAGO` del turno, lista de deudores con `wa.me`, envío de saldo (RF-21, RF-44, RF-71).
  *Acepta:* `Alt+W` de $10.000 en efectivo baja el saldo y suma al efectivo esperado; la lista de deudores abre un enlace `wa.me` por cliente.
- [x] **T-PC1-16 Cobro en efectivo y fiado; máquina de estados.** `Espacio`, medios `1` y `5`, pagos mixtos entre ellos, billetes rápidos acumulables, `J`, vuelto, impresión sí/no según configuración, `F11` cancela, estado Confirmada + evento en outbox en una transacción (7.4), sin redondeo de cobro (RF-40, propuesta 0002), funciona sin internet (RF-05, RF-06, RF-47, RF-67).
  *Acepta:* CP-04 (sin impresión real), CP-29, CP-31, CP-34, CP-43 y "Billetes rápidos acumulados" de HU-18.
  *Viene de T-PC1-11 (ADR 0013):* sumar la prueba E2E de CP-37 con el cobro real (el lector se ignora con "Terminá el cobro antes de escanear" y el total no cambia).
- [x] **T-PC1-17 Impresora TM-T20 y cajón.** Puerto `Impresora`, adaptador ESC/POS sobre `/dev/epson-pos`, `FakeImpresora` con golden files, ticket no fiscal con el contenido de 11.1, corte, PC858, pulso de cajón solo con efectivo, reimpresión `P` (RF-04, RF-39, RF-47).
  *Acepta:* golden tests en verde y un ticket real impreso con acentos y ñ correctos.
- [x] **T-PC1-18 Caja: movimientos y cierres.** Retiro `R`, ingreso `Alt+I`, pago a proveedores `Y`, arqueo ciego `F2`, Cierre `X` y `Z`, reimpresión de cierres `F6`, efectivo esperado según RN-22, tickets internos (11.1), tickets en espera que pasan al turno siguiente (RF-20, RF-50, RF-69).
  *Acepta:* CP-15 (parte de retiro), CP-45, escenarios `@PC-1` de HU-18 ("Ingreso de valores") y HU-20, y un Cierre Z con diferencia calculada.
- [x] **T-PC1-19 Ajustes, devoluciones y anulaciones.** `E`/`D` como líneas `AJUSTE`, devoluciones totales y parciales con motivo (efectivo y fiado), `G` cajón, señas y envases retornables, PIN y auditoría para cada acción de RN-21 que exista hasta acá (RF-33, RF-35, RF-46, RN-08).
  *Acepta:* escenarios de HU-17, CP-41 y una prueba que recorre la tabla de RN-21 y verifica PIN y auditoría para cada acción ya implementada.
- [x] **T-PC1-20 Productos y etiquetas.** Pantalla de productos completa, alta por EAN con API y `CACHE_EAN` (RF-12), aumento masivo con `COLA_ETIQUETA` (RF-13) con redondeo hacia arriba del precio calculado por % (`RedondearPrecio`, RF-40, propuesta 0002: solo precios calculados; el aumento en `$` no se redondea y un precio escrito a mano se guarda tal cual), etiquetas de 80 mm (11.1, RF-15), `Alt+E`.
  *Acepta:* CP-13 y un aumento del 10% que deja historial y etiquetas en cola.
- [x] **T-PC1-21 Compras manuales.** `COMPRA` y `COMPRA_ITEM`; la carga actualiza costo, marca "costo real" y deja historial (RF-65).
  *Acepta:* CP-32.
- [x] **T-PC1-22 Consultar ventas e informe básico.** `Alt+T` (buscar, reimprimir, devolver desde T-PC1-19) y `Alt+Z` con informe por día, medio, producto y rubro, exportable a CSV (RF-64).
  *Acepta:* CP-42.
- [x] **T-PC1-23 Cuentas de cobro y medios en modo Manual.** `CUIT_MONOTRIBUTO` mínimo (CUIT y razón social), `CUENTA_COBRO` tipo `MANUAL`, puerto `TerminalTarjeta` con adaptador Manual (marca, cuotas, cupón, lote; recargo por cuotas), Transferencia y QR confirmados a mano (RF-07 parte PC-1, RF-53, RF-77), pagos mixtos con todos los medios, arqueo por cuenta y conciliación por lote.
  *Acepta:* CP-39, escenarios de HU-16 y una venta con tarjeta que se concilia en el cierre.
- [x] **T-PC1-24 Pantalla de Configuración.** Feature flags, atajos, datos del comercio, genéricos, cuentas de cobro, modo de impresión, cambio de PIN del Dueño; cada cambio pide PIN y queda auditado (sección 11).
  *Acepta:* un cambio de `impresion_modo` se aplica en la caja y queda en `LOG_AUDITORIA`.
- [x] **T-PC1-25 Backup local y restauración.** `VACUUM INTO` al Cierre Z, paquete con config, plantillas y clave de datos envuelta, cifrado con la frase del Dueño, restauración, aviso mensual de restauración de prueba (RF-25 parte local, RN-07, RNF-11).
  *Acepta:* CP-44.
- [x] **T-PC1-26 Instalación y actualización.** Scripts en `scripts/`: usuario `pos`, `udev`, `systemd`, Tauri según la decisión 0001, NTP y zona horaria, verificación de que CUPS no tome la impresora, primer arranque (sección 13); comando de actualización con backup previo y vuelta atrás que restaura ese backup (RF-74).
  *Acepta:* CP-33, incluida una versión N+1 con migración que falla al arrancar y vuelve a N sin pérdida de datos.
- [x] **T-PC1-27 (Opcional) Migración desde la base de StarPOS.** ~~Lectura de solo lectura de PostgreSQL: catálogo, clientes con `SALDO_INICIAL` e historial de ventas para Más usados (RF-61). **[Bloquea: pendiente 1]**~~ *Descartada por el Dueño (2026-12-08): no se migra desde PostgreSQL; se usa el importador CSV.*
  *Acepta:* ~~los saldos de clientes coinciden con StarPOS y Más usados refleja la última semana.~~ *(Descartada.)*
- [x] **T-PC1-28 Piloto.** ~~Una semana registrando todas las ventas en el sistema nuevo con StarPOS de respaldo; medir tiempo por venta y diferencias de caja.~~ *Descartada por el Dueño (2026-12-08).*
  *Acepta:* ~~criterio de PC-1 (doc sección 9).~~ *(Descartada.)*

> **Decisión del Dueño (2026-12-08):** no se hacen las pruebas manuales que quedaban sueltas de tareas ya cerradas (TM-T20II y cajón reales, RAM y teclas en Tauri, lector y pantalla táctil, tiempos de búsqueda y aumento masivo, Gemini y Open Food Facts reales, recorridos a mano). Quedan **sin verificar**; no son requisito para seguir.

### PC-2 — Mercado Pago

- [x] **T-PC2-01 Prueba de concepto de transferencias y preparación de cuentas.** Con una cuenta real y transferencias chicas, verificar si las transferencias al CVU aparecen en `/v1/payments/search` y con qué campos; crear sucursal y caja en cada cuenta MP. Es la única excepción a "no usar credenciales reales": prueba manual, fuera de `make test`, con el token cargado a mano y sin guardarlo en el repositorio. *(PoC validada en `0002-deteccion-transferencias.md`; el alta manual de sucursal y caja v2 en las cuentas definitivas del local —Paso 3 de `persona.md`— queda diferida por decisión del Dueño para ejecutarse al cargarlas en `T-PC2-02`.)*
  *Acepta:* `docs/decisiones/0002-deteccion-transferencias.md` con el resultado (funciona o no) y los filtros a usar.
- [x] **T-PC2-02 Cuentas de cobro MP.** Token cifrado, `mp_user_id`, `mp_store_id`, `mp_external_pos_id`, verificación del token con el adaptador falso en pruebas (RF-07).
  *Acepta:* alta de cuenta con token verificado; el token nunca aparece en logs ni en la API.
- [x] **T-PC2-03 Intentos de cobro y QR estático.** `INTENTO_COBRO`, orden por API de Orders con `external_reference` por intento, `X-Idempotency-Key` UUID, vencimiento, cancelación y consulta final (RF-08, RN-03, CU-01).
  *Acepta:* CP-05 y CP-36 con el adaptador falso de MP.
- [x] **T-PC2-04 Poller central y eventos por WebSocket.** Un poller por cuenta, solo con un intento abierto; espera ante HTTP 429; avisos al modal y al visor.
  *Acepta:* con dos cobros abiertos en la misma cuenta hay un solo poller; al cerrar el cobro el poller se detiene.
- [x] **T-PC2-05 Transferencias automáticas.** Según la decisión 0002: búsqueda por monto exacto, ventana de RN-03, `UNIQUE` del pago (RN-12). Si la prueba de concepto falló, esta tarea se cancela y sigue el modo Manual.
  *Acepta:* CP-06 y CP-21.
- [x] **T-PC2-09 Cobros recibidos.** Pantalla y API de las transferencias que entran a las cuentas marcadas, sin venta, con consulta periódica mientras la PC está prendida (RF-80, RN-23 punto 1).
  *Acepta:* una transferencia entrante aparece una sola vez; las salidas no aparecen; sin internet se ve lo ya traído y la hora de la última consulta (adaptador falso).
- [x] **T-PC2-06 MP Point.** Adaptador `TerminalTarjeta` para Point por API de Orders, con `Consultar` antes de reintentar (RF-53, RN-14).
  *Acepta:* CP-22 con el adaptador falso de Point.
- [x] **T-PC2-07 Aprobación manual y pagos mixtos digitales.** "Aprobar manualmente" (CU-01 Alternativo D), vínculo posterior del pago real sin duplicar, pagos mixtos con varios medios digitales.
  *Acepta:* un pago aprobado a mano y luego detectado queda como un solo `PAGO` con su ID externo; una venta QR + efectivo se confirma con dos pagos.
- [x] **T-PC2-08 Medición y criterio de PC-2.** 50 cobros QR seguidos.
  *Acepta:* criterio de PC-2 (doc sección 9).
  *Estado: cerrada. PC-2 cerrada con aprobación del Dueño (2026-12-12). La corrida real de 50 cobros [Persona] queda para la validación final (`docs/tareas/T-PC2-08/persona.md`); no bloquea.*

### PC-3 — ARCA

- [x] **T-PC3-01 CUITs, certificados y WSAA.** Datos completos de `CUIT_MONOTRIBUTO`, certificado y clave privada cifrados, alerta de vencimiento a 30 días, TA de WSAA cacheado en disco (RF-09).
  *Acepta:* el TA se reutiliza hasta que vence; un certificado que vence en 29 días genera alerta.
- [x] **T-PC3-02 Cliente WSFEv1 en homologación.** `FECompUltimoAutorizado`, `FECAESolicitar` con `CondicionIVAReceptorId`, `FECompConsultar` y `FEParamGetCondicionIvaReceptor` (RN-11).
  *Acepta:* CP-23.
- [x] **T-PC3-03 Cola por CUIT + PV e idempotencia.** Número guardado antes de enviar; `FECompConsultar` antes de reintentar (RN-10).
  *Acepta:* CP-24.
- [x] **T-PC3-04 Política de facturación por pago.** Strategy de RN-01, un `COMPROBANTE_FISCAL` por pago digital (RN-04), tecla `C`, CUIT de la cuenta que cobró (RN-16), cobros digitales de cuenta corriente con imputación FIFO (RF-10).
  *Acepta:* CP-07, CP-35, CP-47 y los escenarios de pago mixto de HU-08.
- [x] **T-PC3-05 Validaciones al abrir el cobro.** Filtro de cuentas por `CUIT_RUBRO`, aviso si se elige otra, DNI/CUIT/CUIL desde el tope de RN-09, condición IVA del receptor (RF-54, RN-09, RN-11, RN-16).
  *Acepta:* CP-08 y CP-28.
- [x] **T-PC3-12 Identificar al receptor en el cobro de cuenta (`Alt+W`).** Un cobro de cuenta igual o superior al tope de RN-09 pide DNI/CUIT/CUIL y condición IVA al abrirlo, como el cobro de una venta (ADR 0041, punto 21); el comprobante lleva ese receptor en vez de 99/0/5. Sin ticket, no valida rubros. Sale de la decisión del Dueño del 2026-12-11. (RN-09, RN-11, RN-01).
  *Acepta:* un cobro de cuenta por encima del tope no se factura sin receptor; por debajo sigue igual (CP-08, CP-47).
- [x] **T-PC3-06 Factura impresa y entrega digital.** Contenido de 11.1, QR de ARCA (nativo o imagen según el modelo), entrega `impreso`/`digital`/`rechazado`, leyenda "Comprobante en trámite" (RF-55, RN-13).
  *Acepta:* golden test de una Factura C y envío `wa.me` con el enlace del comprobante.
- [x] **T-PC3-07 Nota de Crédito total y parcial.** Una NC por comprobante en devolución total; parcial sobre el comprobante elegido, sin superar su monto (RF-38).
  *Acepta:* CP-11.
- [x] **T-PC3-08 Estados del comprobante y contingencia.** `PendienteCAE`, `RechazadaARCA`, `Descartado` con PIN, reintentos, alerta a las 24 h, límite de 5 días (RN-19, 7.4).
  *Acepta:* CP-10.
- [x] **T-PC3-09 Tope anual, proyección y recategorización.** Ventana de 12 meses, alertas 80/95%, CUIT sugerido, proyección, recordatorio en enero y julio (RF-11, RF-70, RN-02).
  *Acepta:* CP-09 y escenarios de HU-21.
- [x] **T-PC3-11 Facturación automática de cobros recibidos.** Activación y pausa por cuenta, estados de 7.4, vínculo con la venta sin facturar dos veces, "No es venta" y NC (RF-81, RN-23, RN-21).
  *Acepta:* CP-48, CP-49 y CP-50.
- [x] **T-PC3-10 Homologación completa y paso a producción.** 100 comprobantes en homologación con cortes de red simulados; certificados de producción.
  *Acepta:* criterio de PC-3 (doc sección 9).
  *Estado: cerrada. Corrida real en homologación OK (2026-12-12, `docs/tareas/T-PC3-10/persona.md`). PC-3 cerrada con aprobación del Dueño (2026-12-12). Quedan para la instalación: el chequeo de la caja en homologación (paso 6 de `persona.md`) y los certificados de producción (`docs/runbooks/produccion-arca.md`).*

### Rediseño — capa visual «Mostrador» (decidido por el Dueño, 2026-12-12)

- [x] **T-DIS-01 Partir los archivos grandes de la caja.** Partir `CajaPC.svelte`, `ModalCobro.svelte` y `ModalConsultarVentas.svelte` en componentes y sacar la lógica a `lib/` y `stores/` con Vitest, **sin cambiar lo que se ve ni el comportamiento** (ADR 0028; ideas H9 y H11). Es el primer paso del rediseño: ningún diseño se aplica antes.
  *Acepta:* mismas pruebas Vitest y `make test-e2e` en verde sin tocar los guiones; ningún archivo de esos tres con más de ~600 líneas de script; capturas antes/después (`make capturas-diseno`) idénticas.

- [x] **T-DIS-02 Diseño «Mostrador»: caja y ticket.** Aplicar el diseño de Claude Design a la cabecera, el campo Código, el ticket, el Total como botón de cobrar, las acciones, la búsqueda, el panel lateral y los estados vacío, sin turno, sin red y error (ADR 0028). Sin cambiar el comportamiento. Tandas 0 a 3 en `docs/tareas/T-DIS-02/02-plan.md`.
  *Acepta:* los 8 `caracterizacion-*.spec.ts` y `make test-e2e` en verde (solo cambian selectores), capturas antes/después revisadas por el Dueño, pesables con nombre y gramos grandes.

- [x] **T-DIS-03 Diseño «Mostrador»: cobro y sus medios.** Aplicar el diseño de Claude Design al modal de cobro (efectivo, transferencia, QR, tarjeta, fiado, mixto), sus estados (QR vencido, rechazado, sin red) y el cobro de cuenta (ADR 0028). Sin cambiar el comportamiento.
  *Acepta:* `make test-e2e` en verde (solo cambian selectores), capturas antes/después del cobro, controles ≥ 44 px.

- [x] **T-DIS-05 Fidelidad al lienzo: caja y cobro.** Corregir las 112 diferencias del relevamiento lado a lado (`docs/tareas/T-DIS-05/01-relevamiento.md`) para que caja y cobro queden como el diseño, con las decisiones del Dueño; botón + en la línea seleccionada con `POST /api/caja/ticket/items/{id}/sumar`. Va antes de T-DIS-04.
  *Acepta:* comparación lado a lado sin diferencias abiertas salvo las excepciones de `ESTADO.md`, `make test` y `make test-e2e` en verde.

- [x] **T-DIS-04 Diseño «Mostrador»: modales de la caja.** Aplicar el diseño de Claude Design a los modales de la caja (espera, pesable, genérico, producto rápido, cliente, cancelar, ajuste, movimientos, fondo fijo, PIN, cierres X/Z, informe, declaración, devolución y ventas, ayuda, etc.) sobre el marco común del cobro (ADR 0028). Sin cambiar el comportamiento.
  *Acepta:* `make test-e2e` en verde (solo cambian selectores), capturas antes/después de los modales, controles ≥ 44 px.

- [x] **T-DIS-06 Diseño «Mostrador»: pantallas de gestión.** Aplicar el diseño de Claude Design a Productos, Clientes, Compras, Configuración, Cobros recibidos y Facturación pendiente (con sus fichas, altas y subpantallas), para que toda la app se vea acorde (ADR 0028; decisión del Dueño, 2026-12-14). Lo que el lienzo no tiene sale de un boceto del rol `disenador` con `docs/diseno/GUIA-MOSTRADOR.md` (skill `diseno-mostrador`). Sin cambiar el comportamiento. Una tanda por pantalla, cada una con su zona `pantalla-<nombre>` (`.agents/ORQUESTADOR.md` §11). Depende de la guía `docs/diseno/GUIA-MOSTRADOR.md`; no depende de T-DIS-04 ni de T-DIS-05 (no toca la caja).
  *Acepta:* comparación lado a lado contra el lienzo o el boceto aprobado sin diferencias abiertas salvo las deliberadas de `ESTADO.md`, `make test` y `make test-e2e` en verde (solo cambian selectores), controles ≥ 44 px.

- [x] **T-DIS-07 Estilo «Almacén»: caja.** Aplicar el estilo Almacén (ADR 0076, `docs/diseno/GUIA-ALMACEN.md`) a los tokens de `app.css` (con `marca` y colores por rubro), la letra Inter incluida en la app y la caja: cabecera `marca`, productos en 3 columnas con filtros por rubro a la izquierda, ticket a la derecha con Cobrar abajo, último ítem más grande sin color, − cantidad + en el renglón elegido y el botón de cobros recibidos al pie que se ilumina (decisión del Dueño, 2026-12-16). Sin cambiar el comportamiento. Va antes de las pantallas de PC-4 a PC-6.
- [x] **T-DIS-08 Estilo «Almacén»: marco de gestión.** Pasar al estilo Almacén (ADR 0076, `docs/diseno/GUIA-ALMACEN.md` §4) lo que comparten todas las pantallas de gestión: menú lateral en `marca` con el ítem activo en blanco, cabecera y título, botón «+ Nuevo» y botones de la barra, subnavegación y pestañas, chips, insignias, tablas, filas y tarjetas de lista (nombre e importe en negrita, el resto en `tinta-2`), estados vacíos y avisos (`frontend/src/components/gestion/`, `components/marco/` y las vistas de `views/` solo en lo que es marco). Se compara contra los dibujos de `../pos-rediseno/almacen/project/` (Productos, Clientes, Compras, Configuración, Cobros recibidos…), no contra los bocetos Mostrador. Revisar además que las pantallas de PC-4 y PC-5 ya hechas queden bien con el marco nuevo (capturas antes y después). Sin cambiar el comportamiento ni el contenido propio de cada pantalla; la caja ya quedó en T-DIS-07. Una sola tarea con la zona `pantalla-gestion` (decisión del Dueño, 2026-12-17). Depende de T-DIS-07. Va antes de las pantallas de PC-5 y PC-6 que todavía no empezaron.
  *Acepta:* comparación lado a lado contra los dibujos de `../pos-rediseno/almacen/` sin diferencias abiertas salvo las deliberadas de `ESTADO.md`, `make test` y `make test-e2e` en verde (solo cambian selectores), controles ≥ 44 px, peso de la letra medido.

### PC-4 — Balanza, roles y continuidad

- [x] **T-PC4-01 Etiquetas de balanza y exportación de PLU.** Lectura de EAN-13 configurable (`balanza_ean`) y archivo de PLU para iTegra/Qendra (RF-03, 10.4).
  *Acepta:* escenario `@PC-4` de HU-02.
- [x] **T-PC4-02 Usuarios Cajero, roles y cambio de operador.** Permisos de Cajero, bloqueo tras 5 PIN fallidos, `U` (RF-26 parte PC-4, RF-32).
  *Acepta:* CP-20 y escenarios `@PC-4` de HU-03.
- [ ] **T-PC4-03 Backup a Google Drive.** Subida con cola offline, alcance `drive.file` (RF-25).
  *Acepta:* CP-19 y escenario `@PC-4` de HU-06.
- [x] **T-PC4-07 Antigüedad del fiado y saldo vencido.** Plazo de pago general y por cliente, tramos de 0 a 30, 31 a 60 y más de 60 días, lista de deudores por antigüedad y aviso al asignar con `W` (RF-86).
  *Acepta:* CP-62, CP-63 y los escenarios `@PC-4` de HU-07.
- [x] **T-PC4-04 Resumen diario y avisos de salud.** RF-58 y RF-75.
  *Acepta:* escenarios "Aviso de backup fallido" y "Resumen diario por WhatsApp" de HU-19.
- [x] **T-PC4-05 Informe de aperturas de cajón y anulaciones.** RF-76.
  *Acepta:* escenario "Informe de aperturas de cajón y anulaciones" de HU-19.
- [x] **T-PC4-08 Notas para el turno siguiente.** Notas o pendientes que ve quien abre el turno, sin bloquear la venta; se marcan hechas con usuario y hora (RF-91). Depende de T-PC4-02 (usuarios Cajero).
  *Acepta:* escenario «Nota para el turno siguiente» de HU-06 (CP-72).
> **T-PC4-06 (dos semanas sin StarPOS) pasó a «Validación física final»** (decisión del Dueño, 2026-12-15): no se programa, se hace en el local con la app completa.

### PC-5 — Ofertas, analítica y costos

- [x] **T-PC5-01 Ofertas en caja.** Precio, combo, cantidad y vigencia aplicados al escanear, convivencia con la agrupación de RF-60; venta cruzada con aviso en caja (RF-84), piso de margen (RN-25) y simulador (RF-85 b) (RF-14, RN-18).
  *Acepta:* CP-26, CP-58 a CP-61 y escenario "La oferta se aplica en caja" de HU-11.
- [x] **T-PC5-02 Diseñador de imagen.** Plantillas de posteo y de Estado, copiar imagen y texto, abrir WhatsApp Web (RF-57, RF-73).
  *Acepta:* escenario "Publicar una oferta desde la PC" de HU-11 y HU-22.
- [ ] **T-PC5-03 Carteles A4/PDF.** *(pantalla hecha; falta [Persona]: primera impresión real en la TM-T20II)* Desde las ofertas (RF-16).
  *Acepta:* PDF A4 de una oferta con producto, precio y vigencia.
- [x] **T-PC5-04 Fotos de productos desde la PC.** Archivo o webcam, quitar fondo con el adaptador LLM (falso en pruebas) (RF-56).
  *Acepta:* foto cargada desde archivo y desde webcam, con el fondo quitado por el adaptador falso.
- [x] **T-PC5-05 Visor cliente.** Segunda pantalla por WebSocket (RF-52).
  *Acepta:* CP-16.
- [x] **T-PC5-06 Ranking, rentabilidad neta y mapa de productos.** Real y estimada, con ajustes prorrateados, comisiones de cobro por cuenta y medio, y clasificación Estrella / Gancho / Inmovilizado / A revisar (RF-22, RN-17, RN-08, RN-26).
  *Acepta:* el ranking distingue ganancia real de estimada y suma igual que el informe de ventas; CP-66, CP-67 y los escenarios `@PC-5` de HU-12.
- [x] **T-PC5-10 Asistente IA: consultas.** Asistente en lenguaje natural para consultas, con funciones de lectura de un catálogo cerrado (RF-82, RN-24). Va después de T-PC5-06 y depende de T-PC4-02 (roles).
  *Acepta:* CP-52, CP-53 y CP-55 a CP-57, y el escenario `@PC-5` de HU-23.
- [x] **T-PC5-11 Búsqueda tolerante y sinónimos.** RF-87.
  *Acepta:* CP-64, CP-65 y los escenarios `@PC-5` de HU-01.
- [x] **T-PC5-12 Combos sugeridos y resultado de ofertas.** Combos sugeridos desde las ventas (RF-85 a) y resultado real de cada oferta al terminar su vigencia (RF-85 b). Depende de T-PC5-06: usa su rentabilidad real o estimada (RF-85, RN-25).
  *Acepta:* escenario "Combo sugerido desde las ventas" de HU-11.
- [x] **T-PC5-07 Mermas y consumo interno.** RF-51.
  *Acepta:* CP-15 (parte de merma).
- [x] **T-PC5-08 Exportación mensual por CUIT y conciliación del mes.** CSV/Excel de comprobantes por CUIT, conciliación de cobros digitales contra comprobantes y paquete del mes para el contador (RF-48, RF-89). Depende de PC-3 (T-PC3-04, T-PC3-07, T-PC3-08, T-PC3-09 y T-PC3-11).
  *Acepta:* el CSV de cada CUIT suma facturas − NC del mes; CP-68, CP-69 y el escenario `@PC-5` de HU-12.
- [x] **T-PC5-09 IA de boletas y alerta de costo.** RF-41 y RF-72.
  *Acepta:* CP-17 y escenario `@PC-5` de HU-20.

### PC-6 — Compras inteligentes y control

> **Orden (decisión del Dueño, 2026-12-15):** primero lo que protege los datos y la plata (T-PC6-14 a 17), las pruebas de jornada y de fallas y los pendientes menores; stock opcional (T-PC6-04) y borradores del asistente (T-PC6-09) van al final.

- [x] **T-PC6-14 Backup sin frase en el Cierre Z.** La frase del Dueño se carga y se confirma una sola vez, con PIN y auditoría, y desde ahí cada Cierre Z crea su backup sin pedirla; se pide solo para restaurar (RNF-04, RN-07, RF-25; decisión del Dueño, 2026-12-15). Necesita un ADR: qué se guarda (nunca la frase), cifrado con la clave de datos, y qué pasa al cambiarla. La pantalla del Cierre Z y la de cargar la frase van a `docs/tareas/historial/FRONTEND-PENDIENTE-2026-12.md` y las aprueba el Dueño. Va antes de T-PC6-11 y T-PC6-08.
  *Acepta:* con la frase cargada, un Z sin `frase_backup` crea un backup que se restaura con esa frase en una carpeta nueva y no abre con otra (CP-44); sin frase cargada el Z cierra igual y avisa; dos frases distintas al cargarla se rechazan; los backups ya creados se siguen restaurando; la frase y su clave no aparecen en logs, API ni auditoría.
- [x] **T-PC6-15 Cobro de cuenta corriente sin pagos dobles.** Clave de idempotencia por envío en el cobro de `Alt+W`, en efectivo y digital, guardada con índice único en la misma transacción que el pago (RF-21, RN-22; reemplaza el desvío 6 del ADR 0040). La pantalla manda la clave: va a `docs/tareas/historial/FRONTEND-PENDIENTE-2026-12.md`. Va antes de T-PC6-11 y T-PC6-08.
  *Acepta:* primero, una prueba que reproduce el pago doble; después, repetir el mismo envío (también a la vez) devuelve el primer resultado con un solo `PAGO`, un movimiento, una auditoría y un evento de facturación; la misma clave con otro monto, cliente o medio se rechaza; dos cobros iguales con claves distintas valen los dos.
- [x] **T-PC6-16 Homologación separada de producción.** La base recuerda con qué entorno de ARCA se emitieron sus comprobantes y el servicio no arranca si no coincide con `POS_ARCA` (RF-09, RF-10, RF-11; riesgo del ADR 0049). Migración nueva, sin editar comprobantes existentes. Va antes de T-PC6-08.
  *Acepta:* una base con comprobantes de homologación o `falso`, o con eventos de facturación sin procesar de esos entornos, no arranca con `POS_ARCA=produccion` y el mensaje dice qué hacer; una base sin comprobantes arranca; una de producción no arranca en homologación; el paso 1 de `docs/runbooks/produccion-arca.md` queda al día.
- [x] **T-PC6-17 Instalador: modo de ARCA y UPS.** El instalador de `scripts/mint/` pide y deja fijado `POS_ARCA` en el servicio, sin elegir producción por su cuenta, y lo conserva al actualizar; revisa que NUT esté configurado para apagar la PC ordenadamente (instalación, documento maestro, paso 7). Va después de T-PC6-16. Va antes de T-PC6-12 y T-PC6-08.
  *Acepta:* pruebas en `scripts/mint/instalacion_test.sh`: la unidad queda con el modo elegido, un valor inválido corta la instalación, actualizar no lo cambia y sin UPS configurada avisa sin frenar.
- [ ] **T-PC6-18 Carteles de ofertas con los modelos del Dueño.** *(backend y pantalla hechos; falta [Persona]: primera impresión real en la TM-T20II)* Backend de los carteles de `../pos-rediseno/lienzo` (Epson 80 mm vertical, horizontal y tira; A4 de 1, 2 o 4 por hoja): `GET /api/ofertas/{id}/cartel` con las partes calculadas en `shared/dinero` y los modelos que sirven a cada tipo, `POST /api/carteles/imprimir` (imagen PNG de 576 puntos → `GS v 0` por franjas, por la cola de etiquetas) y `POST /api/carteles/pdf` (imagen en el escritor PDF de ADR 0061 con `FlateDecode`), lote y «Lista de ofertas»; contenido neto opcional en el producto con su migración (RF-16 según propuesta 0043; ADR 0068). Depende de aplicar la propuesta 0043 al maestro. La pantalla es T-PC5-03 (diseño aparte).
  *Acepta:* el JSON de partes coincide al centavo con la oferta en los cuatro tipos y redondea el % para abajo; una imagen de prueba da el golden ESC/POS esperado y un ancho distinto de 576 se rechaza; el PDF pasa `pdfprueba` con 1, 2 y 4 carteles por hoja; sin contenido neto no hay precio por unidad; ninguna prueba usa la impresora real.
- [x] **T-PC6-10 Repetición de una jornada real.** Prueba automática que reproduce contra el POS las 59 ventas de los exportes de StarPOS de `testdata/starpos/` (cabecera, detalle y pie; doc 1.6): abre turno, carga cada venta con sus líneas y su medio (digitales en modo Manual, «Vale Ofertas» como «Otro»), hace el arqueo y el Cierre Z. No agrega funciones al sistema: solo pruebas y datos de prueba. *(Agregada el 2026-12-11 por decisión del Dueño: reemplaza con pruebas lo que se pueda del piloto.)*
  *Acepta:* el total de cada venta y el total por medio coinciden al centavo con los exportes; el efectivo esperado del cierre coincide con RN-22; corre dentro de `make test` en la PC de desarrollo. Los `VENTAS_*.csv` son ventas reales y no se versionan (`.gitignore`): donde no están (CI), la prueba se saltea con un aviso claro y corre una versión reducida con ventas inventadas del mismo formato.
- [x] **T-PC6-11 Pruebas de fallas.** Pruebas de integración que cortan el proceso (`kill -9`) a mitad de una venta, de un cobro abierto y de la entrega del outbox, y simulan disco lleno, base bloqueada y reloj corrido; restauración automática de un backup en una carpeta limpia. Si aparece un error, se corrige en esta tarea con su prueba (RNF-11, RNF-13, RNF-14, RN-07, RN-10, RN-12). No agrega funciones.
  *Acepta:* después de cada corte no hay venta a medio confirmar, ningún pago ni comprobante duplicado y el outbox entrega lo pendiente una sola vez en su efecto; el backup restaurado abre y sus totales coinciden con el original.
- [x] **T-PC6-13 Pendientes menores de PC-3, PC-4 y PC-5.** Los hallazgos MENOR de `docs/tareas/AUDITORIA-PC-4.md` (H6–H8 y H10–H14) y de `docs/tareas/AUDITORIA-PC-5.md` (H4–H13, H17–H20 y H22), más «Quitar fondo» solo para el Dueño y con tope diario de usos (decisión del Dueño, 2026-12-15, `docs/ideas.md`). Sin requisitos nuevos. Va antes de T-PC6-08.
  *Acepta:* cada hallazgo corregido con su prueba o descartado con el motivo anotado en la auditoría; «Quitar fondo» da 403 al Cajero y rechaza el uso que pasa el tope diario.
- [x] **T-PC6-01 IA de listas de corredores.** RF-17.
  *Acepta:* comparación entre dos proveedores con el adaptador falso; nada se aplica sin confirmar.
- [x] **T-PC6-02 Lista de reposición.** RF-18 y RF-90 (armado y envío del pedido por `wa.me`).
  *Acepta:* escenario de HU-14.
- [x] **T-PC6-03 Agenda de proveedores.** Pagos pendientes con vencimiento y aviso (RF-43); pedido desde la agenda, vínculo con la compra y comparación con lo recibido (RF-90). Depende de T-PC6-02.
  *Acepta:* un pago pendiente que vence mañana aparece en los avisos, y «Faltantes al recibir la compra» (CP-71).
- [x] **T-PC6-05 Vencimientos y precios desactualizados.** RF-36 y RF-45.
  *Acepta:* parte de precio desactualizado de HU-15.
- [x] **T-PC6-06 Tablero de auditoría.** RF-46.
  *Acepta:* parte de auditoría de HU-15.
  Depende de T-PC6-05.
> **T-PC6-07 (Payway integrado) se sacó del alcance** (decisión del Dueño, 2026-12-15; propuesta 0039). Las tarjetas van por Point o por el modo Manual, que ya están.
- [x] **T-PC6-12 Diagnóstico para la puesta en marcha.** Comando `pos-server diagnostico` que en la PC del local revisa y deja un informe de texto, sin secretos: impresora y regla `udev` (sin imprimir, salvo que se pida la página de prueba), CUPS sin tomar la impresora, permisos de `/var/lib/pos`, NTP y zona horaria, espacio en disco, RAM del backend con 4.000 productos y un ticket de 50 ítems, tiempos de búsqueda y de escritura en el disco, y último backup (RNF-01, RNF-02, RNF-04, RNF-05, RNF-15, sección 13). Solo lee: no cambia nada del sistema.
  *Acepta:* con adaptadores falsos y carpetas temporales, el informe marca ✅/❌ cada punto y una prueba cubre cada ❌ posible; ningún secreto aparece en el informe.
- [x] **T-PC6-04 Stock opcional.** Global, por categoría o producto; `Alt+S` en la búsqueda (RF-19, RN-05).
  *Acepta:* con stock apagado no se bloquea ni se descuenta; con stock activo se descuenta al confirmar.
- [x] **T-PC6-09 Asistente IA: borradores.** Etiquetas en la cola, ofertas en borrador, carteles, compra «a revisar» desde la foto de una boleta y lista de reposición, siempre confirmados por el Dueño (RF-83, RN-24). Va antes de T-PC6-08 y depende de T-PC5-01 a 03, T-PC5-09, T-PC6-01 y T-PC6-02.
  *Acepta:* CP-54 y el escenario `@PC-6` de HU-23.
- [x] **T-PC6-19 Etiqueta automática del producto nuevo.** El alta y el alta rápida encolan la etiqueta con motivo `PRODUCTO_NUEVO` (RF-13, propuesta 0049). Migración nueva. Va antes de T-PC6-08.
  *Acepta:* CP-74.
- [x] **T-PC6-20 Costo con impuestos.** IVA y otros impuestos, o precio final, en la ficha, el alta y las compras, con el IVA por producto y la preferencia del proveedor (RF-92, propuesta 0050). Migración nueva. Va antes de T-PC6-08. (Alta rápida de caja pendiente: `docs/tareas/historial/FRONTEND-PENDIENTE-2026-12.md`.)
  *Acepta:* CP-75.
- [ ] **T-PC6-21 Modelos de etiqueta del Dueño.** Subir, probar, elegir y eliminar modelos SVG, impresos como imagen (RF-15, propuesta 0051). Necesita ADR propio y migración nueva. Va antes de T-PC6-08.
  *Acepta:* CP-76.
- [ ] **T-PC6-08 Revisión final.** Todos los RF de la fase PC cerrados y todos los escenarios `@PC-1` a `@PC-6` en verde. **Versión PC completa.** Depende de T-PC6-06 (pantalla del tablero de auditoría).
  *Acepta:* criterio de PC-6 (doc sección 9).

### Mejora de la interfaz (antes de AND-1)

Sale del análisis de pantallas y flujos del 2026-12-18 (propuestas 0053 a 0059, aprobadas por el Dueño). Decisión del Dueño (2026-12-18): se programan las cuatro seguidas, con las pruebas rápidas de lo tocado en cada una, y `make test`, `make lint` y `make test-e2e` una sola vez al final de las cuatro. Las pantallas se arman con las piezas y la guía Almacén que ya existen; el Dueño las mira al final en capturas.

- [x] **T-DIS-09 Navegación: Informes y Asistente en Gestión.** Pantalla «Informes» (`#/informes/<pestaña>`: Ventas, Control, Rentabilidad, Mermas) y «Asistente» (`#/asistente`) en Gestión con los cuerpos que ya existen; `Alt+Z` sigue abriendo Ventas en la caja (propuesta 0053). Menú «Caja y cierres» en tres grupos, sin «Otros» (0054). Barra de Gestión en tres grupos con rótulo (0055). El menú «Gestión» de la caja sale de la misma lista que la barra, así aparece Control, y pierde las dos pruebas (0056, puntos 1 y 2).
  *Acepta:* cada informe abre por su dirección y vuelve con `Esc`; el Cajero ve solo Ventas; ninguna tecla de la sección 5 cambia; pruebas de lo tocado en verde.

- [x] **T-DIS-10 Configuración en cuatro grupos.** Subnavegación con los grupos El local, La caja, Cobros y facturas, Seguridad y sistema; «Opciones» se reparte en Caja y teclas, Fiado, Precios y stock, Cuentas de cobro y Asistente e IA; sección nueva «Diagnóstico» con las pruebas de memoria y de teclas; `#/configuracion/opciones` lleva a Caja y teclas (propuestas 0057 y 0056, punto 2).
  *Acepta:* cada llave de `features.json` se cambia en su sección con el mismo PIN y la misma auditoría de hoy (RN-21); ninguna llave se pierde; pruebas de lo tocado en verde.

- [x] **T-DIS-11 Detalles de caja y cobro.** Aviso que dice qué falta al elegir un medio sin cuenta; «Reimprimir último» pasa a `Alt+P` (RF-47, sección 5; `config/atajos.json`, ayuda `H`); la pantalla sin turno lista notas, facturas pendientes y pagos por vencer; «Dueño · sin verificar»; el resumen de unidades baja al pie del ticket (propuesta 0059).
  *Acepta:* `P` en modo Escaneo no imprime nada y `Alt+P` reimprime; dentro del cobro `P` sigue confirmando e imprimiendo; pruebas de lo tocado en verde.

- [x] **T-DIS-12 Una sola versión de etiquetas, cobro de cuenta y cobros recibidos.** Un modal «Etiquetas y carteles» para la caja y Productos; el cobro de cuenta desde la ficha del cliente usa el modal de la caja, con todos los medios y turno abierto; la ventana de la caja y la pantalla de Cobros recibidos comparten lista y fila; botón «Listas de corredores» en Compras (propuestas 0058 y 0056, punto 3). Riesgo alto en el cobro de cuenta (idempotencia de ADR 0062).
  *Acepta:* cobrar la cuenta desde Clientes con transferencia deja el mismo `PAGO` que `Alt+W`; repetir la `clave_solicitud` no duplica; pruebas de lo tocado en verde.

### Mejora de la interfaz, segunda tanda (antes de AND-1)

Observaciones del Dueño del 2026-12-18 después de usar las pantallas. Misma forma que T-DIS-09 a 12: agentes en paralelo, pruebas rápidas de lo tocado y las suites completas una sola vez al final.

- [x] **T-DIS-13 Producto y proveedor.** Margen propio al calcular el precio (arranca con el de la categoría; RF-40, siempre hacia arriba), «Sumar impuestos» dentro del formulario del producto y del proveedor en vez de una ventana (RF-92), y «Cambiar» un código de barras (RF-12).
  *Acepta:* precio = costo + margen escrito, redondeado hacia arriba; impuestos sin ventana flotante; cambiar un código no deja el producto sin código; «Guardar» de la ficha siempre a la vista a 1366×768 (mejora 3 del Dueño); pruebas de lo tocado en verde.

- [x] **T-DIS-14 Etiquetas por nombre y carteles con modelos propios.** La cola de etiquetas busca por nombre o código; el Dueño sube modelos de cartel SVG para la Epson 80 mm, como los de etiqueta (propuesta 0060, ADR 0078).
  *Acepta:* el validador rechaza lo mismo que en etiquetas; el cartel con modelo subido se ve en la vista previa y se imprime; pruebas de lo tocado en verde.

- [x] **T-DIS-15 Caja sin depender del cursor y Gestión directa.** Las teclas de la caja (lector, búsqueda con letras, `*4`, dígitos) andan aunque el cursor no esté en Código, y el cursor vuelve solo; «Gestión» entra directo a la última pantalla; pagos por vencer en la pantalla sin turno; botones de la barra de Gestión de 44 px (RNF-10).
  *Acepta:* con el foco en el fondo de la pantalla, `*4` + código suma 4; Enter de un modal no se pierde; pruebas de lo tocado en verde.

- [x] **T-DIS-17 Búsqueda de Productos como la de la caja y ayuda en Conciliación y Facturación pendiente.** La lista de Productos busca con la misma búsqueda tolerante y con sinónimos de la caja (RF-87), y Conciliación y Facturación pendiente tienen una línea arriba que explica para qué sirven (mejoras 2 y 5 del Dueño, 2026-12-18).
  *Acepta:* lo que aparece en la búsqueda de la caja aparece en Productos (y los dados de baja siguen con su filtro); pruebas de lo tocado en verde.

- [x] **T-DIS-16 Asistente configurable desde la pantalla.** Interruptor del asistente (`asistente_enabled`) y carga de la clave de la IA con PIN en Configuración › Asistente e IA (cifrada, nunca se muestra; ADR 0079); las llaves que vinieron de «Opciones» van debajo del título de su sección.
  *Acepta:* la clave no vuelve nunca en la API ni en logs; cargarla, cambiarla y borrarla piden PIN y quedan auditadas; pruebas de lo tocado en verde.

### Mejora de la interfaz, tercera tanda (antes de AND-1)

Aprobada por el Dueño el 2026-12-18 sobre los bocetos de `../pos-rediseno/mejora-interfaz-3/`.

- [x] **T-DIS-18 Pantalla «Etiquetas y carteles».** Una pantalla de Gestión con tres pestañas (etiquetas de góndola, carteles de oferta, mis modelos) que reemplaza las siete ventanas de hoy; Productos, Ofertas y `Alt+E` llevan ahí (propuesta 0061; bocetos 03 a 05).
  *Acepta:* todo lo que hoy se imprime (etiquetas, carteles sueltos y en lote, lista de ofertas, modelos propios) se hace desde la pantalla nueva; no queda ninguna ventana vieja; pruebas de lo tocado en verde.

- [x] **T-DIS-19 Menos texto y limpieza de Gestión.** Ayudas detrás del «?» (boceto 06), «Control» solo como pestaña de Informes, «Facturas pendientes» en la barra, un solo «Guardar · PIN» por sección de Configuración y el menú lateral de Configuración entero a 1366×768.
  *Acepta:* ninguna frase explicativa fija fuera de vacíos, errores y «?»; pruebas de lo tocado en verde.

- [x] **T-DIS-20 Búsqueda de Productos completa.** La búsqueda tolerante vale también con filtros y «Dados de baja» y trae fecha de precio y nota (cambio chico de backend); revisar el paso «03b caja vacía con vuelto» de las capturas.
  *Acepta:* «yrba» encuentra «Yerba» con cualquier filtro y con «Precio cambiado» completo; pruebas de lo tocado en verde.

- [x] **T-DIS-21 Producto y proveedor.** Bloque «Precio» nuevo en el alta y la ficha (costo → impuestos → margen → precio, con el precio escribible directo) y ficha de proveedor como página.

- [x] **T-DIS-22 Más fuentes de códigos de barras y foto sugerida.** El alta por código consulta la familia Open Food Facts con un solo pedido (alimentos, limpieza, mascotas, perfumería) y Precios Claros; ofrece la foto como sugerencia y muestra de dónde vino cada dato; cada fuente se prende o apaga en Configuración (propuesta 0062, ADR 0080, RF-12).
  *Acepta:* solo viaja el código; una fuente caída o apagada no frena el alta; la foto se guarda local con su atribución; ninguna prueba toca las fuentes reales; pruebas de lo tocado en verde.

- [x] **T-DIS-23 Ficha de producto a la vista y grupos de precio.** Ficha y alta de producto con todo a la vista (precio grande con el grupo al lado, cálculo costo → impuestos → otros → margen siempre abierto, categoría con insignia de rubro, proveedor, referencia, contenido, tipo, códigos, nota y «Dar de baja»; stock en tarjeta a la derecha) y grupos de precio: tabla `GRUPO_PRECIO` y `PRODUCTO.grupo_precio_id`, cambio de precio y costo propagado al grupo en la misma transacción desde la ficha, compras, boletas IA y aumento masivo, con historial y etiqueta por producto; pestaña «Grupos de precio» en Productos, ficha del grupo y modales de elegir, aviso y confirmación (propuesta 0063, RF-93, RF-13; bocetos aprobados en `../pos-rediseno/bocetos/T-DIS-23/`). Riesgo medio: toca el único camino de actualización de precios.
  *Acepta:* CP-77 a CP-79 y CP-32 en verde; pesables y precio libre no se agrupan; el cajero no ve costo ni margen; la ficha entra en 1366×768 igual que los bocetos 01, 02, 05, 06 y 13; pruebas de lo tocado en verde.

---

## Rediseño desde cero (lienzo «POS desde cero», aprobado el 2026-12-23)

Encargo: `../pos-rediseno/desde-cero/PROMPT-FRONTEND.md`. Rama `frontend/desde-cero`. Las suites se corren una sola vez, en T-CERO-10.

### Carril A · Frontend

- [x] **T-CERO-01 Base.** Tokens en `app.css` (colores, letra, medidas ×1,25, foco, movimiento) y piezas de `S1`–`S4`: botón, campo, elegir, tabla, lista, ficha, ventana, menú, aviso, estado vacío, etiquetas, PIN de un campo, tarjeta de número, menú lateral de 12 secciones (7 para el cajero) y encabezado de pantalla. Se reemplaza `components/marco` y las piezas viejas.
  *Acepta:* una página de muestra se ve igual a S1–S4; sin sombras ni blur; foco siempre visible; anda a 1366 y 1024.
- [x] **T-CERO-02 Caja (`C-`, 34 láminas).** Venta con ticket, panel de rápidos, búsqueda, pesable, importe libre, descuento, quitar renglón, cancelar, en espera, cliente, consultor (conecta N4), notas, seña o envase, devolución, ventas, «Deshacer una venta» (nuevo), después de cobrar (efectivo y digital, nuevo), errores, menús, teclas con Alt y ayuda `H`, usuario, sin turno, cobros recibidos, producto nuevo (cajero y Dueño), visor y visor con QR de factura. Pantallas de N1, N2, N3 y N5.
  *Acepta:* lado a lado con las 34 láminas, incluidas 1366 y 1024; RN-15 intacta; ninguna tecla escrita en botones.
- [x] **T-CERO-03 Cobro (`K-`, 22 láminas).** El modal de cobro se escribe de nuevo reusando la lógica: efectivo, falta, mixto, transferencia, QR, Point, tarjeta a mano, fiado, esperas y sus fallas, registrando, receptor, rubro, negocio, sin internet.
  *Acepta:* lado a lado; el lector se ignora con sonido de error; ninguna regla de cobro cambia.
- [x] **T-CERO-04 Turnos y cierres (`Z-`, 12).** Abrir turno, contar (con N6), Cierre X y Z, cierre bloqueado, turno cerrado, cierres anteriores, retiro, ingreso, pago a proveedor, resumen del día, salud.
- [x] **T-CERO-05 Productos, ofertas, etiquetas y carteles (`P-`, 30, más `F-Impuestos-historial-y-stock` y `F-Importar-*`).** Lista y ficha, alta, «Cambios sin guardar» (nuevo), grupos, categorías, genéricos, sinónimos, stock y baja, foto, aumento, ofertas, ideas, WhatsApp, etiquetas, modelos, carteles, balanza e importador de cuatro pasos (N8). Conecta los contratos de ADR 0086 y 0089.
- [x] **T-CERO-06 Compras (`Q-`, 15).** Compras, cargar, detalle, factura repetida, boletas, listas, reposición, pedidos, proveedores, pagos (N9 y N17).
- [x] **T-CERO-07 Clientes (`L-`, 10).** Lista y ficha, alta y baja, deudores, cobrar en efectivo y por transferencia, cobro registrado, enviar saldo, sin turno, vacío y fiado apagado.
- [x] **T-CERO-08 Informes, cobros y facturas (`I-`, 18, más `F-Nota-de-credito-de-una-venta` y `F-Devolver-fiado-y-anular`).** Hoy, ventas, ganancia, mapa, mermas, movimientos, precios sin cambiar (N11), auditoría, cobros recibidos, conciliación (N10), facturas pendientes y sus ventanas. Conecta hora pico, cobros digitales, destrabar con número de ARCA y `pago_anotado`.
- [x] **T-CERO-09 Configuración, asistente y primer arranque (`H-`, 20).** Las secciones de Configuración (N12, N13, N14), asistente y sus estados, primer PIN (N15), primeros pasos, emparejar, recuperar copia. Conecta los contratos de ADR 0087 y 0088.
- [x] **T-CERO-10 Limpieza y cierre final.** Borrar lo que quede de Mostrador y Almacén; `impeccable polish`; una vez `make test`, `make lint` y `make test-e2e`; se corrige y se repite solo lo que falle; `pos:revisor-caja`, `pos:revisor-alcance`, revisores del backend y `pos:verificador`.
  *Acepta:* todo en verde y la lista final entregada.

De T-CERO-04 a T-CERO-09 el criterio es el mismo: lado a lado con todas sus láminas, estados de las notas de diseño programados, lo viejo de la zona borrado y sus líneas de `BACKEND-PENDIENTE.md` actualizadas.

### Carril B · Backend (contrato escrito en `docs/tareas/historial/BACKEND-PENDIENTE-2026-12.md`, pruebas con el código)

Orden: primero lo que necesita la caja, después por zona.

- [x] **T-NUE-01 (N1) Descartar un ticket en espera.** `POST /api/ventas/{id}/descartar` con motivo; auditado como cancelación; 409 con cobro abierto o pago. Propuesta (RN-21).
- [x] **T-NUE-02 (N3) Nota en el ticket.** `PUT /api/ventas/{id}/nota` (120 letras), migración, sale al pie del ticket (golden ESC/POS). Propuesta.
- [x] **T-NUE-03 (N5) Restaurar el último renglón quitado.** `POST /api/ventas/{id}/items/{item_id}/restaurar`; 409 si ya se agregó otro o hay cobro abierto.
- [x] **T-NUE-04 (N2) Filtros de ventas.** `?medio=` y `?cliente_id=` en el listado, resueltos en SQL.
- [x] **T-NUE-05 (N6) Conteo billete por billete.** Campo opcional `detalle` en la declaración; migración; la suma tiene que dar el total declarado.
- [x] **T-NUE-06 (N8) Importador de StarPOS por pantalla.** Vista previa con archivo y mapeo (estado por fila, categoría sugerida) e importación, reusando el importador existente.
- [x] **T-NUE-07 (N9) Pagos que se repiten.** `repite: "mensual"`; al marcar pagado crea el del mes siguiente en la misma transacción.
- [x] **T-NUE-08 (N17) Deshacer un pago marcado pagado.** `POST /api/compras/pagos/{id}/reabrir` con un movimiento nuevo que lo revierte (sin tocar el candado ni el registro), auditado. Migración y ADR. Acordado con T-NUE-07: reabrir no duplica el pago del mes siguiente.
- [x] **T-NUE-09 (N10) Conciliación por medio.** `medios[]` en `GET /api/fiscal/conciliacion`.
- [x] **T-NUE-10 (N11) Cuánto subió el costo.** `costo_variacion_pb` en desactualizados, solo Dueño.
- [x] **T-NUE-11 (N12) Mensaje al pie del ticket.** `mensaje_pie` (42 letras) en `comercio.json`; golden. Propuesta.
- [x] **T-NUE-12 (N13) Diagnóstico en pantalla.** `GET /api/diagnostico` y `POST /api/diagnostico/imprimir`, solo Dueño, reusando `pos-server diagnostico` sin carga sintética. ADR que amplía el 0070.
- [x] **T-NUE-13 (N14) Uso del día de la IA.** `uso` (boletas, listas, fondos) en `GET /api/ia/estado`.

Revisores por función, al cierre final: datos en las que llevan migración; dinero en T-NUE-05, 09 y 10; pagos en T-NUE-01, 03, 07 y 08; seguridad en T-NUE-01, 08 y 12.

---

## Fase Android (PWA)

Orden cambiado por el Dueño (2026-12-29): la copia de datos (T-AND2-01) y «Vender sin sistema» (T-AND2-04) van después de T-AND1-02, para poder vender cuando se corta la luz. T-AND1-04 (propuesta 0172) va entre T-AND1-02 y T-AND2-01.

- [ ] **T-AND1-01 PWA instalable por Tailscale.** HTTPS, manifest e instalación, diseño adaptable, entrada aparte para los celulares detrás de Tailscale (propuesta 0171), token por dispositivo (RNF-04). Varios dispositivos: código de un solo uso pedido en la PC con PIN, nombre por celular, lista y baja; vincular un celular no desconecta la caja (RF-23, propuesta 0152). El WebSocket deja de mandar todo a todos. Diseño: `docs/diseno/android/` (láminas `04-pantallas.html` y `04b-pantallas.html`, piezas en `sistema.css`). La app abre aunque la PC esté apagada y dice que no hay conexión.
  *Acepta:* la PWA instalada abre por HTTPS desde el celular; un dispositivo sin token es rechazado; CP-103, CP-104 y CP-119.
- [ ] **T-AND1-02 Productos, cobro, etiquetas y carteles desde el celular.** RF-15, RF-16 y RF-23: las cinco secciones, el escáner con modos Consultar y Etiqueta, alta rápida, cambio de precio con control de «precio visto», cola de Imprimir y carteles de oferta (propuesta 0152). *(cerrada salvo [Persona]: probar en un celular real la cámara, un corte de señal al cobrar y la etiqueta con un modelo propio; ADR 0144 y 0145; propuesta 0174)*
  *Acepta:* CP-14, CP-105 y HU-09.
- [x] **T-NUE-154 Una transferencia no confirma dos ventas.** RN-03 (pedido del Dueño, 2026-12-30): hoy una transferencia cargada a mano puede dar por pagadas dos ventas del mismo monto y cuenta, en la PC y en el celular. Cuando haya duda, la caja avisa y el Dueño o el Cajero elige; nunca se factura solo un posible duplicado. Reproducirlo primero con una prueba, y revisar si se facturaba dos veces. Lámina del aviso antes de programar. Revisores de pagos, dinero y fiscal. Va antes de cobrar con el celular en el local. Detalle: P4 en `docs/tareas/T-AND1-02/06-cierre.md`.
  *Acepta:* dos ventas del mismo monto y cuenta con una sola transferencia: la segunda no queda pagada sin que alguien lo decida.
- [x] **T-NUE-155 Una transferencia no paga una venta y una deuda.** RN-03 y RN-12 (hallazgo de pagos en T-NUE-154, visto en el código y sin probar): al cobrar una deuda por transferencia, a mano o en la espera, la caja no pregunta si ya hay una venta cobrada a mano por el mismo monto y cuenta. Reproducirlo primero con una prueba. *(cerrada salvo [Persona]: probar con transferencias reales; ADR 0146, propuesta 0176)*
  *Acepta:* una venta y una deuda del mismo monto y cuenta con una sola transferencia: el cobro de la deuda no se anota sin que alguien lo decida.
- [x] **T-NUE-156 Elegir el modelo de la IA y que el asistente vea más datos.** RF-82 y RN-24 (pedido del Dueño, 2026-12-31: «la parte de ia que pueda elegir el modelo tambien por si se cambio etc, tambien que se pueda mejor que vea mas cosas»). modelo de texto y de imágenes elegible con PIN, prueba antes de guardar y auditoría (`ia_modelo.json`); siete funciones de lectura nuevas (qué falta, vencimientos, ventas por hora y por día, mermas, pagos a proveedores, fiado en totales, facturado contra el tope). Pantalla «Clave y modelos» en Configuración. Propuesta 0190 aplicada (v3.64). Falta probarla con la clave real de Gemini (Dueño). Ver `docs/tareas/T-NUE-156/`.
  *Acepta:* el Dueño elige el modelo en Configuración, con PIN, y vale sin reiniciar; el asistente responde con las funciones nuevas sin nombres de clientes ni de quien pagó, y el fiado solo en totales.
- [x] **T-AND1-04 Encargado y vista simple.** RF-26, RF-99 y RN-30 (propuesta 0172): rol que usa solo el celular, vista simple por persona, ofertas y pedidos en borrador, comparar costos. Láminas primero. Depende de T-AND1-01 y T-AND1-02.
  *Acepta:* CP-124 a CP-128.
- [ ] **T-AND2-01 Snapshot offline.** IndexedDB y sincronización por diferencias con `updated_at`/`deleted_at` (RF-24). Incluye ofertas vigentes, cuentas de cobro y clientes (propuesta 0170); costos solo para quien puede verlos; la pantalla dice de cuándo es la copia. *(cerrada salvo [Persona]: probar en un celular real el modo avión y la PC apagada; ADR 0148)*
  *Acepta:* después de sincronizar, en modo avión se consulta un producto; un producto borrado en la PC desaparece en la próxima sincronización.
- [ ] **T-AND2-04 Vender sin sistema.** RF-95 y RN-28: ventas guardadas en el celular, pasar a la caja en lote, unión con cobros recibidos, tarjeta con terminal suelta, renglón aparte en el Cierre (propuestas 0154 y 0170). Backend primero; revisores de dinero, pagos y fiscal. Depende de T-AND1-01, T-AND1-02 y T-AND2-01. *(cerrada salvo [Persona]: probar en un celular real, con un QR suelto y con el Point sin vincular; ADR 0149, propuestas 0178 y 0179)*
  *Acepta:* CP-109 a CP-112, CP-118, CP-120 a CP-123 y HU-24.
- [ ] **T-AND1-03 Asistente desde el celular.** La misma API de T-PC5-10 desde la PWA por Tailscale, sin funciones nuevas (RF-82). Depende de T-AND1-01, T-AND1-02 y T-PC5-10. *(cerrada salvo [Persona]: preguntar y mandar la foto de una boleta desde un celular real)*
  *Acepta:* escenario `@AND-1` de HU-23.
- [ ] **T-AND2-02 Escáner con cámara y calculadora de pack.** Librería WASM (RF-42). «Guardar este costo» como cotización (propuesta 0155). *(cerrada salvo [Persona]: leer y calcular con un celular real, también en modo avión)*
  *Acepta:* CP-18, CP-113 y HU-10.
- [ ] **T-AND2-05 Anotar sin conexión.** RN-29: cola de anotaciones con clave única, subida en lote y rechazos explicados (propuesta 0155). Depende de T-AND2-01. Va antes de T-AND2-03. *(cerrada salvo [Persona]: anotar en modo avión con un celular real y ver que suba)*
  *Acepta:* CP-114 y CP-115.
- [ ] **T-AND2-03 Compra encargada.** RF-78, RF-94, RN-27 y «Queda poco» de RF-18: encargar un pedido a una persona con tope, efectivo y porcentaje de consulta; motivo por renglón; respuestas de un toque; rendición; foto de la boleta (propuesta 0153). Backend primero. Depende de T-AND2-01 y T-AND2-05. *(cerrada salvo [Persona]: hacer una compra de prueba con un celular real)*
  *Acepta:* CP-106 a CP-108 y el escenario nuevo de HU-10.
- [ ] **T-AND3-01 Foto rápida de productos.** Escanear → foto → quitar fondo (RF-56). *(cerrada salvo [Persona]: sacar fotos con un celular real, también con la linterna y en modo avión)*
  *Acepta:* la foto queda asociada al producto escaneado y se ve en la PC.
- [ ] **T-AND3-02 Publicar ofertas con Compartir.** RF-57. *(cerrada salvo [Persona]: compartir por WhatsApp desde un celular real)*
  *Acepta:* CP-27.
- [ ] **T-AND3-03 Tablero del Dueño en el celular.** RF-79, con el Inicio del cajero (propuesta 0152). *(cerrada salvo [Persona]: mirarlo en un celular real y compararlo con el Cierre X)*
  *Acepta:* los totales del día coinciden con el Cierre X de la PC.
- [ ] **T-AND3-04 Control de góndola.** RF-96 (propuesta 0155). *(cerrada salvo [Persona]: probarlo en un celular real con la impresora)*
  *Acepta:* una lectura marcada «No, imprimir» manda la etiqueta y queda anotado cuándo se controló el producto.
- [ ] **T-AND3-05 Conteo de stock.** RF-97 (propuesta 0155). *(cerrada salvo [Persona]: probarlo en un celular real)*
  *Acepta:* CP-116.
- [ ] **T-AND3-06 Recepción por renglón.** RF-98 (propuesta 0155). *(cerrada salvo [Persona]: probarlo en un celular real)*
  *Acepta:* CP-117.

---

## Validación física final

Después de cerrar las tareas técnicas y Android, hacer una sola sesión de puesta en marcha real:

- Restablecer y verificar un backup en otra PC.
- Instalar y actualizar en la PC del local, y correr `pos-server diagnostico` (T-PC6-12): el informe cubre RAM, disco, impresora, reloj y tiempos de búsqueda.
- Medir RAM y verificar teclado, lecturas, pantalla táctil y tiempos de búsqueda.
- Probar impresora, cajón, balanza y etiquetas en hardware real.
- Cargar certificados reales y completar homologación y producción fiscal.
- Verificar Mercado Pago con cuentas y transferencias reales.
- Hacer 50 cobros QR seguidos y un piloto de una semana con StarPOS de respaldo.
- Confirmar dos semanas operando sin StarPOS y recién ahí apagarlo (era T-PC4-06; criterio de PC-4, doc sección 9).

---

## Después de la puesta en marcha

**Se empiezan ya: el Dueño lo ordenó el 2026-12-31 («Arrancá ahora»), sin esperar a la puesta en marcha.** Es una excepción al alcance congelado del 2026-12-11 solo para estas cinco tareas; el documento maestro las sigue llamando etapa POST. Antes de anunciar un sorteo, el Dueño consulta la parte legal (abogado, contador o lotería provincial). Propuesta 0192 (aprobada por el Dueño el 2026-12-31 y aplicada al documento maestro en v3.65). Orden de la propuesta: la 157 primero; la 160 usa la lista de participantes de la 159; la 161 es independiente.

- [x] **T-NUE-157 Oferta que se apaga sola bajo el costo.** RN-25 (propuesta 0192, decisión 2): si el costo de un producto sube y una oferta de precio queda por debajo del costo, deja de aplicarse sola a las unidades que se carguen desde ese momento y avisa «Sacá el cartel», también en las ofertas que ya existen; vuelve cuando el Dueño la corrige. Lámina: `docs/diseno/desde-cero/propuestas-2026-12-31-sorteo-ofertas/project/P-Oferta-escalera-bajo-margen-1920.dc.html`.
  *Acepta:* CP-150.
- [x] **T-NUE-158 Oferta por escalera.** RF-14, RN-31 y RN-18 (propuesta 0192): de 1 a 3 escalones desde 2 unidades para un producto o un grupo de precio; cada escalón por debajo del anterior; un escalón por debajo del piso de margen se guarda solo con el PIN del Dueño. Láminas: `P-Oferta-escalera-1920.dc.html` y `P-Oferta-escalera-bajo-margen-1920.dc.html`, en la misma carpeta `project/`. Depende de T-NUE-157.
  *Acepta:* CP-133 y CP-143.
- [x] **T-NUE-159 Oferta por categoría.** RF-14, RN-31, RN-18 y RF-16 (propuesta 0192): un porcentaje para los productos de una categoría, con el piso de margen producto por producto (costo real, comisión más alta cargada) y la lista de los que quedan afuera con su motivo; aceptar un producto nuevo lo deja en auditoría (`OFERTA_PRODUCTO_ACEPTADO`). Láminas: `P-Oferta-categoria-1920.dc.html` y `P-Cartel-categoria-80mm.dc.html`, en la misma carpeta `project/`. Depende de T-NUE-158.
  *Acepta:* CP-134, CP-135, CP-146 y CP-147.
- [x] **T-NUE-160 Descuento por monto.** RF-14, RF-84, RN-18 y RN-31 (propuesta 0192): un porcentaje cuando la compra llega a un importe, con el aviso «Le faltan $X para el N % de descuento» y la devolución parcial recalculada (decisión 3). Usa la lista de participantes de T-NUE-159. Láminas: `P-Oferta-monto-1920.dc.html`, `C-Venta-descuento-por-monto-1920.dc.html` y `C-Venta-falta-para-descuento-1920.dc.html`, en la misma carpeta `project/`. Depende de T-NUE-159.
  *Acepta:* CP-136, CP-137, CP-144 y CP-145.
- [ ] **T-NUE-161 Sorteo con cupones.** RF-100 y RN-32 (propuesta 0192): sorteo con nombre, premio y números por monto; cupón impreso por el outbox, cupones gratis con tope diario, elección del ganador con PIN y una sola vez, premio retirado como consumo interno, y enlace de WhatsApp validado. Láminas: `P-Sorteos-1920.dc.html`, `P-Sorteo-nuevo-1920.dc.html`, `P-Sorteo-en-marcha-1920.dc.html`, `P-Sorteo-elegir-ganador-1920.dc.html`, `P-Sorteo-ganador-1920.dc.html`, `P-Sorteo-suspender-1920.dc.html`, `P-Sorteos-vacio-1920.dc.html` y los `P-Cupon-sorteo-*-80mm.dc.html`, en la misma carpeta `project/`. Independiente de las otras cuatro.
  *Acepta:* CP-138 a CP-142, CP-148 y CP-149.
