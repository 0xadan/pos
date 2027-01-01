# Tablas, triggers e índices únicos

GENERADO, no editar a mano. Se regenera con `python3 scripts/documentacion/generar.py`.
131 tablas y 8 vistas, tal como quedan con todas las migraciones aplicadas.
Ejemplo: `grep '| pago |' docs/sistema/generado/tablas.md` da la tabla, sus triggers y sus índices únicos.
El módulo dueño sale de `backend/internal/cruces_tablas_test.go` (`duenoDeTabla`).
«Solo agregado» y «no se borra» se deducen de los triggers que lo impiden siempre. «Con límites» es que un trigger
lo impide en algunos casos: el detalle está en la segunda lista. «Creada en» y «Último cambio» (de la definición) son números de migración.

## Tablas y vistas

| Tabla | Módulo dueño | Regla | ¿Se modifica? | ¿Se borra? | Creada en | Último cambio | Triggers |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| ajuste_cc_facturado | contabilidad | solo agregado | nunca | nunca | 0103 | 0103 | 3 |
| ajuste_sistema | shared | - | sí | sí | 0072 | 0072 | 0 |
| anotacion_celular | catalogo | solo agregado | nunca | nunca | 0141 | 0141 | 3 |
| anulacion_cobro_cc | contabilidad | solo agregado | nunca | nunca | 0119 | 0119 | 3 |
| arca_condicion_iva | fiscal | - | sí | sí | 0021 | 0021 | 0 |
| arqueo_detalle | contabilidad | solo agregado | nunca | nunca | 0076 | 0076 | 3 |
| asistente_adjunto | compras_ia | solo agregado | nunca | nunca | 0053 | 0095 | 3 |
| asistente_conversacion | compras_ia | solo agregado | nunca | nunca | 0045 | 0045 | 3 |
| asistente_mensaje | compras_ia | solo agregado | nunca | nunca | 0045 | 0045 | 3 |
| asistente_paso | compras_ia | solo agregado | nunca | nunca | 0045 | 0045 | 3 |
| asistente_texto_pedido | compras_ia | no se borra | con límites | nunca | 0071 | 0071 | 3 |
| backup | backups | solo agregado | nunca | nunca | 0033 | 0102 | 3 |
| backup_subida | backups | no se borra | con límites | nunca | 0033 | 0074 | 5 |
| cache_ean | catalogo | - | sí | sí | 0010 | 0010 | 0 |
| caja_turno | contabilidad | no se borra | con límites | nunca | 0005 | 0080 | 5 |
| caja_turno_mas_usado | contabilidad | solo agregado | nunca | nunca | 0005 | 0005 | 3 |
| cargo_cc_facturacion | contabilidad | vista | - | - | 0119 | 0119 | 0 |
| categoria | catalogo | no se borra | sí | nunca | 0002 | 0054 | 2 |
| cliente | contabilidad | no se borra | con límites | nunca | 0007 | 0036 | 5 |
| cobro_cc_excedente | contabilidad | solo agregado | nunca | nunca | 0084 | 0084 | 3 |
| cobro_cc_factura | contabilidad | solo agregado | nunca | nunca | 0083 | 0083 | 3 |
| cobro_cc_facturable | contabilidad | vista | - | - | 0119 | 0119 | 0 |
| cobro_recibido | pagos | no se borra | con límites | nunca | 0016 | 0108 | 6 |
| cobro_recibido_consulta | pagos | - | sí | sí | 0016 | 0016 | 0 |
| cobro_retencion | pagos | solo agregado | nunca | nunca | 0108 | 0108 | 3 |
| cobro_ticket_espera | pagos | solo agregado | nunca | nunca | 0106 | 0106 | 3 |
| codigo_barra | catalogo | - | sí | sí | 0002 | 0002 | 0 |
| cola_cartel | ofertas | no se borra | con límites | nunca | 0055 | 0060 | 7 |
| cola_etiqueta | catalogo | no se borra | con límites | nunca | 0010 | 0057 | 6 |
| comision_cobro | pagos | solo agregado | nunca | nunca | 0041 | 0041 | 3 |
| comision_informada | pagos | solo agregado | nunca | nunca | 0121 | 0121 | 3 |
| compra | catalogo | solo agregado | nunca | nunca | 0011 | 0091 | 5 |
| compra_anulacion | catalogo | solo agregado | nunca | nunca | 0065 | 0065 | 3 |
| compra_item | catalogo | solo agregado | nunca | nunca | 0011 | 0105 | 3 |
| compra_pedido_cambio | catalogo | solo agregado | nunca | nunca | 0122 | 0122 | 3 |
| compra_pedido_vigente | catalogo | vista | - | - | 0122 | 0122 | 0 |
| comprobante_fiscal | fiscal | no se borra | con límites | nunca | 0019 | 0019 | 10 |
| conciliacion_lote | contabilidad | solo agregado | nunca | nunca | 0013 | 0013 | 4 |
| conteo_stock | catalogo | no se borra | con límites | nunca | 0144 | 0144 | 3 |
| conteo_stock_renglon | catalogo | solo agregado | nunca | nunca | 0144 | 0144 | 3 |
| control_gondola | catalogo | solo agregado | nunca | nunca | 0143 | 0143 | 3 |
| control_lote | contabilidad | solo agregado | nunca | nunca | 0124 | 0124 | 3 |
| control_lote_cierre | contabilidad | solo agregado | nunca | nunca | 0124 | 0124 | 3 |
| correccion_deuda_inicial | contabilidad | solo agregado | nunca | nunca | 0115 | 0115 | 3 |
| cuenta_cobro | pagos | no se borra | con límites | nunca | 0013 | 0100 | 10 |
| cuit_monotributo | fiscal | no se borra | con límites | nunca | 0013 | 0112 | 6 |
| cuit_rubro | fiscal | - | sí | sí | 0021 | 0021 | 1 |
| devolucion | pos | solo agregado | nunca | nunca | 0009 | 0067 | 4 |
| devolucion_item | pos | solo agregado | nunca | nunca | 0012 | 0012 | 3 |
| devolucion_nc | fiscal | solo agregado | nunca | nunca | 0025 | 0025 | 3 |
| devolucion_tramo | pos | no se borra | con límites | nunca | 0079 | 0079 | 3 |
| diseno_publicacion | ofertas | no se borra | sí | nunca | 0070 | 0070 | 1 |
| dispositivo | shared | - | sí | sí | 0001 | 0035 | 0 |
| drive_conexion | backups | - | sí | sí | 0033 | 0033 | 0 |
| entorno_arca | fiscal | - | sí | sí | 0048 | 0048 | 0 |
| espera_transferencia_cc | contabilidad | no se borra | con límites | nunca | 0085 | 0135 | 3 |
| facturado_externo | fiscal | - | sí | sí | 0107 | 0107 | 0 |
| faltante_anotado | catalogo | no se borra | con límites | nunca | 0117 | 0142 | 4 |
| foto_quitar_fondo_uso | compras_ia | solo agregado | nunca | nunca | 0050 | 0050 | 3 |
| grupo_precio | catalogo | - | sí | sí | 0061 | 0061 | 0 |
| historial_precio | catalogo | solo agregado | nunca | nunca | 0002 | 0090 | 3 |
| importacion_mapeo | catalogo | - | sí | sí | 0003 | 0003 | 0 |
| impuesto_compra | catalogo | - | sí | sí | 0063 | 0063 | 0 |
| imputacion_cc | contabilidad | solo agregado | nunca | nunca | 0020 | 0119 | 3 |
| imputacion_cc_anulada | contabilidad | solo agregado | nunca | nunca | 0119 | 0119 | 3 |
| imputacion_cc_refacturada | contabilidad | solo agregado | nunca | nunca | 0103 | 0103 | 3 |
| imputacion_cc_vigente | contabilidad | vista | - | - | 0119 | 0119 | 0 |
| imputacion_facturable | contabilidad | vista | - | - | 0103 | 0119 | 0 |
| intento_cobro | pagos | no se borra | con límites | nunca | 0015 | 0015 | 5 |
| intento_cobro_cc | contabilidad | no se borra | con límites | nunca | 0123 | 0123 | 6 |
| item_venta | pos | no se borra | con límites | nunca | 0006 | 0150 | 7 |
| item_venta_monto | pos | solo agregado | nunca | nunca | 0150 | 0150 | 4 |
| lectura_boleta | compras_ia | solo agregado | nunca | nunca | 0044 | 0053 | 3 |
| lectura_boleta_resultado | compras_ia | solo agregado | nunca | nunca | 0044 | 0044 | 3 |
| lectura_boleta_revision | compras_ia | solo agregado | nunca | nunca | 0053 | 0053 | 3 |
| lectura_lista | compras_ia | solo agregado | nunca | nunca | 0049 | 0049 | 3 |
| lectura_lista_resultado | compras_ia | solo agregado | nunca | nunca | 0049 | 0049 | 3 |
| lista_proveedor_carga | catalogo | solo agregado | nunca | nunca | 0049 | 0140 | 3 |
| lista_proveedor_item | catalogo | solo agregado | nunca | nunca | 0049 | 0049 | 3 |
| llm_clave_rechazo | compras_ia | - | sí | sí | 0096 | 0096 | 0 |
| log_auditoria | shared | solo agregado | nunca | nunca | 0001 | 0001 | 3 |
| merma_consumo | contabilidad | solo agregado | nunca | nunca | 0043 | 0152 | 4 |
| modelo_cartel | catalogo | no se borra | con límites | nunca | 0060 | 0060 | 5 |
| modelo_cartel_fijo | ofertas | no se borra | sí | nunca | 0066 | 0113 | 1 |
| modelo_cartel_predeterminado | ofertas | - | sí | sí | 0066 | 0113 | 0 |
| modelo_etiqueta | catalogo | no se borra | con límites | nunca | 0059 | 0064 | 6 |
| movimiento_caja | contabilidad | solo agregado | nunca | nunca | 0008 | 0111 | 5 |
| movimiento_cc | contabilidad | no se borra | con límites | nunca | 0007 | 0022 | 5 |
| movimiento_cc_anulado | contabilidad | vista | - | - | 0119 | 0119 | 0 |
| movimiento_stock | catalogo | solo agregado | nunca | nunca | 0054 | 0054 | 5 |
| nota_credito_cc | fiscal | solo agregado | nunca | nunca | 0103 | 0103 | 3 |
| nota_credito_venta | fiscal | solo agregado | nunca | nunca | 0082 | 0082 | 3 |
| nota_turno | contabilidad | no se borra | con límites | nunca | 0037 | 0040 | 3 |
| oferta | ofertas | no se borra | con límites | nunca | 0039 | 0150 | 5 |
| oferta_apagada | ofertas | no se borra | con límites | nunca | 0147 | 0147 | 5 |
| oferta_aviso | ofertas | no se borra | con límites | nunca | 0039 | 0039 | 3 |
| oferta_cartel | ofertas | no se borra | sí | nunca | 0114 | 0114 | 1 |
| oferta_costo_autorizado | ofertas | - | sí | sí | 0153 | 0153 | 0 |
| oferta_escalon | ofertas | - | sí | sí | 0148 | 0148 | 1 |
| oferta_item | ofertas | - | sí | sí | 0039 | 0039 | 0 |
| oferta_participante | ofertas | solo agregado | nunca | nunca | 0149 | 0149 | 4 |
| oferta_participante_vigente | ofertas | vista | - | - | 0149 | 0149 | 0 |
| outbox | shared | no se borra | con límites | nunca | 0001 | 0001 | 4 |
| pago | contabilidad | no se borra | con límites | nunca | 0007 | 0046 | 7 |
| pago_celular | contabilidad | solo agregado | nunca | nunca | 0135 | 0135 | 3 |
| pago_pendiente_proveedor | catalogo | no se borra | con límites | nunca | 0051 | 0078 | 7 |
| pago_sin_union | pagos | solo agregado | nunca | nunca | 0139 | 0139 | 3 |
| pedido_encargo | catalogo | solo agregado | nunca | nunca | 0142 | 0142 | 3 |
| pedido_encargo_cierre | catalogo | solo agregado | nunca | nunca | 0142 | 0142 | 3 |
| pedido_encargo_foto | catalogo | solo agregado | nunca | nunca | 0142 | 0142 | 3 |
| pedido_encargo_respuesta | catalogo | solo agregado | nunca | nunca | 0142 | 0142 | 4 |
| pedido_proveedor | catalogo | - | con límites | con límites | 0047 | 0137 | 5 |
| pedido_proveedor_item | catalogo | - | con límites | con límites | 0047 | 0142 | 4 |
| pedido_recepcion | catalogo | solo agregado | nunca | nunca | 0145 | 0145 | 3 |
| pedido_recepcion_foto | catalogo | solo agregado | nunca | nunca | 0145 | 0145 | 3 |
| pedido_recepcion_item | catalogo | solo agregado | nunca | nunca | 0145 | 0145 | 3 |
| primer_uso_dato | shared | - | sí | sí | 0097 | 0097 | 0 |
| producto | catalogo | no se borra | con límites | nunca | 0002 | 0127 | 11 |
| proveedor | catalogo | no se borra | sí | nunca | 0002 | 0094 | 2 |
| rubro | catalogo | no se borra | sí | nunca | 0002 | 0069 | 2 |
| secreto | shared | - | sí | sí | 0004 | 0004 | 0 |
| sinonimo | catalogo | - | sí | sí | 0042 | 0088 | 0 |
| solicitud_celular | catalogo | solo agregado | nunca | nunca | 0134 | 0134 | 3 |
| sorteo | ofertas | no se borra | con límites | nunca | 0151 | 0151 | 5 |
| sorteo_anulacion | ofertas | solo agregado | nunca | nunca | 0151 | 0151 | 3 |
| sorteo_cupon | ofertas | solo agregado | nunca | nunca | 0151 | 0151 | 3 |
| sorteo_impresion | ofertas | no se borra | con límites | nunca | 0151 | 0151 | 3 |
| sorteo_numero | ofertas | solo agregado | nunca | nunca | 0151 | 0151 | 4 |
| sorteo_premio | ofertas | - | con límites | con límites | 0151 | 0151 | 3 |
| sorteo_resultado | ofertas | solo agregado | nunca | nunca | 0151 | 0151 | 4 |
| sorteo_retiro | ofertas | solo agregado | nunca | nunca | 0151 | 0151 | 4 |
| tope_monotributo | fiscal | - | sí | sí | 0029 | 0029 | 0 |
| transferencia_a_elegir | pagos | no se borra | con límites | nunca | 0068 | 0068 | 3 |
| usuario | shared | - | sí | sí | 0001 | 0142 | 0 |
| venta | pos | no se borra | con límites | nunca | 0006 | 0138 | 15 |
| venta_contingencia | pos | solo agregado | nunca | nunca | 0138 | 0138 | 3 |
| venta_contingencia_anulada | pos | solo agregado | nunca | nunca | 0139 | 0139 | 3 |
| venta_refacturable | fiscal | vista | - | - | 0103 | 0125 | 0 |
| ventas_en_celular | pos | - | sí | sí | 0138 | 0138 | 0 |

