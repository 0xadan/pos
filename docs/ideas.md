# Ideas para después de la puesta en marcha

El alcance está congelado desde el 2026-12-11 (decisión del Dueño): hasta que el sistema esté instalado y vendiendo en el local no se suman requisitos al documento maestro. Las ideas nuevas se anotan acá, una por línea, y se revisan todas juntas después de la validación final. Recién ahí las que valgan pasan a propuesta (`docs/propuestas/`).

| Fecha | Idea | Quién | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-11 | Poller QR: tras un reinicio, el 429 vigente no se recuerda (la espera vive en memoria); persistirla | T-PC2-08 | Fuera de alcance de la revisión ronda 1 |
| 2026-12-11 | Transferencia duplicada: dos cobros de transferencia iguales podrían vincularse a la misma venta; revisar | T-PC2-08 | Fuera de alcance de la revisión ronda 1 |
| 2026-12-11 | Mismo intento: reintento con la misma X-Idempotency-Key tras caída entre crear la orden y guardar el intento | T-PC2-08 | Fuera de alcance de la revisión ronda 1 |
| 2026-12-11 | Aceptar el punto de miles en «Efectivo recibido» (13.000 = 13000) en vez de solo avisar; exige cambiar vectores compartidos con Go | cajero PC-2 (corregir/pc-2-5) | Hoy solo se mejora el mensaje (decisión del Dueño delegado) |
| 2026-12-11 | Avisar cuando se escribe un nombre en «Código» + Enter (hoy no avisa) | cajero PC-2 (corregir/pc-2-7) | Con el botón «Buscar por nombre» alcanza por ahora |
| 2026-12-11 | H9 (auditoría PC-2): partir `CajaPC.svelte` (1815 líneas) y `ModalCobro.svelte` (847) y sacar la lógica a `stores/` y `lib/` con Vitest. Condición: la primera tarea de PC-3 que toque `ModalCobro`/`CajaPC` pone su lógica nueva en `lib/` o `stores/` con Vitest | auditor PC-2 (Dueño delegado: diferido) | Capa visual separada de la lógica, ADR 0028 |
| 2026-12-11 | Botones y casillas menores a 44 px en la caja y Configuración («Cambiar medio», «Actualizar», «Ver todos», pestañas, menú, «Ver cobros», «Sonido»); ver `docs/tareas/CAJERO-PC-2.md` | cajero PC-2 | Táctil, ADR 0028 |
| 2026-12-11 | A 1366×768 el panel de Cobros recibidos queda bajo el pliegue y el modal mixto necesita scroll interno | cajero PC-2 | |
| 2026-12-11 | Textos: transferencia pasada a Manual dice «El cobro se canceló.»; aviso rojo de cobro «pasado a mano» tapa el título del tramo y usa jerga; escanear con pago parcial no da mensaje; tras reiniciar con un QR abierto no hay aviso | cajero PC-2 | Detalle en `CAJERO-PC-2.md` |
| 2026-12-11 | Cobros recibidos: acción para pasar un cobro a «A revisar / A facturar / No es venta» desde la pantalla; distinguir candidatas de igual monto | cajero PC-2 | Probablemente T-PC3-11 |
| 2026-12-11 | Rendimiento PC-2 I1/I2: índices parciales para `pagosPendientes` (11 ms con 20.000 pagos) y `cobrosSinVinculo` (9,9 ms con 10.000; también corre al cerrar una venta con transferencia manual). Condición: medir ambas en el HDD del local con `synchronous=FULL` en la validación final; si I2 pasa de 10 ms, migración antes de instalar | revisor-rendimiento PC-2 (Dueño delegado: diferido) | Ver `docs/tareas/RENDIMIENTO-PC-2.md` |
| 2026-12-11 | Impreso de cierre: línea propia para los cobros digitales de cuenta corriente (hoy cuentan por cuenta y lote, no en «ventas por medio») | T-PC3-04 (R2, Dueño delegado) | ADR 0040, desvío 3 |
| 2026-12-11 | `Alt+W` en vivo: cobrar deuda con QR o tarjeta Point (hoy solo Manual, sin consultar a Mercado Pago ni a la terminal) | T-PC3-04 (decisión 1 del Dueño delegado) | ADR 0040, punto 6 |
| 2026-12-11 | `Alt+W` digital sin clave de idempotencia: un reintento del mismo envío puede dar dos pagos (riesgo aceptado) | T-PC3-04 (revisión, fila 6) | ADR 0040, desvío 6. Si pasa, clave por envío |
| 2026-12-11 | `Alt+W` Manual: pedir PIN si el operador es Cajero (RN-21, RF-77) | T-PC3-04 (revisión, fila 7) | Pendiente para PC-4 (T-PC4-02), ADR 0040, desvío 7 |
| 2026-12-12 | Reembolso del pago digital por la API de Mercado Pago al devolver (hoy la devolución de transferencia, QR o tarjeta solo registra el `PAGO` negativo) | T-PC3-07 (decisión 4 del Dueño delegado) | ADR 0044, punto 8 |
| 2026-12-12 | «Devolver igual con PIN y sin NC» cuando falta el punto de venta del CUIT (hoy la devolución se bloquea con `falta_punto_venta`) | T-PC3-07 (decisión 18) | ADR 0044, punto 9; avisar en T-PC3-10 |
| 2026-12-12 | NC suelta (sin devolución) para facturas que quedaron sin nota de crédito, por ejemplo un fiado devuelto cuyo cargo se facturó por `Alt+W` | T-PC3-07 (decisión 11) | ADR 0044, punto 15; se apoya en T-PC3-11 |
| 2026-12-12 | Columna de entorno (`homologacion` o `produccion`) en `comprobante_fiscal`, o guarda de arranque que compare la base con `POS_ARCA=produccion`; hoy la base limpia se chequea a mano | T-PC3-10 | ADR 0049, riesgo de la base compartida; pide migración, no se hace (alcance congelado). Ver `docs/runbooks/produccion-arca.md`, paso 1 |
| 2026-12-12 | `redactarSecretos` del subcomando `homologacion`: aceptar `"token":"…"` con comillas y XML escapado, y filtrar también stdout | T-PC3-10 (ronda 2, seguridad) | Defensa en profundidad; hoy los valores reales los tapa la regla de blobs largos |

