# Plan — T-PC5-08 Exportación mensual por CUIT y conciliación del mes

Modo backend, sin migración. Decisiones: `docs/decisiones/0056-conciliacion-mes-contador.md`.

## Archivos
- `fiscal/dominio/conciliacion.go`: `Conciliar` (lógica pura), mes en hora argentina.
- `fiscal/adaptadores/sqlite/conciliacion.go`: `DatosConciliacion` (solo `SELECT`).
- `fiscal/servicio/conciliacion.go`: `Conciliador` (JSON de pantalla, CSV de RF-48, ZIP del mes).
- `fiscal/adaptadores/http/conciliacion.go` y cableado en `cmd/server/main.go`; rutas vedadas al Cajero en `shared/permisos/rutas.go`.

## Contrato de la API (importes en `*_centavos`; solo lectura; Dueño)
- `GET /api/fiscal/conciliacion?mes=AAAA-MM[&cuit=11 dígitos]` → 200
  `{mes, cuit, aclaracion_tope, cuits:[{cuit, razon_social, facturas_centavos, notas_credito_centavos, facturado_centavos, facturado_por_c_centavos, cobrado_digital_centavos, facturas_cantidad, notas_credito_cantidad, tope:{tope_anual_centavos|null, facturado_12_meses_centavos, en_tramite_centavos, nivel, porcentaje_pb|null}|null}], inconsistencias:[{tipo, cuit, fecha, detalle, monto_centavos, monto_comprobante_centavos|null, acciones:[facturar|marcar_no_es_venta|revisar], pantalla:comprobantes|contingencia|cobros_recibidos|devoluciones, pago_id?, venta_id?, cobro_recibido_id?, comprobante_id?, devolucion_id?}], facturado_en_otro_mes:[{cuit, pago_id?, monto_centavos, comprobante_id, fecha_comprobante}], notas_credito:[{comprobante_id, cuit, fecha_comprobante, numero, factura_asociada, monto_centavos}], devoluciones:[{id, venta_id, cuit, fecha_hora, monto_centavos, digital_devuelto_centavos, pago_facturado, notas_credito}], ultima_consulta_cuentas:[{cuenta_id, cuit, nombre, ultima_consulta_en, estado_consulta}]}` (listas nunca `null`).
- `GET /api/fiscal/exportacion/comprobantes?mes=&cuit=` → 200 `text/csv` (CUIT obligatorio).
- `GET /api/fiscal/exportacion/paquete?mes=[&cuit=]` → 200 `application/zip`.
- Errores: 400 `datos_invalidos` (mes o CUIT mal formados, CSV sin CUIT), 401 sin sesión, 403 Cajero.

## Pruebas
`fiscal/servicio/conciliacion_test.go` (CP-68, CP-69, borde de 24 h, descartado, cuenta corriente imputada, cobro vinculado), `fiscal/dominio/conciliacion_test.go` (mes y UTC−3), `fiscal/adaptadores/http/conciliacion_test.go` (contrato).

## Pantalla diferida
La pantalla de conciliación y los botones de descarga: `docs/tareas/FRONTEND-PENDIENTE.md`.