## Triggers

| Tabla | Trigger | Cuándo | Qué hace |
| :--- | :--- | :--- | :--- |
| ajuste_cc_facturado | ajuste_cc_facturado_alta | BEFORE INSERT | impide a veces: ajuste_cc_facturado es de solo agregado |
| ajuste_cc_facturado | ajuste_cc_facturado_sin_delete | BEFORE DELETE | impide siempre: ajuste_cc_facturado es de solo agregado |
| ajuste_cc_facturado | ajuste_cc_facturado_sin_update | BEFORE UPDATE | impide siempre: ajuste_cc_facturado es de solo agregado |
| anotacion_celular | anotacion_celular_alta | BEFORE INSERT | impide a veces: anotacion_celular es de solo agregado |
| anotacion_celular | anotacion_celular_sin_delete | BEFORE DELETE | impide siempre: anotacion_celular es de solo agregado |
| anotacion_celular | anotacion_celular_sin_update | BEFORE UPDATE | impide siempre: anotacion_celular es de solo agregado |
| anulacion_cobro_cc | anulacion_cobro_cc_alta | BEFORE INSERT | impide a veces: anulacion_cobro_cc es de solo agregado; anulacion_cobro_cc: tiene que ser un cobro de cuenta aprobado y un AJUSTE del cliente, sin venta, por el mismo monto; anulacion_cobro_cc: el turno tiene que estar abierto |
| anulacion_cobro_cc | anulacion_cobro_cc_sin_delete | BEFORE DELETE | impide siempre: anulacion_cobro_cc es de solo agregado |
| anulacion_cobro_cc | anulacion_cobro_cc_sin_update | BEFORE UPDATE | impide siempre: anulacion_cobro_cc es de solo agregado |
| arqueo_detalle | arqueo_detalle_sin_delete | BEFORE DELETE | impide siempre: arqueo_detalle es de solo agregado |
| arqueo_detalle | arqueo_detalle_sin_reemplazo | BEFORE INSERT | impide a veces: arqueo_detalle es de solo agregado |
| arqueo_detalle | arqueo_detalle_sin_update | BEFORE UPDATE | impide siempre: arqueo_detalle es de solo agregado |
| asistente_adjunto | asistente_adjunto_sin_delete | BEFORE DELETE | impide siempre: asistente_adjunto es de solo agregado |
| asistente_adjunto | asistente_adjunto_sin_reemplazo | BEFORE INSERT | impide a veces: asistente_adjunto es de solo agregado |
| asistente_adjunto | asistente_adjunto_sin_update | BEFORE UPDATE | impide siempre: asistente_adjunto es de solo agregado |
| asistente_conversacion | asistente_conversacion_sin_delete | BEFORE DELETE | impide siempre: asistente_conversacion es de solo agregado |
| asistente_conversacion | asistente_conversacion_sin_reemplazo | BEFORE INSERT | impide a veces: asistente_conversacion es de solo agregado |
| asistente_conversacion | asistente_conversacion_sin_update | BEFORE UPDATE | impide siempre: asistente_conversacion es de solo agregado |
| asistente_mensaje | asistente_mensaje_sin_delete | BEFORE DELETE | impide siempre: asistente_mensaje es de solo agregado |
| asistente_mensaje | asistente_mensaje_sin_reemplazo | BEFORE INSERT | impide a veces: asistente_mensaje es de solo agregado |
| asistente_mensaje | asistente_mensaje_sin_update | BEFORE UPDATE | impide siempre: asistente_mensaje es de solo agregado |
| asistente_paso | asistente_paso_sin_delete | BEFORE DELETE | impide siempre: asistente_paso es de solo agregado |
| asistente_paso | asistente_paso_sin_reemplazo | BEFORE INSERT | impide a veces: asistente_paso es de solo agregado |
| asistente_paso | asistente_paso_sin_update | BEFORE UPDATE | impide siempre: asistente_paso es de solo agregado |
| asistente_texto_pedido | asistente_texto_pedido_sin_delete | BEFORE DELETE | impide siempre: asistente_texto_pedido es de solo agregado |
| asistente_texto_pedido | asistente_texto_pedido_sin_reemplazo | BEFORE INSERT | impide a veces: asistente_texto_pedido es de solo agregado |
| asistente_texto_pedido | asistente_texto_pedido_solo_cierre | BEFORE UPDATE | impide a veces: asistente_texto_pedido solo se cierra una vez |
| backup | backup_sin_delete | BEFORE DELETE | impide siempre: backup es de solo agregado |
| backup | backup_sin_reemplazo | BEFORE INSERT | impide a veces: backup es de solo agregado |
| backup | backup_sin_update | BEFORE UPDATE | impide siempre: backup es de solo agregado |
| backup_subida | backup_subida_id_inmutable | BEFORE UPDATE OF drive_file_id | impide a veces: backup_subida: drive_file_id no cambia una vez puesto (solo vuelve a NULL en PENDIENTE o ERROR) |
| backup_subida | backup_subida_sin_cambiar_backup | BEFORE UPDATE OF backup_id | impide a veces: backup_subida: backup_id no cambia |
| backup_subida | backup_subida_sin_delete | BEFORE DELETE | impide siempre: backup_subida es de solo agregado |
| backup_subida | backup_subida_solo_creado | BEFORE INSERT | impide a veces: solo se encola un backup CREADO |
| backup_subida | backup_subida_subido_final | BEFORE UPDATE | impide a veces: backup_subida: SUBIDO es final |
| caja_turno | caja_turno_cerrado_final | BEFORE UPDATE | impide a veces: caja_turno: un turno CERRADO no cambia |
| caja_turno | caja_turno_cierre_valido | BEFORE UPDATE | impide a veces: caja_turno: cierre sin importes válidos |
| caja_turno | caja_turno_inmutable | BEFORE UPDATE | impide a veces: caja_turno: los datos de la apertura no cambian |
| caja_turno | caja_turno_sin_delete | BEFORE DELETE | impide siempre: caja_turno es de solo agregado |
| caja_turno | caja_turno_sin_reemplazo | BEFORE INSERT | impide a veces: caja_turno es de solo agregado; caja_turno: ya hay un turno ABIERTO |
| caja_turno_mas_usado | caja_turno_mas_usado_sin_delete | BEFORE DELETE | impide siempre: caja_turno_mas_usado es de solo agregado |
| caja_turno_mas_usado | caja_turno_mas_usado_sin_reemplazo | BEFORE INSERT | impide a veces: caja_turno_mas_usado es de solo agregado |
| caja_turno_mas_usado | caja_turno_mas_usado_sin_update | BEFORE UPDATE | impide siempre: caja_turno_mas_usado es de solo agregado |
| categoria | categoria_sin_delete | BEFORE DELETE | impide siempre: categoria: baja lógica, no se borra |
| categoria | categoria_sin_reemplazo | BEFORE INSERT | impide a veces: categoria: baja lógica, no se reemplaza |
| cliente | cliente_baja_con_saldo | BEFORE UPDATE | impide a veces: cliente: no se puede dar de baja con saldo distinto de cero |
| cliente | cliente_doc_unico_update | BEFORE UPDATE OF doc_nro, activo | impide a veces: cliente: doc_nro repetido |
| cliente | cliente_id_inmutable | BEFORE UPDATE | impide a veces: cliente: id y created_at no cambian |
| cliente | cliente_sin_delete | BEFORE DELETE | impide siempre: cliente es de solo agregado |
| cliente | cliente_sin_reemplazo | BEFORE INSERT | impide a veces: cliente es de solo agregado; cliente: doc_nro repetido |
| cobro_cc_excedente | cobro_cc_excedente_alta | BEFORE INSERT | impide a veces: cobro_cc_excedente es de solo agregado |
| cobro_cc_excedente | cobro_cc_excedente_sin_delete | BEFORE DELETE | impide siempre: cobro_cc_excedente es de solo agregado |
| cobro_cc_excedente | cobro_cc_excedente_sin_update | BEFORE UPDATE | impide siempre: cobro_cc_excedente es de solo agregado |
| cobro_cc_factura | cobro_cc_factura_alta | BEFORE INSERT | impide a veces: cobro_cc_factura es de solo agregado |
| cobro_cc_factura | cobro_cc_factura_sin_delete | BEFORE DELETE | impide siempre: cobro_cc_factura es de solo agregado |
| cobro_cc_factura | cobro_cc_factura_sin_update | BEFORE UPDATE | impide siempre: cobro_cc_factura es de solo agregado |
| cobro_recibido | cobro_recibido_devuelto_no_baja | BEFORE UPDATE OF monto_devuelto_centavos | impide a veces: cobro_recibido: ese dato no cambia |
| cobro_recibido | cobro_recibido_inmutable | BEFORE UPDATE | impide a veces: cobro_recibido: ese dato no cambia |
| cobro_recibido | cobro_recibido_pagador_inmutable | BEFORE UPDATE OF nombre_pagador, medio | impide siempre: cobro_recibido: ese dato no cambia |
| cobro_recibido | cobro_recibido_sin_delete | BEFORE DELETE | impide siempre: cobro_recibido es de solo agregado |
| cobro_recibido | cobro_recibido_sin_reemplazo | BEFORE INSERT | impide a veces: cobro_recibido es de solo agregado |
| cobro_recibido | cobro_recibido_transicion | BEFORE UPDATE OF estado | impide a veces: cobro_recibido: transición no permitida |
| cobro_retencion | cobro_retencion_sin_delete | BEFORE DELETE | impide siempre: cobro_retencion es de solo agregado |
| cobro_retencion | cobro_retencion_sin_reemplazo | BEFORE INSERT | impide a veces: cobro_retencion es de solo agregado |
| cobro_retencion | cobro_retencion_sin_update | BEFORE UPDATE | impide siempre: cobro_retencion es de solo agregado |
| cobro_ticket_espera | cobro_ticket_espera_sin_delete | BEFORE DELETE | impide siempre: cobro_ticket_espera es de solo agregado |
| cobro_ticket_espera | cobro_ticket_espera_sin_reemplazo | BEFORE INSERT | impide a veces: cobro_ticket_espera es de solo agregado |
| cobro_ticket_espera | cobro_ticket_espera_sin_update | BEFORE UPDATE | impide siempre: cobro_ticket_espera es de solo agregado |
| cola_cartel | cola_cartel_final | BEFORE UPDATE | impide a veces: cola_cartel: IMPRESA y DESCARTADA son finales |
| cola_cartel | cola_cartel_inmutable | BEFORE UPDATE | impide a veces: cola_cartel: solo cambian estado, imagen (a NULL), impresa_en, intento_en y updated_at |
| cola_cartel | cola_cartel_modelo_con_oferta | BEFORE INSERT | impide a veces: cola_cartel: un modelo subido va solo con una oferta |
| cola_cartel | cola_cartel_modelo_inmutable | BEFORE UPDATE | impide a veces: cola_cartel: el modelo del cartel no cambia |
| cola_cartel | cola_cartel_sin_delete | BEFORE DELETE | impide siempre: cola_cartel no se borra |
| cola_cartel | cola_cartel_sin_reemplazo | BEFORE INSERT | impide a veces: cola_cartel no se reemplaza |
| cola_cartel | cola_cartel_tope | BEFORE INSERT | impide a veces: cola_cartel: hay 20 pendientes |
| cola_etiqueta | cola_etiqueta_final | BEFORE UPDATE | impide a veces: cola_etiqueta: IMPRESA y DESCARTADA son finales |
| cola_etiqueta | cola_etiqueta_inmutable | BEFORE UPDATE | impide a veces: cola_etiqueta: id, producto y alta no cambian |
| cola_etiqueta | cola_etiqueta_origen_coherente | BEFORE INSERT | impide a veces: cola_etiqueta: origen ASISTENTE y paso van juntos |
| cola_etiqueta | cola_etiqueta_origen_inmutable | BEFORE UPDATE | impide a veces: cola_etiqueta: origen y paso no cambian |
| cola_etiqueta | cola_etiqueta_sin_delete | BEFORE DELETE | impide siempre: cola_etiqueta no se borra |
| cola_etiqueta | cola_etiqueta_sin_reemplazo | BEFORE INSERT | impide a veces: cola_etiqueta no se reemplaza |
| comision_cobro | comision_cobro_sin_delete | BEFORE DELETE | impide siempre: comision_cobro es de solo agregado |
| comision_cobro | comision_cobro_sin_reemplazo | BEFORE INSERT | impide a veces: comision_cobro es de solo agregado |
| comision_cobro | comision_cobro_sin_update | BEFORE UPDATE | impide siempre: comision_cobro es de solo agregado |
| comision_informada | comision_informada_sin_delete | BEFORE DELETE | impide siempre: comision_informada es de solo agregado |
| comision_informada | comision_informada_sin_reemplazo | BEFORE INSERT | impide a veces: comision_informada es de solo agregado |
| comision_informada | comision_informada_sin_update | BEFORE UPDATE | impide siempre: comision_informada es de solo agregado |
| compra | compra_archivo_unico | BEFORE INSERT | impide a veces: UNIQUE constraint failed: compra.archivo_path |
| compra | compra_pedido_valido | BEFORE INSERT | impide a veces: compra: el pedido no existe, no está enviado o es de otro proveedor |
| compra | compra_sin_delete | BEFORE DELETE | impide siempre: compra es de solo agregado |
| compra | compra_sin_reemplazo | BEFORE INSERT | impide a veces: compra es de solo agregado |
| compra | compra_sin_update | BEFORE UPDATE | impide siempre: compra es de solo agregado |
| compra_anulacion | compra_anulacion_sin_delete | BEFORE DELETE | impide siempre: compra_anulacion es de solo agregado |
| compra_anulacion | compra_anulacion_sin_reemplazo | BEFORE INSERT | impide a veces: compra_anulacion es de solo agregado |
| compra_anulacion | compra_anulacion_sin_update | BEFORE UPDATE | impide siempre: compra_anulacion es de solo agregado |
| compra_item | compra_item_sin_delete | BEFORE DELETE | impide siempre: compra_item es de solo agregado |
| compra_item | compra_item_sin_reemplazo | BEFORE INSERT | impide a veces: compra_item es de solo agregado |
| compra_item | compra_item_sin_update | BEFORE UPDATE | impide siempre: compra_item es de solo agregado |
| compra_pedido_cambio | compra_pedido_cambio_alta | BEFORE INSERT | impide a veces: compra_pedido_cambio es de solo agregado; compra_pedido_cambio: la compra está anulada; compra_pedido_cambio: la compra ya está en ese pedido; compra_pedido_cambio: el pedido no existe, no está enviado o es de otro proveedor |
| compra_pedido_cambio | compra_pedido_cambio_sin_delete | BEFORE DELETE | impide siempre: compra_pedido_cambio es de solo agregado |
| compra_pedido_cambio | compra_pedido_cambio_sin_update | BEFORE UPDATE | impide siempre: compra_pedido_cambio es de solo agregado |
| comprobante_fiscal | comprobante_fiscal_alta | BEFORE INSERT | impide a veces: comprobante_fiscal es de solo agregado |
| comprobante_fiscal | comprobante_fiscal_entrega | BEFORE UPDATE OF entrega | impide a veces: comprobante_fiscal: la entrega solo existe con CAE y no vuelve a vacía |
| comprobante_fiscal | comprobante_fiscal_entrega_alta | BEFORE INSERT | impide a veces: comprobante_fiscal: la entrega solo existe con CAE |
| comprobante_fiscal | comprobante_fiscal_inmutable | BEFORE UPDATE | impide a veces: comprobante_fiscal: ese dato no cambia |
| comprobante_fiscal | comprobante_fiscal_nc_alta | BEFORE INSERT | impide a veces: comprobante_fiscal: nota de crédito inválida o por encima del saldo |
| comprobante_fiscal | comprobante_fiscal_nc_asociado | BEFORE UPDATE OF estado | impide a veces: comprobante_fiscal: el estado no coincide con las notas de crédito con CAE |
| comprobante_fiscal | comprobante_fiscal_nc_inmutable | BEFORE UPDATE OF monto_centavos, cbte_asociado_id | impide a veces: comprobante_fiscal: el monto y la factura asociada de una nota de crédito no cambian |
| comprobante_fiscal | comprobante_fiscal_nc_reintento | BEFORE UPDATE OF estado | impide a veces: comprobante_fiscal: la nota de crédito supera el saldo de la factura |
| comprobante_fiscal | comprobante_fiscal_sin_delete | BEFORE DELETE | impide siempre: comprobante_fiscal es de solo agregado |
| comprobante_fiscal | comprobante_fiscal_transicion | BEFORE UPDATE OF estado | impide a veces: comprobante_fiscal: transición no permitida |
| conciliacion_lote | conciliacion_lote_sin_delete | BEFORE DELETE | impide siempre: conciliacion_lote es de solo agregado |
| conciliacion_lote | conciliacion_lote_sin_reemplazo | BEFORE INSERT | impide a veces: conciliacion_lote es de solo agregado |
| conciliacion_lote | conciliacion_lote_sin_update | BEFORE UPDATE | impide siempre: conciliacion_lote es de solo agregado |
| conciliacion_lote | conciliacion_lote_turno_abierto | BEFORE INSERT | impide a veces: conciliacion_lote: el turno debe estar ABIERTO |
| conteo_stock | conteo_stock_alta | BEFORE INSERT | impide a veces: conteo_stock: no se pisa un conteo |
| conteo_stock | conteo_stock_sin_delete | BEFORE DELETE | impide siempre: conteo_stock no se borra |
| conteo_stock | conteo_stock_update | BEFORE UPDATE | impide a veces: conteo_stock: solo se puede cerrar, una vez |
| conteo_stock_renglon | conteo_stock_renglon_alta | BEFORE INSERT | impide a veces: conteo_stock_renglon es de solo agregado; conteo_stock_renglon: el conteo está cerrado |
| conteo_stock_renglon | conteo_stock_renglon_sin_delete | BEFORE DELETE | impide siempre: conteo_stock_renglon es de solo agregado |
| conteo_stock_renglon | conteo_stock_renglon_sin_update | BEFORE UPDATE | impide siempre: conteo_stock_renglon es de solo agregado |
| control_gondola | control_gondola_alta | BEFORE INSERT | impide a veces: control_gondola es de solo agregado |
| control_gondola | control_gondola_sin_delete | BEFORE DELETE | impide siempre: control_gondola es de solo agregado |
| control_gondola | control_gondola_sin_update | BEFORE UPDATE | impide siempre: control_gondola es de solo agregado |
| control_lote | control_lote_sin_delete | BEFORE DELETE | impide siempre: control_lote es de solo agregado |
| control_lote | control_lote_sin_reemplazo | BEFORE INSERT | impide a veces: control_lote es de solo agregado |
| control_lote | control_lote_sin_update | BEFORE UPDATE | impide siempre: control_lote es de solo agregado |
| control_lote_cierre | control_lote_cierre_alta | BEFORE INSERT | impide a veces: control_lote_cierre es de solo agregado; control_lote_cierre: el cierre tiene que ser del mismo lote y cuenta |
| control_lote_cierre | control_lote_cierre_sin_delete | BEFORE DELETE | impide siempre: control_lote_cierre es de solo agregado |
| control_lote_cierre | control_lote_cierre_sin_update | BEFORE UPDATE | impide siempre: control_lote_cierre es de solo agregado |
| correccion_deuda_inicial | correccion_deuda_inicial_alta | BEFORE INSERT | impide a veces: correccion_deuda_inicial es de solo agregado; correccion_deuda_inicial: tiene que ser un AJUSTE del cliente, sin venta, por la diferencia; correccion_deuda_inicial: la anterior no es la deuda inicial vigente |
| correccion_deuda_inicial | correccion_deuda_inicial_sin_delete | BEFORE DELETE | impide siempre: correccion_deuda_inicial es de solo agregado |
| correccion_deuda_inicial | correccion_deuda_inicial_sin_update | BEFORE UPDATE | impide siempre: correccion_deuda_inicial es de solo agregado |
| cuenta_cobro | cuenta_cobro_cuit_activo_insert | BEFORE INSERT | impide a veces: cuenta_cobro: requiere un CUIT activo |
| cuenta_cobro | cuenta_cobro_cuit_activo_update | BEFORE UPDATE OF cuit, activo | impide a veces: cuenta_cobro: requiere un CUIT activo |
| cuenta_cobro | cuenta_cobro_inmutable | BEFORE UPDATE | impide a veces: cuenta_cobro: id y created_at no cambian |
| cuenta_cobro | cuenta_cobro_mp_datos_insert | BEFORE INSERT | impide a veces: cuenta_cobro: datos de Mercado Pago incompletos |
| cuenta_cobro | cuenta_cobro_mp_datos_update | BEFORE UPDATE | impide a veces: cuenta_cobro: datos de Mercado Pago incompletos |
| cuenta_cobro | cuenta_cobro_mp_repetida_insert | BEFORE INSERT | impide a veces: cuenta_cobro: mp_user_id activo repetido |
| cuenta_cobro | cuenta_cobro_mp_repetida_update | BEFORE UPDATE | impide a veces: cuenta_cobro: mp_user_id activo repetido |
| cuenta_cobro | cuenta_cobro_nombre_unico_update | BEFORE UPDATE OF nombre, activo | impide a veces: cuenta_cobro: nombre activo repetido |
| cuenta_cobro | cuenta_cobro_sin_delete | BEFORE DELETE | impide siempre: cuenta_cobro no se borra |
| cuenta_cobro | cuenta_cobro_sin_reemplazo | BEFORE INSERT | impide a veces: cuenta_cobro: id o nombre activo repetido |
| cuit_monotributo | cuit_monotributo_baja_con_cuentas | BEFORE UPDATE OF activo | impide a veces: cuit_monotributo: no se puede dar de baja con cuentas activas |
| cuit_monotributo | cuit_monotributo_fiscal_insert | BEFORE INSERT | impide a veces: cuit_monotributo: datos fiscales, certificado o TA incoherentes |
| cuit_monotributo | cuit_monotributo_fiscal_update | BEFORE UPDATE OF punto_venta, cert_cifrado, clave_privada_cifrada, cert_vence, ta_cifrado | impide a veces: cuit_monotributo: datos fiscales, certificado o TA incoherentes |
| cuit_monotributo | cuit_monotributo_inmutable | BEFORE UPDATE | impide a veces: cuit_monotributo: cuit y created_at no cambian |
| cuit_monotributo | cuit_monotributo_sin_delete | BEFORE DELETE | impide siempre: cuit_monotributo no se borra |
| cuit_monotributo | cuit_monotributo_sin_reemplazo | BEFORE INSERT | impide a veces: cuit_monotributo: cuit duplicado |
| cuit_rubro | cuit_rubro_rubro_activo | BEFORE INSERT | impide a veces: cuit_rubro: el rubro está dado de baja |
| devolucion | devolucion_clave_solicitud_alta | BEFORE INSERT | impide a veces: devolucion: clave de solicitud repetida |
| devolucion | devolucion_sin_delete | BEFORE DELETE | impide siempre: devolucion es de solo agregado |
| devolucion | devolucion_sin_reemplazo | BEFORE INSERT | impide a veces: devolucion es de solo agregado |
| devolucion | devolucion_sin_update | BEFORE UPDATE | impide siempre: devolucion es de solo agregado |
| devolucion_item | devolucion_item_sin_delete | BEFORE DELETE | impide siempre: devolucion_item es de solo agregado |
| devolucion_item | devolucion_item_sin_reemplazo | BEFORE INSERT | impide a veces: devolucion_item es de solo agregado |
| devolucion_item | devolucion_item_sin_update | BEFORE UPDATE | impide siempre: devolucion_item es de solo agregado |
| devolucion_nc | devolucion_nc_alta | BEFORE INSERT | impide a veces: devolucion_nc es de solo agregado |
| devolucion_nc | devolucion_nc_sin_delete | BEFORE DELETE | impide siempre: devolucion_nc es de solo agregado |
| devolucion_nc | devolucion_nc_sin_update | BEFORE UPDATE | impide siempre: devolucion_nc es de solo agregado |
| devolucion_tramo | devolucion_tramo_inmutable | BEFORE UPDATE | impide a veces: devolucion_tramo: ese cambio no se permite |
| devolucion_tramo | devolucion_tramo_sin_delete | BEFORE DELETE | impide siempre: devolucion_tramo es de solo agregado |
| devolucion_tramo | devolucion_tramo_sin_reemplazo | BEFORE INSERT | impide a veces: devolucion_tramo es de solo agregado |
| diseno_publicacion | diseno_publicacion_sin_delete | BEFORE DELETE | impide siempre: diseno_publicacion no se borra: se da de baja |
| espera_transferencia_cc | espera_transferencia_cc_sin_borrado | BEFORE DELETE | impide siempre: espera_transferencia_cc es de solo agregado |
| espera_transferencia_cc | espera_transferencia_cc_sin_reemplazo | BEFORE INSERT | impide a veces: espera_transferencia_cc es de solo agregado |
| espera_transferencia_cc | espera_transferencia_cc_solo_estado | BEFORE UPDATE | impide a veces: espera_transferencia_cc: solo cambian el estado, el pago y las candidatas |
| faltante_anotado | faltante_anotado_inmutable | BEFORE UPDATE | impide a veces: faltante_anotado: solo se quita, una vez |
| faltante_anotado | faltante_anotado_nivel_fijo | BEFORE UPDATE | impide a veces: faltante_anotado: el nivel no cambia |
| faltante_anotado | faltante_anotado_sin_delete | BEFORE DELETE | impide siempre: faltante_anotado no se borra |
| faltante_anotado | faltante_anotado_sin_reemplazo | BEFORE INSERT | impide a veces: faltante_anotado no se reemplaza |
| foto_quitar_fondo_uso | foto_quitar_fondo_uso_sin_delete | BEFORE DELETE | impide siempre: foto_quitar_fondo_uso es de solo agregado |
| foto_quitar_fondo_uso | foto_quitar_fondo_uso_sin_reemplazo | BEFORE INSERT | impide a veces: foto_quitar_fondo_uso es de solo agregado |
| foto_quitar_fondo_uso | foto_quitar_fondo_uso_sin_update | BEFORE UPDATE | impide siempre: foto_quitar_fondo_uso es de solo agregado |
| historial_precio | historial_precio_sin_delete | BEFORE DELETE | impide siempre: historial_precio es de solo agregado |
| historial_precio | historial_precio_sin_reemplazo | BEFORE INSERT | impide a veces: historial_precio es de solo agregado |
| historial_precio | historial_precio_sin_update | BEFORE UPDATE | impide siempre: historial_precio es de solo agregado |
| imputacion_cc | imputacion_cc_alta | BEFORE INSERT | impide a veces: imputacion_cc es de solo agregado; imputacion_cc: un cobro anulado y su ajuste no se imputan; imputacion_cc: abono y deuda tienen que ser del mismo cliente, con abono negativo y deuda positiva; imputacion_cc: lo imputado a la deuda supera su monto; imputacion_cc: lo imputado desde el abono supera su monto; imputacion_cc: solo es facturable un PAGO imputado a un CARGO |
| imputacion_cc | imputacion_cc_sin_delete | BEFORE DELETE | impide siempre: imputacion_cc es de solo agregado |
| imputacion_cc | imputacion_cc_sin_update | BEFORE UPDATE | impide siempre: imputacion_cc es de solo agregado |
| imputacion_cc_anulada | imputacion_cc_anulada_alta | BEFORE INSERT | impide a veces: imputacion_cc_anulada es de solo agregado; imputacion_cc_anulada: la imputación no es del cobro anulado |
| imputacion_cc_anulada | imputacion_cc_anulada_sin_delete | BEFORE DELETE | impide siempre: imputacion_cc_anulada es de solo agregado |
| imputacion_cc_anulada | imputacion_cc_anulada_sin_update | BEFORE UPDATE | impide siempre: imputacion_cc_anulada es de solo agregado |
| imputacion_cc_refacturada | imputacion_cc_refacturada_alta | BEFORE INSERT | impide a veces: imputacion_cc_refacturada: alta inválida |
| imputacion_cc_refacturada | imputacion_cc_refacturada_sin_delete | BEFORE DELETE | impide siempre: imputacion_cc_refacturada es de solo agregado |
| imputacion_cc_refacturada | imputacion_cc_refacturada_sin_update | BEFORE UPDATE | impide siempre: imputacion_cc_refacturada es de solo agregado |
| intento_cobro | intento_cobro_cuenta_ocupada_cc | BEFORE INSERT | impide a veces: intento_cobro: esa cuenta ya tiene un cobro abierto |
| intento_cobro | intento_cobro_inmutable | BEFORE UPDATE | impide a veces: intento_cobro: ese dato no cambia |
| intento_cobro | intento_cobro_sin_delete | BEFORE DELETE | impide siempre: intento_cobro es de solo agregado |
| intento_cobro | intento_cobro_sin_reemplazo | BEFORE INSERT | impide a veces: intento_cobro es de solo agregado |
| intento_cobro | intento_cobro_transicion | BEFORE UPDATE OF estado | impide a veces: intento_cobro: transición no permitida |
| intento_cobro_cc | intento_cc_cuenta_ocupada | BEFORE INSERT | impide a veces: intento_cobro_cc: esa cuenta ya tiene un cobro abierto |
| intento_cobro_cc | intento_cc_inmutable | BEFORE UPDATE | impide a veces: intento_cobro_cc: ese dato no cambia |
| intento_cobro_cc | intento_cc_pago_propio | BEFORE UPDATE OF pago_id | impide a veces: intento_cobro_cc: el pago es de otro cobro |
| intento_cobro_cc | intento_cc_sin_borrado | BEFORE DELETE | impide siempre: intento_cobro_cc es de solo agregado |
| intento_cobro_cc | intento_cc_sin_reemplazo | BEFORE INSERT | impide a veces: intento_cobro_cc es de solo agregado |
| intento_cobro_cc | intento_cc_transicion | BEFORE UPDATE OF estado | impide a veces: intento_cobro_cc: transición no permitida |
| item_venta | item_venta_oferta_existe | BEFORE INSERT | impide a veces: item_venta: la oferta no existe |
| item_venta | item_venta_pausa_solo_curso | BEFORE UPDATE | impide a veces: item_venta: la pausa solo cambia con la venta en curso |
| item_venta | item_venta_por_importe_fijo | BEFORE UPDATE OF por_importe | impide a veces: item_venta: por_importe no cambia |
| item_venta | item_venta_regla_monto_fija | BEFORE UPDATE | impide a veces: item_venta: la regla del descuento por monto no cambia |
| item_venta | item_venta_sin_delete | BEFORE DELETE | impide siempre: item_venta es de solo agregado |
| item_venta | item_venta_sin_reemplazo | BEFORE INSERT | impide a veces: item_venta es de solo agregado |
| item_venta | item_venta_solo_curso | BEFORE UPDATE | impide a veces: item_venta: solo se modifica cantidad en una venta EnCurso |
| item_venta_monto | item_venta_monto_sin_delete | BEFORE DELETE | impide siempre: item_venta_monto es de solo agregado |
| item_venta_monto | item_venta_monto_sin_reemplazo | BEFORE INSERT | impide a veces: item_venta_monto es de solo agregado |
| item_venta_monto | item_venta_monto_sin_update | BEFORE UPDATE | impide siempre: item_venta_monto es de solo agregado |
| item_venta_monto | item_venta_monto_tipo | BEFORE INSERT | impide a veces: item_venta_monto: solo de una oferta por monto |
| lectura_boleta | lectura_boleta_sin_delete | BEFORE DELETE | impide siempre: lectura_boleta es de solo agregado |
| lectura_boleta | lectura_boleta_sin_reemplazo | BEFORE INSERT | impide a veces: lectura_boleta es de solo agregado |
| lectura_boleta | lectura_boleta_sin_update | BEFORE UPDATE | impide siempre: lectura_boleta es de solo agregado |
| lectura_boleta_resultado | lectura_boleta_resultado_sin_delete | BEFORE DELETE | impide siempre: lectura_boleta_resultado es de solo agregado |
| lectura_boleta_resultado | lectura_boleta_resultado_sin_reemplazo | BEFORE INSERT | impide a veces: lectura_boleta_resultado es de solo agregado |
| lectura_boleta_resultado | lectura_boleta_resultado_sin_update | BEFORE UPDATE | impide siempre: lectura_boleta_resultado es de solo agregado |
| lectura_boleta_revision | lectura_boleta_revision_sin_delete | BEFORE DELETE | impide siempre: lectura_boleta_revision es de solo agregado |
| lectura_boleta_revision | lectura_boleta_revision_sin_reemplazo | BEFORE INSERT | impide a veces: lectura_boleta_revision es de solo agregado |
| lectura_boleta_revision | lectura_boleta_revision_sin_update | BEFORE UPDATE | impide siempre: lectura_boleta_revision es de solo agregado |
| lectura_lista | lectura_lista_sin_delete | BEFORE DELETE | impide siempre: lectura_lista es de solo agregado |
| lectura_lista | lectura_lista_sin_reemplazo | BEFORE INSERT | impide a veces: lectura_lista es de solo agregado |
| lectura_lista | lectura_lista_sin_update | BEFORE UPDATE | impide siempre: lectura_lista es de solo agregado |
| lectura_lista_resultado | lectura_lista_resultado_sin_delete | BEFORE DELETE | impide siempre: lectura_lista_resultado es de solo agregado |
| lectura_lista_resultado | lectura_lista_resultado_sin_reemplazo | BEFORE INSERT | impide a veces: lectura_lista_resultado es de solo agregado |
| lectura_lista_resultado | lectura_lista_resultado_sin_update | BEFORE UPDATE | impide siempre: lectura_lista_resultado es de solo agregado |
| lista_proveedor_carga | lista_proveedor_carga_sin_delete | BEFORE DELETE | impide siempre: lista_proveedor_carga es de solo agregado |
| lista_proveedor_carga | lista_proveedor_carga_sin_reemplazo | BEFORE INSERT | impide a veces: lista_proveedor_carga es de solo agregado |
| lista_proveedor_carga | lista_proveedor_carga_sin_update | BEFORE UPDATE | impide siempre: lista_proveedor_carga es de solo agregado |
| lista_proveedor_item | lista_proveedor_item_sin_delete | BEFORE DELETE | impide siempre: lista_proveedor_item es de solo agregado |
| lista_proveedor_item | lista_proveedor_item_sin_reemplazo | BEFORE INSERT | impide a veces: lista_proveedor_item es de solo agregado |
| lista_proveedor_item | lista_proveedor_item_sin_update | BEFORE UPDATE | impide siempre: lista_proveedor_item es de solo agregado |
| log_auditoria | log_auditoria_sin_delete | BEFORE DELETE | impide siempre: log_auditoria es de solo agregado |
| log_auditoria | log_auditoria_sin_reemplazo | BEFORE INSERT | impide a veces: log_auditoria es de solo agregado |
| log_auditoria | log_auditoria_sin_update | BEFORE UPDATE | impide siempre: log_auditoria es de solo agregado |
| merma_consumo | merma_consumo_clave_solicitud_alta | BEFORE INSERT | impide a veces: merma_consumo: clave de solicitud repetida |
| merma_consumo | merma_consumo_sin_delete | BEFORE DELETE | impide siempre: merma_consumo no se borra |
| merma_consumo | merma_consumo_sin_reemplazo | BEFORE INSERT | impide a veces: merma_consumo no se reemplaza |
| merma_consumo | merma_consumo_sin_update | BEFORE UPDATE | impide siempre: merma_consumo no se edita |
| modelo_cartel | modelo_cartel_baja_final | BEFORE UPDATE | impide a veces: modelo_cartel: la baja es final |
| modelo_cartel | modelo_cartel_inmutable | BEFORE UPDATE | impide a veces: modelo_cartel: el modelo no se edita, se sube otro |
| modelo_cartel | modelo_cartel_sin_delete | BEFORE DELETE | impide siempre: modelo_cartel no se borra |
| modelo_cartel | modelo_cartel_sin_reemplazo | BEFORE INSERT | impide a veces: modelo_cartel no se reemplaza |
| modelo_cartel | modelo_cartel_tope | BEFORE INSERT | impide a veces: modelo_cartel: hay 20 modelos activos |
| modelo_cartel_fijo | modelo_cartel_fijo_sin_delete | BEFORE DELETE | impide siempre: modelo_cartel_fijo no se borra |
| modelo_etiqueta | modelo_etiqueta_baja_final | BEFORE UPDATE | impide a veces: modelo_etiqueta: la baja es final y la clásica no se da de baja |
| modelo_etiqueta | modelo_etiqueta_fabrica_fija | BEFORE UPDATE | impide a veces: modelo_etiqueta: la clave de fábrica no cambia |
| modelo_etiqueta | modelo_etiqueta_inmutable | BEFORE UPDATE | impide a veces: modelo_etiqueta: el modelo no se edita, se sube otro |
| modelo_etiqueta | modelo_etiqueta_sin_delete | BEFORE DELETE | impide siempre: modelo_etiqueta no se borra |
| modelo_etiqueta | modelo_etiqueta_sin_reemplazo | BEFORE INSERT | impide a veces: modelo_etiqueta no se reemplaza |
| modelo_etiqueta | modelo_etiqueta_tope | BEFORE INSERT | impide a veces: modelo_etiqueta: hay 20 modelos activos |
| movimiento_caja | movimiento_caja_clave_solicitud_alta | BEFORE INSERT | impide a veces: movimiento_caja: clave de solicitud repetida |
| movimiento_caja | movimiento_caja_sin_delete | BEFORE DELETE | impide siempre: movimiento_caja es de solo agregado |
| movimiento_caja | movimiento_caja_sin_reemplazo | BEFORE INSERT | impide a veces: movimiento_caja es de solo agregado |
| movimiento_caja | movimiento_caja_sin_update | BEFORE UPDATE | impide siempre: movimiento_caja es de solo agregado |
| movimiento_caja | movimiento_caja_turno_abierto | BEFORE INSERT | impide a veces: movimiento_caja: el turno no está ABIERTO |
| movimiento_cc | movimiento_cc_inmutable | BEFORE UPDATE | impide a veces: movimiento_cc es de solo agregado |
| movimiento_cc | movimiento_cc_receptor_forma | BEFORE INSERT | impide a veces: movimiento_cc: receptor incompleto o con documento inválido |
| movimiento_cc | movimiento_cc_receptor_solo_pago | BEFORE INSERT | impide a veces: movimiento_cc: solo el pago lleva receptor |
| movimiento_cc | movimiento_cc_sin_delete | BEFORE DELETE | impide siempre: movimiento_cc es de solo agregado |
| movimiento_cc | movimiento_cc_sin_reemplazo | BEFORE INSERT | impide a veces: movimiento_cc es de solo agregado |
| movimiento_stock | movimiento_stock_encadenado | BEFORE INSERT | impide a veces: movimiento_stock: el saldo anterior no coincide con el del producto |
| movimiento_stock | movimiento_stock_saldo | AFTER INSERT | escribe en producto |
| movimiento_stock | movimiento_stock_sin_delete | BEFORE DELETE | impide siempre: movimiento_stock: solo agregado |
| movimiento_stock | movimiento_stock_sin_reemplazo | BEFORE INSERT | impide a veces: movimiento_stock: no se reemplaza |
| movimiento_stock | movimiento_stock_sin_update | BEFORE UPDATE | impide siempre: movimiento_stock: solo agregado |
| nota_credito_cc | nota_credito_cc_alta | BEFORE INSERT | impide a veces: nota_credito_cc es de solo agregado |
| nota_credito_cc | nota_credito_cc_sin_delete | BEFORE DELETE | impide siempre: nota_credito_cc es de solo agregado |
| nota_credito_cc | nota_credito_cc_sin_update | BEFORE UPDATE | impide siempre: nota_credito_cc es de solo agregado |
| nota_credito_venta | nota_credito_venta_alta | BEFORE INSERT | impide a veces: nota_credito_venta es de solo agregado |
| nota_credito_venta | nota_credito_venta_sin_delete | BEFORE DELETE | impide siempre: nota_credito_venta es de solo agregado |
| nota_credito_venta | nota_credito_venta_sin_update | BEFORE UPDATE | impide siempre: nota_credito_venta es de solo agregado |
| nota_turno | nota_turno_inmutable | BEFORE UPDATE | impide a veces: nota_turno: solo se marca hecha, una vez |
| nota_turno | nota_turno_sin_delete | BEFORE DELETE | impide siempre: nota_turno no se borra |
| nota_turno | nota_turno_sin_reemplazo | BEFORE INSERT | impide a veces: nota_turno no se reemplaza |
| oferta | oferta_estados | BEFORE UPDATE | impide a veces: oferta: transicion de estado invalida |
| oferta | oferta_origen_inmutable | BEFORE UPDATE | impide a veces: oferta: el origen no cambia |
| oferta | oferta_paso_insert | BEFORE INSERT | impide a veces: oferta: paso del asistente inválido |
| oferta | oferta_paso_update | BEFORE UPDATE | impide a veces: oferta: paso del asistente inválido |
| oferta | oferta_sin_delete | BEFORE DELETE | impide siempre: oferta no se borra |
| oferta_apagada | oferta_apagada_inmutable | BEFORE UPDATE OF id, oferta_id, motivo, producto_id, costo_centavos, precio_centavos, apagada_en | impide siempre: oferta_apagada solo cambia resuelta_en y sacado |
| oferta_apagada | oferta_apagada_resuelta_fija | BEFORE UPDATE OF resuelta_en | impide a veces: oferta_apagada es de solo agregado |
| oferta_apagada | oferta_apagada_sacado_fijo | BEFORE UPDATE OF sacado_en, sacado_por | impide a veces: oferta_apagada es de solo agregado |
| oferta_apagada | oferta_apagada_sin_delete | BEFORE DELETE | impide siempre: oferta_apagada es de solo agregado |
| oferta_apagada | oferta_apagada_sin_reemplazo | BEFORE INSERT | impide a veces: oferta_apagada es de solo agregado |
| oferta_aviso | oferta_aviso_inmutable | BEFORE UPDATE | impide a veces: oferta_aviso: solo aceptado puede pasar de 0 a 1 |
| oferta_aviso | oferta_aviso_sin_delete | BEFORE DELETE | impide siempre: oferta_aviso es de solo agregado |
| oferta_aviso | oferta_aviso_sin_reemplazo | BEFORE INSERT | impide a veces: oferta_aviso es de solo agregado |
| oferta_cartel | oferta_cartel_sin_delete | BEFORE DELETE | impide siempre: oferta_cartel no se borra |
| oferta_escalon | oferta_escalon_valido | BEFORE INSERT | impide a veces: oferta_escalon: hasta 3 y solo en una escalera |
| oferta_participante | oferta_participante_sin_delete | BEFORE DELETE | impide siempre: oferta_participante es de solo agregado |
| oferta_participante | oferta_participante_sin_reemplazo | BEFORE INSERT | impide a veces: oferta_participante es de solo agregado |
| oferta_participante | oferta_participante_sin_update | BEFORE UPDATE | impide siempre: oferta_participante es de solo agregado |
| oferta_participante | oferta_participante_tipo | BEFORE INSERT | impide a veces: oferta_participante: solo en una oferta por categoría o por monto |
| outbox | outbox_inmutable | BEFORE UPDATE | impide a veces: outbox: id, evento, payload y created_at no cambian |
| outbox | outbox_procesado_final | BEFORE UPDATE | impide a veces: outbox: un evento PROCESADO no cambia |
| outbox | outbox_sin_delete | BEFORE DELETE | impide siempre: outbox es de solo agregado |
| outbox | outbox_sin_reemplazo | BEFORE INSERT | impide a veces: outbox es de solo agregado |
| pago | pago_clave_solicitud_alta | BEFORE INSERT | impide a veces: pago: clave de solicitud repetida o fuera de un cobro de cuenta |
| pago | pago_cuenta_cobro_insert | BEFORE INSERT | impide a veces: pago: cuenta_cobro_id inexistente |
| pago | pago_cuenta_cobro_update | BEFORE UPDATE OF cuenta_cobro_id | impide a veces: pago: cuenta_cobro_id inexistente |
| pago | pago_inmutable | BEFORE UPDATE | impide a veces: pago: solo puede cambiar estado o vincular id_externo desde aprobado_manual |
| pago | pago_intento_de_su_venta | BEFORE INSERT | impide a veces: pago: el intento de cobro es de otra venta o ya tiene pago |
| pago | pago_sin_delete | BEFORE DELETE | impide siempre: pago es de solo agregado |
| pago | pago_sin_reemplazo | BEFORE INSERT | impide a veces: pago es de solo agregado |
| pago_celular | pago_celular_alta | BEFORE INSERT | impide a veces: pago_celular es de solo agregado |
| pago_celular | pago_celular_sin_delete | BEFORE DELETE | impide siempre: pago_celular es de solo agregado |
| pago_celular | pago_celular_sin_update | BEFORE UPDATE | impide siempre: pago_celular es de solo agregado |
| pago_pendiente_proveedor | pago_pendiente_proveedor_compra_fija | BEFORE UPDATE | impide a veces: pago_pendiente_proveedor: la compra ligada no cambia |
| pago_pendiente_proveedor | pago_pendiente_proveedor_reabre_fijo | BEFORE UPDATE | impide a veces: pago_pendiente_proveedor: la reapertura no cambia |
| pago_pendiente_proveedor | pago_pendiente_proveedor_reabre_valido | BEFORE INSERT | impide a veces: pago_pendiente_proveedor: solo se reabre un pagado, con sus mismos datos |
| pago_pendiente_proveedor | pago_pendiente_proveedor_repite_fijo | BEFORE UPDATE | impide a veces: pago_pendiente_proveedor: la repetición no cambia |
| pago_pendiente_proveedor | pago_pendiente_proveedor_sin_delete | BEFORE DELETE | impide siempre: pago_pendiente_proveedor: solo agregado |
| pago_pendiente_proveedor | pago_pendiente_proveedor_sin_reemplazo | BEFORE INSERT | impide a veces: pago_pendiente_proveedor: no se reemplaza |
| pago_pendiente_proveedor | pago_pendiente_proveedor_transiciones | BEFORE UPDATE | impide a veces: pago_pendiente_proveedor: transición o cambio no permitido |
| pago_sin_union | pago_sin_union_alta | BEFORE INSERT | impide a veces: pago_sin_union es de solo agregado; pago_sin_union: el pago no espera un cobro |
| pago_sin_union | pago_sin_union_sin_delete | BEFORE DELETE | impide siempre: pago_sin_union es de solo agregado |
| pago_sin_union | pago_sin_union_sin_update | BEFORE UPDATE | impide siempre: pago_sin_union es de solo agregado |
| pedido_encargo | pedido_encargo_alta | BEFORE INSERT | impide a veces: pedido_encargo es de solo agregado |
| pedido_encargo | pedido_encargo_sin_delete | BEFORE DELETE | impide siempre: pedido_encargo es de solo agregado |
| pedido_encargo | pedido_encargo_sin_update | BEFORE UPDATE | impide siempre: pedido_encargo es de solo agregado |
| pedido_encargo_cierre | pedido_encargo_cierre_alta | BEFORE INSERT | impide a veces: pedido_encargo_cierre es de solo agregado |
| pedido_encargo_cierre | pedido_encargo_cierre_sin_delete | BEFORE DELETE | impide siempre: pedido_encargo_cierre es de solo agregado |
| pedido_encargo_cierre | pedido_encargo_cierre_sin_update | BEFORE UPDATE | impide siempre: pedido_encargo_cierre es de solo agregado |
| pedido_encargo_foto | pedido_encargo_foto_alta | BEFORE INSERT | impide a veces: pedido_encargo_foto es de solo agregado |
| pedido_encargo_foto | pedido_encargo_foto_sin_delete | BEFORE DELETE | impide siempre: pedido_encargo_foto es de solo agregado |
| pedido_encargo_foto | pedido_encargo_foto_sin_update | BEFORE UPDATE | impide siempre: pedido_encargo_foto es de solo agregado |
| pedido_encargo_respuesta | pedido_encargo_respuesta_alta | BEFORE INSERT | impide a veces: pedido_encargo_respuesta es de solo agregado |
| pedido_encargo_respuesta | pedido_encargo_respuesta_del_pedido | BEFORE INSERT | impide a veces: pedido_encargo_respuesta: el renglón es de otro pedido |
| pedido_encargo_respuesta | pedido_encargo_respuesta_sin_delete | BEFORE DELETE | impide siempre: pedido_encargo_respuesta es de solo agregado |
| pedido_encargo_respuesta | pedido_encargo_respuesta_sin_update | BEFORE UPDATE | impide siempre: pedido_encargo_respuesta es de solo agregado |
| pedido_proveedor | pedido_proveedor_anular_sin_compras | BEFORE UPDATE | impide a veces: pedido_proveedor: con compras vinculadas solo se marca recibido |
| pedido_proveedor | pedido_proveedor_envio_fijo | BEFORE UPDATE | impide a veces: pedido_proveedor: los datos del envío no cambian |
| pedido_proveedor | pedido_proveedor_sin_delete | BEFORE DELETE | impide a veces: pedido_proveedor: solo se descarta un borrador |
| pedido_proveedor | pedido_proveedor_sin_reemplazo | BEFORE INSERT | impide a veces: pedido_proveedor: no se reemplaza |
| pedido_proveedor | pedido_proveedor_transiciones | BEFORE UPDATE | impide a veces: pedido_proveedor: transición o cambio no permitido |
| pedido_proveedor_item | pedido_proveedor_item_sin_reemplazo | BEFORE INSERT | impide a veces: pedido_proveedor_item: no se reemplaza |
| pedido_proveedor_item | pedido_proveedor_item_solo_borrador_delete | BEFORE DELETE | impide a veces: pedido_proveedor_item: el pedido ya no es un borrador |
| pedido_proveedor_item | pedido_proveedor_item_solo_borrador_insert | BEFORE INSERT | impide a veces: pedido_proveedor_item: el pedido ya no es un borrador |
| pedido_proveedor_item | pedido_proveedor_item_solo_borrador_update | BEFORE UPDATE | impide a veces: pedido_proveedor_item: el pedido ya no es un borrador |
| pedido_recepcion | pedido_recepcion_alta | BEFORE INSERT | impide a veces: pedido_recepcion es de solo agregado; pedido_recepcion: el pedido no está enviado |
| pedido_recepcion | pedido_recepcion_sin_delete | BEFORE DELETE | impide siempre: pedido_recepcion es de solo agregado |
| pedido_recepcion | pedido_recepcion_sin_update | BEFORE UPDATE | impide siempre: pedido_recepcion es de solo agregado |
| pedido_recepcion_foto | pedido_recepcion_foto_alta | BEFORE INSERT | impide a veces: pedido_recepcion_foto es de solo agregado |
| pedido_recepcion_foto | pedido_recepcion_foto_sin_delete | BEFORE DELETE | impide siempre: pedido_recepcion_foto es de solo agregado |
| pedido_recepcion_foto | pedido_recepcion_foto_sin_update | BEFORE UPDATE | impide siempre: pedido_recepcion_foto es de solo agregado |
| pedido_recepcion_item | pedido_recepcion_item_alta | BEFORE INSERT | impide a veces: pedido_recepcion_item es de solo agregado; pedido_recepcion_item: el renglón es de otro pedido |
| pedido_recepcion_item | pedido_recepcion_item_sin_delete | BEFORE DELETE | impide siempre: pedido_recepcion_item es de solo agregado |
| pedido_recepcion_item | pedido_recepcion_item_sin_update | BEFORE UPDATE | impide siempre: pedido_recepcion_item es de solo agregado |
| producto | producto_alta_oferta_grupo | AFTER INSERT | escribe en oferta_item |
| producto | producto_contenido_neto_alta | BEFORE INSERT | impide a veces: producto: el contenido neto lleva cantidad y unidad, y solo va en productos por unidad |
| producto | producto_contenido_neto_cambio | BEFORE UPDATE OF contenido_milesimas, unidad_contenido, tipo | impide a veces: producto: el contenido neto lleva cantidad y unidad, y solo va en productos por unidad |
| producto | producto_entra_oferta_grupo | AFTER UPDATE OF grupo_precio_id | escribe en oferta_item |
| producto | producto_grupo_solo_normal_ins | BEFORE INSERT | impide a veces: producto: solo los productos normales van en un grupo de precio |
| producto | producto_grupo_solo_normal_upd | BEFORE UPDATE | impide a veces: producto: solo los productos normales van en un grupo de precio |
| producto | producto_sale_oferta_grupo | AFTER UPDATE OF grupo_precio_id | escribe en oferta_item |
| producto | producto_sin_delete | BEFORE DELETE | impide siempre: producto: baja lógica, no se borra |
| producto | producto_sin_reemplazo | BEFORE INSERT | impide a veces: producto: baja lógica, no se reemplaza |
| producto | producto_sin_stock_inicial | BEFORE INSERT | impide a veces: producto: nace sin stock |
| producto | producto_stock_solo_por_movimiento | BEFORE UPDATE OF stock_milesimas | impide a veces: producto: el stock solo se mueve con un movimiento |
| proveedor | proveedor_sin_delete | BEFORE DELETE | impide siempre: proveedor: baja lógica, no se borra |
| proveedor | proveedor_sin_reemplazo | BEFORE INSERT | impide a veces: proveedor: baja lógica, no se reemplaza |
| rubro | rubro_sin_delete | BEFORE DELETE | impide siempre: rubro: baja lógica, no se borra |
| rubro | rubro_sin_reemplazo | BEFORE INSERT | impide a veces: rubro: baja lógica, no se reemplaza |
| solicitud_celular | solicitud_celular_alta | BEFORE INSERT | impide a veces: solicitud_celular es de solo agregado |
| solicitud_celular | solicitud_celular_sin_delete | BEFORE DELETE | impide siempre: solicitud_celular es de solo agregado |
| solicitud_celular | solicitud_celular_sin_update | BEFORE UPDATE | impide siempre: solicitud_celular es de solo agregado |
| sorteo | sorteo_condiciones_fijas | BEFORE UPDATE | impide a veces: el sorteo ya entregó números |
| sorteo | sorteo_sin_delete | BEFORE DELETE | impide siempre: sorteo no se borra |
| sorteo | sorteo_sin_reemplazo | BEFORE INSERT | impide a veces: sorteo no se reemplaza |
| sorteo | sorteo_sin_superposicion_alta | BEFORE INSERT | impide a veces: ya hay un sorteo activo en esas fechas |
| sorteo | sorteo_sin_superposicion_cambio | BEFORE UPDATE OF estado, compras_desde, compras_hasta | impide a veces: ya hay un sorteo activo en esas fechas |
| sorteo_anulacion | sorteo_anulacion_sin_delete | BEFORE DELETE | impide siempre: sorteo_anulacion es de solo agregado |
| sorteo_anulacion | sorteo_anulacion_sin_reemplazo | BEFORE INSERT | impide a veces: sorteo_anulacion es de solo agregado |
| sorteo_anulacion | sorteo_anulacion_sin_update | BEFORE UPDATE | impide siempre: sorteo_anulacion es de solo agregado |
| sorteo_cupon | sorteo_cupon_sin_delete | BEFORE DELETE | impide siempre: sorteo_cupon es de solo agregado |
| sorteo_cupon | sorteo_cupon_sin_reemplazo | BEFORE INSERT | impide a veces: sorteo_cupon es de solo agregado |
| sorteo_cupon | sorteo_cupon_sin_update | BEFORE UPDATE | impide siempre: sorteo_cupon es de solo agregado |
| sorteo_impresion | sorteo_impresion_inmutable | BEFORE UPDATE | impide a veces: en sorteo_impresion solo se marca impreso_en, una vez |
| sorteo_impresion | sorteo_impresion_sin_delete | BEFORE DELETE | impide siempre: sorteo_impresion es de solo agregado |
| sorteo_impresion | sorteo_impresion_sin_reemplazo | BEFORE INSERT | impide a veces: sorteo_impresion es de solo agregado |
| sorteo_numero | sorteo_numero_de_su_cupon | BEFORE INSERT | impide a veces: el número no es de ese cupón |
| sorteo_numero | sorteo_numero_sin_delete | BEFORE DELETE | impide siempre: sorteo_numero es de solo agregado |
| sorteo_numero | sorteo_numero_sin_reemplazo | BEFORE INSERT | impide a veces: sorteo_numero es de solo agregado |
| sorteo_numero | sorteo_numero_sin_update | BEFORE UPDATE | impide siempre: sorteo_numero es de solo agregado |
| sorteo_premio | sorteo_premio_fijo_alta | BEFORE INSERT | impide a veces: el premio no se puede cambiar |
| sorteo_premio | sorteo_premio_fijo_baja | BEFORE DELETE | impide a veces: el premio no se puede cambiar |
| sorteo_premio | sorteo_premio_fijo_cambio | BEFORE UPDATE | impide a veces: el premio no se puede cambiar |
| sorteo_resultado | sorteo_resultado_sin_delete | BEFORE DELETE | impide siempre: sorteo_resultado es de solo agregado |
| sorteo_resultado | sorteo_resultado_sin_reemplazo | BEFORE INSERT | impide a veces: sorteo_resultado es de solo agregado |
| sorteo_resultado | sorteo_resultado_sin_retiro_previo | BEFORE INSERT | impide a veces: no se puede elegir ese ganador |
| sorteo_resultado | sorteo_resultado_sin_update | BEFORE UPDATE | impide siempre: sorteo_resultado es de solo agregado |
| sorteo_retiro | sorteo_retiro_del_vigente | BEFORE INSERT | impide a veces: ese premio no se puede retirar |
| sorteo_retiro | sorteo_retiro_sin_delete | BEFORE DELETE | impide siempre: sorteo_retiro es de solo agregado |
| sorteo_retiro | sorteo_retiro_sin_reemplazo | BEFORE INSERT | impide a veces: sorteo_retiro es de solo agregado |
| sorteo_retiro | sorteo_retiro_sin_update | BEFORE UPDATE | impide siempre: sorteo_retiro es de solo agregado |
| transferencia_a_elegir | transferencia_a_elegir_alta | BEFORE INSERT | impide a veces: transferencia_a_elegir es de solo agregado |
| transferencia_a_elegir | transferencia_a_elegir_cambio | BEFORE UPDATE | impide a veces: transferencia_a_elegir: solo se resuelve una vez |
| transferencia_a_elegir | transferencia_a_elegir_sin_delete | BEFORE DELETE | impide siempre: transferencia_a_elegir es de solo agregado |
| venta | venta_cliente_insert | BEFORE INSERT | impide a veces: venta: cliente_id inexistente |
| venta | venta_cliente_update | BEFORE UPDATE OF cliente_id | impide a veces: venta: cliente_id inexistente |
| venta | venta_contingencia_fija | BEFORE UPDATE | impide a veces: venta: el origen y su clave no cambian |
| venta | venta_contingencia_insert | BEFORE INSERT | impide a veces: venta: clave de contingencia repetida o fuera de una venta sin sistema |
| venta | venta_en_curso_unica_update | BEFORE UPDATE | impide a veces: venta: ya hay un ticket EnCurso en este dispositivo |
| venta | venta_estado_final | BEFORE UPDATE | impide a veces: venta: estado final inmutable |
| venta | venta_inmutable_identidad | BEFORE UPDATE | impide a veces: venta: los datos de identidad no cambian |
| venta | venta_nota_solo_curso | BEFORE UPDATE OF nota | impide a veces: venta: la nota solo se cambia con la venta EnCurso |
| venta | venta_receptor_estado | BEFORE UPDATE OF receptor_doc_tipo, receptor_doc_nro, receptor_condicion_iva | impide a veces: venta: el receptor ya no se puede cambiar |
| venta | venta_receptor_forma | BEFORE UPDATE OF receptor_doc_tipo, receptor_doc_nro, receptor_condicion_iva | impide a veces: venta: receptor incompleto o con documento inválido |
| venta | venta_receptor_forma_insert | BEFORE INSERT | impide a veces: venta: receptor incompleto o con documento inválido |
| venta | venta_receptor_tope | BEFORE UPDATE OF receptor_tope_centavos | impide a veces: venta: el tope congelado no se puede cambiar |
| venta | venta_sena_abierta | BEFORE UPDATE OF sena | impide a veces: venta: la seña solo se cambia con el ticket abierto o en espera |
| venta | venta_sin_delete | BEFORE DELETE | impide siempre: venta es de solo agregado |
| venta | venta_sin_reemplazo | BEFORE INSERT | impide a veces: venta es de solo agregado |
| venta_contingencia | venta_contingencia_alta | BEFORE INSERT | impide a veces: venta_contingencia es de solo agregado; venta_contingencia: la venta no es sin sistema |
| venta_contingencia | venta_contingencia_sin_delete | BEFORE DELETE | impide siempre: venta_contingencia es de solo agregado |
| venta_contingencia | venta_contingencia_sin_update | BEFORE UPDATE | impide siempre: venta_contingencia es de solo agregado |
| venta_contingencia_anulada | venta_contingencia_anulada_alta | BEFORE INSERT | impide a veces: venta_contingencia_anulada es de solo agregado |
| venta_contingencia_anulada | venta_contingencia_anulada_sin_delete | BEFORE DELETE | impide siempre: venta_contingencia_anulada es de solo agregado |
| venta_contingencia_anulada | venta_contingencia_anulada_sin_update | BEFORE UPDATE | impide siempre: venta_contingencia_anulada es de solo agregado |

