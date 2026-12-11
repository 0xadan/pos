# Ideas para después de la puesta en marcha

El alcance está congelado desde el 2026-12-11 (decisión del Dueño): hasta que el sistema esté instalado y vendiendo en el local no se suman requisitos al documento maestro. Las ideas nuevas se anotan acá, una por línea, y se revisan todas juntas después de la validación final. Recién ahí las que valgan pasan a propuesta (`docs/propuestas/`).

| Fecha | Idea | Quién | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-11 | Poller QR: tras un reinicio, el 429 vigente no se recuerda (la espera vive en memoria); persistirla | T-PC2-08 | Fuera de alcance de la revisión ronda 1 |
| 2026-12-11 | Transferencia duplicada: dos cobros de transferencia iguales podrían vincularse a la misma venta; revisar | T-PC2-08 | Fuera de alcance de la revisión ronda 1 |
| 2026-12-11 | Mismo intento: reintento con la misma X-Idempotency-Key tras caída entre crear la orden y guardar el intento | T-PC2-08 | Fuera de alcance de la revisión ronda 1 |
| 2026-12-11 | Aceptar el punto de miles en «Efectivo recibido» (13.000 = 13000) en vez de solo avisar; exige cambiar vectores compartidos con Go | cajero PC-2 (corregir/pc-2-5) | Hoy solo se mejora el mensaje (decisión del Dueño delegado) |
| 2026-12-11 | Avisar cuando se escribe un nombre en «Código» + Enter (hoy no avisa) | cajero PC-2 (corregir/pc-2-7) | Con el botón «Buscar por nombre» alcanza por ahora |
