// El renglón «vencen esta semana» de Hoy (RF-36, propuesta 0143). Puro, sin DOM.
import type { Producto } from './productosApi'
import { avisoVence } from './vencimiento'

export interface ResumenVencen<P> {
  titulo: string
  detalle: string
  /** Hay alguno al que se le puede armar una oferta (todavía no venció). */
  conOferta: boolean
  /** Es uno solo y no venció: el botón va derecho a la oferta. */
  unico: P | null
}

/** «1 producto ya venció y 3 vencen esta semana.» con los primeros nombres. `productos`, del que vence primero al último. */
export function resumenVencen<P extends Pick<Producto, 'nombre' | 'venceEl' | 'tipo'>>(productos: readonly P[], hoy: string): ResumenVencen<P> | null {
  const filas = productos.flatMap((p) => {
    const a = avisoVence(p.venceEl, hoy)
    return a === null ? [] : [{ p, a }]
  })
  if (filas.length === 0) return null
  const pasados = filas.filter((f) => f.a.vencido).length
  const cerca = filas.length - pasados
  const nombre = (n: number): string => (n === 1 ? '1 producto' : `${n} productos`)
  const vencidos = `${nombre(pasados)} ya ${pasados === 1 ? 'venció' : 'vencieron'}`
  const titulo =
    pasados === 0 ? `${nombre(cerca)} ${cerca === 1 ? 'vence' : 'vencen'} esta semana.` : cerca === 0 ? `${vencidos}.` : `${vencidos} y ${cerca} ${cerca === 1 ? 'vence' : 'vencen'} esta semana.`
  const nombres = filas.slice(0, 3).map((f) => `${f.p.nombre} (${f.a.corto})`)
  const resto = filas.length - nombres.length
  const ofrecibles = filas.filter((f) => !f.a.vencido && f.p.tipo !== 'PRECIO_LIBRE')
  return {
    titulo,
    detalle: `${nombres.join(', ')}${resto > 0 ? ` y ${resto} más` : ''}.`,
    conOferta: ofrecibles.length > 0,
    unico: filas.length === 1 && ofrecibles.length === 1 ? ofrecibles[0].p : null,
  }
}