## Índices únicos

| Tabla | Columnas | Solo si | Índice |
| :--- | :--- | :--- | :--- |
| anotacion_celular | clave | - | en la tabla |
| anulacion_cobro_cc | clave_solicitud | - | en la tabla |
| anulacion_cobro_cc | movimiento_cc_id | - | en la tabla |
| anulacion_cobro_cc | pago_id | - | en la tabla |
| asistente_adjunto | mensaje_id | - | en la tabla |
| asistente_paso | mensaje_id, numero | - | asistente_paso_mensaje_numero |
| backup | turno_id | - | en la tabla |
| caja_turno | estado | estado = 'ABIERTO' | caja_turno_un_abierto |
| caja_turno_mas_usado | turno_id, producto_id | - | en la tabla |
| categoria | rubro_id, nombre | deleted_at IS NULL | categoria_nombre_activo |
| cliente | doc_nro | doc_nro IS NOT NULL AND activo = 1 | cliente_doc_nro_activo |
| cobro_recibido | id_externo | - | en la tabla |
| cobro_recibido | pago_id | pago_id IS NOT NULL | cobro_recibido_pago |
| cola_cartel | huella | estado = 'PENDIENTE' | cola_cartel_pendiente |
| cola_etiqueta | producto_id | estado = 'PENDIENTE' | cola_etiqueta_pendiente |
| comision_informada | id_externo | - | en la tabla |
| compra | clave_solicitud | - | en la tabla |
| compra_item | compra_id, producto_id | - | en la tabla |
| comprobante_fiscal | cobro_recibido_id | tipo_cbte = 11 AND cobro_recibido_id IS NOT NULL AND estado <> 'Descartado' | comprobante_fiscal_cobro_vigente |
| comprobante_fiscal | cuit, punto_venta, tipo_cbte | numero IS NOT NULL AND cae IS NULL AND estado = 'PendienteCAE' | comprobante_fiscal_en_vuelo |
| comprobante_fiscal | cuit, punto_venta, tipo_cbte, numero | numero IS NOT NULL | comprobante_fiscal_numero |
| comprobante_fiscal | pago_id | pago_id IS NOT NULL AND tipo_cbte = 11 AND estado NOT IN ('Descartado', 'AnuladaConNC') | comprobante_fiscal_pago |
| comprobante_fiscal | venta_id | tipo_cbte = 11 AND pago_id IS NULL AND cobro_recibido_id IS NULL AND venta_id IS NOT NULL AND estado NOT IN ('Descartado', 'ConNCParcial', 'AnuladaConNC') | comprobante_fiscal_c_venta |
| conciliacion_lote | turno_id, cuenta_cobro_id, lote | - | en la tabla |
| conteo_stock | (expresión) | cierre IS NULL | conteo_stock_abierto |
| conteo_stock_renglon | clave_solicitud | - | en la tabla |
| correccion_deuda_inicial | clave_solicitud | - | en la tabla |
| cuenta_cobro | mp_user_id | activo = 1 AND tipo = 'MP' | cuenta_cobro_mp_user_activo |
| cuenta_cobro | nombre | activo = 1 | cuenta_cobro_nombre_activo |
| devolucion | clave_solicitud | clave_solicitud IS NOT NULL | devolucion_clave_solicitud |
| devolucion_item | devolucion_id, item_venta_id | - | en la tabla |
| devolucion_nc | devolucion_id, comprobante_id | - | en la tabla |
| devolucion_nc | nota_credito_id | - | en la tabla |
| devolucion_tramo | clave_idempotencia | - | en la tabla |
| devolucion_tramo | intento_id | - | en la tabla |
| diseno_publicacion | nombre_clave | activo = 1 | diseno_publicacion_nombre |
| dispositivo | token_hash | token_hash IS NOT NULL | dispositivo_token_hash |
| espera_transferencia_cc | clave_solicitud | - | en la tabla |
| espera_transferencia_cc | cliente_id | estado = 'EsperandoPago' | espera_transferencia_cc_abierta |
| facturado_externo | cuit, mes | - | en la tabla |
| grupo_precio | (expresión) | - | grupo_precio_nombre |
| impuesto_compra | (expresión) | activo = 1 | impuesto_compra_nombre |
| intento_cobro | cuenta_cobro_id | estado IN ('Creado', 'EsperandoPago', 'Timeout') | intento_abierto_cuenta |
| intento_cobro | external_reference | - | en la tabla |
| intento_cobro | idempotency_key | - | en la tabla |
| intento_cobro | venta_id | estado IN ('Creado', 'EsperandoPago', 'Timeout') | intento_abierto_venta |
| intento_cobro | venta_id, numero | - | en la tabla |
| intento_cobro_cc | clave_solicitud | - | en la tabla |
| intento_cobro_cc | cuenta_cobro_id | estado IN ('Creado', 'EsperandoPago', 'Timeout') | intento_cc_abierto_cuenta |
| intento_cobro_cc | external_reference | - | en la tabla |
| intento_cobro_cc | idempotency_key | - | en la tabla |
| intento_cobro_cc | pago_id | - | en la tabla |
| lectura_boleta | boleta_token | - | en la tabla |
| lectura_lista | lista_token | - | en la tabla |
| lista_proveedor_carga | clave_solicitud | - | en la tabla |
| lista_proveedor_carga | lista_token | - | en la tabla |
| lista_proveedor_item | carga_id, producto_id | - | en la tabla |
| merma_consumo | clave_solicitud | clave_solicitud IS NOT NULL | merma_consumo_clave_solicitud |
| modelo_cartel | (expresión) | activo = 1 | modelo_cartel_nombre_activo |
| modelo_etiqueta | (expresión) | activo = 1 | modelo_etiqueta_nombre_activo |
| modelo_etiqueta | (expresión) | svg IS NULL | modelo_etiqueta_una_clasica |
| modelo_etiqueta | predeterminado | predeterminado = 1 | modelo_etiqueta_un_predeterminado |
| movimiento_caja | clave_solicitud | clave_solicitud IS NOT NULL | movimiento_caja_clave_solicitud |
| movimiento_stock | clave_solicitud | tipo = 'AJUSTE' | movimiento_stock_ajuste |
| movimiento_stock | compra_id, producto_id | tipo = 'COMPRA' | movimiento_stock_compra |
| movimiento_stock | devolucion_id, item_venta_id | tipo = 'DEVOLUCION' | movimiento_stock_devolucion |
| movimiento_stock | item_venta_id | tipo = 'VENTA' | movimiento_stock_venta |
| nota_credito_cc | clave_solicitud | - | en la tabla |
| nota_credito_cc | nota_credito_id | - | en la tabla |
| nota_credito_venta | clave_solicitud | - | en la tabla |
| nota_credito_venta | nota_credito_id | - | en la tabla |
| oferta | clave_solicitud | clave_solicitud IS NOT NULL | oferta_clave_solicitud |
| oferta_apagada | oferta_id | resuelta_en IS NULL | oferta_apagada_abierta |
| oferta_aviso | venta_id, oferta_id | - | en la tabla |
| pago | clave_solicitud | clave_solicitud IS NOT NULL | pago_clave_solicitud |
| pago | id_externo | id_externo IS NOT NULL | pago_id_externo |
| pago | intento_cobro_id | intento_cobro_id IS NOT NULL | pago_intento_cobro |
| pago_pendiente_proveedor | clave_solicitud | - | en la tabla |
| pago_pendiente_proveedor | compra_id | compra_id IS NOT NULL AND reabre_pago_id IS NULL | pago_pendiente_proveedor_compra |
| pago_pendiente_proveedor | origen_id | origen_id IS NOT NULL | pago_pendiente_proveedor_origen |
| pago_pendiente_proveedor | reabre_pago_id | reabre_pago_id IS NOT NULL | pago_pendiente_proveedor_reabre |
| pedido_encargo | clave_solicitud | - | en la tabla |
| pedido_encargo_foto | pedido_id, sha256 | - | en la tabla |
| pedido_proveedor | clave_solicitud | clave_solicitud IS NOT NULL | pedido_proveedor_clave_solicitud |
| pedido_proveedor_item | pedido_id, producto_id | - | en la tabla |
| pedido_recepcion | clave_solicitud | - | en la tabla |
| pedido_recepcion_foto | pedido_id, sha256 | - | en la tabla |
| producto | codigo_generico | codigo_generico IS NOT NULL AND activo = 1 | producto_generico_activo |
| producto | plu | plu IS NOT NULL AND activo = 1 | producto_plu_activo |
| producto | referencia | referencia IS NOT NULL AND activo = 1 | producto_referencia_activo |
| proveedor | nombre | activo = 1 | proveedor_nombre_activo |
| rubro | nombre | deleted_at IS NULL | rubro_nombre_activo |
| sinonimo | termino, tipo, (expresión), (expresión) | deleted_at IS NULL | sinonimo_unico |
| solicitud_celular | clave_solicitud | - | en la tabla |
| sorteo | clave_solicitud | - | en la tabla |
| sorteo_anulacion | sorteo_numero_id | - | en la tabla |
| sorteo_cupon | clave_solicitud | - | en la tabla |
| sorteo_cupon | venta_id | - | en la tabla |
| sorteo_impresion | clave_solicitud | - | en la tabla |
| sorteo_numero | sorteo_id, numero | - | en la tabla |
| sorteo_premio | sorteo_id, producto_id | - | en la tabla |
| sorteo_resultado | clave_solicitud | - | en la tabla |
| sorteo_resultado | sorteo_id, orden | - | en la tabla |
| sorteo_resultado | sorteo_numero_id | - | en la tabla |
| sorteo_retiro | clave_solicitud | - | en la tabla |
| sorteo_retiro | sorteo_resultado_id | - | en la tabla |
| tope_monotributo | categoria, vigencia_desde | - | en la tabla |
| venta | clave_contingencia | clave_contingencia IS NOT NULL | venta_clave_contingencia |
| venta | dispositivo_id | estado = 'EnCurso' | venta_en_curso_dispositivo |
| venta | numero_ticket | - | en la tabla |
