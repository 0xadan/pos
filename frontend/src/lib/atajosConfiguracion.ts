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
  cierre_z: 'Cerrar el turno',
  ayuda: 'Ayuda de teclas',
  buscar_articulo: 'Buscar producto (nombre o código)',
  consultar_precio: 'Consultar precio',
  cancelar_ticket: 'Cancelar el ticket',
  cobro_cuenta_corriente: 'Cobrar una cuenta',
  ingreso_valores: 'Poner plata en el cajón',
  fondo_fijo: 'Plata para arrancar',
  cierre_x: 'Cómo va el turno',
  declaracion_caja: 'Contar el efectivo',
  reimprimir_cierres: 'Cierres anteriores',
  etiquetas: 'Etiquetas',
  consultar_ventas: 'Ventas del día (reimprimir o anular)',
  reportes: 'Informes y planillas',
  medio_efectivo: 'En el cobro: Efectivo',
  medio_transferencia: 'En el cobro: Transferencia',
  medio_qr: 'En el cobro: QR',
  medio_tarjeta: 'En el cobro: Tarjeta',
  medio_fiado: 'En el cobro: Fiado',
}

// Las que hablaban de «ítem», «modal» o «panel lateral»: acá se dicen como en la caja. No cambian el orden.
const RENOMBRADOS: Record<string, string> = {
  volver: 'Volver a la venta o cerrar la ventana',
  borrar_item: 'Borrar el renglón elegido',
  sumar_uno: 'Sumar uno al renglón elegido',
  restar_uno: 'Restar uno al renglón elegido',
  linea_anterior: 'Renglón de arriba',
  linea_siguiente: 'Renglón de abajo',
  panel_pestana_1: 'Rubro 1',
  panel_pestana_2: 'Rubro 2',
  panel_pestana_3: 'Rubro 3',
  panel_pestana_4: 'Rubro 4',
  panel_pestana_5: 'Rubro 5',
  stock_articulo: 'Stock del renglón elegido',
}

/**
 * La otra acción que ya usa esa tecla y se escucha a la vez (la misma regla que valida el backend al guardar): el mismo
 * modo, el global con cualquiera y, en el cobro, «Elegir cliente» con los medios.
 */
export function accionQueUsa<T extends Pick<Atajo, 'accion' | 'modo'>>(
  atajos: readonly T[],
  teclas: Readonly<Record<string, string>>,
  accion: string,
  tecla: string,
): T | undefined {
  const propia = atajos.find((a) => a.accion === accion)
  if (!propia) return undefined
  const medio = (x: string): boolean => x.startsWith('medio_')
  return atajos.find(
    (a) =>
      a.accion !== accion &&
      teclas[a.accion] === tecla &&
      (a.modo === propia.modo ||
        a.modo === 'global' ||
        propia.modo === 'global' ||
        (accion === 'asignar_cliente' && medio(a.accion)) ||
        (medio(accion) && a.accion === 'asignar_cliente')),
  )
}

/** Las acciones que dibuja la lámina, en su orden; las demás se ven al pedirlas o al buscarlas. */
export const ACCIONES_LAMINA: ReadonlySet<string> = new Set([
  'cobrar', 'buscar_nombre', 'buscar_referencia', 'asignar_cliente', 'alternar_factura', 'retiro', 'pago_proveedores',
  'enviar_espera', 'ver_espera', 'recargo', 'descuento', 'abrir_cajon', 'cierre_z', 'ayuda',
])

/** Texto de la acción en esta pantalla (el de la lámina, o la descripción del backend si no está en la lista). */
export function textoAtajo(a: Pick<Atajo, 'accion' | 'descripcion'>): string {
  return NOMBRES[a.accion] ?? RENOMBRADOS[a.accion] ?? a.descripcion
}

/** Los atajos en el orden de la lámina; lo que no está en la lista va al final, en el orden del backend. */
export function ordenarAtajos<T extends Pick<Atajo, 'accion'>>(atajos: readonly T[]): T[] {
  const orden = Object.keys(NOMBRES)
  const puesto = (a: T): number => (orden.indexOf(a.accion) + 1 || orden.length + 1)
  return [...atajos].sort((x, y) => puesto(x) - puesto(y))
}
