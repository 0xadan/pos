# Cajero simulado — PC-2

Veredicto: CAMBIOS REQUERIDOS (sin bloqueantes de dinero; hay un riesgo a decidir con el Dueño).

Entorno: backend e2e con adaptadores falsos (`POS_MP=falso`, `POS_EAN=falso`, impresora falsa) en 127.0.0.1:7373, datos temporales propios (no se usó `make dev` porque pide PIN interactivo; mismo binario con `-tags e2e`). Chromium 1366×768 con toques (`tap`). Scripts y capturas fuera del repo: `/tmp/cajero-pc2/` (capturas en `/tmp/cajero-pc2/capturas/`, 57 PNG; notas crudas en `/tmp/cajero-pc2/notas.txt`).

## Qué se recorrió
QR integrado (toque, doble toque, recarga a mitad, lector durante la espera, Esc, caído -> Manual, vencido -> «Generar otro QR», Confirmar a mano), transferencia automática (2 candidatas, doble clic en Confirmar, ventana vencida -> Manual), Point (ok, doble toque, recarga, caído -> Manual, action_required, manual con campos vacíos), mixto QR $5.000 + Point $8.000 (recarga entre tramos, F11/Supr con parcial, escaneo con parcial), cobros recibidos (Configuración, panel, pantalla completa), errores (ticket vacío, importes, doble Enter, código inexistente, Supr con modal), 50 lecturas.

## Hallazgos

- [IMPORTANTE] Venta con Point «pasado a mano» y orden sin cerrar: el cajero puede vaciarla (`Supr`) o cancelarla (`F11` con motivo) y la orden puede seguir viva en la terminal; si el cliente paga después, queda dinero cobrado sin venta ni aviso. Pasos: Point `TEST-point-caido-`, Cobrar con Point, «Pasar a Manual», `Esc`, `Supr` (o `F11`): se permite. Esperaba (RN-14, RF-53) que la venta con una orden abierta no se pueda vaciar/cancelar hasta cerrarla, o que el pago tardío caiga en Cobros recibidos. El documento no lo dice: va como duda para el Dueño. Capturas: `capturas/f01-tras-esc-manual.png`, `f02-supr.png`, `f03-f11.png`.
- [IMPORTANTE] Efectivo recibido no acepta el punto de miles: escribir `13.000` (también `13.000,50`) muestra Vuelto «—» y, al dar Enter, «Ingresá el efectivo recibido.» (mensaje confuso: el cajero ya escribió un importe). En cambio `5.000` en «Monto QR» se lee como $5.000 y `5000,5` como $5.000,50 (inconsistencia entre campos). `abc` tampoco da mensaje. Esperaba el mismo parser en todos los importes (RN-15 / mensajes claros). Captura: `k01-efectivo-13punto000.png`, `k02-despues-enter.png`.
- [IMPORTANTE] Solo mouse/táctil (ADR 0028): un producto normal no se puede agregar sin escribir un código; en el panel solo hay «Importe libre» y pesables. Escribir un nombre en «Código» + Enter no hace nada (sin mensaje). Esperaba un camino gráfico a la búsqueda por nombre. Captura: `b02-despues-enter.png`. (Es de PC-1; se anota por ADR 0028.)
- [MENOR] Botones menores a 44 px en la caja: «Cambiar medio» (20 px, enlace) en cada panel del cobro; «Actualizar» (26 px) y «Ver todos» (24 px) del panel de Cobros recibidos; «Prueba de memoria/teclas» (24 px); pestañas de panel (36 px), «+ Seña/+ Envase» y menú superior (34 px). En Configuración, los checkboxes «Ver cobros» y «Sonido» son de 16×16. Los botones de las esperas (54 px), candidatas «Confirmar» (52 px) y principales del cobro (50 px) están bien. Capturas: `b03-qr-selector.png`, `i03-panel-recibidos.png`.
- [MENOR] A 1366×768 el panel de Cobros recibidos queda bajo el pliegue de la caja (hay que desplazar) y el modal mixto (2 tramos) necesita scroll interno. Captura: `i03-panel-recibidos.png`, `g02-qr-esperando.png`.
- [MENOR] Al pasar a Manual una transferencia aparece el aviso «El cobro se canceló.» (QR y Point dicen algo distinto y más claro: «Cobro Point pasado a carga manual.»). Confunde: nada se canceló. Captura: `d06-transf-manual.png`.
- [MENOR] Aviso rojo «Esta venta … tiene un cobro pasado a mano que Mercado Pago todavía no cerró» tapa el título del primer tramo del modal (`g02-qr-esperando.png`) y nombra la cuenta técnica; con jerga («pasado a mano»).
- [MENOR] Escanear con un pago parcial aprobado: suena el error pero no hay mensaje (en el modal sí dice «Cerrá esta ventana antes de escanear»). Notas `h`. Sugerencia: reusar el mensaje del F11 parcial.
- [MENOR] Tras reiniciar el backend con un QR abierto, la espera desaparece sin aviso y el intento queda «Vencido» (con el falso la orden se pierde al reiniciar: no concluyente con MP real). Pedir el aviso al volver. `l01-tras-reinicio.png`.
- [MENOR] sugerencia (docs/ideas.md): en Cobros recibidos no hay acción para pasar un cobro a «A revisar/A facturar/No es venta» desde la pantalla; el filtro existe pero no hay botón (se supone de T-PC3-11). Con 2 transferencias de igual monto las candidatas solo se distinguen por hora/COELSA (RN-03 prohíbe mostrar al pagador).

## Verificado sin hallazgos
- Doble toque/doble clic en «Cobrar con QR», «Cobrar con Point» y «Confirmar» de transferencia: 1 sola orden y 1 solo pago. Doble Enter en efectivo: 1 venta.
- Recarga a mitad de QR y Point reabre la espera; el cobro se cierra solo y sin pulso de cajón. Lector durante la espera/modal: se ignora con error y mensaje «Terminá el cobro antes de escanear».
- Mixto QR+Point: tramos aprobados $5.000 + $8.000 = $13.000, sin comprobante fiscal (PC-2), el modal reabre por el restante y F11/Supr con parcial se frenan con mensaje claro.
- QR caído y Point caído habilitan «Pasar a Manual»; QR vencido ofrece «Generar otro QR»; Point manual vacío pide la marca; Confirmar a mano con el Dueño no pide PIN (correcto, RN-21 solo con Cajero).
- Transferencia sin candidatas: «La ventana de búsqueda terminó…» al minuto, sigue abierta.
- Cobros recibidos: entrantes 1 sola vez, salidas descartadas, suena solo en Caja, pantalla completa con filtros.
- Velocidad: 50 lecturas seguidas, ninguna perdida ni duplicada (50 unidades, $650.000); respuesta p50 11 ms, p95 40 ms, máx 44 ms (RNF-01 < 300 ms).
- Sin red: `setOffline` no corta el WebSocket local; la prueba no es concluyente (el cobro se cerró al volver).

## Notas del entorno
Al empezar había dos servidores e2e ajenos corriendo (puertos 7171 y 7272, de otras sesiones); no se tocaron. El mío (7373) quedó apagado y no se usó `make dev`.
