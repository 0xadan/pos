// Teclas de la vista de caja para apertura y operación de ticket (RF-20, RF-27,
// sección 5, CP-01, CP-02, RN-15, RNF-12). Los modos formales y
// config/atajos.json llegan en T-PC1-11. Pura, sin DOM. T-PC1-09 / T-PC1-10.
import { parsearMultiplicador } from '../lib/dinero'
import type { EventoTecla } from './teclasVerificar'

export type AccionCaja =
  | 'abrir_modal'
  | 'confirmar'
  | 'cancelar'
  | 'reintentar'
  | 'cerrar_aviso'
  | 'subir'
  | 'bajar'
  | 'suprimir'
  | 'enviar_codigo'
  | 'limpiar_entrada'
  | 'ninguna'

export interface TeclaCaja extends EventoTecla {
  repeat: boolean
}

export interface ContextoCaja {
  turno: 'cargando' | 'sin_turno' | 'abierto' | 'error'
  modalAbierto: boolean
  /** La operación espera respuesta del backend. */
  enviando: boolean
  /** Hay un aviso visible (p. ej. «La caja ya está abierta.» o «próxima versión»). */
  aviso?: boolean
  /** El campo de código tiene texto (T-PC1-10). */
  hayEntrada?: boolean
  /** Hay multiplicador N* pendiente (T-PC1-10). */
  tieneMultiplicador?: boolean
  /** Está visible la oferta de código inexistente (T-PC1-10). */
  hayInexistente?: boolean
}

export interface EntradaCodigo {
  multiplicador: number
  codigo: string
  esGenerico: boolean
}

const CARACTER_CODIGO = /^[0-9*,.]$/
const CODIGO_DIGITOS = /^[0-9]{1,20}$/
const CODIGO_GENERICO = /^0[1-9]$/

export function esCaracterCodigoValido(tecla: string): boolean {
  return CARACTER_CODIGO.test(tecla)
}

export function filtrarEntradaCodigo(texto: string): string {
  let out = ''
  for (const ch of texto) {
    if (CARACTER_CODIGO.test(ch)) out += ch
  }
  return out
}

export function parsearEntradaCodigo(texto: string): EntradaCodigo | null {
  const limpio = texto.trim()
  if (limpio === '') return null
  const partes = limpio.split('*')
  if (partes.length > 2) return null

  let multiplicador = 1
  let codigo = limpio
  if (partes.length === 2) {
    const m = parsearMultiplicador(partes[0])
    if (m === null) return null
    multiplicador = m
    codigo = partes[1].trim()
  }
  if (!CODIGO_DIGITOS.test(codigo)) return null
  return {
    multiplicador,
    codigo,
    esGenerico: CODIGO_GENERICO.test(codigo),
  }
}

export function accionCaja(t: TeclaCaja, ctx: ContextoCaja): AccionCaja {
  const k = t.key.toLowerCase()
  const sinMods = !t.altKey && !t.ctrlKey && !t.metaKey
  if (ctx.modalAbierto) {
    if (ctx.enviando) return 'ninguna'
    if (t.key === 'Escape') return 'cancelar'
    if (t.altKey && !t.ctrlKey && !t.metaKey && k === 'v') return 'cancelar'
    if (t.key === 'Enter' && !t.repeat && sinMods) return 'confirmar'
    return 'ninguna'
  }
  if (t.key === 'Escape' && !t.repeat && sinMods) {
    if (ctx.aviso) return 'cerrar_aviso'
    if (ctx.turno === 'abierto' && (ctx.hayEntrada || ctx.tieneMultiplicador || ctx.hayInexistente)) {
      return 'limpiar_entrada'
    }
    return 'ninguna'
  }
  if (t.repeat || !sinMods) return 'ninguna'
  if (ctx.turno === 'error' && (k === 'f' || t.key === 'Enter')) return 'reintentar'
  if (k === 'f' && ctx.turno === 'sin_turno') return 'abrir_modal'
  if (ctx.turno === 'abierto') {
    if (t.key === 'ArrowUp') return 'subir'
    if (t.key === 'ArrowDown') return 'bajar'
    if (t.key === 'Delete') return 'suprimir'
    if (t.key === 'Enter' && ctx.hayEntrada) return 'enviar_codigo'
  }
  return 'ninguna'
}
