// Lista fija de medios del cobro (T-DIS-03, tanda 1): qué medio está elegido, cuál deshabilitado y la nota
// escrita de cada uno. Puro y sin DOM: la plantilla solo pinta lo que devuelve (RF-06, RN-15, ADR 0028).
import type { MedioPago } from './cobro'
import type { PasoCobro } from '../components/cobro/propsCobro'

export interface EntradaListaMedios {
  paso: PasoCobro
  /** Medios de los tramos en edición (vacío en 'selector'). */
  medios: MedioPago[]
  enviando: boolean
  fiadoEnabled: boolean
  cliente: { nombre: string } | null
  /** Cuentas de cobro habilitadas por medio. */
  cuentas: { TRANSFERENCIA: number; QR: number; TARJETA: number }
}

export interface ItemMedio {
  medio: MedioPago
  testid: string
  etiqueta: string
  /** Tecla 1–5; va en un <kbd> oculto salvo con Alt. */
  atajo: string
  elegido: boolean
  deshabilitado: boolean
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
  const enTramos = new Set<MedioPago>(e.paso === 'selector' ? [] : e.medios)
  return MEDIOS.map((m, i) => {
    let sinOpcion = false
    let nota: string | null = null
    if (m.medio === 'TRANSFERENCIA' || m.medio === 'QR' || m.medio === 'TARJETA') {
      sinOpcion = e.cuentas[m.medio] === 0
      nota = sinOpcion ? 'Sin cuenta' : null
    } else if (m.medio === 'FIADO') {
      sinOpcion = !e.fiadoEnabled
      nota = !e.fiadoEnabled ? '(Deshabilitado)' : e.cliente ? e.cliente.nombre : '(Sin cliente asignado)'
    }
    return {
      ...m,
      atajo: String(i + 1),
      elegido: enTramos.has(m.medio),
      deshabilitado: sinOpcion || e.enviando,
      nota,
    }
  })
}

/** En el selector se elige; en el detalle, tocar otro medio es «Cambiar medio» + elegir. */
export function accionAlTocarMedio(paso: PasoCobro): 'elegir' | 'cambiar' {
  return paso === 'selector' ? 'elegir' : 'cambiar'
}
