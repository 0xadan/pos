// Acciones del mapa (config/atajos.json) que ya funcionan en esta versión
// (RF-27, hueco 7). Las demás se ven deshabilitadas en la ayuda H y avisan
// «Todavía no está disponible.». Cada tarea que implementa una acción la suma
// acá. T-PC1-11.
export const ACCIONES_IMPLEMENTADAS: ReadonlySet<string> = new Set([
  'fondo_fijo',
  'buscar_articulo',
  'buscar_nombre',
  'buscar_referencia',
  'ayuda',
  'volver',
  'borrar_item',
  'sumar_uno', // propuesta 0161-35
  'restar_uno',
  'linea_anterior',
  'linea_siguiente',
  'panel_pestana_1',
  'panel_pestana_2',
  'panel_pestana_3',
  'panel_pestana_4',
  'panel_pestana_5',
  'consultar_precio', // T-PC1-13
  'ver_espera', // T-PC1-14
  'enviar_espera', // T-PC1-14
  'asignar_cliente', // T-PC1-15
  'cobro_cuenta_corriente', // T-PC1-15
  'cobrar', // T-PC1-16
  'cancelar_ticket', // T-PC1-16
  'billete_1000', // T-PC1-16
  'billete_2000', // T-PC1-16
  'billete_10000', // T-PC1-16
  'billete_20000', // T-PC1-16
  'justo', // T-PC1-16
  'confirmar_imprimir', // T-PC1-16
  'medio_efectivo', // D41 (las cinco)
  'medio_transferencia',
  'medio_qr',
  'medio_tarjeta',
  'medio_fiado',
  'reimprimir_ultimo', // T-PC1-17
  'retiro', // T-PC1-18
  'ingreso_valores', // T-PC1-18
  'pago_proveedores', // T-PC1-18
  'declaracion_caja', // T-PC1-18
  'cierre_x', // T-PC1-18
  'cierre_z', // T-PC1-18
  'reimprimir_cierres', // T-PC1-18
  'recargo', // T-PC1-19
  'descuento', // T-PC1-19
  'abrir_cajon', // T-PC1-19
  'consultar_ventas', // T-PC1-19
  'etiquetas', // T-PC1-20
  'reportes', // T-PC1-22
  'alternar_factura', // T-PC3-04
  'cambiar_usuario', // T-PC4-02
  'stock_articulo', // T-PC6-04 (Alt+S, RF-19)
])
