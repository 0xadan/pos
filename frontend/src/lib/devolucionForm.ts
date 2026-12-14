// Validación y armado del pedido de devolución de venta (RF-38, RN-21, HU-17, T-DIS-01).
// Función pura: sin runas, sin DOM ni audio. Importes en centavos enteros (parsearCentavos).
import { parsearCantidadMilesimas, parsearCentavos } from './dinero'
import type { ComprobanteVenta } from './comprobantesApi'
import { armarTramos, eleccionDelMedio, type EleccionMedio } from './notaCredito'
import type { PedidoDevolucionVenta } from './devolucionesApi'

/** Sin nada elegido con − / + (ventana de devolución, T-DIS-04). */
export const TXT_SIN_CANTIDAD = 'Elegí con + qué productos vuelven.'

export type FocoDevolucion = 'motivo' | 'pin' | null

export interface EntradaDevolucion {
  itemsDevolvibles: Array<{ itemId: number; descripcion: string; tipo: string; disponibleMilesimas: number }>
  devolucionTotal: boolean
  cantidadesTexto: Record<number, string>
  mostrarReparto: boolean
  mediosActivos: Array<{ medio: string; disponible: number }>
  tramosTexto: Record<string, string>
  elecciones: Record<string, EleccionMedio>
  eleccionNC: Record<string, { comprobanteId: number | null; sin: boolean }>
  bloqueo: { mensaje: string } | null
  motivo: string
  /** PIN tecleado en el modal (flujo viejo). Sin PIN (undefined) no se valida: lo junta la ventanita (T-DIS-04). */
  pin?: string
  /** Cantidades en milésimas por itemId (− / + de la ventana de devolución, T-DIS-04); si está, manda sobre el texto. */
  cantidades?: Record<number, number>
}

export type ResultadoDevolucion =
  | { ok: true; pedido: PedidoDevolucionVenta }
  | { ok: false; mensaje: string; foco: FocoDevolucion }

export function nombreMedio(medio: string): string {
  if (medio === 'EFECTIVO') return 'Efectivo'
  if (medio === 'TRANSFERENCIA') return 'Transferencia'
  if (medio === 'QR') return 'QR'
  if (medio === 'TARJETA') return 'Tarjeta'
  if (medio === 'FIADO') return 'Fiado'
  return medio
}

function error(mensaje: string, foco: FocoDevolucion = null): ResultadoDevolucion {
  return { ok: false, mensaje, foco }
}

