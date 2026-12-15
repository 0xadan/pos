# Plan — T-PC4-05 (modo backend)

## Archivos
- `pos/dominio/informe_control.go`: `FilaAuditoriaControl`, `EventoControl`, `ResumenUsuarioControl`, `InformeControl`, `ArmarInformeControl(filas)` (interpreta el detalle por acción, totales y resumen por usuario).
- `pos/servicio/servicio.go`: método `EventosControl` en el puerto del repositorio; `pos/servicio/informe_control.go`: `InformeControl(ctx, desde, hasta)` (mismo rango de días que `InformeVentas`; solo lectura).
- `pos/adaptadores/sqlite/informe_control.go`: consulta sobre `log_auditoria` con `LEFT JOIN usuario` (usuario y autorizante), acciones `CAJON_ABIERTO`, `DEVOLUCION_REGISTRADA`, `DESCUENTO_MANUAL`, `[desde, hasta)`, orden `fecha_hora, id`.
- `pos/adaptadores/http`: `GET /api/informes/control?desde&hasta` y `GET /api/informes/control.csv?desde&hasta`.
- Sin migración, sin outbox, sin ADR.

## Contrato de la API
`GET /api/informes/control?desde=AAAA-MM-DD&hasta=AAAA-MM-DD` → 200
```
{cajones, anulaciones, descuentos,
 anulado_centavos, descontado_centavos,
 usuarios:[{usuario, cajones, anulaciones, descuentos, anulado_centavos, descontado_centavos}],
 eventos:[{id, fecha_hora (ISO, -03:00), tipo: CAJON_SIN_VENTA|ANULACION|DESCUENTO,
           usuario, autorizante, motivo, detalle, venta_id|null, monto_centavos}]}
```
Signos: `monto_centavos` y `descontado_centavos` siempre ≥ 0 (descuento y anulación en positivo); el cajón va con `monto_centavos` 0.
400 `datos_invalidos`: período faltante, inválido, invertido o > 366 días.
`GET /api/informes/control.csv` → `;`, BOM, CRLF, columnas `Fecha;Tipo;Usuario;Autorizante;Motivo;Detalle;Venta;Importe`, celdas con `csvseguro.Celda`.

## Pruebas (primero)
- Dominio (tabla): conteos y montos, resumen por usuario, motivo vacío en cajón, descuento en positivo, detalle roto no rompe. RF-76.
- Servicio (SQLite, entorno de cobro): 3 `G` + 2 devoluciones (+1 descuento) → eventos con usuario, autorizante, motivo; filtro por días locales; sin turno; período inválido. HU-19 `@PC-4`.
- HTTP: JSON, CSV (BOM, `;`), 400.

## Pantalla diferida
Informe de control en la sección Informes: `docs/tareas/FRONTEND-PENDIENTE.md`.
