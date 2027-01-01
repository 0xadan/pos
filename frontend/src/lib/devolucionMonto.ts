// Devolución de una venta con descuento por monto (T-NUE-160, RF-38, RN-18): el importe lo da la previa del backend y
// acá solo se arman los textos de la ventana (láminas C-Devolucion-descuento-perdido, -monto-sin-plata, -monto-error).
import { ErrorApi } from './api'
import type { PreviaDevolucion } from './devolucionesApi'
import { formatearPantalla, formatearRestado } from './dinero'
import type { ItemTicket } from './ticket'

export type EstadoPreviaDevolucion = { fase: 'calculando' } | { fase: 'lista'; previa: PreviaDevolucion } | { fase: 'error'; error: unknown }

export interface VistaDevolucionMonto {
  seDevuelve: string
  renglones: { rotulo: string; valor: string; nota?: string }[]
  aviso: string | null
  reintentar: boolean
  boton: string
  habilitado: boolean
}

const SIN_PLATA = 'Con esto no queda plata para devolver: devolvé más o hacé la devolución total.'

/** Solo las ventas que tuvieron descuento por monto piden la previa; el resto se calcula como siempre. */
export function usaPreviaDevolucion(items: readonly Pick<ItemTicket, 'tipo' | 'ofertaTipo' | 'cantidadMilesimas'>[]): boolean {
  return items.some((i) => i.tipo === 'AJUSTE' && i.ofertaTipo === 'MONTO' && i.cantidadMilesimas !== 0)
}

export function vistaDevolucionMonto(estado: EstadoPreviaDevolucion, montoMinimoCentavos: number | null): VistaDevolucionMonto {
  const apagado = { renglones: [], aviso: null, reintentar: false, boton: 'Devolver', habilitado: false }
  if (estado.fase === 'calculando') return { ...apagado, seDevuelve: 'Calculando…' }
  if (estado.fase === 'error') {
    // Con respuesta del servidor va su mensaje; «Probar de nuevo» solo cuando no contestó.
    const delServidor = estado.error instanceof ErrorApi && estado.error.codigo !== 'sin_conexion' ? estado.error : null
    const aviso = delServidor === null ? 'No se pudo calcular cuánto devolver.' : delServidor.codigo === 'sin_plata_para_devolver' ? SIN_PLATA : delServidor.message
    return { ...apagado, seDevuelve: '—', aviso, reintentar: delServidor === null }
  }
  const p = estado.previa
  const monto = formatearPantalla(p.montoCentavos)
  const renglones =
    p.descuentoPerdidoCentavos > 0
      ? [
          { rotulo: 'Pagó por lo que devuelve', valor: formatearPantalla(p.pagadoCentavos) },
          {
            rotulo: 'Menos el descuento que ya no corresponde',
            valor: formatearRestado(p.descuentoPerdidoCentavos),
            ...(montoMinimoCentavos === null ? {} : { nota: `Con lo que se queda ya no llega a ${formatearPantalla(montoMinimoCentavos)}.` }),
          },
        ]
      : []
  return { seDevuelve: monto, renglones, aviso: null, reintentar: false, boton: `Devolver ${monto}`, habilitado: true }
}