export function validarDevolucion(e: EntradaDevolucion): ResultadoDevolucion {
  if (e.bloqueo !== null) return error(e.bloqueo.mensaje)

  const items: Array<{ itemId: number; cantidadMilesimas: number }> = []
  if (!e.devolucionTotal) {
    for (const it of e.itemsDevolvibles) {
      if (it.disponibleMilesimas <= 0) continue
      const mil = e.cantidades ? (e.cantidades[it.itemId] ?? 0) : parsearCantidadMilesimas(e.cantidadesTexto[it.itemId] ?? '', it.tipo === 'PESABLE')
      if (mil === null) return error(`Cantidad inválida para "${it.descripcion}".`)
      if (mil > it.disponibleMilesimas) return error(`La cantidad a devolver de "${it.descripcion}" supera lo disponible.`)
      if (mil > 0) items.push({ itemId: it.itemId, cantidadMilesimas: mil })
    }
    if (items.length === 0) return error(e.cantidades ? TXT_SIN_CANTIDAD : 'Ingresá al menos una cantidad a devolver o marcá devolución total.')
  }

  const tramos: Array<{ medio: string; montoCentavos: number; comprobanteId?: number | null; sinNotaCredito?: boolean }> = []
  if (!e.devolucionTotal && e.mostrarReparto) {
    for (const m of e.mediosActivos) {
      const raw = (e.tramosTexto[m.medio] ?? '').trim()
      if (raw === '') continue
      const c = parsearCentavos(raw)
      if (c === null) return error(`Monto inválido para ${nombreMedio(m.medio)}.`)
      if (c === 0) continue
      const el = e.elecciones[m.medio]
      const sel = e.eleccionNC[m.medio]
      if (el?.modo === 'elegir') {
        const elegida = sel?.comprobanteId ?? null
        const factura = elegida !== null && el.candidatos.some((k) => k.comprobanteId === elegida)
        const sinNC = sel?.sin === true && el.puedeSinNotaCredito
        if (!factura && !sinNC) return error(`Elegí la factura de ${nombreMedio(m.medio)} que anula la devolución.`)
        tramos.push({ medio: m.medio, montoCentavos: c, comprobanteId: factura ? elegida : null, sinNotaCredito: sinNC })
      } else {
        tramos.push({ medio: m.medio, montoCentavos: c })
      }
    }
    if (tramos.length === 0) return error('Indicá cuánto devolver por cada medio de pago.')
  }

  const motivo = e.motivo.trim()
  if (motivo === '' || [...motivo].length > 500) {
    return error('Ingresá un motivo de hasta 500 caracteres para registrar la devolución.', 'motivo')
  }
  const pin = e.pin === undefined ? '' : e.pin.trim()
  if (e.pin !== undefined && pin === '') return error('Ingresá el PIN del Dueño para registrar la devolución.', 'pin')

  return { ok: true, pedido: { motivo, total: e.devolucionTotal, items, tramos: armarTramos(tramos), pin } }
}

type EleccionNC = Record<string, { comprobanteId: number | null; sin: boolean }>

/** Textos vacíos del formulario: un campo por ítem y por medio con saldo. */
export function formularioInicial(det: {
  itemsDevolvibles: Array<{ itemId: number }>
  mediosRemanentes: Record<string, number>
}): { cantidadesTexto: Record<number, string>; tramosTexto: Record<string, string> } {
  const cantidadesTexto: Record<number, string> = {}
  for (const it of det.itemsDevolvibles) cantidadesTexto[it.itemId] = ''
  const tramosTexto: Record<string, string> = {}
  for (const [medio, disp] of Object.entries(det.mediosRemanentes)) if (disp > 0) tramosTexto[medio] = ''
  return { cantidadesTexto, tramosTexto }
}

/** Elegir la factura de un medio; volver a tocarla la desmarca. */
export function alternarFactura(el: EleccionNC, medio: string, comprobanteId: number): EleccionNC {
  const mismo = el[medio]?.comprobanteId === comprobanteId
  return { ...el, [medio]: mismo ? { comprobanteId: null, sin: false } : { comprobanteId, sin: false } }
}

/** Elegir «Sin nota de crédito» para un medio; volver a tocarla la desmarca. */
export function alternarSinNC(el: EleccionNC, medio: string): EleccionNC {
  return { ...el, [medio]: el[medio]?.sin ? { comprobanteId: null, sin: false } : { comprobanteId: null, sin: true } }
}

/** Medios con saldo para devolver. */
export function mediosConSaldo(mediosRemanentes: Record<string, number>): Array<{ medio: string; disponible: number }> {
  return Object.entries(mediosRemanentes)
    .filter(([, disp]) => disp > 0)
    .map(([medio, disponible]) => ({ medio, disponible }))
}

/** Cómo se anula cada medio: factura a elegir, automática o ninguna. */
export function eleccionesPorMedio(
  medios: Array<{ medio: string; disponible: number }>,
  pagos: Parameters<typeof eleccionDelMedio>[0]['pagos'],
  comprobantes: ComprobanteVenta[],
): Record<string, EleccionMedio> {
  const r: Record<string, EleccionMedio> = {}
  for (const m of medios) r[m.medio] = eleccionDelMedio({ medio: m.medio, pagos, comprobantes, disponibleCentavos: m.disponible })
  return r
}
