// Orden y nombres de los atajos en Configuración › Caja y teclas (lámina H-Caja-y-teclas): una sola tabla, con el nombre de
// cada acción en el lenguaje del Dueño. El texto de la ayuda `H` sale del mapa del backend; acá solo cambia lo que se lee en
// esta pantalla. Lo que la lámina no nombra va al final, con su texto o la descripción del backend.
import type { Atajo } from './teclado'

const NOMBRES: Record<string, string> = {
  cobrar: 'Cobrar',
  buscar_nombre: 'Buscar por nombre',
  buscar_referencia: 'Buscar por referencia',
  asignar_cliente: 'Elegir cliente',
  alternar_factura: 'Pedir factura',
  retiro: 'Retiro de caja',
  pago_proveedores: 'Pago a proveedor',
  enviar_espera: 'Mandar a espera',
  ver_espera: 'Ver en espera',
  recargo: 'Recargo',
  descuento: 'Descuento',
  abrir_cajon: 'Abrir el cajón',
  cierre_z: 'Cierre de turno',
  ayuda: 'Ayuda de teclas',
  buscar_articulo: 'Buscar producto (nombre o código)',
  consultar_precio: 'Consultar precio',
  cancelar_ticket: 'Cancelar el ticket',
  cobro_cuenta_corriente: 'Cobrar una deuda',
  ingreso_valores: 'Poner plata en el cajón',
  fondo_fijo: 'Plata para arrancar',
  cierre_x: 'Cómo va el turno',
  declaracion_caja: 'Contar el efectivo',
  reimprimir_cierres: 'Volver a imprimir un cierre',
  etiquetas: 'Etiquetas',
  consultar_ventas: 'Ventas del día (reimprimir o anular)',
  reportes: 'Informes y planillas',
  medio_efectivo: 'En el cobro: Efectivo',
  medio_transferencia: 'En el cobro: Transferencia',
  medio_qr: 'En el cobro: QR',
  medio_tarjeta: 'En el cobro: Tarjeta',
  medio_fiado: 'En el cobro: Fiado',
}

/** Las acciones que dibuja la lámina, en su orden; las demás se ven al pedirlas o al buscarlas. */
export const ACCIONES_LAMINA: ReadonlySet<string> = new Set([
  'cobrar', 'buscar_nombre', 'buscar_referencia', 'asignar_cliente', 'alternar_factura', 'retiro', 'pago_proveedores',
  'enviar_espera', 'ver_espera', 'recargo', 'descuento', 'abrir_cajon', 'cierre_z', 'ayuda',
])

/** Texto de la acción en esta pantalla (el de la lámina, o la descripción del backend si no está en la lista). */
export function textoAtajo(a: Pick<Atajo, 'accion' | 'descripcion'>): string {
  return NOMBRES[a.accion] ?? a.descripcion
}

/** Los atajos en el orden de la lámina; lo que no está en la lista va al final, en el orden del backend. */
export function ordenarAtajos<T extends Pick<Atajo, 'accion'>>(atajos: readonly T[]): T[] {
  const orden = Object.keys(NOMBRES)
  const puesto = (a: T): number => (orden.indexOf(a.accion) + 1 || orden.length + 1)
  return [...atajos].sort((x, y) => puesto(x) - puesto(y))
}
