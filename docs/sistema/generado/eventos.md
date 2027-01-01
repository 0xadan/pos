# Eventos del outbox y avisos por WebSocket

GENERADO, no editar a mano. Se regenera con `python3 scripts/documentacion/generar.py`.
10 eventos. Ejemplo: `grep VentaConfirmada docs/sistema/generado/eventos.md`.
El outbox es la cola de efectos que se guarda en la misma transacción que el dato; los carriles y los reintentos se
explican en `docs/sistema/arquitectura/segundo-plano.md`. «Intentos» es el nombre de la constante del tope.
Los avisos son mensajes a la pantalla: no se guardan y, si nadie escucha, se pierden. Falta en la lista `hola`, el
saludo que manda `backend/internal/shared/tiemporeal/ws.go` al conectar.
«Destino» sale de `backend/internal/shared/tiemporeal/avisos.go`: «caja» es la PC y su visor; un celular solo recibe lo que dice su rol.

## Eventos

| Evento | Lo maneja (archivo y función o tipo) | Carril | Intentos |
| :--- | :--- | :--- | :--- |
| CajaImpresionPedida | backend/internal/hardware/servicio/manejadores.go Caja | caja | MaxIntentosImpresora |
| CajonAperturaPedida | backend/internal/hardware/servicio/manejadores.go Cajon | caja | MaxIntentosImpresora |
| CobroCCFacturacionPedida | backend/internal/fiscal/servicio/facturacion.go ManejadorFacturacion | caja | SinTope |
| CobroRecibidoFacturacionPedida | backend/internal/fiscal/servicio/facturacion.go ManejadorFacturacion | fiscal | SinTope |
| ComprobanteEmisionPedida | backend/internal/fiscal/servicio/manejador.go ManejadorEmision | fiscal | SinTope |
| CuponSorteoImpresionPedida | backend/internal/hardware/servicio/cupon_sorteo.go CuponSorteo | caja | SinTope |
| PLUBalanzaExportacionPedida | backend/internal/catalogo/servicio/balanza.go ManejadorPLU | caja | SinTope |
| TicketImpresionPedida | backend/internal/hardware/servicio/manejadores.go Ticket | caja | MaxIntentosImpresora |
| VentaConfirmada | backend/internal/pos/servicio/repartidor.go NuevoRepartidor | caja | MaxIntentosPorDefecto |
| VentaFacturacionPedida | backend/internal/fiscal/servicio/facturacion.go ManejadorFacturacion | caja | SinTope |

## Quién publica cada evento

