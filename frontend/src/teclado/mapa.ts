// Mapa de atajos de la caja (RF-27, sección 5): traduce un keydown al id de
// tecla de config/atajos.json y resuelve la acción según el modo. Mayúscula
// = minúscula (hueco 17); Alt+1…Alt+5 (RF-63). La ayuda H se arma desde el
// mapa: las acciones de otra etapa se ven «Desde PC-x» y las de esta etapa
// sin hacer, «Próximamente» (hueco 6). Pura, sin DOM. T-PC1-11.
import type { Atajo, ModoAtajo } from '../lib/teclado'
import type { EventoTecla } from './teclasVerificar'

export const ETAPA_ACTUAL = 'PC-1'

const NOMBRADAS: Readonly<Record<string, string>> = {
  ' ': 'Espacio',
  Delete: 'Supr',
  ArrowUp: '↑',
  ArrowDown: '↓',
  Enter: 'Enter',
  Escape: 'Esc',
}

const LETRA = /^[a-z]$/i
const DIGITO = /^[0-9]$/
const FUNCION = /^F([1-9]|1[0-2])$/
const FIJA_SIMBOLO = /^[0-9*,.]$/
/** Sumar y restar uno (propuesta 0161-35): se pueden reasignar, no son fijas. */
const SIGNO = /^[+-]$/

/**
 * Id de la tecla con la gramática de atajos.json ('R', 'Alt+V', 'Alt+1',
 * 'F3', 'Espacio', 'Supr', '↑', '↓', '+', '-', '0'…'9', '*', ',', '.', 'Enter', 'Esc'),
 * o null si la tecla no tiene id (Ctrl/Meta, Tab, Shift sola, símbolos…).
 */
export function idDeEvento(ev: EventoTecla): string | null {
  if (ev.ctrlKey || ev.metaKey) return null
  const key = ev.key
  if (ev.altKey) {
    if (LETRA.test(key)) return `Alt+${key.toUpperCase()}`
    if (DIGITO.test(key)) return `Alt+${key}`
    return null
  }
  if (LETRA.test(key)) return key.toUpperCase()
  if (FUNCION.test(key)) return key
  if (FIJA_SIMBOLO.test(key) || SIGNO.test(key)) return key
  return NOMBRADAS[key] ?? null
}

export interface MapaTeclas {
  /** modo → (tecla → acción). */
  readonly porModo: ReadonlyMap<ModoAtajo, ReadonlyMap<string, string>>
  /** acción → tecla vigente. */
  readonly teclas: ReadonlyMap<string, string>
}

export function crearMapa(atajos: readonly Atajo[]): MapaTeclas {
  const porModo = new Map<ModoAtajo, Map<string, string>>()
  const teclas = new Map<string, string>()
  for (const a of atajos) {
    let m = porModo.get(a.modo)
    if (m === undefined) {
      m = new Map()
      porModo.set(a.modo, m)
    }
    m.set(a.tecla, a.accion)
    teclas.set(a.accion, a.tecla)
  }
  return { porModo, teclas }
}

/** Acción de `modo` (o global) para la tecla `id`; si no hay, null. */
export function accionPara(mapa: MapaTeclas, id: string | null, modo: 'escaneo' | 'busqueda' | 'cobro'): string | null {
  if (id === null) return null
  return mapa.porModo.get(modo)?.get(id) ?? mapa.porModo.get('global')?.get(id) ?? null
}

/** Tecla vigente de una acción, o null. */
export function teclaDe(mapa: MapaTeclas, accion: string): string | null {
  return mapa.teclas.get(accion) ?? null
}

export interface FilaAyuda {
  accion: string
  tecla: string
  descripcion: string
  modo: ModoAtajo
  disponible: boolean
  nota: string | null
  /** Columna y texto corto de la ayuda H como el lienzo (T-DIS-04); ausentes con un backend viejo. */
  tema?: Atajo['tema']
  corto?: string
  etapa?: string
}

export function filasAyuda(atajos: readonly Atajo[], implementadas: ReadonlySet<string>, etapaActual: string = ETAPA_ACTUAL): FilaAyuda[] {
  return atajos.map((a) => {
    const disponible = implementadas.has(a.accion)
    let nota: string | null = null
    if (!disponible) nota = a.etapa !== etapaActual ? `Desde ${a.etapa}` : 'Próximamente'
    const fila: FilaAyuda = { accion: a.accion, tecla: a.tecla, descripcion: a.descripcion, modo: a.modo, disponible, nota }
    if (a.tema !== undefined) fila.tema = a.tema
    if (a.corto !== undefined) fila.corto = a.corto
    if (a.etapa !== undefined) fila.etapa = a.etapa
    return fila
  })
}

export interface FilaFija {
  tecla: string
  descripcion: string
}

/**
 * Filas de la ayuda H para el teclado del cobro (T-DIS-05, decisión 13): las flechas cambian el medio y los dígitos siempre
 * escriben el monto. Son teclas fijas del modal; la de cada medio (Alt+1…Alt+5 de fábrica) viene del mapa.
 */
export const FILAS_MEDIO_COBRO: readonly FilaFija[] = [
  { tecla: '↑ ↓ ← →', descripcion: 'En el cobro: medio anterior o siguiente' },
  { tecla: '0…9', descripcion: 'En el cobro: escribir el monto' },
]

/** Teclas de la ventana «Tickets en espera» (`Q`; RF-02, sección 5). Son fijas: no se reasignan. */
export const FILAS_ESPERA: readonly FilaFija[] = [
  { tecla: '1…9', descripcion: 'En tickets en espera: retomar el de esa fila' },
  { tecla: 'Tab', descripcion: 'En tickets en espera: escribir la seña' },
]

const DIGITOS = ['0', '1', '2', '3', '4', '5', '6', '7', '8', '9']

/**
 * Filas de la ayuda H para las teclas fijas que entrega la API (no se
 * reasignan): multiplicador, genéricos, Enter, Esc y separador decimal, con
 * los textos de la sección 5. Cada fila sale solo si están todas sus teclas
 * (revisión ronda 1, hallazgo 6).
 */
export function filasFijas(fijas: readonly string[]): FilaFija[] {
  const hay = (...ks: string[]) => ks.every((k) => fijas.includes(k))
  const out: FilaFija[] = []
  if (hay(...DIGITOS, '*')) out.push({ tecla: 'N*', descripcion: 'Multiplicador antes del código (3*)' })
  if (hay(...DIGITOS, 'Enter')) out.push({ tecla: '01…09 + Enter', descripcion: 'Genérico de precio libre: pide el importe' })
  if (hay('Enter')) out.push({ tecla: 'Enter', descripcion: 'Agregar el código escrito / confirmar; en el aviso de rubro del cobro, activa el botón con foco' })
  if (hay('Esc')) out.push({ tecla: 'Esc', descripcion: 'Volver a la venta, cancelar o limpiar el código' })
  if (hay(',', '.')) out.push({ tecla: ', .', descripcion: 'Separador decimal' })
  return out
}
