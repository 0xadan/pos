# Revisión de pagos e idempotencia — T-PC3-06 (diff 023d059..HEAD)

Solo lectura; no se corrieron pruebas. Veredicto: sin bloqueantes; 1 importante y 4 menores.

## BLOQUEANTE
Ninguno.

## IMPORTANTE
1. `backend/internal/pos/servicio/repartidor.go:49` vs `:69` — el cajón se publica después de `VentaFacturacionPedida`.
   La cola es un solo worker que toma `ORDER BY id LIMIT 1` (`shared/outbox/outbox.go`, `cola.Correr` en `cmd/server/main.go:426`).
   En una venta mixta el pulso del cajón espera a que termine el manejador fiscal. Ese manejador hace un `FECAESolicitar` por pago digital, con hasta 8 s cada uno (`wsfe.PlazoSolicitarCAE`) y más si hay que renovar el TA de WSAA.
   Con varios tramos digitales la espera pasa de 8 s, y con 5 tramos puede acercarse o superar la ventana de 60 s (RN-13, ADR 0018). El pulso se descarta por vencido y el cajón no abre.
   Eso contradice "pulso inmediato en venta mixta" y es un efecto de ARCA sobre el hardware.
   Corrección sugerida: publicar el cajón antes que la facturación. El orden queda cajón, facturación, ticket. El ticket sigue después de la facturación porque necesita su id. Falta además una prueba que fije el orden por id (cajón menor que facturación) y otra de venta mixta con un handler de facturación lento.

## MENOR
1. `backend/internal/hardware/servicio/manejadores.go:299` — `resueltos`, `marcas` y `vistos` viven en memoria. Si el proceso se reinicia entre `Enviar` y el cierre, el evento vuelve y reimprime ticket y facturas. Es el "al menos una vez" ya aceptado para el ticket, pero ahora el papel duplicado incluye facturas. La marca IMPRESO sin sobrescribir sigue siendo idempotente. Alcanza con dejarlo documentado en el ADR 0043.
2. `manejadores.go:349` — si `Facturas == nil` y el pedido trae `comprobante_id`, cae al ticket completo en vez de solo la factura. Es solo de cableado (main.go lo configura siempre), pero conviene descartar el pedido con un aviso.
3. `manejadores.go:399-415` — `espera_cae_hasta` es `confirmada + 10 s` (fijo). Si el worker estuvo ocupado con ARCA, la espera ya venció al ver el evento y el ticket sale "en trámite". Antes de decidir se relee `FacturasDeVenta`, así que no se pierde un CAE ya emitido. Una factura que llega después de "en trámite" no se imprime sola: queda para el botón de Alt+T o `P`. Está alineado con el diseño, solo hay que dejarlo escrito.
4. `fuente.go` (`FacturasDeVenta`) — `ConError` mezcla `ultimo_error` del evento con `intentos > 0`. Un `ultimo_error` de un reintento ya resuelto corta la espera sin necesidad. Es conservador y seguro (nunca reintenta ni espera de más). Sin acción.

## Verificado sin hallazgos
- No hay llamadas a ARCA ni a la impresora dentro de la transacción de la venta. `ReimprimirComprobante` solo lee y publica en la tx. `MarcarImpresos` se ejecuta en `Aplicar`, en la misma tx que el cierre del evento.
- `SeguirEn` no gasta intentos (el outbox hace `intentos - 1` y piso de `EsperaBase`). La espera está acotada por `espera_cae_hasta`, `vence_en` (120 s) y 10 s desde la primera vez que se vio el evento.
- Reentrega tras un cierre fallido: `resueltos` evita reimprimir y `aplicarMarca` devuelve el mismo `Aplicar`. No se vuelve a escribir en la impresora. `FijarEntrega` solo actúa con CAE, y con `soloSiVacia` no pisa DIGITAL ni RECHAZADO.
- El cajón no se reintenta si el pulso quedó incierto (`manejadores.go` ~línea 310). El cajón no depende del CAE ni del ticket.
- Ventanas: ticket 120 s (`VentanaTicket`), cajón 60 s (`VentanaCajon`), `EsperaCAE` 10 s menor que 120 s. El repartidor descarta lo vencido.
- `P` y la reimpresión usan `evID = 0` (no esperan) y marcan IMPRESO sin sobrescribir. "Imprimir factura" sobrescribe a propósito, audita `TICKET_REIMPRESO` sin PIN con `comprobante_id` y verifica pertenencia y CAE.
- No hay estados nuevos en las máquinas de estados. El trigger 0023 solo restringe la entrega a comprobantes con CAE.
