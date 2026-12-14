// Recuadro de resumen de la ventana de devolución (T-DIS-04 carril D; RF-38, ADR 0044). Puro, sin DOM.
// Nunca afirma un reintegro automático (la devolución no llama a Mercado Pago): le dice al cajero
// «Devolvele $X por <medio>». La NC es una vista previa; la decide el backend (contra qué factura y por cuánto).
import type { ComprobanteVenta } from './comprobantesApi'
import { formatearPantalla } from './dinero'
import { nombreMedio } from './devolucionForm'
import type { EleccionMedio } from './notaCredito'
import { numeroComprobante } from './ventasLista'

/** Un renglón con una parte en negrita. */
export interface RenglonResumen {
  antes: string
  negrita: string
  despues: string
}

export interface EntradaResumen {
  montoCentavos: number
  /** Monto por medio (ya resuelto por quien llama: único medio, total o reparto tecleado). */
  porMedio: Array<{ medio: string; montoCentavos: number }>
  elecciones: Record<string, EleccionMedio>
  eleccionNC: Record<string, { comprobanteId: number | null; sin: boolean }>
  comprobantes: ComprobanteVenta[]
}

function renglonMedio(medio: string, monto: number): RenglonResumen {
  const m = formatearPantalla(monto)
  if (medio === 'FIADO') return { antes: 'Se descuentan ', negrita: m, despues: ' de la cuenta del cliente.' }
  if (medio === 'EFECTIVO') return { antes: 'Devolvele ', negrita: `${m} en efectivo`, despues: '.' }
  return { antes: 'Devolvele ', negrita: `${m} por ${nombreMedio(medio)}`, despues: '.' }
}

function facturaDe(medio: string, e: EntradaResumen): { id: number; saldo: number } | null {
  const el = e.elecciones[medio]
  if (!el || el.modo === 'ninguna') return null
  if (el.modo === 'automatica') {
    const k = el.candidatos[0]
    return k ? { id: k.comprobanteId, saldo: k.saldoCentavos } : null
  }
  const elegida = e.eleccionNC[medio]?.comprobanteId ?? null
  const k = el.candidatos.find((c) => c.comprobanteId === elegida)
  return k ? { id: k.comprobanteId, saldo: k.saldoCentavos } : null
}

/** Renglones del recuadro: qué devolver por cada medio y la NC que sale (si la hay). */
export function renglonesResumen(e: EntradaResumen): RenglonResumen[] {
  if (e.montoCentavos <= 0) return [{ antes: 'Elegí con ', negrita: '− y +', despues: ' qué vuelve.' }]
  const r: RenglonResumen[] = []
  const conMonto = e.porMedio.filter((p) => p.montoCentavos > 0)
  if (conMonto.length === 0) r.push({ antes: 'Se devuelven ', negrita: formatearPantalla(e.montoCentavos), despues: '.' })
  for (const p of conMonto) r.push(renglonMedio(p.medio, p.montoCentavos))
  for (const p of conMonto) {
    const f = facturaDe(p.medio, e)
    if (f === null) continue
    const c = e.comprobantes.find((x) => x.id === f.id)
    const numero = c && c.numero !== null ? ` contra la factura ${numeroComprobante(c.puntoVenta, c.numero)}` : ''
    r.push({ antes: 'Sale la ', negrita: 'Nota de Crédito C', despues: ` por ${formatearPantalla(Math.min(p.montoCentavos, f.saldo))}${numero}.` })
  }
  return r
}
