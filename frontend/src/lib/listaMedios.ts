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
  /** Tecla vigente de cada medio (config/atajos.json); sin esto, las de fábrica. */
  teclas?: Record<MedioPago, string>
  /** Medio del tramo que se ve en el panel (mixto: un medio por vez, T-DIS-05 tanda 6). */
  visible?: MedioPago | null
}

export interface ItemMedio {
  medio: MedioPago
  testid: string
  etiqueta: string
  /** Su tecla (Alt+1…Alt+5 de fábrica; T-DIS-05, decisión 13); va en un <kbd> oculto salvo con Alt. */
  atajo: string
  elegido: boolean
  /** En mixto: el medio tiene un tramo (tocarlo lo muestra en el panel). */
  conTramo: boolean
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
  const enTramos = new Set<MedioPago>(e.paso === 'selector' ? [] : e.medios)
  // En el PIN la lista no se toca (la única salida es «Volver»). Con ≥ 2 tramos (mixto) se bloquean los medios
  // sin tramo (sumar es «+ Pagar una parte…», quitar es «Quitar»); los que tienen tramo se tocan para verlo y
  // solo el que se ve queda marcado (T-DIS-05 tanda 6, 16.3).
  const mixto = e.paso !== 'selector' && e.paso !== 'pin' && e.medios.length >= 2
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
    const conTramo = mixto && enTramos.has(m.medio)
    const avisaAlTocar = sinOpcion && !mixto && !bloqueada && !e.enviando
    return {
      ...m,
      atajo: e.teclas?.[m.medio] ?? `Alt+${i + 1}`,
      elegido: mixto ? e.visible === m.medio : enTramos.has(m.medio),
      conTramo,
      deshabilitado: e.enviando || bloqueada || (mixto ? !conTramo : sinOpcion),
      avisaAlTocar,
      nota,
    }
  })
}

/** En el selector se elige; en el detalle, tocar otro medio es «Cambiar medio» + elegir. */
export function accionAlTocarMedio(paso: PasoCobro): 'elegir' | 'cambiar' {
  return paso === 'selector' ? 'elegir' : 'cambiar'
}
