// Textos de las ventas guardadas en el celular (RF-95, láminas 04h).
import { horaDeInstante } from '../../lib/fechaAR'
import { cuando, plata } from './fichaCelular'
import type { Resumen, VentaGuardada } from './ventaSinSistema'

export const cuantasVentas = (n: number): string => (n === 1 ? '1 venta' : `${n} ventas`)
export const cuantasPorError = (n: number): string => (n === 1 ? '1 cargada por error' : `${n} cargadas por error`)

/** «10:24», o con el día si no es de hoy. */
export function horaVenta(iso: string, ahora: Date = new Date()): string {
  const dia = cuando(iso, ahora)
  return dia === 'hoy' ? horaDeInstante(iso) : `${dia.replace(/^el /, '')} ${horaDeInstante(iso)}`
}

/** «3 ventas · 09:12 a 10:24». */
export function rangoDe(r: Resumen, ahora: Date = new Date()): string {
  if (r.desde === null || r.hasta === null) return cuantasVentas(r.cantidad)
  const [desde, hasta] = [horaVenta(r.desde, ahora), horaVenta(r.hasta, ahora)]
  return `${cuantasVentas(r.cantidad)} · ${desde === hasta ? desde : `${desde} a ${hasta}`}`
}

export const detalleGuardadas = (r: Resumen): string => (r.cantidad === 0 ? 'Cargadas por error' : `${r.cantidad} por ${plata(r.totalCentavos)}`)

/** «Mercado Pago · Local», «Visa · 3 cuotas · Mercado Pago» o el cliente. */
export function conQue(v: VentaGuardada): string {
  const { lote } = v
  if (lote.medio === 'FIADO') return v.cliente ?? ''
  const cuotas = lote.cuotas === null ? null : lote.cuotas === 1 ? '1 cuota' : `${lote.cuotas} cuotas`
  return [lote.marca, cuotas, v.cuenta].filter(Boolean).join(' · ')
}
