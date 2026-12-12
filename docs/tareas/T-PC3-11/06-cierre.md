# Cierre — T-PC3-11 Facturación automática de cobros recibidos

## Qué se hizo
- Cada cuenta de Mercado Pago tiene «Facturar automáticamente» (apagado de fábrica), con rubro y Pausar/Reanudar con PIN.
- Un cobro recibido que cumple RN-23 sale como Factura C a Consumidor Final por su monto y con el CUIT de la cuenta, por el tercer evento `CobroRecibidoFacturacionPedida`. `AFacturar` es estado final.
- Pausa: no sale nada, ni lo encolado (decisión del Dueño delegado). Reanudar no factura lo anterior.
- «A revisar» con motivo (tope, 5 días, rubro, cuenta apagada): el motivo se recalcula con la configuración de hoy.
- Pantalla de cobros: Facturar a mano (rechaza sobre el tope), No es venta, Volver a revisar, NC (PIN).
- Un cobro vinculado a una venta de caja no se factura dos veces. Vinculación de un `AFacturar` sin `pago_id` conserva el estado.
- NC de un cobro recibido (ADR 0048), incluida la devolución de una venta con cobro facturado vinculado (P1).
- Migraciones `0031` y `0032`; ADR 0047 y 0048; línea en `CLAUDE.md`; entrada en `CHANGELOG.md`; README de decisiones. Sin atajos nuevos. Skill `maquinas-estados` alineada con `AFacturar` final.

## Fuera
Conciliación mensual (T-PC5-08), homologación real (T-PC3-10), NC parcial en pantalla, consulta a ARCA al clasificar, NC automática al devolver una venta con cobro vinculado (límite de ADR 0044). Lista de abiertos en `03-implementacion.md`.

## Evidencia
Pendiente de F5 (`make test`, `make lint`, `make test-e2e` completo). Lo que consta hasta ahora: `make test` y `make lint` verdes en la última corrección (`04bc15f`, `0ddefb6`); spec `cobros-recibidos-facturacion.spec.ts` 3/3. Revisión ronda 1 consolidada en `04-revision.md`; ronda 2 pendiente.

## Pendiente del Dueño
Nada que pida el Dueño real para cerrar. Antes de producción: el CUIT emisor al cambiar de cuenta (F8) y la marca de falta de PV o certificado (F9).

## Mensaje de commit
T-PC3-11: facturación automática de cobros recibidos
