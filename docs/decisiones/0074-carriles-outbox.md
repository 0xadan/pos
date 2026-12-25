# 0074 — Dos carriles en el outbox: ARCA no frena el cajón ni el ticket

- Estado: aceptada (2026-12-16, Dueño)
- Tarea: FIX-20261216-outbox-carriles
- Requisitos: RNF-08 (outbox), RN-13 (ventana de impresión), RF-39, RF-55, RN-10
- Cambia: ADR 0005 («un único worker»), ADR 0018 (nota «Revisar al armar la cola fiscal») y ADR 0043 (la emisión compartía worker con la impresión)

## Contexto
Un solo worker procesaba todo el outbox. Una emisión puede ocupar hasta 9 s (`PlazoEmision`), y con varias facturas atrasadas (vuelve internet, cobros recibidos) van una detrás de otra. Mientras tanto, el cajón y el ticket de la venta siguiente esperaban. El pulso del cajón se descarta a los 60 s: con ARCA lento, el cajón podía no abrirse. Medido con una prueba temporal: con 5 emisiones de 1 s delante, el cajón salió a los 5,0 s.

## Decisión
1. `outbox.Politica` lleva un `Carril`. `CarrilCaja` es el valor por defecto; `CarrilFiscal` es solo para `ComprobanteEmisionPedida`, el único manejador que llama a ARCA.
2. Un worker por carril, los dos dentro de `Outbox.Correr`. Dentro de un carril, de a uno y `ORDER BY id`, como siempre (el de la caja, desde el 2026-12-25, con el agregado de abajo). Entre carriles no hay orden.
3. Cajón, ticket, impresos de caja, PLU y los tres eventos de facturación (que solo crean comprobantes, sin red) siguen en el carril de la caja: la impresora no recibe dos trabajos del outbox a la vez y la facturación queda resuelta antes del ticket (ADR 0043, decisión 4).
4. El ticket que espera el CAE sigue con `SeguirEn` de 2 s y, con `EsperaFiscal`, se adelanta apenas termina una emisión. La lista de los que esperan vive en memoria; si se pierde, rige el `SeguirEn`.
5. El primer intento de una emisión `EN_PROCESO` no cuenta como falla para el ticket (`ConError`): es ARCA contestando. Un reintento en curso sí cuenta, como antes.
6. `Correr` vuelve cuando terminaron los dos carriles: el apagado sigue cerrando la base al final.

No cambian: los plazos de ARCA (8 s y 9 s), la espera del CAE (10 s), las ventanas de RN-13, el candado y el índice de número en vuelo por serie (ADR 0039), los estados (7.4) ni la base (sin migración).

**Agregado (2026-12-25, T-NUE-111, punto M5 de la auditoría aprobado por el Dueño).** El carril de la caja toma primero los eventos sin intentos fallidos y después los reintentos, cada grupo por id (`ORDER BY (intentos > 0), id`). Sin papel, cada envío ocupa hasta 5 s, y con varios tickets viejos reintentando, el cajón y el pedido de factura de la venta nueva esperaban más de un minuto. Seguir sin error (`SeguirEn`) no cuenta como intento. El carril fiscal no cambia: sigue por id.

## Alternativas
- **Un worker por tipo de evento:** cajón y ticket competirían por la impresora. Descartada.
- **Emitir en una goroutine suelta del manejador:** pierde la marca `EN_PROCESO` y la recuperación al reiniciar. Descartada.
- **Columna `carril` en la tabla:** no hace falta; el carril sale del tipo de evento. Descartada.

## Consecuencias
- Una impresora apagada (hasta 5 s por intento) ya no frena una emisión en curso ni las que siguen en la cola fiscal.
- Las emisiones siguen de a una, también entre CUIT distintos. Paralelizar por serie queda fuera.
- Un manejador nuevo que llame a la red no va en el carril de la caja.
- El tick del carril fiscal lo pasa el bucle de la caja: si la impresora tarda, los reintentos fiscales se demoran ese rato (no se pierden).

## Cómo se revierte
Sacar `Carril: outbox.CarrilFiscal` de `fiscal/servicio/manejador.go`: todo vuelve al carril de la caja.
