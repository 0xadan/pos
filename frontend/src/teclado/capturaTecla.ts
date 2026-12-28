// Campo que captura la tecla de un atajo en #/configuracion (RF-27, CP-46).
// Rechaza las teclas fijas, eliminadas, reservadas y bloqueadas; una lectura
// del lector no asigna nada (RN-15). Los choques entre acciones los valida el
// backend al guardar. Pura, sin DOM. T-PC1-24.
import type { ConfigTeclado, ModoAtajo } from '../lib/teclado'
import { DetectorLector, type TeclaLector } from './lector'
import { idDeEvento } from './mapa'

export type ListasTeclas = Pick<ConfigTeclado, 'fijas' | 'eliminadas' | 'reservadas' | 'bloqueadas'>

export type ResultadoCaptura =
  | { tipo: 'asignada'; tecla: string }
  | { tipo: 'rechazada'; tecla: string; mensaje: string }
  | { tipo: 'lectura' }
  | { tipo: 'nada' }

/** Teclas que conservan su función en el campo. */
export const TECLAS_DE_PASO: ReadonlySet<string> = new Set(['Tab', 'Escape', 'Enter', 'Shift', 'Control', 'Alt', 'AltGraph', 'Meta', 'CapsLock'])

/** En Global y Búsqueda estas teclas escriben o mueven la selección (CP-46). */
const DEL_TEXTO: ReadonlySet<string> = new Set(['Espacio', 'Supr', '↑', '↓', '+', '-'])

/** En el cobro las flechas ya recorren los medios: no sirven para elegir uno (D41). */
const FLECHAS: ReadonlySet<string> = new Set(['↑', '↓'])

const LEGIBLES: Readonly<Record<string, string>> = {
  Backspace: 'Retroceso',
  Home: 'Inicio',
  End: 'Fin',
  PageUp: 'Re Pág',
  PageDown: 'Av Pág',
  Insert: 'Insertar',
  ArrowLeft: '←',
  ArrowRight: '→',
  ContextMenu: 'Menú',
  Dead: 'de acento',
}

function nombreDe(ev: TeclaLector): string {
  // Campo por campo: un KeyboardEvent no se copia con spread.
  const sinMods = { key: ev.key, altKey: false, ctrlKey: false, metaKey: false, shiftKey: ev.shiftKey, repeat: ev.repeat }
  const base = idDeEvento(sinMods) ?? LEGIBLES[ev.key] ?? ev.key
  const mods = [
    ev.ctrlKey ? 'Ctrl+' : '',
    ev.metaKey ? 'Meta+' : '',
    ev.altKey ? 'Alt+' : '',
    ev.shiftKey && /^F\d+$/.test(ev.key) ? 'Shift+' : '',
  ]
  return mods.join('') + base
}

export class CapturaTecla {
  private actual: string
  private previa: string
  private readonly listas: ListasTeclas
  private readonly detector: DetectorLector
  private readonly modo: ModoAtajo | undefined
  private readonly esMedio: boolean

  constructor(op: { tecla: string; listas: ListasTeclas; umbralMs: number; modo?: ModoAtajo; accion?: string }) {
    this.modo = op.modo
    this.esMedio = op.accion?.startsWith('medio_') === true
    this.actual = op.tecla
    this.previa = op.tecla
    this.listas = op.listas
    this.detector = new DetectorLector({ umbralMs: op.umbralMs })
  }

  /** Valor del campo. */
  get tecla(): string {
    return this.actual
  }

  procesar(ev: TeclaLector): ResultadoCaptura {
    const r = this.detector.procesar(ev)
    if (r.tipo === 'lectura') {
      this.actual = this.previa
      return { tipo: 'lectura' }
    }
    if (r.tipo === 'rafaga' || ev.repeat || TECLAS_DE_PASO.has(ev.key)) return { tipo: 'nada' }
    if (r.tipo === 'inicio') this.previa = this.actual

    const nombre = nombreDe(ev)
    const { fijas, eliminadas, reservadas, bloqueadas } = this.listas
    const prohibida = [fijas, eliminadas, reservadas, bloqueadas].some((l) => l.includes(nombre))
    const conShiftF = ev.shiftKey && /^F\d+$/.test(ev.key)
    const delTexto = (this.modo === 'global' || this.modo === 'busqueda') && DEL_TEXTO.has(nombre)
    const flechaDeMedio = this.esMedio && FLECHAS.has(nombre)
    if (prohibida || conShiftF || delTexto || flechaDeMedio || nombre === 'Alt+0' || idDeEvento(ev) === null) {
      return { tipo: 'rechazada', tecla: nombre, mensaje: `La tecla ${nombre} no se puede usar.` }
    }
    this.actual = nombre
    return { tipo: 'asignada', tecla: nombre }
  }
}
