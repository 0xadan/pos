# Decisiones técnicas (ADR)

Cada decisión técnica que cambia algo del stack, del esquema, de un formato o de una regla de `CLAUDE.md` se registra acá como `NNNN-titulo.md`, con la plantilla `.agents/plantillas/adr.md`.

- Numeración: correlativa, sin saltos. Un ADR aceptado no se edita para cambiar la decisión: se escribe otro que lo reemplaza.
- Si la decisión cambia algo de `CLAUDE.md`, se actualiza `CLAUDE.md` y se corre `python3 scripts/agentes/generar.py`.

| Nº | Título | Estado | Tarea |
| :--- | :--- | :--- | :--- |
| 0001 | Interfaz de la PC (Tauri 2 o navegador en kiosco) | aceptada (2026-12-01): Tauri 2 (kiosco queda como plan B opcional) | T-PC1-08 |
| 0002 | Detección de transferencias al CVU por API de Mercado Pago (`GET /v1/payments/search`) | aceptada (2026-12-08): funciona; `T-PC2-05` sigue adelante | T-PC2-01 |
| 0003 | Estructura del backend, variables `POS_*` y módulo `pos/backend` | aceptada (2026-11-29) | T-PC1-01 |
| 0004 | Dinero, cantidades y redondeos (`shared/dinero`) | aceptada (2026-11-29); punto de redondeo de efectivo reemplazado por la propuesta 0002 | T-PC1-02 |
| 0005 | Base SQLite, migraciones, outbox y auditoría | aceptada (2026-11-29); implementada en las partes (a) y (b) de T-PC1-03 (la (b), 2026-11-30). La cola fiscal con orden por CUIT + PV va en un ADR de PC-3 | T-PC1-03 |
| 0006 | Secretos, PIN del Dueño y primer arranque (PIN, pepper y `dueno-pin`, pendientes de la parte (b)) | aceptada en la parte (a) (2026-11-30); la (b) completa el PIN | T-PC1-04 |
| 0007 | Módulo de catálogo: paquetes, API y esquema | aceptada (2026-11-30); implementadas las partes (a) y (b). Destino inexistente: mover da 400, agregar da 404. La auditoría del pack incluye las unidades | T-PC1-05 |
| 0008 | Importador de catálogo StarPOS (CSV), migración 0003 y topes máximos | aceptada (2026-12-01) | T-PC1-06 |
| 0009 | IA de categorización: clave de Gemini en tabla `secreto` (migración 0004), carga con PIN y lote de 100 | aceptada (2026-12-01) | T-PC1-07 |
| 0010 | Sesión por dispositivo, WebSocket, frontend embebido y versiones del frontend | aceptada (2026-12-01) | T-PC1-08 |
| 0011 | Turno de caja (apertura) y Más usados fijo al abrir (`caja_turno`, `caja_turno_mas_usado`, migración 0005) | aceptada (2026-12-02) | T-PC1-09 |
| 0012 | Ventas, ticket en curso, escaneo, `Supr` sin borrado físico y audio local (`venta`, `item_venta`, migración 0006) | aceptada (2026-12-03) | T-PC1-10 |
| 0013 | Atajos por modo, ayuda `H` y detección del lector (`shared/atajos`, `config/atajos.json`, `GET /api/caja/teclado`) | aceptada (2026-12-03); límites conocidos y `F5` pendientes de decisión del Dueño | T-PC1-11 |
| 0014 | Panel lateral, pesables y genéricos (`GET /api/caja/panel`, `POST /api/caja/ticket/pesables`, `BigInt`) | aceptada (2026-12-03) | T-PC1-12 |
| 0015 | Búsqueda por texto, consultor `V` y excepción de RNF-01 (sin migración, `GET /api/caja/busqueda` y `GET /api/caja/consultor/{codigo}`) | aceptada (2026-12-04); excepción de RNF-01 (`articulo` "779"/"7" ~13–14 ms, objetivo 10) aceptada por el Dueño el 2026-12-04, a volver a medir en la PC del local | T-PC1-13 |
| 0016 | Clientes, cuenta corriente, tabla `pago`, `movimiento_cc` y efectivo esperado (`0007_clientes_cc_pagos.sql`, `#/clientes`, `W`, `Alt+W`) | aceptada (2026-12-05) | T-PC1-15 |
| 0017 | Cobro en efectivo y fiado, PIN fuera de transacción, outbox `VentaConfirmada` y flujo de `ModalCobro` | aceptada (2026-12-06) | T-PC1-16 |
| 0018 | Impresora ESC/POS, repartidor de `VentaConfirmada` con ventana corta (60 s / 120 s), reimpresión `P` y PC858 propia | aceptada (2026-12-06); prueba de cajón sin PIN a confirmar por el Dueño (RN-21) | T-PC1-17 |
| 0019 | Movimientos de caja, arqueo ciego, flujo F2/Z, cierres X/Z e impresos de caja | aceptada (2026-12-06); propuestas 0009 y 0010 aprobadas | T-PC1-18 |
| 0020 | Ajustes `E`/`D`, devoluciones parciales/totales, señas/envases sin ticket y cajón `G` | aceptada (2026-12-06) | T-PC1-19 |
| 0021 | Alta por EAN con Open Food Facts (`POS_EAN`, caché `CACHE_EAN`), aumento masivo con huella, cola de etiquetas y etiqueta de 80 mm (`0010_etiquetas_ean.sql`, `#/productos`, `Alt+E`) | aceptada (2026-12-06); propuesta 0012 (encolado por precio manual, columnas de la cola, margen) pendiente de aprobación | T-PC1-20 |
| 0022 | Compras manuales: packs por línea, clave idempotente del alta y cambio de costo (`0011_compras.sql`, `#/compras`, `COMPRA`, `COMPRA_ITEM`) | aceptada (2026-12-07); `clave_solicitud` agregada a 7.2 (propuesta 0013) | T-PC1-21 |
| 0023 | Informe de ventas (RF-64), consulta y reimpresión desde `Alt+T`, y líneas de devolución (`0012_devolucion_items.sql`, modales `Alt+T` y `Alt+Z` en la caja) | aceptada (2026-12-07); propuestas 0014 y 0015 pendientes de aplicar al maestro | T-PC1-22 |
| 0024 | Cuentas de cobro Manual, puerto `TerminalTarjeta` (`POS_TERMINAL`), recargo por cuotas como `AJUSTE`, `COBRO_DIGITAL_MANUAL` y conciliación de lotes (`0013_cuentas_cobro_manual.sql`) | aceptada (2026-12-08); propuesta 0016 pendiente de aprobación | T-PC1-23 |
| 0025 | Pantalla de Configuración: escritura atómica con huella y PIN, auditoría `CONFIGURACION_CAMBIADA`, aplicación al instante o al reiniciar, editor de atajos (reemplaza la edición de atajos de 0013), genéricos y copia de `config/` en dev y e2e (`#/configuracion`, `/api/configuracion`) | aceptada (2026-12-08); reemplaza la línea de 0013 sobre edición de atajos | T-PC1-24 |
| 0026 | Formato local de backup cifrado (`POS-BKP/1`, Argon2id + AES-256-GCM, restauración con rollback global) | aceptada (2026-12-08) | T-PC1-25 |
| 0027 | Instalación en Mint, protocolo de actualización con guardia por FIFOs y rollback en 60 s | aceptada (2026-12-08) | T-PC1-26 |
| 0028 | Interfaz gráfica rica (no solo atajos) y rediseño futuro en Claude Design | aceptada (2026-12-08) | transversal |
| 0029 | Cuentas de cobro conectadas a Mercado Pago: puerto `CuentasMP`, `POS_MP`, token cifrado por cuenta (AAD), migración 0014 y salida de red a `api.mercadopago.com` | aceptada (2026-12-08); el punto 7 (salida de red) lo reemplaza 0030; supuestos de la API sin probar con token real (ver ADR) | T-PC2-02 |
| 0030 | Intentos de cobro con QR estático de Mercado Pago: puerto `OrdenesMP`, cuerpo determinista y clave de cancelación, seguimiento cada 2 s, salida a Manual, pago tardío y columnas `imprimir` y `visto_en` (`0015_intento_cobro.sql`) | aceptada (2026-12-09); reemplaza el punto 7 de 0029; supuestos de Orders sin probar con la API real (ver ADR) | T-PC2-03 |
| 0031 | Poller por cuenta de Mercado Pago, espera ante 429, salida a Manual a los 60 s y eventos WS para el visor | aceptada (2026-12-09); reemplaza el punto 6 de 0030 | T-PC2-04 |
| 0032 | Transferencias automáticas al CVU: búsqueda por monto exacto, ventana fija de RN-03, confirmación con un toque y candidatas persistidas (`payments/search`, `medio = TRANSFERENCIA`) | aceptada (2026-12-09); MP→MP pasa a T-PC2-09 (nota en 0002) | T-PC2-05 |
| 0033 | Cobros recibidos sin venta: tablas `cobro_recibido` y `cobro_recibido_consulta` (`0016`), clasificación RN-23.1, coordinador 429 compartido (`ControlLimiteMP`), `config/cobros_recibidos.json` y sin atajo nuevo | aceptada (2026-12-09); `money_transfer` queda para validar opcionalmente con 1 envío real MP→MP | T-PC2-09 |
| 0034 | Mercado Pago Point por API de Orders (`type: "point"`), `GET /terminals/v1/list`, cancelación `200`/`202`, recuperación `CP-22` por `Consultar`, `ValidarCobroVenta` integrada vs Manual, recargo `AJUSTE` al confirmar y `TerminalPoint` falso | aceptada (2026-12-11); supuestos de Orders Point sin probar contra terminal física real (ver ADR) | T-PC2-06 |
| 0039 | ARCA: cola por CUIT + PV e idempotencia de la emisión (candado por serie, un número en vuelo en la base, consulta antes de reintentar, rechazo que libera el número) | aceptada (2026-12-11); destrabe de series bloqueadas pendiente del Dueño (T-PC3-08) | T-PC3-03 |
| 0042 | Receptor en el cobro de cuenta corriente (`Alt+W`): `receptor_*` en `movimiento_cc` (`0022`), `tope_centavos` en el evento, endpoint de aptitud y `falta_receptor`; reemplaza el punto 21 de 0041 | aceptada (2026-12-11) | T-PC3-12 |
| 0043 | Factura impresa, espera del CAE (10 s), plazos ARCA (8 s y 9 s), entrega digital y QR nativo (`0023`, `0024`) | aceptada (2026-12-11) | T-PC3-06 |
| 0044 | Nota de Crédito por devolución: `devolucion_nc` (fuera de 7.2), reserva por inserción, reparto por pago, bloqueos, impresión y ajuste de fiado a su propio cargo (precisa el punto 7 de 0040; cierra el desvío 2 de 0040) | aceptada (2026-12-12); propuesta 0032 pendiente de aprobación | T-PC3-07 |
| 0045 | Contingencia fiscal: destrabe de series con tabla y 10 min mínimos, reenvío de rechazados, descarte de facturas, «Vencido» (5 días), «trabado» y «omitido» derivados, enmascarado de ARCA y documentos (precisa 0039 y 0044) | aceptada (2026-12-12); propuesta 0033 pendiente de aprobación | T-PC3-08 |
| 0047 | Facturación automática de cobros recibidos: tercer evento `CobroRecibidoFacturacionPedida`, `AFacturar` final, pausa = no sale nada, tope RN-09 congelado al publicar y falla cerrado (`0031`, `0032`) | aceptada (2026-12-12); ajusta la decisión 6 de 0035 (vínculo de un cobro `AFacturar`) | T-PC3-11 |
| 0048 | Nota de Crédito de un cobro recibido: `cobro_recibido_id` en la NC, reserva por inserción igual que 0044, NC de devolución de un cobro vinculado, NC parcial solo por API | aceptada (2026-12-12) | T-PC3-11 |
| 0049 | Subcomando `pos-server homologacion`: solo con `POS_ARCA=homologacion`, nunca abre la base del local, base y carpeta propias, credencial por archivo con clave efímera, cortes por decorador y transporte solo-loopback en `cmd/server` | aceptada (2026-12-12) | T-PC3-10 |
| 0051 | Backup a Google Drive: device flow con `drive.file`, secretos con AAD, cola propia `backup_subida` con ID remoto guardado antes de subir, subida resumable de 8 MiB, backoff y REAUTORIZAR; tablas fuera de 7.2 (propuesta 0036) | aceptada (2026-12-12), parte (a); pantalla en la parte (b) | T-PC4-03 |
| 0052 | Usuarios Cajero: operador por dispositivo (migración 0035), bloqueo de PIN de 5 min, Dueño verificado, permisos por patrón y filtro de costos, PIN del cobro manual | aceptada (2026-12-15), backend | T-PC4-02 |
| 0055 | Comisión real de cobro: `cobro_recibido.comision_real_centavos` fuera de 7.2, real solo desde `fee_details`, estimada con la tarifa vigente en la fecha del pago | aceptada (2026-12-15), backend | T-PC5-06 |
| 0056 | Conciliación del mes y paquete para el contador: solo lectura local, mes en hora argentina, una inconsistencia por pago, CSV en ZIP determinista | aceptada (2026-12-15), backend | T-PC5-08 |
| 0058 | Asistente IA de consultas: ubicación en `compras_ia`, puertos `Conversador` y `Herramienta`, límites (6 pasos, 90 s, cupo), catálogo de 11 funciones de lectura, tablas `asistente_*` (`0045`), costos en la lista blanca, respuesta síncrona y contrato de la API | aceptada (2026-12-15, Dueño delegado): el costo en la lista blanca queda para confirmar del Dueño | T-PC5-10 |
| 0059 | Gemini con function calling para el asistente: Interactions stateless con `store:false`, `gemini-3.5-flash-lite` y costo marginal; formato sin probar contra servidor real (ver ADR) | aceptada (2026-12-15, Dueño delegado) | T-PC5-10 |
