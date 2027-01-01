# Columnas

GENERADO, no editar a mano. Se regenera con `python3 scripts/documentacion/generar.py`.
1187 columnas de tablas y vistas, tal como quedan con todas las migraciones aplicadas.
Ejemplos: `grep '^| pago\.' docs/sistema/generado/columnas.md` (una tabla) y `grep '| pago.id |' docs/sistema/generado/columnas.md`
(quién la referencia). Los valores permitidos (`CHECK`) están en las migraciones: `tablas.md` dice cuáles.

| Columna | Tipo | Notas | Referencia a |
| :--- | :--- | :--- | :--- |
| ajuste_cc_facturado.movimiento_id | INTEGER | clave primaria | movimiento_cc.id |
| ajuste_cc_facturado.cargo_movimiento_id | INTEGER | obligatoria | movimiento_cc.id |
| ajuste_cc_facturado.monto_centavos | INTEGER | obligatoria | - |
| ajuste_cc_facturado.created_at | TEXT | obligatoria | - |
| ajuste_sistema.clave | TEXT | clave primaria | - |
| ajuste_sistema.valor | INTEGER | obligatoria | - |
| ajuste_sistema.updated_at | TEXT | obligatoria | - |
| anotacion_celular.id | INTEGER | clave primaria | - |
| anotacion_celular.clave | TEXT | obligatoria | - |
| anotacion_celular.tipo | TEXT | obligatoria | - |
| anotacion_celular.huella | TEXT | obligatoria | - |
| anotacion_celular.usuario_id | INTEGER | obligatoria | usuario.id |
| anotacion_celular.subida_por | INTEGER | obligatoria | usuario.id |
| anotacion_celular.dispositivo_id | INTEGER | obligatoria | dispositivo.id |
| anotacion_celular.anotada_en | TEXT | obligatoria | - |
| anotacion_celular.created_at | TEXT | obligatoria | - |
| anulacion_cobro_cc.id | INTEGER | clave primaria | - |
| anulacion_cobro_cc.pago_id | INTEGER | obligatoria | pago.id |
| anulacion_cobro_cc.movimiento_cc_id | INTEGER | obligatoria | movimiento_cc.id |
| anulacion_cobro_cc.turno_id | INTEGER | obligatoria | caja_turno.id |
| anulacion_cobro_cc.monto_centavos | INTEGER | obligatoria | - |
| anulacion_cobro_cc.motivo | TEXT | obligatoria | - |
| anulacion_cobro_cc.usuario_id | INTEGER | obligatoria | usuario.id |
| anulacion_cobro_cc.autorizado_por | INTEGER | obligatoria | usuario.id |
| anulacion_cobro_cc.clave_solicitud | TEXT | obligatoria | - |
| anulacion_cobro_cc.created_at | TEXT | obligatoria | - |
| arca_condicion_iva.id | INTEGER | clave primaria | - |
| arca_condicion_iva.descripcion | TEXT | obligatoria | - |
| arca_condicion_iva.actualizado_at | TEXT | obligatoria | - |
| arqueo_detalle.turno_id | INTEGER | clave primaria | caja_turno.id |
| arqueo_detalle.detalle_json | TEXT | obligatoria | - |
| arqueo_detalle.created_at | TEXT | obligatoria | - |
| asistente_adjunto.id | INTEGER | clave primaria | - |
| asistente_adjunto.conversacion_id | INTEGER | obligatoria | asistente_conversacion.id |
| asistente_adjunto.mensaje_id | INTEGER | obligatoria | asistente_mensaje.id |
| asistente_adjunto.tipo | TEXT | obligatoria | - |
| asistente_adjunto.proveedor_id | INTEGER | obligatoria | proveedor.id |
| asistente_adjunto.mime | TEXT | obligatoria | - |
| asistente_adjunto.bytes | INTEGER | obligatoria | - |
| asistente_adjunto.sha256 | TEXT | obligatoria | - |
| asistente_adjunto.created_at | TEXT | obligatoria | - |
| asistente_adjunto.nombre | TEXT | - | - |
| asistente_conversacion.id | INTEGER | clave primaria | - |
| asistente_conversacion.usuario_id | INTEGER | obligatoria | usuario.id |
| asistente_conversacion.dispositivo_id | INTEGER | obligatoria | dispositivo.id |
| asistente_conversacion.created_at | TEXT | obligatoria | - |
| asistente_mensaje.id | INTEGER | clave primaria | - |
| asistente_mensaje.conversacion_id | INTEGER | obligatoria | asistente_conversacion.id |
| asistente_mensaje.rol | TEXT | obligatoria | - |
| asistente_mensaje.texto | TEXT | obligatoria | - |
| asistente_mensaje.estado | TEXT | - | - |
| asistente_mensaje.modelo | TEXT | - | - |
| asistente_mensaje.created_at | TEXT | obligatoria | - |
| asistente_paso.id | INTEGER | clave primaria | - |
| asistente_paso.conversacion_id | INTEGER | obligatoria | asistente_conversacion.id |
| asistente_paso.mensaje_id | INTEGER | obligatoria | asistente_mensaje.id |
| asistente_paso.numero | INTEGER | obligatoria | - |
| asistente_paso.herramienta | TEXT | obligatoria | - |
| asistente_paso.argumentos_json | TEXT | obligatoria | - |
| asistente_paso.estado | TEXT | obligatoria | - |
| asistente_paso.resultado_json | TEXT | obligatoria | - |
| asistente_paso.filas | INTEGER | obligatoria | - |
| asistente_paso.recortado | INTEGER | obligatoria | - |
| asistente_paso.created_at | TEXT | obligatoria | - |
| asistente_texto_pedido.id | INTEGER | clave primaria | - |
| asistente_texto_pedido.usuario_id | INTEGER | obligatoria | usuario.id |
| asistente_texto_pedido.dispositivo_id | INTEGER | obligatoria | dispositivo.id |
| asistente_texto_pedido.datos_json | TEXT | obligatoria | - |
| asistente_texto_pedido.estado | TEXT | obligatoria | - |
| asistente_texto_pedido.texto | TEXT | - | - |
| asistente_texto_pedido.created_at | TEXT | obligatoria | - |
| backup.id | INTEGER | clave primaria | - |
| backup.turno_id | INTEGER | - | caja_turno.id |
| backup.origen | TEXT | obligatoria | - |
| backup.estado | TEXT | obligatoria | - |
| backup.archivo | TEXT | - | - |
| backup.tamano_bytes | INTEGER | - | - |
| backup.sha256 | TEXT | - | - |
| backup.error | TEXT | - | - |
| backup.created_at | TEXT | obligatoria | - |
| backup_subida.backup_id | INTEGER | clave primaria | backup.id |
| backup_subida.estado | TEXT | obligatoria | - |
| backup_subida.drive_file_id | TEXT | - | - |
| backup_subida.intentos | INTEGER | obligatoria, por defecto 0 | - |
| backup_subida.proximo_intento | TEXT | - | - |
| backup_subida.ultimo_intento_en | TEXT | - | - |
| backup_subida.ultimo_error | TEXT | - | - |
| backup_subida.subido_en | TEXT | - | - |
| backup_subida.created_at | TEXT | obligatoria | - |
| backup_subida.updated_at | TEXT | obligatoria | - |
| cache_ean.codigo | TEXT | clave primaria | - |
| cache_ean.fuente | TEXT | obligatoria | - |
| cache_ean.respuesta_json | TEXT | obligatoria | - |
| cache_ean.consultado_en | TEXT | obligatoria | - |
| caja_turno.id | INTEGER | clave primaria | - |
| caja_turno.usuario_id | INTEGER | obligatoria | usuario.id |
| caja_turno.dispositivo_id | INTEGER | obligatoria | dispositivo.id |
| caja_turno.estado | TEXT | obligatoria | - |
| caja_turno.fondo_fijo_centavos | INTEGER | obligatoria | - |
| caja_turno.esperado_efectivo_centavos | INTEGER | - | - |
| caja_turno.contado_efectivo_centavos | INTEGER | - | - |
| caja_turno.diferencia_centavos | INTEGER | - | - |
| caja_turno.apertura | TEXT | obligatoria | - |
| caja_turno.cierre | TEXT | - | - |
| caja_turno.created_at | TEXT | obligatoria | - |
| caja_turno.nota_cierre | TEXT | - | - |
| caja_turno_mas_usado.turno_id | INTEGER | clave primaria | caja_turno.id |
| caja_turno_mas_usado.posicion | INTEGER | clave primaria | - |
| caja_turno_mas_usado.producto_id | INTEGER | obligatoria | producto.id |
| caja_turno_mas_usado.created_at | TEXT | obligatoria | - |
| cargo_cc_facturacion.movimiento_id | INTEGER | - | - |
| cargo_cc_facturacion.facturado | - | - | - |
| cargo_cc_facturacion.refacturable_centavos | - | - | - |
| categoria.id | INTEGER | clave primaria | - |
| categoria.rubro_id | INTEGER | obligatoria | rubro.id |
| categoria.nombre | TEXT | obligatoria | - |
| categoria.margen_objetivo_pb | INTEGER | obligatoria | - |
| categoria.created_at | TEXT | obligatoria | - |
| categoria.updated_at | TEXT | obligatoria | - |
| categoria.deleted_at | TEXT | - | - |
| categoria.controla_stock | INTEGER | obligatoria, por defecto 0 | - |
| cliente.id | INTEGER | clave primaria | - |
| cliente.nombre | TEXT | obligatoria | - |
| cliente.telefono | TEXT | - | - |
| cliente.doc_nro | TEXT | - | - |
| cliente.limite_centavos | INTEGER | obligatoria, por defecto 0 | - |
| cliente.activo | INTEGER | obligatoria, por defecto 1 | - |
| cliente.created_at | TEXT | obligatoria | - |
| cliente.updated_at | TEXT | obligatoria | - |
| cliente.deleted_at | TEXT | - | - |
| cliente.plazo_dias | INTEGER | - | - |
| cobro_cc_excedente.pago_id | INTEGER | clave primaria | pago.id |
| cobro_cc_excedente.excedente_centavos | INTEGER | obligatoria | - |
| cobro_cc_excedente.facturado | INTEGER | obligatoria | - |
| cobro_cc_excedente.created_at | TEXT | obligatoria | - |
| cobro_cc_factura.pago_id | INTEGER | clave primaria | pago.id |
| cobro_cc_factura.cuit_factura | TEXT | obligatoria | - |
| cobro_cc_factura.created_at | TEXT | obligatoria | - |
| cobro_cc_facturable.pago_id | INTEGER | - | - |
| cobro_cc_facturable.monto_centavos | - | - | - |
| cobro_recibido.id | INTEGER | clave primaria | - |
| cobro_recibido.cuenta_cobro_id | INTEGER | obligatoria | cuenta_cobro.id |
| cobro_recibido.id_externo | TEXT | obligatoria | - |
| cobro_recibido.monto_centavos | INTEGER | obligatoria | - |
| cobro_recibido.fecha_pago | TEXT | obligatoria | - |
| cobro_recibido.tipo | TEXT | obligatoria | - |
| cobro_recibido.estado | TEXT | obligatoria | - |
| cobro_recibido.pago_id | INTEGER | - | pago.id |
| cobro_recibido.e2e_fin | TEXT | - | - |
| cobro_recibido.created_at | TEXT | obligatoria | - |
| cobro_recibido.comision_real_centavos | INTEGER | - | - |
| cobro_recibido.nombre_pagador | TEXT | - | - |
| cobro_recibido.medio | TEXT | - | - |
| cobro_recibido.monto_devuelto_centavos | INTEGER | obligatoria, por defecto 0 | - |
| cobro_recibido_consulta.cuenta_cobro_id | INTEGER | clave primaria | cuenta_cobro.id |
| cobro_recibido_consulta.ultima_consulta_en | TEXT | - | - |
| cobro_recibido_consulta.ultimo_intento_en | TEXT | obligatoria | - |
| cobro_recibido_consulta.estado_consulta | TEXT | obligatoria | - |
| cobro_retencion.cobro_recibido_id | INTEGER | clave primaria | cobro_recibido.id |
| cobro_retencion.motivo | TEXT | obligatoria | - |
| cobro_retencion.created_at | TEXT | obligatoria | - |
| cobro_ticket_espera.cobro_recibido_id | INTEGER | clave primaria | cobro_recibido.id |
| cobro_ticket_espera.venta_id | INTEGER | clave primaria | venta.id |
| cobro_ticket_espera.created_at | TEXT | obligatoria | - |
| codigo_barra.codigo | TEXT | clave primaria | - |
| codigo_barra.producto_id | INTEGER | obligatoria | producto.id |
| codigo_barra.unidades_por_pack | INTEGER | obligatoria, por defecto 1 | - |
| codigo_barra.precio_pack_centavos | INTEGER | - | - |
| codigo_barra.created_at | TEXT | obligatoria | - |
| codigo_barra.updated_at | TEXT | obligatoria | - |
| cola_cartel.id | INTEGER | clave primaria | - |
| cola_cartel.oferta_id | INTEGER | - | oferta.id |
| cola_cartel.version | TEXT | obligatoria | - |
| cola_cartel.descripcion | TEXT | obligatoria | - |
| cola_cartel.copias | INTEGER | obligatoria | - |
| cola_cartel.alto_px | INTEGER | obligatoria | - |
| cola_cartel.huella | TEXT | obligatoria | - |
| cola_cartel.imagen_png | BLOB | - | - |
| cola_cartel.estado | TEXT | obligatoria | - |
| cola_cartel.intento_en | TEXT | - | - |
| cola_cartel.impresa_en | TEXT | - | - |
| cola_cartel.created_at | TEXT | obligatoria | - |
| cola_cartel.updated_at | TEXT | obligatoria | - |
| cola_cartel.modelo_cartel_id | INTEGER | - | modelo_cartel.id |
| cola_etiqueta.id | INTEGER | clave primaria | - |
| cola_etiqueta.producto_id | INTEGER | obligatoria | producto.id |
| cola_etiqueta.motivo | TEXT | obligatoria | - |
| cola_etiqueta.estado | TEXT | obligatoria | - |
| cola_etiqueta.impresa_en | TEXT | - | - |
| cola_etiqueta.created_at | TEXT | obligatoria | - |
| cola_etiqueta.updated_at | TEXT | obligatoria | - |
| cola_etiqueta.origen | TEXT | obligatoria, por defecto 'MANUAL' | - |
| cola_etiqueta.asistente_paso_id | INTEGER | - | asistente_paso.id |
| comision_cobro.id | INTEGER | clave primaria | - |
| comision_cobro.cuenta_cobro_id | INTEGER | obligatoria | cuenta_cobro.id |
| comision_cobro.medio | TEXT | obligatoria | - |
| comision_cobro.cuotas | INTEGER | - | - |
| comision_cobro.comision_pb | INTEGER | obligatoria | - |
| comision_cobro.vigente_desde | TEXT | obligatoria | - |
| comision_cobro.usuario_id | INTEGER | obligatoria | usuario.id |
| comision_cobro.created_at | TEXT | obligatoria | - |
| comision_informada.id | INTEGER | clave primaria | - |
| comision_informada.cuenta_cobro_id | INTEGER | obligatoria | cuenta_cobro.id |
| comision_informada.id_externo | TEXT | obligatoria | - |
| comision_informada.intento_cobro_id | INTEGER | - | intento_cobro.id |
| comision_informada.medio | TEXT | obligatoria | - |
| comision_informada.cuotas | INTEGER | - | - |
| comision_informada.monto_centavos | INTEGER | obligatoria | - |
| comision_informada.comision_centavos | INTEGER | obligatoria | - |
| comision_informada.fecha_pago | TEXT | obligatoria | - |
| comision_informada.created_at | TEXT | obligatoria | - |
| compra.id | INTEGER | clave primaria | - |
| compra.proveedor_id | INTEGER | obligatoria | proveedor.id |
| compra.usuario_id | INTEGER | obligatoria | usuario.id |
| compra.fecha | TEXT | obligatoria | - |
| compra.numero_comprobante | TEXT | - | - |
| compra.total_centavos | INTEGER | obligatoria | - |
| compra.origen | TEXT | obligatoria | - |
| compra.archivo_path | TEXT | - | - |
| compra.clave_solicitud | TEXT | obligatoria | - |
| compra.created_at | TEXT | obligatoria | - |
| compra.pedido_id | INTEGER | - | pedido_proveedor.id |
| compra.pago_estado | TEXT | - | - |
| compra.iva_centavos | INTEGER | - | - |
| compra.percepciones_centavos | INTEGER | - | - |
| compra.descuento_centavos | INTEGER | - | - |
| compra_anulacion.compra_id | INTEGER | clave primaria | compra.id |
| compra_anulacion.usuario_id | INTEGER | obligatoria | usuario.id |
| compra_anulacion.created_at | TEXT | obligatoria | - |
| compra_item.id | INTEGER | clave primaria | - |
| compra_item.compra_id | INTEGER | obligatoria | compra.id |
| compra_item.producto_id | INTEGER | obligatoria | producto.id |
| compra_item.descripcion | TEXT | obligatoria | - |
| compra_item.cantidad_milesimas | INTEGER | obligatoria | - |
| compra_item.unidades_por_pack | INTEGER | obligatoria | - |
| compra_item.costo_unitario_centavos | INTEGER | obligatoria | - |
| compra_item.created_at | TEXT | obligatoria | - |
| compra_item.costo_neto_unitario_centavos | INTEGER | - | - |
| compra_pedido_cambio.id | INTEGER | clave primaria | - |
| compra_pedido_cambio.compra_id | INTEGER | obligatoria | compra.id |
| compra_pedido_cambio.pedido_id | INTEGER | - | pedido_proveedor.id |
| compra_pedido_cambio.usuario_id | INTEGER | obligatoria | usuario.id |
| compra_pedido_cambio.created_at | TEXT | obligatoria | - |
| compra_pedido_vigente.compra_id | INTEGER | - | - |
| compra_pedido_vigente.pedido_id | INTEGER | - | - |
| comprobante_fiscal.id | INTEGER | clave primaria | - |
| comprobante_fiscal.venta_id | INTEGER | - | venta.id |
| comprobante_fiscal.cobro_recibido_id | INTEGER | - | cobro_recibido.id |
| comprobante_fiscal.pago_id | INTEGER | - | pago.id |
| comprobante_fiscal.cuit | TEXT | obligatoria | cuit_monotributo.cuit |
| comprobante_fiscal.punto_venta | INTEGER | obligatoria | - |
| comprobante_fiscal.tipo_cbte | INTEGER | obligatoria | - |
| comprobante_fiscal.numero | INTEGER | - | - |
| comprobante_fiscal.fecha_cbte | TEXT | - | - |
| comprobante_fiscal.doc_tipo | INTEGER | obligatoria | - |
| comprobante_fiscal.doc_nro | TEXT | obligatoria | - |
| comprobante_fiscal.condicion_iva_receptor | INTEGER | obligatoria | - |
| comprobante_fiscal.monto_centavos | INTEGER | obligatoria | - |
| comprobante_fiscal.cae | TEXT | - | - |
| comprobante_fiscal.cae_vto | TEXT | - | - |
| comprobante_fiscal.cbte_asociado_id | INTEGER | - | comprobante_fiscal.id |
| comprobante_fiscal.estado | TEXT | obligatoria | - |
| comprobante_fiscal.entrega | TEXT | - | - |
| comprobante_fiscal.intentos | INTEGER | obligatoria | - |
| comprobante_fiscal.request_xml | TEXT | - | - |
| comprobante_fiscal.response_xml | TEXT | - | - |
| comprobante_fiscal.created_at | TEXT | obligatoria | - |
| comprobante_fiscal.updated_at | TEXT | obligatoria | - |
| conciliacion_lote.id | INTEGER | clave primaria | - |
| conciliacion_lote.turno_id | INTEGER | obligatoria | caja_turno.id |
| conciliacion_lote.cuenta_cobro_id | INTEGER | obligatoria | cuenta_cobro.id |
| conciliacion_lote.lote | TEXT | obligatoria | - |
| conciliacion_lote.esperado_centavos | INTEGER | obligatoria | - |
| conciliacion_lote.declarado_centavos | INTEGER | - | - |
| conciliacion_lote.diferencia_centavos | INTEGER | - | - |
| conciliacion_lote.conciliado | INTEGER | obligatoria, por defecto 0 | - |
| conciliacion_lote.usuario_id | INTEGER | obligatoria | usuario.id |
| conciliacion_lote.created_at | TEXT | obligatoria | - |
| conteo_stock.id | INTEGER | clave primaria | - |
| conteo_stock.usuario_id | INTEGER | obligatoria | usuario.id |
| conteo_stock.cierre | TEXT | - | - |
| conteo_stock.cerrado_por | INTEGER | - | usuario.id |
| conteo_stock.autorizado_por | INTEGER | - | usuario.id |
| conteo_stock.cerrado_en | TEXT | - | - |
| conteo_stock.created_at | TEXT | obligatoria | - |
| conteo_stock_renglon.id | INTEGER | clave primaria | - |
| conteo_stock_renglon.conteo_id | INTEGER | obligatoria | conteo_stock.id |
| conteo_stock_renglon.producto_id | INTEGER | obligatoria | producto.id |
| conteo_stock_renglon.clave_solicitud | TEXT | obligatoria | - |
| conteo_stock_renglon.modo | TEXT | obligatoria | - |
| conteo_stock_renglon.cantidad_milesimas | INTEGER | obligatoria | - |
| conteo_stock_renglon.contado_milesimas | INTEGER | - | - |
| conteo_stock_renglon.sistema_milesimas | INTEGER | obligatoria | - |
| conteo_stock_renglon.tras_movimiento_id | INTEGER | obligatoria | - |
| conteo_stock_renglon.usuario_id | INTEGER | obligatoria | usuario.id |
| conteo_stock_renglon.dispositivo_id | INTEGER | obligatoria | dispositivo.id |
| conteo_stock_renglon.created_at | TEXT | obligatoria | - |
| control_gondola.id | INTEGER | clave primaria | - |
| control_gondola.producto_id | INTEGER | obligatoria | producto.id |
| control_gondola.coincide | INTEGER | obligatoria | - |
| control_gondola.precio_centavos | INTEGER | obligatoria | - |
| control_gondola.usuario_id | INTEGER | obligatoria | usuario.id |
| control_gondola.controlado_en | TEXT | obligatoria | - |
| control_gondola.created_at | TEXT | obligatoria | - |
| control_lote.id | INTEGER | clave primaria | - |
| control_lote.cuenta_cobro_id | INTEGER | obligatoria | cuenta_cobro.id |
| control_lote.lote | TEXT | obligatoria | - |
| control_lote.esperado_centavos | INTEGER | obligatoria | - |
| control_lote.declarado_centavos | INTEGER | obligatoria | - |
| control_lote.diferencia_centavos | INTEGER | obligatoria | - |
| control_lote.cerrado | INTEGER | obligatoria | - |
| control_lote.nota | TEXT | - | - |
| control_lote.usuario_id | INTEGER | obligatoria | usuario.id |
| control_lote.created_at | TEXT | obligatoria | - |
| control_lote_cierre.control_lote_id | INTEGER | clave primaria | control_lote.id |
| control_lote_cierre.conciliacion_lote_id | INTEGER | clave primaria | conciliacion_lote.id |
| control_lote_cierre.created_at | TEXT | obligatoria | - |
| correccion_deuda_inicial.movimiento_id | INTEGER | clave primaria | movimiento_cc.id |
| correccion_deuda_inicial.cliente_id | INTEGER | obligatoria | cliente.id |
| correccion_deuda_inicial.anterior_centavos | INTEGER | obligatoria | - |
| correccion_deuda_inicial.nueva_centavos | INTEGER | obligatoria | - |
| correccion_deuda_inicial.motivo | TEXT | obligatoria | - |
| correccion_deuda_inicial.clave_solicitud | TEXT | obligatoria | - |
| correccion_deuda_inicial.usuario_id | INTEGER | obligatoria | usuario.id |
| correccion_deuda_inicial.autorizado_por | INTEGER | obligatoria | usuario.id |
| correccion_deuda_inicial.created_at | TEXT | obligatoria | - |
| cuenta_cobro.id | INTEGER | clave primaria | - |
| cuenta_cobro.cuit | TEXT | obligatoria | cuit_monotributo.cuit |
| cuenta_cobro.tipo | TEXT | obligatoria | - |
| cuenta_cobro.nombre | TEXT | obligatoria | - |
| cuenta_cobro.alias | TEXT | - | - |
| cuenta_cobro.cvu | TEXT | - | - |
| cuenta_cobro.mp_user_id | TEXT | - | - |
| cuenta_cobro.mp_store_id | TEXT | - | - |
| cuenta_cobro.mp_external_pos_id | TEXT | - | - |
| cuenta_cobro.terminal_id | TEXT | - | - |
| cuenta_cobro.token_cifrado | TEXT | - | - |
| cuenta_cobro.admite_transferencia | INTEGER | obligatoria, por defecto 0 | - |
| cuenta_cobro.admite_qr | INTEGER | obligatoria, por defecto 0 | - |
| cuenta_cobro.admite_tarjeta | INTEGER | obligatoria, por defecto 0 | - |
| cuenta_cobro.activo | INTEGER | obligatoria, por defecto 1 | - |
| cuenta_cobro.created_at | TEXT | obligatoria | - |
| cuenta_cobro.updated_at | TEXT | obligatoria | - |
| cuenta_cobro.deleted_at | TEXT | - | - |
| cuenta_cobro.ver_cobros | INTEGER | obligatoria, por defecto 0 | - |
| cuenta_cobro.sonido_cobros | INTEGER | obligatoria, por defecto 1 | - |
| cuenta_cobro.facturar_automatico | INTEGER | obligatoria, por defecto 0 | - |
| cuenta_cobro.facturar_desde | TEXT | - | - |
| cuenta_cobro.rubro_id | INTEGER | - | rubro.id |
| cuenta_cobro.mp_estado | TEXT | - | - |
| cuenta_cobro.mp_probada_en | TEXT | - | - |
| cuenta_cobro.mp_ultima_ok_en | TEXT | - | - |
| cuenta_cobro.mp_cuit | TEXT | - | - |
| cuenta_cobro.admite_tarjeta_manual | INTEGER | - | - |
| cuenta_cobro.admite_point | INTEGER | - | - |
| cuit_monotributo.cuit | TEXT | clave primaria | - |
| cuit_monotributo.razon_social | TEXT | obligatoria | - |
| cuit_monotributo.domicilio | TEXT | - | - |
| cuit_monotributo.inicio_actividades | TEXT | - | - |
| cuit_monotributo.iibb | TEXT | - | - |
| cuit_monotributo.punto_venta | INTEGER | - | - |
| cuit_monotributo.categoria | TEXT | - | - |
| cuit_monotributo.cert_cifrado | TEXT | - | - |
| cuit_monotributo.clave_privada_cifrada | TEXT | - | - |
| cuit_monotributo.cert_vence | TEXT | - | - |
| cuit_monotributo.ta_cifrado | TEXT | - | - |
| cuit_monotributo.activo | INTEGER | obligatoria, por defecto 1 | - |
| cuit_monotributo.created_at | TEXT | obligatoria | - |
| cuit_monotributo.updated_at | TEXT | obligatoria | - |
| cuit_monotributo.deleted_at | TEXT | - | - |
| cuit_monotributo.cert_cargado_en | TEXT | - | - |
| cuit_monotributo.probado_en | TEXT | - | - |
| cuit_monotributo.sin_facturado_externo | INTEGER | obligatoria, por defecto 0 | - |
| cuit_rubro.cuit | TEXT | clave primaria | cuit_monotributo.cuit |
| cuit_rubro.rubro_id | INTEGER | clave primaria | rubro.id |
| cuit_rubro.created_at | TEXT | obligatoria | - |
| devolucion.id | INTEGER | clave primaria | - |
| devolucion.venta_id | INTEGER | - | venta.id |
| devolucion.tipo | TEXT | obligatoria | - |
| devolucion.usuario_id | INTEGER | obligatoria | usuario.id |
| devolucion.autorizado_por | INTEGER | - | usuario.id |
| devolucion.motivo | TEXT | obligatoria | - |
| devolucion.total | INTEGER | obligatoria | - |
| devolucion.monto_centavos | INTEGER | obligatoria | - |
| devolucion.fecha_hora | TEXT | obligatoria | - |
| devolucion.created_at | TEXT | obligatoria | - |
| devolucion.clave_solicitud | TEXT | - | - |
| devolucion_item.id | INTEGER | clave primaria | - |
| devolucion_item.devolucion_id | INTEGER | obligatoria | devolucion.id |
| devolucion_item.item_venta_id | INTEGER | obligatoria | item_venta.id |
| devolucion_item.cantidad_milesimas | INTEGER | obligatoria | - |
| devolucion_item.monto_centavos | INTEGER | obligatoria | - |
| devolucion_item.created_at | TEXT | obligatoria | - |
| devolucion_nc.id | INTEGER | clave primaria | - |
| devolucion_nc.devolucion_id | INTEGER | obligatoria | devolucion.id |
| devolucion_nc.comprobante_id | INTEGER | obligatoria | comprobante_fiscal.id |
| devolucion_nc.nota_credito_id | INTEGER | obligatoria | comprobante_fiscal.id |
| devolucion_nc.monto_centavos | INTEGER | obligatoria | - |
| devolucion_nc.created_at | TEXT | obligatoria | - |
| devolucion_tramo.id | INTEGER | clave primaria | - |
| devolucion_tramo.venta_id | INTEGER | obligatoria | venta.id |
| devolucion_tramo.intento_id | INTEGER | obligatoria | intento_cobro.id |
| devolucion_tramo.turno_id | INTEGER | obligatoria | - |
| devolucion_tramo.dispositivo_id | INTEGER | obligatoria | - |
| devolucion_tramo.usuario_id | INTEGER | obligatoria | - |
| devolucion_tramo.autorizado_por | INTEGER | obligatoria | - |
| devolucion_tramo.cuenta_cobro_id | INTEGER | obligatoria | - |
| devolucion_tramo.medio | TEXT | obligatoria | - |
| devolucion_tramo.monto_centavos | INTEGER | obligatoria | - |
| devolucion_tramo.modo | TEXT | obligatoria | - |
| devolucion_tramo.estado | TEXT | obligatoria | - |
| devolucion_tramo.clave_idempotencia | TEXT | obligatoria | - |
| devolucion_tramo.created_at | TEXT | obligatoria | - |
| devolucion_tramo.resuelta_at | TEXT | - | - |
| diseno_publicacion.id | INTEGER | clave primaria | - |
| diseno_publicacion.nombre | TEXT | obligatoria | - |
| diseno_publicacion.nombre_clave | TEXT | obligatoria | - |
| diseno_publicacion.plantilla | TEXT | obligatoria | - |
| diseno_publicacion.colores | TEXT | obligatoria, por defecto '' | - |
| diseno_publicacion.formato | TEXT | obligatoria, por defecto '' | - |
| diseno_publicacion.texto | TEXT | obligatoria, por defecto '' | - |
| diseno_publicacion.producto_ids | TEXT | obligatoria, por defecto '[]' | - |
| diseno_publicacion.activo | INTEGER | obligatoria, por defecto 1 | - |
| diseno_publicacion.created_at | TEXT | obligatoria | - |
| diseno_publicacion.updated_at | TEXT | obligatoria | - |
| dispositivo.id | INTEGER | clave primaria | - |
| dispositivo.nombre | TEXT | obligatoria | - |
| dispositivo.tipo | TEXT | obligatoria | - |
| dispositivo.token_hash | TEXT | - | - |
| dispositivo.ultimo_uso | TEXT | - | - |
| dispositivo.activo | INTEGER | obligatoria, por defecto 1 | - |
| dispositivo.created_at | TEXT | obligatoria | - |
| dispositivo.updated_at | TEXT | obligatoria | - |
| dispositivo.deleted_at | TEXT | - | - |
| dispositivo.operador_usuario_id | INTEGER | - | usuario.id |
| drive_conexion.id | INTEGER | clave primaria | - |
| drive_conexion.estado | TEXT | obligatoria | - |
| drive_conexion.carpeta_id | TEXT | - | - |
| drive_conexion.conectada_en | TEXT | - | - |
| drive_conexion.updated_at | TEXT | obligatoria | - |
| entorno_arca.id | INTEGER | clave primaria | - |
| entorno_arca.entorno | TEXT | obligatoria | - |
| entorno_arca.actualizado_en | TEXT | obligatoria | - |
| espera_transferencia_cc.id | INTEGER | clave primaria | - |
| espera_transferencia_cc.cliente_id | INTEGER | obligatoria | cliente.id |
| espera_transferencia_cc.cuenta_cobro_id | INTEGER | obligatoria | cuenta_cobro.id |
| espera_transferencia_cc.monto_centavos | INTEGER | obligatoria | - |
| espera_transferencia_cc.estado | TEXT | obligatoria | - |
| espera_transferencia_cc.clave_solicitud | TEXT | obligatoria | - |
| espera_transferencia_cc.desde | TEXT | obligatoria | - |
| espera_transferencia_cc.vence_en | TEXT | obligatoria | - |
| espera_transferencia_cc.nota | TEXT | - | - |
| espera_transferencia_cc.receptor_doc_tipo | INTEGER | - | - |
| espera_transferencia_cc.receptor_doc_nro | TEXT | - | - |
| espera_transferencia_cc.receptor_condicion_iva | INTEGER | - | - |
| espera_transferencia_cc.a_favor | INTEGER | obligatoria, por defecto 0 | - |
| espera_transferencia_cc.imprimir | INTEGER | obligatoria, por defecto 0 | - |
| espera_transferencia_cc.usuario_id | INTEGER | obligatoria | usuario.id |
| espera_transferencia_cc.candidatas_json | TEXT | obligatoria, por defecto '[]' | - |
| espera_transferencia_cc.pago_id | INTEGER | - | pago.id |
| espera_transferencia_cc.created_at | TEXT | obligatoria | - |
| espera_transferencia_cc.dispositivo_id | INTEGER | - | dispositivo.id |
| facturado_externo.id | INTEGER | clave primaria | - |
| facturado_externo.cuit | TEXT | obligatoria | cuit_monotributo.cuit |
| facturado_externo.mes | TEXT | obligatoria | - |
| facturado_externo.monto_centavos | INTEGER | obligatoria | - |
| facturado_externo.created_at | TEXT | obligatoria | - |
| facturado_externo.updated_at | TEXT | obligatoria | - |
| faltante_anotado.id | INTEGER | clave primaria | - |
| faltante_anotado.producto_id | INTEGER | obligatoria | producto.id |
| faltante_anotado.usuario_id | INTEGER | obligatoria | usuario.id |
| faltante_anotado.quitado_por | INTEGER | - | usuario.id |
| faltante_anotado.quitado_en | TEXT | - | - |
| faltante_anotado.created_at | TEXT | obligatoria | - |
| faltante_anotado.nivel | TEXT | obligatoria, por defecto 'ACABADO' | - |
| foto_quitar_fondo_uso.id | INTEGER | clave primaria | - |
| foto_quitar_fondo_uso.producto_id | INTEGER | obligatoria | producto.id |
| foto_quitar_fondo_uso.usuario_id | INTEGER | obligatoria | usuario.id |
| foto_quitar_fondo_uso.dispositivo_id | INTEGER | - | dispositivo.id |
| foto_quitar_fondo_uso.created_at | TEXT | obligatoria | - |
| grupo_precio.id | INTEGER | clave primaria | - |
| grupo_precio.nombre | TEXT | obligatoria | - |
| grupo_precio.costo_centavos | INTEGER | - | - |
| grupo_precio.costo_real | INTEGER | obligatoria, por defecto 0 | - |
| grupo_precio.margen_pb | INTEGER | - | - |
| grupo_precio.precio_venta_centavos | INTEGER | - | - |
| grupo_precio.created_at | TEXT | obligatoria | - |
| grupo_precio.updated_at | TEXT | obligatoria | - |
| historial_precio.id | INTEGER | clave primaria | - |
| historial_precio.producto_id | INTEGER | obligatoria | producto.id |
| historial_precio.usuario_id | INTEGER | obligatoria | usuario.id |
| historial_precio.campo | TEXT | obligatoria | - |
| historial_precio.valor_anterior_centavos | INTEGER | - | - |
| historial_precio.valor_nuevo_centavos | INTEGER | - | - |
| historial_precio.origen | TEXT | obligatoria | - |
| historial_precio.fecha_hora | TEXT | obligatoria | - |
| historial_precio.created_at | TEXT | obligatoria | - |
| historial_precio.compra_id | INTEGER | - | compra.id |
| importacion_mapeo.origen | TEXT | clave primaria | - |
| importacion_mapeo.clave_origen | TEXT | clave primaria | - |
| importacion_mapeo.producto_id | INTEGER | obligatoria | producto.id |
| importacion_mapeo.created_at | TEXT | obligatoria | - |
| impuesto_compra.id | INTEGER | clave primaria | - |
| impuesto_compra.nombre | TEXT | obligatoria | - |
| impuesto_compra.pb | INTEGER | obligatoria | - |
| impuesto_compra.es_iva | INTEGER | obligatoria, por defecto 0 | - |
| impuesto_compra.activo | INTEGER | obligatoria, por defecto 1 | - |
| imputacion_cc.id | INTEGER | clave primaria | - |
| imputacion_cc.abono_movimiento_id | INTEGER | obligatoria | movimiento_cc.id |
| imputacion_cc.cargo_movimiento_id | INTEGER | obligatoria | movimiento_cc.id |
| imputacion_cc.monto_centavos | INTEGER | obligatoria | - |
| imputacion_cc.facturable | INTEGER | obligatoria | - |
| imputacion_cc.created_at | TEXT | obligatoria | - |
| imputacion_cc_anulada.imputacion_id | INTEGER | clave primaria | imputacion_cc.id |
| imputacion_cc_anulada.anulacion_id | INTEGER | obligatoria | anulacion_cobro_cc.id |
| imputacion_cc_anulada.created_at | TEXT | obligatoria | - |
| imputacion_cc_refacturada.imputacion_id | INTEGER | clave primaria | imputacion_cc.id |
| imputacion_cc_refacturada.monto_centavos | INTEGER | obligatoria | - |
| imputacion_cc_refacturada.created_at | TEXT | obligatoria | - |
| imputacion_cc_vigente.id | INTEGER | - | - |
| imputacion_cc_vigente.abono_movimiento_id | INTEGER | - | - |
| imputacion_cc_vigente.cargo_movimiento_id | INTEGER | - | - |
| imputacion_cc_vigente.monto_centavos | INTEGER | - | - |
| imputacion_cc_vigente.facturable | INTEGER | - | - |
| imputacion_cc_vigente.created_at | TEXT | - | - |
| imputacion_facturable.abono_movimiento_id | INTEGER | - | - |
| imputacion_facturable.cargo_movimiento_id | INTEGER | - | - |
| imputacion_facturable.monto_centavos | INTEGER | - | - |
| imputacion_facturable.created_at | TEXT | - | - |
| intento_cobro.id | INTEGER | clave primaria | - |
| intento_cobro.venta_id | INTEGER | obligatoria | venta.id |
| intento_cobro.numero | INTEGER | obligatoria | - |
| intento_cobro.medio | TEXT | obligatoria | - |
| intento_cobro.cuenta_cobro_id | INTEGER | obligatoria | cuenta_cobro.id |
| intento_cobro.monto_centavos | INTEGER | obligatoria | - |
| intento_cobro.idempotency_key | TEXT | obligatoria | - |
| intento_cobro.external_reference | TEXT | obligatoria | - |
| intento_cobro.mp_order_id | TEXT | - | - |
| intento_cobro.estado | TEXT | obligatoria | - |
| intento_cobro.respuesta_json | TEXT | - | - |
| intento_cobro.vence_en | TEXT | obligatoria | - |
| intento_cobro.imprimir | INTEGER | obligatoria | - |
| intento_cobro.created_at | TEXT | obligatoria | - |
| intento_cobro.visto_en | TEXT | - | - |
| intento_cobro_cc.id | INTEGER | clave primaria | - |
| intento_cobro_cc.cliente_id | INTEGER | obligatoria | cliente.id |
| intento_cobro_cc.cuenta_cobro_id | INTEGER | obligatoria | cuenta_cobro.id |
| intento_cobro_cc.medio | TEXT | obligatoria | - |
| intento_cobro_cc.monto_centavos | INTEGER | obligatoria | - |
| intento_cobro_cc.clave_solicitud | TEXT | obligatoria | - |
| intento_cobro_cc.idempotency_key | TEXT | obligatoria | - |
| intento_cobro_cc.external_reference | TEXT | obligatoria | - |
| intento_cobro_cc.mp_order_id | TEXT | - | - |
| intento_cobro_cc.estado | TEXT | obligatoria | - |
| intento_cobro_cc.vence_en | TEXT | obligatoria | - |
| intento_cobro_cc.respuesta_json | TEXT | - | - |
| intento_cobro_cc.nota | TEXT | - | - |
| intento_cobro_cc.receptor_doc_tipo | INTEGER | - | - |
| intento_cobro_cc.receptor_doc_nro | TEXT | - | - |
| intento_cobro_cc.receptor_condicion_iva | INTEGER | - | - |
| intento_cobro_cc.tope_centavos | INTEGER | obligatoria | - |
| intento_cobro_cc.a_favor | INTEGER | obligatoria | - |
| intento_cobro_cc.imprimir | INTEGER | obligatoria | - |
| intento_cobro_cc.usuario_id | INTEGER | obligatoria | usuario.id |
| intento_cobro_cc.dispositivo_id | INTEGER | obligatoria | dispositivo.id |
| intento_cobro_cc.pago_id | INTEGER | - | pago.id |
| intento_cobro_cc.tardio | TEXT | - | - |
| intento_cobro_cc.visto_en | TEXT | - | - |
| intento_cobro_cc.created_at | TEXT | obligatoria | - |
| item_venta.id | INTEGER | clave primaria | - |
| item_venta.venta_id | INTEGER | obligatoria | venta.id |
| item_venta.producto_id | INTEGER | - | producto.id |
| item_venta.rubro_id | INTEGER | - | rubro.id |
| item_venta.oferta_id | INTEGER | - | - |
| item_venta.item_ajustado_id | INTEGER | - | item_venta.id |
| item_venta.tipo | TEXT | obligatoria | - |
| item_venta.descripcion | TEXT | obligatoria | - |
| item_venta.cantidad_milesimas | INTEGER | obligatoria | - |
| item_venta.unidades_por_pack | INTEGER | obligatoria, por defecto 1 | - |
| item_venta.precio_unitario_centavos | INTEGER | obligatoria | - |
| item_venta.importe_centavos | INTEGER | obligatoria | - |
| item_venta.costo_unitario_centavos | INTEGER | obligatoria, por defecto 0 | - |
| item_venta.costo_estimado | INTEGER | obligatoria, por defecto 0 | - |
| item_venta.devuelto_milesimas | INTEGER | obligatoria, por defecto 0 | - |
| item_venta.created_at | TEXT | obligatoria | - |
| item_venta.por_importe | INTEGER | obligatoria, por defecto 0 | - |
| item_venta.monto_minimo_centavos | INTEGER | - | - |
| item_venta.monto_descuento_pb | INTEGER | - | - |
| item_venta.en_pausa | INTEGER | obligatoria, por defecto 0 | - |
| item_venta_monto.item_venta_id | INTEGER | clave primaria | item_venta.id |
| item_venta_monto.oferta_id | INTEGER | clave primaria | oferta.id |
| item_venta_monto.created_at | TEXT | obligatoria | - |
| lectura_boleta.id | INTEGER | clave primaria | - |
| lectura_boleta.boleta_token | TEXT | obligatoria | - |
| lectura_boleta.proveedor_id | INTEGER | obligatoria | proveedor.id |
| lectura_boleta.usuario_id | INTEGER | obligatoria | usuario.id |
| lectura_boleta.dispositivo_id | INTEGER | obligatoria | dispositivo.id |
| lectura_boleta.sha256_imagen | TEXT | obligatoria | - |
| lectura_boleta.funcion | TEXT | obligatoria | - |
| lectura_boleta.modelo | TEXT | obligatoria | - |
| lectura_boleta.fecha_hora | TEXT | obligatoria | - |
| lectura_boleta.created_at | TEXT | obligatoria | - |
| lectura_boleta.asistente_adjunto_id | INTEGER | - | asistente_adjunto.id |
| lectura_boleta_resultado.lectura_id | INTEGER | clave primaria | lectura_boleta.id |
| lectura_boleta_resultado.codigo | TEXT | obligatoria | - |
| lectura_boleta_resultado.lineas | INTEGER | obligatoria | - |
| lectura_boleta_resultado.descartadas | INTEGER | obligatoria | - |
| lectura_boleta_resultado.created_at | TEXT | obligatoria | - |
| lectura_boleta_revision.lectura_id | INTEGER | clave primaria | lectura_boleta.id |
| lectura_boleta_revision.lineas_json | TEXT | obligatoria | - |
| lectura_boleta_revision.created_at | TEXT | obligatoria | - |
| lectura_lista.id | INTEGER | clave primaria | - |
| lectura_lista.lista_token | TEXT | obligatoria | - |
| lectura_lista.proveedor_id | INTEGER | obligatoria | proveedor.id |
| lectura_lista.usuario_id | INTEGER | obligatoria | usuario.id |
| lectura_lista.dispositivo_id | INTEGER | obligatoria | dispositivo.id |
| lectura_lista.sha256_archivo | TEXT | obligatoria | - |
| lectura_lista.mime_type | TEXT | obligatoria | - |
| lectura_lista.modelo | TEXT | obligatoria | - |
| lectura_lista.fecha_hora | TEXT | obligatoria | - |
| lectura_lista.created_at | TEXT | obligatoria | - |
| lectura_lista_resultado.lectura_id | INTEGER | clave primaria | lectura_lista.id |
| lectura_lista_resultado.codigo | TEXT | obligatoria | - |
| lectura_lista_resultado.lineas | INTEGER | obligatoria | - |
| lectura_lista_resultado.descartadas | INTEGER | obligatoria | - |
| lectura_lista_resultado.created_at | TEXT | obligatoria | - |
| lista_proveedor_carga.id | INTEGER | clave primaria | - |
| lista_proveedor_carga.lista_token | TEXT | obligatoria | - |
| lista_proveedor_carga.clave_solicitud | TEXT | obligatoria | - |
| lista_proveedor_carga.hash_solicitud | TEXT | obligatoria | - |
| lista_proveedor_carga.proveedor_id | INTEGER | obligatoria | proveedor.id |
| lista_proveedor_carga.usuario_id | INTEGER | obligatoria | usuario.id |
| lista_proveedor_carga.dispositivo_id | INTEGER | obligatoria | dispositivo.id |
| lista_proveedor_carga.vigencia_desde | TEXT | obligatoria | - |
| lista_proveedor_carga.items_guardados | INTEGER | obligatoria | - |
| lista_proveedor_carga.created_at | TEXT | obligatoria | - |
| lista_proveedor_carga.precios_con_iva | INTEGER | - | - |
| lista_proveedor_carga.costo_visto | INTEGER | obligatoria, por defecto 0 | - |
| lista_proveedor_item.id | INTEGER | clave primaria | - |
| lista_proveedor_item.carga_id | INTEGER | obligatoria | lista_proveedor_carga.id |
| lista_proveedor_item.proveedor_id | INTEGER | obligatoria | proveedor.id |
| lista_proveedor_item.producto_id | INTEGER | obligatoria | producto.id |
| lista_proveedor_item.codigo_proveedor | TEXT | obligatoria, por defecto '' | - |
| lista_proveedor_item.descripcion | TEXT | obligatoria | - |
| lista_proveedor_item.unidades_por_pack | INTEGER | obligatoria, por defecto 1 | - |
| lista_proveedor_item.precio_costo_centavos | INTEGER | obligatoria | - |
| lista_proveedor_item.vigencia_desde | TEXT | obligatoria | - |
| lista_proveedor_item.confianza_pb | INTEGER | obligatoria | - |
| lista_proveedor_item.created_at | TEXT | obligatoria | - |
| llm_clave_rechazo.id | INTEGER | clave primaria | - |
| llm_clave_rechazo.clave_cargada_en | TEXT | obligatoria | - |
| llm_clave_rechazo.rechazada_en | TEXT | obligatoria | - |
| log_auditoria.id | INTEGER | clave primaria | - |
| log_auditoria.usuario_id | INTEGER | obligatoria | usuario.id |
| log_auditoria.autorizado_por | INTEGER | - | usuario.id |
| log_auditoria.dispositivo_id | INTEGER | obligatoria | dispositivo.id |
| log_auditoria.accion | TEXT | obligatoria | - |
| log_auditoria.entidad | TEXT | obligatoria | - |
| log_auditoria.entidad_id | INTEGER | - | - |
| log_auditoria.detalle_json | TEXT | obligatoria, por defecto '{}' | - |
| log_auditoria.fecha_hora | TEXT | obligatoria | - |
| log_auditoria.created_at | TEXT | obligatoria | - |
| merma_consumo.id | INTEGER | clave primaria | - |
| merma_consumo.producto_id | INTEGER | obligatoria | producto.id |
| merma_consumo.usuario_id | INTEGER | obligatoria | usuario.id |
| merma_consumo.dispositivo_id | INTEGER | - | dispositivo.id |
| merma_consumo.tipo | TEXT | obligatoria | - |
| merma_consumo.cantidad_milesimas | INTEGER | obligatoria | - |
| merma_consumo.costo_unitario_centavos | INTEGER | obligatoria | - |
| merma_consumo.costo_real | INTEGER | obligatoria | - |
| merma_consumo.motivo | TEXT | obligatoria | - |
| merma_consumo.fecha_hora | TEXT | obligatoria | - |
| merma_consumo.clave_solicitud | TEXT | - | - |
| modelo_cartel.id | INTEGER | clave primaria | - |
| modelo_cartel.nombre | TEXT | obligatoria | - |
| modelo_cartel.svg | TEXT | obligatoria | - |
| modelo_cartel.alto_px | INTEGER | obligatoria | - |
| modelo_cartel.activo | INTEGER | obligatoria | - |
| modelo_cartel.created_at | TEXT | obligatoria | - |
| modelo_cartel.updated_at | TEXT | obligatoria | - |
| modelo_cartel_fijo.clave | TEXT | clave primaria | - |
| modelo_cartel_fijo.activo | INTEGER | obligatoria | - |
| modelo_cartel_fijo.updated_at | TEXT | obligatoria | - |
| modelo_cartel_predeterminado.id | INTEGER | clave primaria | - |
| modelo_cartel_predeterminado.clave | TEXT | - | modelo_cartel_fijo.clave |
| modelo_cartel_predeterminado.modelo_cartel_id | INTEGER | - | modelo_cartel.id |
| modelo_cartel_predeterminado.updated_at | TEXT | obligatoria | - |
| modelo_etiqueta.id | INTEGER | clave primaria | - |
| modelo_etiqueta.nombre | TEXT | obligatoria | - |
| modelo_etiqueta.svg | TEXT | - | - |
| modelo_etiqueta.alto_px | INTEGER | - | - |
| modelo_etiqueta.para_pesables | INTEGER | obligatoria | - |
| modelo_etiqueta.predeterminado | INTEGER | obligatoria | - |
| modelo_etiqueta.activo | INTEGER | obligatoria | - |
| modelo_etiqueta.created_at | TEXT | obligatoria | - |
| modelo_etiqueta.updated_at | TEXT | obligatoria | - |
| modelo_etiqueta.fabrica | TEXT | - | - |
| movimiento_caja.id | INTEGER | clave primaria | - |
| movimiento_caja.turno_id | INTEGER | obligatoria | caja_turno.id |
| movimiento_caja.usuario_id | INTEGER | obligatoria | usuario.id |
| movimiento_caja.tipo | TEXT | obligatoria | - |
| movimiento_caja.proveedor_id | INTEGER | - | proveedor.id |
| movimiento_caja.monto_centavos | INTEGER | obligatoria | - |
| movimiento_caja.concepto | TEXT | - | - |
| movimiento_caja.fecha_hora | TEXT | obligatoria | - |
| movimiento_caja.created_at | TEXT | obligatoria | - |
| movimiento_caja.clave_solicitud | TEXT | - | - |
| movimiento_cc.id | INTEGER | clave primaria | - |
| movimiento_cc.cliente_id | INTEGER | obligatoria | cliente.id |
| movimiento_cc.venta_id | INTEGER | - | venta.id |
| movimiento_cc.turno_id | INTEGER | - | caja_turno.id |
| movimiento_cc.usuario_id | INTEGER | obligatoria | usuario.id |
| movimiento_cc.tipo | TEXT | obligatoria | - |
| movimiento_cc.monto_centavos | INTEGER | obligatoria | - |
| movimiento_cc.facturado | INTEGER | obligatoria, por defecto 0 | - |
| movimiento_cc.nota | TEXT | - | - |
| movimiento_cc.fecha_hora | TEXT | obligatoria | - |
| movimiento_cc.created_at | TEXT | obligatoria | - |
| movimiento_cc.receptor_doc_tipo | INTEGER | - | - |
| movimiento_cc.receptor_doc_nro | TEXT | - | - |
| movimiento_cc.receptor_condicion_iva | INTEGER | - | - |
| movimiento_cc_anulado.movimiento_id | INTEGER | - | - |
| movimiento_stock.id | INTEGER | clave primaria | - |
| movimiento_stock.producto_id | INTEGER | obligatoria | producto.id |
| movimiento_stock.tipo | TEXT | obligatoria | - |
| movimiento_stock.item_venta_id | INTEGER | - | item_venta.id |
| movimiento_stock.devolucion_id | INTEGER | - | devolucion.id |
| movimiento_stock.compra_id | INTEGER | - | compra.id |
| movimiento_stock.delta_milesimas | INTEGER | obligatoria | - |
| movimiento_stock.stock_anterior_milesimas | INTEGER | obligatoria | - |
| movimiento_stock.stock_nuevo_milesimas | INTEGER | obligatoria | - |
| movimiento_stock.usuario_id | INTEGER | obligatoria | usuario.id |
| movimiento_stock.dispositivo_id | INTEGER | - | dispositivo.id |
| movimiento_stock.motivo | TEXT | - | - |
| movimiento_stock.clave_solicitud | TEXT | - | - |
| movimiento_stock.created_at | TEXT | obligatoria | - |
| nota_credito_cc.id | INTEGER | clave primaria | - |
| nota_credito_cc.comprobante_id | INTEGER | obligatoria | comprobante_fiscal.id |
| nota_credito_cc.nota_credito_id | INTEGER | obligatoria | comprobante_fiscal.id |
| nota_credito_cc.monto_centavos | INTEGER | obligatoria | - |
| nota_credito_cc.total | INTEGER | obligatoria | - |
| nota_credito_cc.motivo | TEXT | obligatoria | - |
| nota_credito_cc.clave_solicitud | TEXT | obligatoria | - |
| nota_credito_cc.usuario_id | INTEGER | obligatoria | usuario.id |
| nota_credito_cc.autorizado_por | INTEGER | obligatoria | usuario.id |
| nota_credito_cc.created_at | TEXT | obligatoria | - |
| nota_credito_venta.id | INTEGER | clave primaria | - |
| nota_credito_venta.venta_id | INTEGER | obligatoria | venta.id |
| nota_credito_venta.comprobante_id | INTEGER | obligatoria | comprobante_fiscal.id |
| nota_credito_venta.nota_credito_id | INTEGER | obligatoria | comprobante_fiscal.id |
| nota_credito_venta.monto_centavos | INTEGER | obligatoria | - |
| nota_credito_venta.total | INTEGER | obligatoria | - |
| nota_credito_venta.motivo | TEXT | obligatoria | - |
| nota_credito_venta.clave_solicitud | TEXT | obligatoria | - |
| nota_credito_venta.usuario_id | INTEGER | obligatoria | usuario.id |
| nota_credito_venta.autorizado_por | INTEGER | obligatoria | usuario.id |
| nota_credito_venta.created_at | TEXT | obligatoria | - |
| nota_turno.id | INTEGER | clave primaria | - |
| nota_turno.texto | TEXT | obligatoria | - |
| nota_turno.creada_por | INTEGER | obligatoria | usuario.id |
| nota_turno.dispositivo_id | INTEGER | - | dispositivo.id |
| nota_turno.creada_en | TEXT | obligatoria | - |
| nota_turno.hecha_por | INTEGER | - | usuario.id |
| nota_turno.hecha_en | TEXT | - | - |
| nota_turno.turno_origen_id | INTEGER | - | caja_turno.id |
| oferta.id | INTEGER | clave primaria | - |
| oferta.titulo | TEXT | obligatoria | - |
| oferta.tipo | TEXT | obligatoria | - |
| oferta.estado | TEXT | obligatoria | - |
| oferta.origen | TEXT | obligatoria, por defecto 'MANUAL' | - |
| oferta.precio_centavos | INTEGER | - | - |
| oferta.cantidad_minima | INTEGER | - | - |
| oferta.descuento_centavos | INTEGER | - | - |
| oferta.descuento_pb | INTEGER | - | - |
| oferta.margen_minimo_pb | INTEGER | obligatoria | - |
| oferta.vigencia_desde | TEXT | obligatoria | - |
| oferta.vigencia_hasta | TEXT | obligatoria | - |
| oferta.publicada_en | TEXT | - | - |
| oferta.imagen_path | TEXT | - | - |
| oferta.asistente_paso_id | INTEGER | - | - |
| oferta.created_at | TEXT | obligatoria | - |
| oferta.updated_at | TEXT | obligatoria | - |
| oferta.deleted_at | TEXT | - | - |
| oferta.dias_semana | INTEGER | obligatoria, por defecto 0 | - |
| oferta.grupo_precio_id | INTEGER | - | - |
| oferta.armada_por_usuario_id | INTEGER | - | usuario.id |
| oferta.clave_solicitud | TEXT | - | - |
| oferta.huella_solicitud | TEXT | - | - |
| oferta.bajo_piso_autorizada | INTEGER | obligatoria, por defecto 0 | - |
| oferta.categoria_id | INTEGER | - | categoria.id |
| oferta.salidas_vistas_id | INTEGER | obligatoria, por defecto 0 | - |
| oferta.monto_minimo_centavos | INTEGER | - | - |
| oferta_apagada.id | INTEGER | clave primaria | - |
| oferta_apagada.oferta_id | INTEGER | obligatoria | oferta.id |
| oferta_apagada.motivo | TEXT | obligatoria | - |
| oferta_apagada.producto_id | INTEGER | - | producto.id |
| oferta_apagada.costo_centavos | INTEGER | obligatoria | - |
| oferta_apagada.precio_centavos | INTEGER | obligatoria | - |
| oferta_apagada.apagada_en | TEXT | obligatoria | - |
| oferta_apagada.resuelta_en | TEXT | - | - |
| oferta_apagada.sacado_en | TEXT | - | - |
| oferta_apagada.sacado_por | INTEGER | - | usuario.id |
| oferta_aviso.id | INTEGER | clave primaria | - |
| oferta_aviso.oferta_id | INTEGER | obligatoria | oferta.id |
| oferta_aviso.venta_id | INTEGER | obligatoria | venta.id |
| oferta_aviso.mostrado_en | TEXT | obligatoria | - |
| oferta_aviso.aceptado | INTEGER | obligatoria, por defecto 0 | - |
| oferta_aviso.usuario_id | INTEGER | obligatoria | usuario.id |
| oferta_aviso.created_at | TEXT | obligatoria | - |
| oferta_cartel.oferta_id | INTEGER | clave primaria | oferta.id |
| oferta_cartel.impreso_en | TEXT | obligatoria | - |
| oferta_cartel.sacado_en | TEXT | - | - |
| oferta_cartel.sacado_por | INTEGER | - | usuario.id |
| oferta_costo_autorizado.oferta_id | INTEGER | clave primaria | oferta.id |
| oferta_costo_autorizado.producto_id | INTEGER | clave primaria | producto.id |
| oferta_costo_autorizado.costo_centavos | INTEGER | obligatoria | - |
| oferta_escalon.oferta_id | INTEGER | clave primaria | oferta.id |
| oferta_escalon.cantidad_desde | INTEGER | clave primaria | - |
| oferta_escalon.precio_centavos | INTEGER | obligatoria | - |
| oferta_item.oferta_id | INTEGER | clave primaria | oferta.id |
| oferta_item.producto_id | INTEGER | clave primaria | producto.id |
| oferta_item.cantidad_milesimas | INTEGER | obligatoria | - |
| oferta_item.rol | TEXT | obligatoria | - |
| oferta_participante.id | INTEGER | clave primaria | - |
| oferta_participante.oferta_id | INTEGER | obligatoria | oferta.id |
| oferta_participante.producto_id | INTEGER | obligatoria | producto.id |
| oferta_participante.participa | INTEGER | obligatoria | - |
| oferta_participante.motivo | TEXT | - | - |
| oferta_participante.subio_costo | INTEGER | obligatoria | - |
| oferta_participante.precio_centavos | INTEGER | obligatoria | - |
| oferta_participante.costo_centavos | INTEGER | obligatoria | - |
| oferta_participante.comision_pb | INTEGER | obligatoria | - |
| oferta_participante.usuario_id | INTEGER | - | usuario.id |
| oferta_participante.creado_en | TEXT | obligatoria | - |
| oferta_participante_vigente.id | INTEGER | - | - |
| oferta_participante_vigente.oferta_id | INTEGER | - | - |
| oferta_participante_vigente.producto_id | INTEGER | - | - |
| oferta_participante_vigente.participa | INTEGER | - | - |
| oferta_participante_vigente.motivo | TEXT | - | - |
| oferta_participante_vigente.subio_costo | INTEGER | - | - |
| oferta_participante_vigente.precio_centavos | INTEGER | - | - |
| oferta_participante_vigente.costo_centavos | INTEGER | - | - |
| oferta_participante_vigente.comision_pb | INTEGER | - | - |
| oferta_participante_vigente.usuario_id | INTEGER | - | - |
| oferta_participante_vigente.creado_en | TEXT | - | - |
| oferta_participante_vigente.participo | - | - | - |
| outbox.id | INTEGER | clave primaria | - |
| outbox.evento | TEXT | obligatoria | - |
| outbox.payload_json | TEXT | obligatoria | - |
| outbox.estado | TEXT | obligatoria, por defecto 'PENDIENTE' | - |
| outbox.intentos | INTEGER | obligatoria, por defecto 0 | - |
| outbox.proximo_intento | TEXT | obligatoria | - |
| outbox.ultimo_error | TEXT | - | - |
| outbox.procesado_en | TEXT | - | - |
| outbox.created_at | TEXT | obligatoria | - |
| pago.id | INTEGER | clave primaria | - |
| pago.venta_id | INTEGER | - | venta.id |
| pago.movimiento_cc_id | INTEGER | - | movimiento_cc.id |
| pago.devolucion_id | INTEGER | - | - |
| pago.turno_id | INTEGER | obligatoria | caja_turno.id |
| pago.intento_cobro_id | INTEGER | - | - |
| pago.cuenta_cobro_id | INTEGER | - | - |
| pago.medio | TEXT | obligatoria | - |
| pago.monto_centavos | INTEGER | obligatoria | - |
| pago.vuelto_centavos | INTEGER | obligatoria, por defecto 0 | - |
| pago.estado | TEXT | obligatoria, por defecto 'APROBADO' | - |
| pago.id_externo | TEXT | - | - |
| pago.aprobado_manual | INTEGER | obligatoria, por defecto 0 | - |
| pago.autorizado_por | INTEGER | - | usuario.id |
| pago.marca_tarjeta | TEXT | - | - |
| pago.ultimos4 | TEXT | - | - |
| pago.cuotas | INTEGER | - | - |
| pago.lote | TEXT | - | - |
| pago.cupon | TEXT | - | - |
| pago.created_at | TEXT | obligatoria | - |
| pago.comision_real_centavos | INTEGER | - | - |
| pago.clave_solicitud | TEXT | - | - |
| pago_celular.pago_id | INTEGER | clave primaria | pago.id |
| pago_celular.dispositivo_id | INTEGER | obligatoria | dispositivo.id |
| pago_pendiente_proveedor.id | INTEGER | clave primaria | - |
| pago_pendiente_proveedor.proveedor_id | INTEGER | obligatoria | proveedor.id |
| pago_pendiente_proveedor.usuario_id | INTEGER | obligatoria | usuario.id |
| pago_pendiente_proveedor.concepto | TEXT | obligatoria | - |
| pago_pendiente_proveedor.monto_centavos | INTEGER | obligatoria | - |
| pago_pendiente_proveedor.vence | TEXT | obligatoria | - |
| pago_pendiente_proveedor.estado | TEXT | obligatoria | - |
| pago_pendiente_proveedor.cerrado_por_usuario_id | INTEGER | - | usuario.id |
| pago_pendiente_proveedor.cerrado_en | TEXT | - | - |
| pago_pendiente_proveedor.clave_solicitud | TEXT | obligatoria | - |
| pago_pendiente_proveedor.created_at | TEXT | obligatoria | - |
| pago_pendiente_proveedor.compra_id | INTEGER | - | compra.id |
| pago_pendiente_proveedor.repite_dia | INTEGER | - | - |
| pago_pendiente_proveedor.origen_id | INTEGER | - | pago_pendiente_proveedor.id |
| pago_pendiente_proveedor.reabre_pago_id | INTEGER | - | pago_pendiente_proveedor.id |
| pago_sin_union.pago_id | INTEGER | clave primaria | pago.id |
| pago_sin_union.motivo | TEXT | obligatoria | - |
| pago_sin_union.created_at | TEXT | obligatoria | - |
| pedido_encargo.pedido_id | INTEGER | clave primaria | pedido_proveedor.id |
| pedido_encargo.comprador_id | INTEGER | obligatoria | usuario.id |
| pedido_encargo.tope_centavos | INTEGER | obligatoria | - |
| pedido_encargo.efectivo_centavos | INTEGER | obligatoria | - |
| pedido_encargo.consultar_desde_pb | INTEGER | obligatoria | - |
| pedido_encargo.mandado_por | INTEGER | obligatoria | usuario.id |
| pedido_encargo.dispositivo_id | INTEGER | obligatoria | dispositivo.id |
| pedido_encargo.clave_solicitud | TEXT | obligatoria | - |
| pedido_encargo.huella_solicitud | TEXT | obligatoria | - |
| pedido_encargo.created_at | TEXT | obligatoria | - |
| pedido_encargo_cierre.pedido_id | INTEGER | clave primaria | pedido_encargo.pedido_id |
| pedido_encargo_cierre.gastado_centavos | INTEGER | obligatoria | - |
| pedido_encargo_cierre.usuario_id | INTEGER | obligatoria | usuario.id |
| pedido_encargo_cierre.anotada_en | TEXT | obligatoria | - |
| pedido_encargo_cierre.created_at | TEXT | obligatoria | - |
| pedido_encargo_foto.id | INTEGER | clave primaria | - |
| pedido_encargo_foto.pedido_id | INTEGER | obligatoria | pedido_encargo.pedido_id |
| pedido_encargo_foto.sha256 | TEXT | obligatoria | - |
| pedido_encargo_foto.extension | TEXT | obligatoria | - |
| pedido_encargo_foto.usuario_id | INTEGER | obligatoria | usuario.id |
| pedido_encargo_foto.created_at | TEXT | obligatoria | - |
| pedido_encargo_respuesta.id | INTEGER | clave primaria | - |
| pedido_encargo_respuesta.pedido_id | INTEGER | obligatoria | pedido_encargo.pedido_id |
| pedido_encargo_respuesta.item_id | INTEGER | obligatoria | pedido_proveedor_item.id |
| pedido_encargo_respuesta.resultado | TEXT | obligatoria | - |
| pedido_encargo_respuesta.cantidad_milesimas | INTEGER | obligatoria | - |
| pedido_encargo_respuesta.unidades_por_bulto | INTEGER | obligatoria | - |
| pedido_encargo_respuesta.precio_bulto_centavos | INTEGER | - | - |
| pedido_encargo_respuesta.reemplazo_producto_id | INTEGER | - | producto.id |
| pedido_encargo_respuesta.usuario_id | INTEGER | obligatoria | usuario.id |
| pedido_encargo_respuesta.anotada_en | TEXT | obligatoria | - |
| pedido_encargo_respuesta.created_at | TEXT | obligatoria | - |
| pedido_proveedor.id | INTEGER | clave primaria | - |
| pedido_proveedor.proveedor_id | INTEGER | obligatoria | proveedor.id |
| pedido_proveedor.usuario_id | INTEGER | obligatoria | usuario.id |
| pedido_proveedor.estado | TEXT | obligatoria | - |
| pedido_proveedor.incluye_costos | INTEGER | obligatoria, por defecto 0 | - |
| pedido_proveedor.texto_enviado | TEXT | - | - |
| pedido_proveedor.enviado_en | TEXT | - | - |
| pedido_proveedor.cerrado_en | TEXT | - | - |
| pedido_proveedor.created_at | TEXT | obligatoria | - |
| pedido_proveedor.updated_at | TEXT | obligatoria | - |
| pedido_proveedor.total_estimado_centavos | INTEGER | - | - |
| pedido_proveedor.contacto_envio | TEXT | - | - |
| pedido_proveedor.medio_envio | TEXT | - | - |
| pedido_proveedor.llega | TEXT | - | - |
| pedido_proveedor.clave_solicitud | TEXT | - | - |
| pedido_proveedor.huella_solicitud | TEXT | - | - |
| pedido_proveedor_item.id | INTEGER | clave primaria | - |
| pedido_proveedor_item.pedido_id | INTEGER | obligatoria | pedido_proveedor.id |
| pedido_proveedor_item.producto_id | INTEGER | obligatoria | producto.id |
| pedido_proveedor_item.descripcion | TEXT | obligatoria | - |
| pedido_proveedor_item.cantidad_milesimas | INTEGER | obligatoria | - |
| pedido_proveedor_item.unidades_por_pack | INTEGER | obligatoria | - |
| pedido_proveedor_item.cantidad_sugerida_milesimas | INTEGER | - | - |
| pedido_proveedor_item.created_at | TEXT | obligatoria | - |
| pedido_proveedor_item.ultimo_costo_centavos | INTEGER | - | - |
| pedido_proveedor_item.piezas | INTEGER | - | - |
| pedido_proveedor_item.motivo | TEXT | - | - |
| pedido_recepcion.id | INTEGER | clave primaria | - |
| pedido_recepcion.pedido_id | INTEGER | obligatoria | pedido_proveedor.id |
| pedido_recepcion.usuario_id | INTEGER | obligatoria | usuario.id |
| pedido_recepcion.dispositivo_id | INTEGER | obligatoria | dispositivo.id |
| pedido_recepcion.clave_solicitud | TEXT | obligatoria | - |
| pedido_recepcion.huella_solicitud | TEXT | obligatoria | - |
| pedido_recepcion.created_at | TEXT | obligatoria | - |
| pedido_recepcion_foto.id | INTEGER | clave primaria | - |
| pedido_recepcion_foto.pedido_id | INTEGER | obligatoria | pedido_proveedor.id |
| pedido_recepcion_foto.sha256 | TEXT | obligatoria | - |
| pedido_recepcion_foto.extension | TEXT | obligatoria | - |
| pedido_recepcion_foto.usuario_id | INTEGER | obligatoria | usuario.id |
| pedido_recepcion_foto.created_at | TEXT | obligatoria | - |
| pedido_recepcion_item.recepcion_id | INTEGER | clave primaria | pedido_recepcion.id |
| pedido_recepcion_item.item_id | INTEGER | clave primaria | pedido_proveedor_item.id |
| pedido_recepcion_item.esperada_milesimas | INTEGER | obligatoria | - |
| pedido_recepcion_item.recibida_milesimas | INTEGER | obligatoria | - |
| primer_uso_dato.clave | TEXT | clave primaria | - |
| primer_uso_dato.valor | TEXT | obligatoria | - |
| primer_uso_dato.updated_at | TEXT | obligatoria | - |
| producto.id | INTEGER | clave primaria | - |
| producto.referencia | TEXT | - | - |
| producto.nombre | TEXT | obligatoria | - |
| producto.marca | TEXT | - | - |
| producto.categoria_id | INTEGER | obligatoria | categoria.id |
| producto.proveedor_id | INTEGER | - | proveedor.id |
| producto.tipo | TEXT | obligatoria | - |
| producto.codigo_generico | TEXT | - | - |
| producto.plu | INTEGER | - | - |
| producto.costo_centavos | INTEGER | obligatoria, por defecto 0 | - |
| producto.costo_real | INTEGER | obligatoria, por defecto 0 | - |
| producto.precio_venta_centavos | INTEGER | - | - |
| producto.precio_kg_centavos | INTEGER | - | - |
| producto.margen_estimado_pb | INTEGER | - | - |
| producto.precio_actualizado_en | TEXT | obligatoria | - |
| producto.activo | INTEGER | obligatoria, por defecto 1 | - |
| producto.created_at | TEXT | obligatoria | - |
| producto.updated_at | TEXT | obligatoria | - |
| producto.deleted_at | TEXT | - | - |
| producto.foto_path | TEXT | - | - |
| producto.nota_vencimiento | TEXT | - | - |
| producto.controla_stock | INTEGER | obligatoria, por defecto 0 | - |
| producto.stock_milesimas | INTEGER | obligatoria, por defecto 0 | - |
| producto.contenido_milesimas | INTEGER | - | - |
| producto.unidad_contenido | TEXT | - | - |
| producto.grupo_precio_id | INTEGER | - | grupo_precio.id |
| producto.costo_neto_centavos | INTEGER | - | - |
| producto.costo_impuestos_ids | TEXT | - | - |
| producto.stock_minimo_milesimas | INTEGER | - | - |
| producto.costo_iva_pb | INTEGER | - | - |
| producto.costo_otros_pb | INTEGER | - | - |
| producto.stock_excluido | INTEGER | obligatoria, por defecto 0 | - |
| producto.vence_el | TEXT | - | - |
| proveedor.id | INTEGER | clave primaria | - |
| proveedor.nombre | TEXT | obligatoria | - |
| proveedor.cuit | TEXT | - | - |
| proveedor.telefono | TEXT | - | - |
| proveedor.contacto | TEXT | - | - |
| proveedor.dias_visita | TEXT | - | - |
| proveedor.notas | TEXT | - | - |
| proveedor.activo | INTEGER | obligatoria, por defecto 1 | - |
| proveedor.created_at | TEXT | obligatoria | - |
| proveedor.updated_at | TEXT | obligatoria | - |
| proveedor.deleted_at | TEXT | - | - |
| proveedor.costo_sin_impuestos | INTEGER | obligatoria, por defecto 0 | - |
| proveedor.iva_pb | INTEGER | obligatoria, por defecto 2100 | - |
| proveedor.otros_impuestos_pb | INTEGER | obligatoria, por defecto 0 | - |
| proveedor.pedido_minimo_centavos | INTEGER | - | - |
| proveedor.rubro | TEXT | - | - |
| rubro.id | INTEGER | clave primaria | - |
| rubro.nombre | TEXT | obligatoria | - |
| rubro.created_at | TEXT | obligatoria | - |
| rubro.updated_at | TEXT | obligatoria | - |
| rubro.deleted_at | TEXT | - | - |
| rubro.color | TEXT | - | - |
| rubro.boton_en_caja | INTEGER | obligatoria, por defecto 1 | - |
| secreto.proposito | TEXT | clave primaria | - |
| secreto.valor_cifrado | TEXT | obligatoria | - |
| secreto.created_at | TEXT | obligatoria | - |
| secreto.updated_at | TEXT | obligatoria | - |
| sinonimo.id | INTEGER | clave primaria | - |
| sinonimo.termino | TEXT | obligatoria | - |
| sinonimo.tipo | TEXT | obligatoria | - |
| sinonimo.equivalente | TEXT | - | - |
| sinonimo.categoria_id | INTEGER | - | categoria.id |
| sinonimo.ambos_sentidos | INTEGER | obligatoria, por defecto 0 | - |
| sinonimo.activo | INTEGER | obligatoria, por defecto 1 | - |
| sinonimo.created_at | TEXT | obligatoria | - |
| sinonimo.updated_at | TEXT | obligatoria | - |
| sinonimo.deleted_at | TEXT | - | - |
| solicitud_celular.id | INTEGER | clave primaria | - |
| solicitud_celular.clave_solicitud | TEXT | obligatoria | - |
| solicitud_celular.tipo | TEXT | obligatoria | - |
| solicitud_celular.producto_id | INTEGER | obligatoria | producto.id |
| solicitud_celular.huella | TEXT | obligatoria | - |
| solicitud_celular.precio_antes_centavos | INTEGER | - | - |
| solicitud_celular.precio_centavos | INTEGER | obligatoria | - |
| solicitud_celular.etiqueta_id | INTEGER | - | cola_etiqueta.id |
| solicitud_celular.usuario_id | INTEGER | obligatoria | usuario.id |
| solicitud_celular.dispositivo_id | INTEGER | obligatoria | dispositivo.id |
| solicitud_celular.created_at | TEXT | obligatoria | - |
| sorteo.id | INTEGER | clave primaria | - |
| sorteo.nombre | TEXT | obligatoria | - |
| sorteo.estado | TEXT | obligatoria | - |
| sorteo.compras_desde | TEXT | - | - |
| sorteo.compras_hasta | TEXT | - | - |
| sorteo.fecha_sorteo | TEXT | - | - |
| sorteo.monto_por_numero_centavos | INTEGER | - | - |
| sorteo.tope_numeros_por_compra | INTEGER | - | - |
| sorteo.plazo_retiro_dias | INTEGER | - | - |
| sorteo.enlace_grupo | TEXT | - | - |
| sorteo.motivo_suspension | TEXT | - | - |
| sorteo.suspendido_en | TEXT | - | - |
| sorteo.creado_en | TEXT | obligatoria | - |
| sorteo.clave_solicitud | TEXT | - | - |
| sorteo_anulacion.id | INTEGER | clave primaria | - |
| sorteo_anulacion.sorteo_numero_id | INTEGER | obligatoria | sorteo_numero.id |
| sorteo_anulacion.devolucion_id | INTEGER | - | devolucion.id |
| sorteo_anulacion.motivo | TEXT | obligatoria | - |
| sorteo_anulacion.creado_en | TEXT | obligatoria | - |
| sorteo_cupon.id | INTEGER | clave primaria | - |
| sorteo_cupon.sorteo_id | INTEGER | obligatoria | sorteo.id |
| sorteo_cupon.venta_id | INTEGER | - | venta.id |
| sorteo_cupon.base_centavos | INTEGER | obligatoria | - |
| sorteo_cupon.fiado_centavos | INTEGER | obligatoria | - |
| sorteo_cupon.tope_aplicado | INTEGER | obligatoria | - |
| sorteo_cupon.usuario_id | INTEGER | obligatoria | usuario.id |
| sorteo_cupon.autorizado_por | INTEGER | - | usuario.id |
| sorteo_cupon.clave_solicitud | TEXT | - | - |
| sorteo_cupon.creado_en | TEXT | obligatoria | - |
| sorteo_impresion.id | INTEGER | clave primaria | - |
| sorteo_impresion.cupon_id | INTEGER | obligatoria | sorteo_cupon.id |
| sorteo_impresion.reimpresion | INTEGER | obligatoria | - |
| sorteo_impresion.clave_solicitud | TEXT | - | - |
| sorteo_impresion.usuario_id | INTEGER | obligatoria | usuario.id |
| sorteo_impresion.autorizado_por | INTEGER | - | usuario.id |
| sorteo_impresion.pedido_en | TEXT | obligatoria | - |
| sorteo_impresion.impreso_en | TEXT | - | - |
| sorteo_numero.id | INTEGER | clave primaria | - |
| sorteo_numero.sorteo_id | INTEGER | obligatoria | sorteo.id |
| sorteo_numero.numero | INTEGER | obligatoria | - |
| sorteo_numero.venta_id | INTEGER | - | venta.id |
| sorteo_numero.cupon_id | INTEGER | obligatoria | sorteo_cupon.id |
| sorteo_premio.sorteo_id | INTEGER | obligatoria | sorteo.id |
| sorteo_premio.producto_id | INTEGER | obligatoria | producto.id |
| sorteo_premio.cantidad_milesimas | INTEGER | obligatoria | - |
| sorteo_premio.costo_centavos | INTEGER | obligatoria | - |
| sorteo_resultado.id | INTEGER | clave primaria | - |
| sorteo_resultado.sorteo_id | INTEGER | obligatoria | sorteo.id |
| sorteo_resultado.sorteo_numero_id | INTEGER | obligatoria | sorteo_numero.id |
| sorteo_resultado.orden | INTEGER | obligatoria | - |
| sorteo_resultado.elegido_en | TEXT | obligatoria | - |
| sorteo_resultado.retira_hasta | TEXT | obligatoria | - |
| sorteo_resultado.usuario_id | INTEGER | obligatoria | usuario.id |
| sorteo_resultado.autorizado_por | INTEGER | obligatoria | usuario.id |
| sorteo_resultado.clave_solicitud | TEXT | obligatoria | - |
| sorteo_resultado.en_juego | INTEGER | obligatoria | - |
| sorteo_resultado.gratis | INTEGER | obligatoria | - |
| sorteo_resultado.anulados | INTEGER | obligatoria | - |
| sorteo_resultado.indice | INTEGER | obligatoria | - |
| sorteo_resultado.lista_sha256 | TEXT | obligatoria | - |
| sorteo_retiro.id | INTEGER | clave primaria | - |
| sorteo_retiro.sorteo_resultado_id | INTEGER | obligatoria | sorteo_resultado.id |
| sorteo_retiro.retirado_en | TEXT | obligatoria | - |
| sorteo_retiro.usuario_id | INTEGER | obligatoria | usuario.id |
| sorteo_retiro.clave_solicitud | TEXT | obligatoria | - |
| tope_monotributo.id | INTEGER | clave primaria | - |
| tope_monotributo.categoria | TEXT | obligatoria | - |
| tope_monotributo.tope_anual_centavos | INTEGER | obligatoria | - |
| tope_monotributo.vigencia_desde | TEXT | obligatoria | - |
| tope_monotributo.created_at | TEXT | obligatoria | - |
| tope_monotributo.updated_at | TEXT | obligatoria | - |
| transferencia_a_elegir.pago_id | INTEGER | clave primaria | pago.id |
| transferencia_a_elegir.created_at | TEXT | obligatoria | - |
| transferencia_a_elegir.ninguna_en | TEXT | - | - |
| usuario.id | INTEGER | clave primaria | - |
| usuario.nombre | TEXT | obligatoria | - |
| usuario.rol | TEXT | obligatoria | - |
| usuario.pin_hash | TEXT | - | - |
| usuario.intentos_fallidos | INTEGER | obligatoria, por defecto 0 | - |
| usuario.bloqueado_hasta | TEXT | - | - |
| usuario.activo | INTEGER | obligatoria, por defecto 1 | - |
| usuario.created_at | TEXT | obligatoria | - |
| usuario.updated_at | TEXT | obligatoria | - |
| usuario.deleted_at | TEXT | - | - |
| usuario.puede_descuentos | INTEGER | obligatoria, por defecto 0 | - |
| usuario.puede_abrir_cajon | INTEGER | obligatoria, por defecto 0 | - |
| usuario.puede_devoluciones | INTEGER | obligatoria, por defecto 0 | - |
| usuario.ultimo_ingreso | TEXT | - | - |
| usuario.vista_simple | INTEGER | obligatoria, por defecto 0 | - |
| usuario.puede_comprar | INTEGER | obligatoria, por defecto 0 | - |
| venta.id | INTEGER | clave primaria | - |
| venta.numero_ticket | INTEGER | obligatoria | - |
| venta.turno_id | INTEGER | obligatoria | caja_turno.id |
| venta.usuario_id | INTEGER | obligatoria | usuario.id |
| venta.dispositivo_id | INTEGER | obligatoria | dispositivo.id |
| venta.cliente_id | INTEGER | - | - |
| venta.fecha_hora | TEXT | obligatoria | - |
| venta.total_bruto_centavos | INTEGER | obligatoria, por defecto 0 | - |
| venta.ajustes_centavos | INTEGER | obligatoria, por defecto 0 | - |
| venta.total_final_centavos | INTEGER | obligatoria, por defecto 0 | - |
| venta.estado | TEXT | obligatoria | - |
| venta.facturar_manual | INTEGER | obligatoria, por defecto 0 | - |
| venta.motivo_cancelacion | TEXT | - | - |
| venta.created_at | TEXT | obligatoria | - |
| venta.receptor_doc_tipo | INTEGER | - | - |
| venta.receptor_doc_nro | TEXT | - | - |
| venta.receptor_condicion_iva | INTEGER | - | - |
| venta.receptor_tope_centavos | INTEGER | - | - |
| venta.nota | TEXT | - | - |
| venta.sena | TEXT | - | - |
| venta.origen | TEXT | obligatoria, por defecto 'CAJA' | - |
| venta.clave_contingencia | TEXT | - | - |
| venta_contingencia.venta_id | INTEGER | clave primaria | venta.id |
| venta_contingencia.huella | TEXT | obligatoria | - |
| venta_contingencia.sin_comprobar | INTEGER | obligatoria | - |
| venta_contingencia.pasada_por | INTEGER | obligatoria | usuario.id |
| venta_contingencia.autorizado_por | INTEGER | - | usuario.id |
| venta_contingencia.pasada_en | TEXT | obligatoria | - |
| venta_contingencia_anulada.clave | TEXT | clave primaria | - |
| venta_contingencia_anulada.hora | TEXT | obligatoria | - |
| venta_contingencia_anulada.total_centavos | INTEGER | obligatoria | - |
| venta_contingencia_anulada.dispositivo_id | INTEGER | obligatoria | dispositivo.id |
| venta_contingencia_anulada.pasada_por | INTEGER | obligatoria | usuario.id |
| venta_contingencia_anulada.registrada_en | TEXT | obligatoria | - |
| venta_refacturable.venta_id | INTEGER | - | - |
| venta_refacturable.monto_centavos | - | - | - |
| ventas_en_celular.celular | TEXT | clave primaria | - |
| ventas_en_celular.dispositivo_id | INTEGER | obligatoria | dispositivo.id |
| ventas_en_celular.ventas_json | TEXT | obligatoria | - |
| ventas_en_celular.avisado_en | TEXT | obligatoria | - |