| Evento | Módulo | Archivo y función |
| :--- | :--- | :--- |
| CajaImpresionPedida | contabilidad | backend/internal/contabilidad/servicio/cierres.go CerrarZViendo |
| CajaImpresionPedida | contabilidad | backend/internal/contabilidad/servicio/cierres.go CierreX |
| CajaImpresionPedida | contabilidad | backend/internal/contabilidad/servicio/cierres.go ReimprimirCierre |
| CajaImpresionPedida | contabilidad | backend/internal/contabilidad/servicio/cobro_detalle.go pedirImpresionCobro |
| CajaImpresionPedida | contabilidad | backend/internal/contabilidad/servicio/movimientos.go RegistrarMovimiento |
| CajonAperturaPedida | contabilidad | backend/internal/contabilidad/servicio/clientes.go cobrarEnTx |
| CajonAperturaPedida | contabilidad | backend/internal/contabilidad/servicio/movimientos.go RegistrarMovimiento |
| CajonAperturaPedida | pos | backend/internal/pos/servicio/cajon.go AbrirCajonSinVenta |
| CajonAperturaPedida | pos | backend/internal/pos/servicio/devolucion.go DevolverSenaEnvaseSinTicket |
| CajonAperturaPedida | pos | backend/internal/pos/servicio/devolucion.go RegistrarDevolucion |
| CajonAperturaPedida | pos | backend/internal/pos/servicio/repartidor.go Manejar |
| CobroCCFacturacionPedida | contabilidad | backend/internal/contabilidad/servicio/clientes.go cobrarEnTx |
| CobroRecibidoFacturacionPedida | pagos | backend/internal/pagos/servicio/facturacion_cobros.go FacturarCobroAMano |
| CobroRecibidoFacturacionPedida | pagos | backend/internal/pagos/servicio/facturas_cierre.go PedirFacturasDelCierre |
| ComprobanteEmisionPedida | fiscal | backend/internal/fiscal/servicio/contingencia.go Reenviar |
| ComprobanteEmisionPedida | fiscal | backend/internal/fiscal/servicio/contingencia.go destrabarBajoCandado |
| ComprobanteEmisionPedida | fiscal | backend/internal/fiscal/servicio/facturacion.go Manejar |
| ComprobanteEmisionPedida | fiscal | backend/internal/fiscal/servicio/facturacion_cobro.go manejarCobroRecibido |
| ComprobanteEmisionPedida | fiscal | backend/internal/fiscal/servicio/nota_credito.go ReservarNCEnTx |
| ComprobanteEmisionPedida | fiscal | backend/internal/fiscal/servicio/nota_credito_cobro.go NotaCreditoCobro |
| ComprobanteEmisionPedida | fiscal | backend/internal/fiscal/servicio/nota_credito_cuenta.go FacturarDeNuevoVenta |
| ComprobanteEmisionPedida | fiscal | backend/internal/fiscal/servicio/nota_credito_cuenta.go NotaCreditoCuenta |
| ComprobanteEmisionPedida | fiscal | backend/internal/fiscal/servicio/nota_credito_venta.go NotaCreditoVenta |
| CuponSorteoImpresionPedida | ofertas | backend/internal/ofertas/servicio/sorteo_cupones.go CuponGratis |
| CuponSorteoImpresionPedida | ofertas | backend/internal/ofertas/servicio/sorteo_cupones.go Reimprimir |
| CuponSorteoImpresionPedida | pos | backend/internal/pos/servicio/repartidor.go Manejar |
| PLUBalanzaExportacionPedida | catalogo | backend/internal/catalogo/servicio/balanza.go PedirExportacionPLU |
| PLUBalanzaExportacionPedida | catalogo | backend/internal/catalogo/servicio/productos.go BajaProducto |
| PLUBalanzaExportacionPedida | catalogo | backend/internal/catalogo/servicio/productos.go ReactivarProducto |
| PLUBalanzaExportacionPedida | catalogo | backend/internal/catalogo/servicio/productos.go crearProductoTx |
| PLUBalanzaExportacionPedida | catalogo | backend/internal/catalogo/servicio/productos.go guardar |
| TicketImpresionPedida | pos | backend/internal/pos/servicio/reimpresion.go reimprimir |
| TicketImpresionPedida | pos | backend/internal/pos/servicio/repartidor.go Manejar |
| VentaConfirmada | pos | backend/internal/pos/servicio/cobro.go CobrarTicket |
| VentaConfirmada | pos | backend/internal/pos/servicio/cobro_parcial.go confirmarIntegrado |
| VentaConfirmada | pos | backend/internal/pos/servicio/contingencia.go PasarVentasSinSistema |
| VentaFacturacionPedida | pos | backend/internal/pos/servicio/repartidor.go Manejar |

## Avisos por WebSocket

| Tipo | Destino | Módulo | Archivo y función que lo manda |
| :--- | :--- | :--- | :--- |
| cobro_cc_cambio | caja | contabilidad | backend/internal/contabilidad/servicio/cobro_integrado.go avisarCambioCC |
| cobro_point_cuotas | caja | pos | backend/internal/pos/servicio/seguidor_qr.go publicarResolucion |
| cobro_qr | caja | pos | backend/internal/pos/servicio/seguidor_qr.go publicarQR |
| cobro_qr_pagado | caja | pos | backend/internal/pos/servicio/seguidor_qr.go publicarResolucion |
| cobro_qr_sin_venta | caja | pos | backend/internal/pos/servicio/seguidor_qr.go publicarResolucion |
| cobro_qr_sin_venta | caja | pos | backend/internal/pos/servicio/seguidor_qr.go sinConfirmar |
| cobro_visor | caja | pos | backend/internal/pos/servicio/visor.go publicarCobroVisor |
| cobros_recibidos_estado | caja | pagos | backend/internal/pagos/servicio/cobros_recibidos.go publicarEstadoCobros |
| cobros_recibidos_nuevos | caja | pagos | backend/internal/pagos/servicio/cobros_recibidos.go publicarNuevosCobros |
| configuracion_cambiada | caja | cmd | backend/cmd/server/configuracion.go avisarConfiguracion |
| dispositivos_cambio | caja | shared | backend/internal/shared/sesion/dispositivos_http.go avisarDispositivos |
| esperas_cuenta_cambio | caja | contabilidad | backend/internal/contabilidad/servicio/espera_transferencia.go buscarEspera |
| impresora | caja | hardware | backend/internal/hardware/adaptadores/tiemporeal/avisador.go Avisar |
| ticket_visor | caja | pos | backend/internal/pos/servicio/visor.go AvisarVisor |
| ticket_visor | caja | pos | backend/internal/pos/servicio/visor.go avisarVisorVacio |
| venta_visor | caja | pos | backend/internal/pos/servicio/visor.go avisarVentaVisor |