## Requisito para T-PC3-11 (anotado en T-PC3-04)
- Un cobro de `Alt+W` registrado en Manual (Transferencia/QR/Tarjeta) ya genera su Factura C en T-PC3-04. Si ese mismo ingreso aparece luego en Cobros recibidos (cuenta con `ver_cobros`), T-PC3-11 **debe** vincularlo al pago y no facturarlo de nuevo (RN-23, RN-04). Sin esa defensa hay doble factura.

- T-PC3-04: una venta vaciada (sin ítems) conserva la marca de factura (C) y el próximo ticket la hereda. Decidir si al vaciar debe apagarse. (Hoy lo evita solo el helper de e2e.)
- T-PC3-04 (R8, menor): renombrar los `*_ronda1_test.go`, e2e del aviso «Cobro anotado.» y prueba de servicio con CUIT elegido inválido.

- T-PC3-09: el nivel del tope (alerta 80/95%) podría considerar la venta en curso (facturado + en trámite + monto ≥ tope) en el modal de cobro. Fuera de alcance de T-PC3-09.
- **T-PC3-11 (C3, menor por decisión del Dueño delegado):** mostrar el error de la Nota de Crédito de un cobro recibido dentro del modal de PIN en vez de cerrar el modal y avisar arriba de la tabla; sumar un e2e del camino `error-accion-cobro`. También: `ModalPIN` muestra `error || aviso` (tras un PIN malo se pierde «NC por $X») y «Facturar» queda deshabilitado sin reintento si falla `GET /api/configuracion`.
- T-PC3-11 (cierre): `e2e/cobro-qr-serie.spec.ts` falló una vez en la corrida entera con `ticket-total` en $0 tras el escaneo (antes de cualquier paso QR) y pasó en 3 reintentos; revisar la intermitencia en la auditoría de PC-3.
