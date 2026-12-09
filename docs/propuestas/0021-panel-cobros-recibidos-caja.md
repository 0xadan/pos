# Propuesta 0021 — Panel de cobros recibidos en la pantalla principal

- Estado: aprobada (2026-12-09). Pendiente de aplicar al documento maestro (lo aplica el Dueño o lo pide explícitamente)
- Detectada en: T-PC2-04 (pedido del Dueño, 2026-12-09)
- Sección del documento maestro: RF-80 (y tabla de pantallas, línea «Cobros recibidos»)

## Motivo
La verdulería casi no usa el POS. El Dueño quiere ver en la pantalla principal lo que va entrando a las cuentas (la de la verdulería y las demás que marque), para poder confirmar a una persona que «ya entró su pago» sin abrir otra pantalla. RF-80 hoy solo prevé una pantalla aparte.

## Texto actual
> **RF-80** Pantalla **Cobros recibidos**: transferencias que entran a las cuentas MP que el Dueño marque, con fecha, hora, monto, número de operación y estado. No muestra quién pagó cuando MP no lo informa. Sin internet muestra lo ya traído y la hora de la última consulta.

## Texto propuesto
> **RF-80** Pantalla **Cobros recibidos** y **panel en la pantalla principal**: transferencias que entran a las cuentas MP que el Dueño marque, con fecha, hora, monto, número de operación y estado. No muestra quién pagó cuando MP no lo informa. Sin internet muestra lo ya traído y la hora de la última consulta.
> El panel de la pantalla principal muestra los últimos cobros recibidos de **todas** las cuentas marcadas, con el nombre de la cuenta de origen bien visible. Cuando entra un cobro nuevo se resalta y suena un aviso. El aviso no tapa el ticket y no suena ni interrumpe con un modal de cobro abierto (queda en el panel). Para cada cuenta el Dueño elige si el aviso **suena** o si solo se resalta en el panel. El panel tiene un filtro por cuenta. Un botón abre la pantalla completa. El panel se actualiza por WebSocket. El backend consulta cada 30 s (ajustable entre 30 y 60 s) mientras la PC está prendida y espera cuando MP responde HTTP 429.

## Impacto
- Requisitos / CP: RF-80 (texto); RN-23 sin cambios. Un CP nuevo: entra un cobro y aparece una sola vez en el panel, con su cuenta; una cuenta con el sonido apagado se resalta sin sonar.
- Tareas del plan: T-PC2-09 suma el panel y el aviso (reusa el WebSocket y la espera ante 429 de T-PC2-04). Si hace falta un atajo para abrir la pantalla completa, se define en la sección 5 al implementar.
- Código ya hecho: ninguno. T-PC2-04 sigue como está.

## Alternativas
- Solo la pantalla aparte (como hoy): más simple, pero hay que salir de la caja para mirar.
- Solo un contador o insignia en la caja: más liviano, pero no muestra cuenta ni monto.
