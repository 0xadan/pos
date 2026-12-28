// Lista fija de medios del cobro (T-DIS-03, tanda 1): qué medio está elegido, cuál deshabilitado y la nota
// escrita de cada uno. Puro y sin DOM: la plantilla solo pinta lo que devuelve (RF-06, RN-15, ADR 0028).
import type { MedioPago } from './cobro'

/** En qué paso está el modal de cobro. */
export type PasoCobro = 'selector' | 'efectivo' | 'transferencia' | 'qr' | 'tarjeta' | 'fiado' | 'pin'

export interface EntradaListaMedios {
  paso: PasoCobro
  /** Medio del pago que se ve en el panel (null en 'selector'). */
  medio: MedioPago | null
  enviando: boolean
  fiadoEnabled: boolean
  cliente: { nombre: string } | null
  /** Cuentas de cobro habilitadas por medio. */
  cuentas: { TRANSFERENCIA: number; QR: number; TARJETA: number }
  /** Tecla vigente de cada medio (config/atajos.json); sin esto, las de fábrica. */
  teclas?: Record<MedioPago, string>
}

export interface ItemMedio {
  medio: MedioPago
  testid: string
  etiqueta: string
  /** Su tecla (Alt+1…Alt+5 de fábrica; T-DIS-05, decisión 13); va en un <kbd> oculto salvo con Alt. */
  atajo: string
  elegido: boolean
  deshabilitado: boolean
  /** Sin cuenta o con fiado apagado: se ve deshabilitado pero tocarlo avisa qué falta (propuesta 0059). */
  avisaAlTocar: boolean
  /** Texto visible (nunca solo color): «Sin cuenta», «(Deshabilitado)», nombre del cliente… */
  nota: string | null
}

const MEDIOS: Array<{ medio: MedioPago; testid: string; etiqueta: string }> = [
  { medio: 'EFECTIVO', testid: 'medio-efectivo', etiqueta: 'Efectivo' },
  { medio: 'TRANSFERENCIA', testid: 'medio-transferencia', etiqueta: 'Transferencia' },
  { medio: 'QR', testid: 'medio-qr', etiqueta: 'QR' },
  { medio: 'TARJETA', testid: 'medio-tarjeta', etiqueta: 'Tarjeta' },
  { medio: 'FIADO', testid: 'medio-fiado', etiqueta: 'Fiado' },
]

export function listaMedios(e: EntradaListaMedios): ItemMedio[] {
  const bloqueada = e.paso === 'pin'
  return MEDIOS.map((m, i) => {
    let sinOpcion = false
    let nota: string | null = null
    if (m.medio === 'TRANSFERENCIA' || m.medio === 'QR' || m.medio === 'TARJETA') {
      sinOpcion = e.cuentas[m.medio] === 0
      nota = sinOpcion ? 'Sin cuenta' : null
    } else if (m.medio === 'FIADO') {
      sinOpcion = !e.fiadoEnabled
      nota = !e.fiadoEnabled ? '(Deshabilitado)' : e.cliente ? e.cliente.nombre : 'Sin cliente'
    }
    const avisaAlTocar = sinOpcion && !bloqueada && !e.enviando
    return {
      ...m,
      atajo: e.teclas?.[m.medio] ?? `Alt+${i + 1}`,
      elegido: e.paso !== 'selector' && e.medio === m.medio,
      deshabilitado: e.enviando || bloqueada || sinOpcion,
      avisaAlTocar,
      nota,
    }
  })
}
