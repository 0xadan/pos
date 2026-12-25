// Modos de teclado de la caja y destino de cada lectura del lector (RF-27,
// RN-15, CP-37, CP-38; huecos 8, 10 y 14). Prioridad: modal > búsqueda >
// escaneo. Pura, sin DOM. T-PC1-11.
import type { CargaTurno } from '../stores/turno.svelte'

export type ModoTeclado = 'escaneo' | 'busqueda' | 'modal'

/**
 * campo_codigo: modal con campo de código («Crear producto ahora»): la
 * lectura llena el campo. ignorar: fondo fijo, genérico, ayuda. cobro y
 * pesable: llegan en T-PC1-16 y T-PC1-12. consultor: V (T-PC1-13, RF-30),
 * con campo de código: la lectura llena su campo y consulta, también sin turno.
 */
export type TipoModal = 'campo_codigo' | 'ignorar' | 'cobro' | 'pesable' | 'consultor'

export interface EstadoModos {
  modal: TipoModal | null
  busqueda: boolean
}

export function modoDe(e: EstadoModos): ModoTeclado {
  if (e.modal !== null) return 'modal'
  if (e.busqueda) return 'busqueda'
  return 'escaneo'
}

/**
 * Modal de cobro: abierto, en espera de QR o reabriéndose tras un tramo parcial
 * (mientras se recarga el ticket ya es Modal: la lectura se ignora, RN-15).
 */
export function tipoModalCobro(e: { cobroAbierto: boolean; esperaQR: boolean; reabriendo: boolean }): 'cobro' | null {
  return e.cobroAbierto || e.esperaQR || e.reabriendo ? 'cobro' : null
}

export const AVISO_SIN_TURNO = 'Abrí la caja con F antes de escanear.'
/** La carga del turno falló con lecturas en cola: no se agregaron y hay que volver a escanear. */
export function avisoLecturasSinCaja(cuantas: number): string {
  const aviso = 'No se cargó la caja. Reintentá y escaneá de nuevo.'
  return cuantas > 1 ? `${aviso} No entraron ${cuantas} productos.` : aviso
}

export const AVISO_COBRO = 'Terminá el cobro antes de escanear'
export const AVISO_MODAL = 'Cerrá esta ventana antes de escanear.'

export type DestinoLectura = { tipo: 'ticket' } | { tipo: 'campo_codigo' } | { tipo: 'ignorar'; aviso: string }

export function destinoLectura(e: EstadoModos & { turno: CargaTurno; menu?: boolean }): DestinoLectura {
  if (e.modal === 'campo_codigo' || e.modal === 'consultor') return { tipo: 'campo_codigo' }
  if (e.modal === 'cobro') return { tipo: 'ignorar', aviso: AVISO_COBRO }
  if (e.modal !== null) return { tipo: 'ignorar', aviso: AVISO_MODAL }
  // Con un menú desplegado el ticket está tapado por el velo: la lectura se ignora como en un modal.
  if (e.menu) return { tipo: 'ignorar', aviso: AVISO_MODAL }
  if (e.turno === 'error') return { tipo: 'ignorar', aviso: avisoLecturasSinCaja(1) }
  // Mientras el turno carga no se sabe si la caja está cerrada: la lectura va al ticket y la cola espera a saberlo.
  if (e.turno !== 'abierto' && e.turno !== 'cargando') return { tipo: 'ignorar', aviso: AVISO_SIN_TURNO }
  return { tipo: 'ticket' }
}

const MULTIPLICADOR_INICIAL = /^\d+\*/
const SOLO_DIGITOS = /^[0-9]+$/

/**
 * Lo que se manda al ticket: la lectura reemplaza lo tecleado a mano, pero
 * un multiplicador N* al principio se conserva (hueco 10, CP-01). Si no hay
 * N* tecleado y el ticket tiene un multiplicador fijado (> 1), viaja con la
 * lectura: así no se pierde si la lectura espera en la cola (hallazgo 9).
 * Una lectura que no es un código numérico no se lo lleva.
 */
export function entradaParaLectura(tecleado: string, lectura: string, multiplicador = 1): string {
  const m = MULTIPLICADOR_INICIAL.exec(tecleado.trim())
  if (m !== null) return `${m[0]}${lectura}`
  if (multiplicador > 1 && SOLO_DIGITOS.test(lectura)) return `${multiplicador}*${lectura}`
  return lectura
}
