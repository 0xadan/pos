// Ayuda H como el lienzo (T-DIS-04 carril D; RF-27, sección 5): cuatro columnas por tema (Venta, Cobro y panel,
// Turno y dinero, Otros) con el texto corto del catálogo (GET /api/caja/teclado). Manda el catálogo, no el lienzo:
// las acciones que comparten `corto` van en una fila («↑ ↓», «Alt+1…5»), las de etapas posteriores en gris con su
// etapa, y las teclas fijas (que no vienen con tema) se reparten con textos cortos. Puro, sin DOM.
import type { TemaAyuda } from './teclado'
import type { FilaAyuda, FilaFija } from '../teclado/mapa'

export const TEMAS_POR_DEFECTO: readonly TemaAyuda[] = ['venta', 'cobro_panel', 'turno_dinero', 'otros']

export const TITULO_TEMA: Record<TemaAyuda, string> = {
  venta: 'Venta',
  cobro_panel: 'Cobro y panel',
  turno_dinero: 'Turno y dinero',
  otros: 'Otros',
}

export interface FilaColumna {
  /** Acciones del mapa que muestra la fila (vacía en una fija). */
  acciones: string[]
  texto: string
  tecla: string
  disponible: boolean
  /** Tecla fija (no se reasigna): N*, Enter, Esc… */
  fija: boolean
}

export interface ColumnaAyuda {
  tema: TemaAyuda
  titulo: string
  filas: FilaColumna[]
}

/** Teclas fijas: texto corto y columna. Las que no están acá van a «Otros» con su descripción. */
const FIJAS: Record<string, { texto: string; tecla?: string; tema: TemaAyuda }> = {
  'N*': { texto: 'Multiplicar cantidad', tema: 'otros' },
  '01…09 + Enter': { texto: 'Genérico (importe libre)', tecla: '01…09', tema: 'otros' },
  Enter: { texto: 'Agregar o confirmar', tema: 'cobro_panel' },
  Esc: { texto: 'Volver o limpiar', tema: 'cobro_panel' },
  ', .': { texto: 'Decimales', tema: 'cobro_panel' },
  'Alt+1…Alt+5': { texto: 'Medio de pago (cobro)', tecla: 'Alt+1…5', tema: 'cobro_panel' },
  '↑ ↓': { texto: 'Otro medio (cobro)', tema: 'cobro_panel' },
  '0…9': { texto: 'Monto (cobro)', tema: 'cobro_panel' },
}

/** Une las teclas de una fila: «↑ ↓»; «Alt+1 … Alt+5» seguidas → «Alt+1…5». */
export function unirTeclas(teclas: readonly string[]): string {
  if (teclas.length === 1) return teclas[0]
  const m = teclas.map((t) => /^(.*?)(\d+)$/.exec(t))
  if (m.every((x) => x !== null && x[1] === m[0]![1])) {
    const nums = m.map((x) => Number(x![2]))
    if (nums.every((n, i) => i === 0 || n === nums[i - 1] + 1)) return `${m[0]![1]}${nums[0]}…${nums[nums.length - 1]}`
  }
  return teclas.join(' ')
}

function textoFila(f: FilaAyuda): string {
  const corto = f.corto ?? f.descripcion
  if (f.disponible) return corto
  return f.etapa && f.nota !== 'Próximamente' ? `${corto} · ${f.etapa}` : `${corto} · Próximamente`
}

/** Arma las columnas en el orden de `temas` (o el del lienzo). Una acción sin tema cae en «Otros». */
export function columnasAyuda(
  filas: readonly FilaAyuda[],
  fijas: readonly FilaFija[],
  temas: readonly TemaAyuda[] = TEMAS_POR_DEFECTO,
): ColumnaAyuda[] {
  const orden = temas.length > 0 ? temas : TEMAS_POR_DEFECTO
  const cols = new Map<TemaAyuda, FilaColumna[]>(orden.map((t) => [t, []]))
  const destino = (t: TemaAyuda | undefined): FilaColumna[] => cols.get(t ?? 'otros') ?? cols.get('otros') ?? [...cols.values()][0]
  const porClave = new Map<string, { fila: FilaColumna; teclas: string[] }>()
  for (const f of filas) {
    const col = destino(f.tema)
    const clave = `${f.tema ?? 'otros'}|${f.corto ?? `#${f.accion}`}|${f.disponible}`
    const previa = porClave.get(clave)
    if (previa && f.corto !== undefined) {
      previa.fila.acciones.push(f.accion)
      previa.teclas.push(f.tecla)
      previa.fila.tecla = unirTeclas(previa.teclas)
      continue
    }
    const fila: FilaColumna = { acciones: [f.accion], texto: textoFila(f), tecla: f.tecla, disponible: f.disponible, fija: false }
    porClave.set(clave, { fila, teclas: [f.tecla] })
    col.push(fila)
  }
  for (const f of fijas) {
    const d = FIJAS[f.tecla]
    destino(d?.tema).push({ acciones: [], texto: d?.texto ?? f.descripcion, tecla: d?.tecla ?? f.tecla, disponible: true, fija: true })
  }
  return orden.map((t) => ({ tema: t, titulo: TITULO_TEMA[t], filas: cols.get(t) ?? [] }))
}

/** Lista corta de teclas para «No hacen nada»: Ctrl+0…9 si están los diez dígitos y las Ctrl+tecla simples juntas
 *  («Ctrl+R W Q»); las demás (F12, Alt, Ctrl+Shift+Supr…) quedan como vienen. Entra en pocos renglones sin truncar. */
export function compactarTeclas(teclas: readonly string[]): string {
  const sueltas: string[] = []
  const ctrl: string[] = []
  for (const t of teclas) {
    const m = /^Ctrl\+(.+)$/.exec(t)
    if (m && !m[1].includes('+', 1) && !/^Shift|^Alt/.test(m[1])) ctrl.push(m[1])
    else sueltas.push(t)
  }
  const digitos = '0123456789'.split('')
  const todosDigitos = digitos.every((d) => ctrl.includes(d))
  const resto = todosDigitos ? ctrl.filter((c) => !digitos.includes(c)) : ctrl
  const partes = [...sueltas]
  if (todosDigitos) partes.push('Ctrl+0…9')
  if (resto.length > 0) partes.push(`Ctrl+${resto.join(' ')}`)
  return partes.join(', ')
}
