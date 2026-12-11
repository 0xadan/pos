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
