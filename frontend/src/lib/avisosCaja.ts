// Prioridad de la banda única de avisos de la caja (T-DIS-02, tanda 3). Función pura: sin DOM ni stores.
// Un aviso de QR es plata cobrada sin ticket: nunca queda tapado. De mayor a menor: QR > pago QR de una deuda > error del ticket > error de código > transferencia de un ticket sin cobrar > impresora > transferencia de una cuenta > cuotas distintas con el Point > reimpresión > informativos > falta devolver un tramo > oferta (auditoría U-002) > tope > nota del turno > retiro.
// El error del ticket y el de código son la respuesta a lo que el cajero acaba de hacer: nunca quedan tapados (ver repartoAvisos).
import { MENSAJE_SIN_CONEXION } from './api'

export type TipoAviso =
  | 'qr' | 'cuentaQR' | 'error' | 'codigo' | 'ticket' | 'impresora' | 'cuenta' | 'cuotas'
  | 'reimpresion' | 'informativo' | 'devoluciones' | 'oferta' | 'tope' | 'nota' | 'retiro'

export const PRIORIDAD_AVISOS: readonly TipoAviso[] = [
  'qr', 'cuentaQR', 'error', 'codigo', 'ticket', 'impresora', 'cuenta', 'cuotas',
  'reimpresion', 'informativo', 'devoluciones', 'oferta', 'tope', 'nota', 'retiro',
]

export interface RepartoAvisos<T> {
  /** Lo que se dibuja, en orden: primero lo que se ve siempre. */
  visibles: T[]
  /** Cuántos quedan detrás de «Ver N avisos más» (cuenta también el aviso del sistema tapado). */
  ocultos: number
  tiposOcultos: TipoAviso[]
  /** El aviso de la zona, sin contar los que se ven siempre. */
  principal: TipoAviso | null
  /** El aviso del sistema: en la banda si no hay ningún otro (el del retiro queda detrás); si no, entre los ocultos. */
  salud: 'banda' | 'oculta' | 'nada'
  saludALaVista: boolean
  ofertaALaVista: boolean
}

/** Qué se ve en la zona única de avisos de la caja (auditoría U-002). */
export function repartoAvisos<T extends { tipo: TipoAviso }>(avisos: readonly T[], e: { haySalud: boolean; verTodos: boolean }): RepartoAvisos<T> {
  const orden = ordenarAvisos(avisos)
  // El error del ticket va siempre aparte. El código inexistente tapa a los de menor prioridad, como siempre; solo cuando
  // otro le gana (un QR) se suma arriba, para no quedar tapado.
  const tapado = (a: T): boolean => a.tipo === 'error' || (a.tipo === 'codigo' && orden.find((o) => o.tipo !== 'error')?.tipo !== 'codigo')
  const fijos = orden.filter(tapado)
  const resto = orden.filter((a) => !tapado(a))
  const principal = resto[0]?.tipo ?? null
  const salud = !e.haySalud ? 'nada' : fijos.length === 0 && (principal === null || principal === 'retiro') ? 'banda' : 'oculta'
  const delResto = salud === 'banda' ? 0 : Math.min(1, resto.length)
  const visibles = [...fijos, ...(e.verTodos ? resto : resto.slice(0, delResto))]
  return {
    visibles,
    ocultos: resto.length - delResto + (salud === 'oculta' ? 1 : 0),
    tiposOcultos: resto.slice(delResto).map((a) => a.tipo),
    principal,
    salud,
    saludALaVista: salud === 'banda' || (salud === 'oculta' && e.verTodos),
    ofertaALaVista: visibles.some((a) => a.tipo === 'oferta'),
  }
}

/** 0 es la prioridad más alta. */
export function prioridadAviso(tipo: TipoAviso): number {
  return PRIORIDAD_AVISOS.indexOf(tipo)
}

/** Ordena por prioridad; estable y sin mutar la entrada. */
export function ordenarAvisos<T extends { tipo: TipoAviso }>(avisos: readonly T[]): T[] {
  return avisos
    .map((a, i) => ({ a, i }))
    .sort((x, y) => prioridadAviso(x.a.tipo) - prioridadAviso(y.a.tipo) || x.i - y.i)
    .map((x) => x.a)
}

/** El aviso que muestra la banda, o null si no hay ninguno. */
export function avisoPrioritario<T extends { tipo: TipoAviso }>(avisos: readonly T[]): T | null {
  return ordenarAvisos(avisos)[0] ?? null
}

/** Cuántos avisos quedan ocultos por prioridad (todos menos el que muestra la banda). */
export function avisosOcultos(avisos: readonly { tipo: TipoAviso }[]): number {
  return Math.max(0, avisos.length - 1)
}

/** El encabezado ya dice «Sin conexión con el sistema»: la banda no lo repite, dice qué hacer (auditoría U-005). */
export function avisoConSalida(texto: string | null): string | null {
  return texto === MENSAJE_SIN_CONEXION ? 'El sistema no responde. Revisá y probá de nuevo.' : texto
}

/**
 * Aviso del sistema y «Conviene hacer un retiro»: solo entre cliente y cliente (ticket vacío) y el del sistema solo al
 * Dueño; el Cajero no puede resolverlo (propuesta 0159-1). Siguen en Hoy y en «Cómo está el sistema». La impresora
 * sin respuesta es la excepción: la ve cualquiera y en cualquier momento.
 */
export function avisosDelSistema<T extends { codigo: string }>(e: { rol: 'DUENO' | 'CAJERO' | null; ticketVacio: boolean; salud: readonly T[]; convieneRetiro: boolean }): {
  salud: readonly T[]
  convieneRetiro: boolean
} {
  // La impresora la puede atender quien esté en la caja: se avisa siempre, también en plena venta.
  const salud = e.ticketVacio && e.rol === 'DUENO' ? e.salud : e.salud.filter((a) => a.codigo === 'IMPRESORA_SIN_RESPUESTA')
  return { salud, convieneRetiro: e.ticketVacio && e.convieneRetiro }
}

/** Chip del encabezado de la caja: facturas que ARCA no aceptó o que quedaron trabadas (propuesta 0159-2). */
export function textoFacturasTrabadas(cantidad: number): string {
  return cantidad === 1 ? '1 factura trabada' : `${cantidad} facturas trabadas`
}
