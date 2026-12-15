# Análisis — T-PC4-05

RF-76 (Should, PC-4): informe de aperturas de cajón sin venta, anulaciones y descuentos por usuario. HU-19, escenario `@PC-4` «Informe de aperturas de cajón y anulaciones»: con 3 aperturas sin venta y 2 anulaciones en la semana, el informe de control muestra cada evento con fecha, usuario, autorizante y motivo.

Ya existe todo el dato: `LOG_AUDITORIA` (solo agregado) guarda `usuario_id`, `autorizado_por`, `accion`, `fecha_hora`, `detalle_json`.
- `CAJON_ABIERTO` (tecla `G`, `pos/servicio/cajon.go`): detalle `{origen}`; sin motivo.
- `DEVOLUCION_REGISTRADA` (`devolucion.go`): detalle con `motivo`, `monto_centavos`, `venta_id`, `tipo`, `total`.
- `DESCUENTO_MANUAL` (`ajustes.go`): detalle con `importe_centavos` (negativo), `venta_id`, `descripcion`; sin motivo.

Fuera de alcance: pantalla (diferida), tablero general de auditoría (PC-6, RF-46), cambiar `G` para pedir motivo, impresión.
Reglas: dinero en centavos; fechas UTC guardadas y días locales Buenos Aires en el filtro; no hay efectos externos.
