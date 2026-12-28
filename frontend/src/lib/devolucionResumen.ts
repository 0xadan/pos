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
  /** Devolución total o «Anular venta»: el backend emite una NC por cada factura con saldo (ADR 0044). */
  total?: boolean
}

function renglonMedio(medio: string, monto: number): RenglonResumen {
  const m = formatearPantalla(monto)
  if (medio === 'FIADO') return { antes: 'Se descuentan ', negrita: m, despues: ' de la cuenta del cliente.' }
  if (medio === 'EFECTIVO') return { antes: 'Devolvele ', negrita: `${m} en efectivo`, despues: '.' }
  return { antes: 'Devolvele ', negrita: `${m} por ${nombreMedio(medio)}`, despues: '.' }
}

function facturasDe(medio: string, e: EntradaResumen): Array<{ id: number; saldo: number }> {
  const el = e.elecciones[medio]
  if (!el || el.modo === 'ninguna') return []
  const todas = el.candidatos.filter((k) => k.saldoCentavos > 0).map((k) => ({ id: k.comprobanteId, saldo: k.saldoCentavos }))
  if (e.total) return todas
  if (el.modo === 'automatica') return todas.slice(0, 1)
  const elegida = e.eleccionNC[medio]?.comprobanteId ?? null
  return todas.filter((k) => k.id === elegida)
}

/** El recuadro «Se devuelve» sobra con un solo medio por el total: el renglón ya dice ese importe. */
export function seDevuelveRepite(porMedio: EntradaResumen['porMedio'], montoCentavos: number): boolean {
  return porMedio.length === 1 && porMedio[0].montoCentavos === montoCentavos
}

/** Renglones del recuadro: qué devolver por cada medio y la NC que sale (si la hay). */
export function renglonesResumen(e: EntradaResumen): RenglonResumen[] {
  if (e.montoCentavos <= 0) return [{ antes: 'Elegí con ', negrita: '− y +', despues: ' qué vuelve.' }]
  const r: RenglonResumen[] = []
  const conMonto = e.porMedio.filter((p) => p.montoCentavos > 0)
  if (conMonto.length === 0) r.push({ antes: 'Se devuelven ', negrita: formatearPantalla(e.montoCentavos), despues: '.' })
  for (const p of conMonto) r.push(renglonMedio(p.medio, p.montoCentavos))
  for (const p of conMonto) {
    let resto = p.montoCentavos
    for (const f of facturasDe(p.medio, e)) {
      if (resto <= 0) break
      const nc = Math.min(resto, f.saldo)
      resto -= nc
      const c = e.comprobantes.find((x) => x.id === f.id)
      const numero = c && c.numero !== null ? ` contra la factura ${numeroComprobante(c.puntoVenta, c.numero)}` : ''
      r.push({ antes: 'Sale la ', negrita: 'Nota de Crédito C', despues: ` por ${formatearPantalla(nc)}${numero}.` })
    }
  }
  return r
}
