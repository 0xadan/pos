# Cierre — T-PC3-04 Política de facturación por pago

## Qué se hizo
- Cada pago digital (Transferencia, QR o Tarjeta) genera su Factura C pendiente, por su monto (con recargo) y con el CUIT de la cuenta que cobró (RN-01, RN-04, RN-16). Efectivo y fiado van en ticket no fiscal.
- `C` (botón «Ticket / Factura» o tecla `C` en Escaneo): factura efectivo (neto de vuelto) y fiado en un comprobante aparte, como Consumidor Final (99 / `"0"` / 5). Una sola `C` por venta (índice de la migración 0020). Selector de CUIT si hay más de uno apto.
- `Alt+W` en modo Manual: cobro de deuda por Transferencia, QR o Tarjeta (cuenta elegida, sin recargo en tarjeta). Se imputa FIFO en la tabla `imputacion_cc` (solo agregado) y se factura solo lo imputado a cargos no facturados (CP-47).
- Política como Strategy (`PoliticaDigitales`, clave `politica_facturacion` en `config/features.json`; otro valor no arranca).
- Eventos al menos una vez e idempotentes: `VentaFacturacionPedida` (sin ventana) y `CobroCCFacturacionPedida`. Los eventos viejos sin `politica` no facturan.
- Espera por PV faltante por comprobante (decisión 6 del Dueño delegado, desvío del maestro; ADR 0040 punto 9).
- Revisión F4 (dos rondas) y correcciones: CUIT en `confirmarIntegrado`, `C` sin CUIT que reintenta, `MarcarCargoFacturado` verifica filas, receptor configurable con validación, texto de CUIT inexistente, mapeo de `ErrAbonoSinDeuda` a dato inválido, cierres acotados a cuenta y lote (R2).
- Documentación: ADR 0040 (decisiones, desvíos y límites), propuesta 0029 (IMPUTACION_CC en 7.2, sin editar el maestro), CHANGELOG, línea en CLAUDE.md, ideas.md (cuatro filas nuevas), encabezado de 02-plan.md, skill `arca-wsfev1` al día.
- Atajos: `config/atajos.json` ya tenía `alternar_factura: "C"` y la ayuda `H` la muestra habilitada en PC-3 (sin cambios).

## Qué quedó fuera
- Datos del receptor (DNI/CUIT, `CUIT_RUBRO`, condición IVA) y aviso por otra cuenta: T-PC3-05.
- Impresión y entrega de la factura: T-PC3-06.
- Notas de crédito (y la devolución de una venta facturada, que hoy queda sin NC): T-PC3-07.
- Rechazos, descartes, PV cambiado y series bloqueadas: T-PC3-08.
- CUIT sugerido por margen: T-PC3-09.
- Facturación de cobros recibidos, con la vinculación obligatoria para no facturar dos veces (RN-23.3): T-PC3-11.
- QR y Point en vivo en `Alt+W`; PIN para Cajero en `Alt+W` Manual (PC-4).

## Pendientes antes de F7 (lo tiene que cerrar el orquestador)
- HECHO: `make test-e2e` completo 183/183. (Antes: la última corrida completa tuvo 182/183 (falla `informe-ventas:65`, arreglada en `frontend/e2e/ayudas.ts`; sin repetir el completo.)
- HECHO: `// TODO PC-4` en `contabilidad/servicio/clientes.go`.
- Decisión del Dueño real sobre un cobro digital de cuenta imputado a SALDO_INICIAL o AJUSTE, que hoy no se factura (ADR 0040, punto 7).

## Entrada de CHANGELOG
```markdown
- T-PC3-04: **facturación por cada pago digital**. Cada cobro con transferencia, QR o tarjeta genera su Factura C por el monto del pago y con el CUIT de la cuenta que lo cobró. Todavía no se imprime en el ticket (eso llega con T-PC3-06), y sin certificado de ARCA cargado la factura queda pendiente.
  - **Efectivo o fiado con `C`:** tocás `C` (o el botón **Ticket / Factura**) y el ticket pasa a factura. La parte en efectivo (sin el vuelto) o en fiado se factura aparte como Consumidor Final. Si tenés más de un CUIT listo para facturar, elegís cuál en el cobro.
  - **Cobro de deuda con `Alt+W`:** podés cobrar a un cliente con transferencia, QR o tarjeta (a mano, en modo Manual). El pago se reparte entre sus deudas más viejas primero, y se factura solo lo que cubre compras que todavía no estaban facturadas. La tarjeta no tiene recargo en este cobro.
  - **Cierres:** los cobros digitales de cuenta corriente aparecen en el cierre por cuenta y lote, pero no en «ventas por medio», porque son otro flujo.
  - **Devoluciones:** las ventas viejas no se facturan. Si devolvés una venta facturada, la factura queda sin nota de crédito por ahora (la nota llega con T-PC3-07).
```

## Mensaje de commit propuesto
```text
T-PC3-04: política de facturación por pago
```

## Pasos [Persona]
No bloquean el cierre. Son para cuando quieras (el plan no pide ninguna prueba manual de esta tarea). Si preferís, se hacen en T-PC3-10 junto con la homologación.
- Prueba manual del *Acepta* (`05-verificacion.md`), con `make dev` y `POS_MP=falso`:
  1. Abrí una venta con dos ítems, tocá `C` (o el botón de factura) y cobrá con QR en Manual. Debería ver el ticket marcado con factura y una sola Factura C por el monto del pago.
  2. Cobrá una venta mixta: efectivo + transferencia. Debería abrir el cajón, quedar una Factura C por el monto digital y el resto en ticket no fiscal.
  3. Con dos cuentas con CUIT y PV distintos, cobrá dos medios digitales. Debería haber dos Facturas C, cada una con el CUIT de su cuenta.

## Aprobación
- Dueño aprobó: pendiente · Commit: pendiente


## Cierre (Dueño delegado, 2026-12-11): APROBADO
