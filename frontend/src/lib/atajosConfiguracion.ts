// Reparto y nombres de los atajos en Configuración › Caja y teclas (lienzo 00f4, ConfCajaTeclas): cuatro tarjetas (Venta, Plata del
// cajón, Turno, Otras) con el nombre de cada acción en el lenguaje del Dueño. El texto de la ayuda `H` sale del mapa del backend;
// acá solo cambia lo que se lee en esta pantalla. Una acción que el lienzo no nombra (consultar precio, cambiar de usuario, las
// teclas de las pestañas…) queda en «Otras» con la descripción del backend, para que se pueda seguir cambiando.
import type { Atajo } from './teclado'

export type GrupoAtajos = 'Venta' | 'Plata del cajón' | 'Turno' | 'Otras'

interface Nombre {
  grupo: GrupoAtajos
  texto: string
}

const NOMBRES: Record<string, Nombre> = {
  cobrar: { grupo: 'Venta', texto: 'Cobrar' },
  buscar_articulo: { grupo: 'Venta', texto: 'Buscar producto (nombre o código)' },
  buscar_nombre: { grupo: 'Venta', texto: 'Buscar por nombre' },
  buscar_referencia: { grupo: 'Venta', texto: 'Buscar por código interno' },
  asignar_cliente: { grupo: 'Venta', texto: 'Buscar o elegir cliente' },
  alternar_factura: { grupo: 'Venta', texto: 'Cambiar entre ticket y factura' },
  enviar_espera: { grupo: 'Venta', texto: 'Dejar el ticket en espera' },
  ver_espera: { grupo: 'Venta', texto: 'Ver tickets en espera' },
  recargo: { grupo: 'Venta', texto: 'Recargo' },
  descuento: { grupo: 'Venta', texto: 'Descuento' },
  cancelar_ticket: { grupo: 'Venta', texto: 'Cancelar el ticket' },
  cobro_cuenta_corriente: { grupo: 'Venta', texto: 'Cobrar una deuda' },
  abrir_cajon: { grupo: 'Plata del cajón', texto: 'Abrir el cajón sin venta' },
  retiro: { grupo: 'Plata del cajón', texto: 'Sacar plata del cajón' },
  ingreso_valores: { grupo: 'Plata del cajón', texto: 'Poner plata en el cajón' },
  pago_proveedores: { grupo: 'Plata del cajón', texto: 'Pagar a un proveedor' },
  fondo_fijo: { grupo: 'Plata del cajón', texto: 'Plata para arrancar' },
  cierre_x: { grupo: 'Turno', texto: 'Cómo va el turno' },
  declaracion_caja: { grupo: 'Turno', texto: 'Contar el efectivo' },
  cierre_z: { grupo: 'Turno', texto: 'Cerrar el turno' },
  reimprimir_cierres: { grupo: 'Turno', texto: 'Volver a imprimir un cierre' },
  etiquetas: { grupo: 'Otras', texto: 'Etiquetas' },
  consultar_ventas: { grupo: 'Otras', texto: 'Ventas del día (reimprimir o anular)' },
  reportes: { grupo: 'Otras', texto: 'Informes y planillas' },
}

export const GRUPOS_ATAJOS: readonly GrupoAtajos[] = ['Venta', 'Plata del cajón', 'Turno', 'Otras']

/** Texto de la acción en esta pantalla (el del lienzo, o la descripción del backend si el lienzo no la nombra). */
export function textoAtajo(a: Pick<Atajo, 'accion' | 'descripcion'>): string {
  return NOMBRES[a.accion]?.texto ?? a.descripcion
}

export function grupoAtajo(a: Pick<Atajo, 'accion'>): GrupoAtajos {
  return NOMBRES[a.accion]?.grupo ?? 'Otras'
}

/** Los atajos de cada grupo en el orden del lienzo; lo que no nombra va al final de «Otras», en el orden del backend. */
export function atajosPorGrupo<T extends Pick<Atajo, 'accion'>>(atajos: readonly T[]): Record<GrupoAtajos, T[]> {
  const orden = Object.keys(NOMBRES)
  const grupos: Record<GrupoAtajos, T[]> = { Venta: [], 'Plata del cajón': [], Turno: [], Otras: [] }
  const conocidos = atajos.filter((a) => a.accion in NOMBRES).sort((x, y) => orden.indexOf(x.accion) - orden.indexOf(y.accion))
  for (const a of conocidos) grupos[grupoAtajo(a)].push(a)
  for (const a of atajos) if (!(a.accion in NOMBRES)) grupos.Otras.push(a)
  return grupos
}
