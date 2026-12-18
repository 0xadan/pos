// Armado de la etiqueta con modelo del Dueño (RF-15, ADR 0068 extendido; plan T-PC6-21 tanda 3). Todo puro: el
// que mide el texto es el que llama (`Medidor`). Los textos (precios, fecha) vienen hechos del backend; acá no
// se calcula plata. El SVG nunca se inserta en el DOM (D12): este módulo solo arma texto y números.
import { modulosEan } from './cartelesEan'
import type { FamiliaCartel } from './cartelesLetrasTabla'
import type { MarcaEtiqueta, TextosEtiqueta } from './modelosEtiquetaApi'

/** Ancho en píxeles de un texto a ese tamaño de letra (lo da el navegador; en las pruebas, uno inventado). */
export type Medidor = (texto: string, tamano: number) => number

/** Ancho del papel en puntos del viewBox. */
export const ANCHO_ETIQUETA = 576

const MARCAS: readonly MarcaEtiqueta[] = ['nombre', 'precio', 'precio_kilo', 'precio_100g', 'antes', 'fecha']
const RE_MARCA = /\{\{\s*(nombre|precio_kilo|precio_100g|precio|antes|fecha)\s*\}\}/g

export function escaparXml(s: string): string {
  return s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;').replace(/'/g, '&apos;')
}

/** Las marcas que aparecen en un texto, sin repetir. */
export function marcasEn(texto: string): MarcaEtiqueta[] {
  const hay = new Set<MarcaEtiqueta>()
  for (const m of texto.matchAll(RE_MARCA)) hay.add(m[1] as MarcaEtiqueta)
  return MARCAS.filter((k) => hay.has(k))
}

/**
 * Reemplaza todas las marcas de UN nodo de texto en una sola pasada (A7): lo que entra por un reemplazo nunca se
 * vuelve a leer, así un producto llamado «{{precio}}» sale tal cual. Una marca sin dato queda vacía (D8).
 */
export function reemplazarMarcas(texto: string, textos: TextosEtiqueta): string {
  return texto.replace(RE_MARCA, (_m, k: MarcaEtiqueta) => textos[k] ?? '')
}

/** Textos de cualquier modelo (etiqueta o cartel, T-DIS-14): una marca sin clave en el mapa queda tal cual. */
export type TextosModelo = Readonly<Record<string, string | null | undefined>>

const RE_MARCA_GENERICA = /\{\{\s*([a-z0-9_]+)\s*\}\}/g

/** Como `reemplazarMarcas`, con el mapa de marcas que sea (una sola pasada, A7). */
export function reemplazarMarcasDe(texto: string, textos: TextosModelo): string {
  return texto.replace(RE_MARCA_GENERICA, (m, k: string) => (Object.hasOwn(textos, k) ? (textos[k] ?? '') : m))
}

/** Marcas de precio (se achican para entrar, nunca se parten): las de la etiqueta y las del cartel. */
export const MARCAS_PRECIO: ReadonlySet<string> = new Set(['precio', 'precio_kilo', 'precio_100g', 'precio_litro', 'precio_100ml'])

/** El texto trae alguna marca de precio. */
export function tieneMarcaDePrecio(texto: string): boolean {
  for (const m of texto.matchAll(RE_MARCA_GENERICA)) if (MARCAS_PRECIO.has(m[1])) return true
  return false
}

/** Solo Liberation Serif y `serif` son serif; cualquier otra letra (también la que no está en la lista) sale en Sans. */
export function familiaDe(fontFamily: string | null | undefined): FamiliaCartel {
  if (!fontFamily) return 'CartelSans'
  for (const parte of fontFamily.split(',')) {
    const f = parte.trim().replace(/^['"]|['"]$/g, '').toLowerCase()
    if (f === 'liberation serif' || f === 'serif' || f === 'cartelserif') return 'CartelSerif'
    if (f === 'liberation sans' || f === 'sans-serif' || f === 'cartelsans') return 'CartelSans'
  }
  return 'CartelSans'
}

/** Ancho disponible para el nombre: `data-ancho` (1..576) o, sin él, del `x` al borde según `text-anchor`. */
export function anchoDisponible(x: number, anchor: string | null | undefined, dataAncho: number | null | undefined): number {
  if (dataAncho != null && Number.isFinite(dataAncho) && dataAncho >= 1) return Math.min(dataAncho, ANCHO_ETIQUETA)
  if (anchor === 'end') return Math.max(1, x)
  if (anchor === 'middle') return Math.max(1, 2 * Math.min(x, ANCHO_ETIQUETA - x))
  return Math.max(1, ANCHO_ETIQUETA - x)
}

function recortarConPuntos(texto: string, ancho: number, tamano: number, medir: Medidor): string {
  if (medir(texto, tamano) <= ancho) return texto
  let t = texto
  while (t.length > 1 && medir(t + '…', tamano) > ancho) t = t.slice(0, -1)
  return t.trimEnd() + '…'
}

export interface NombrePartido {
  lineas: string[]
  tamano: number
}

/**
 * Nombre del producto en el ancho dado: si no entra, achica la letra hasta el 70 % y, si sigue sin entrar, lo
 * parte en 2 renglones por palabras (el segundo con «…» si todavía sobra).
 */
export function partirNombre(nombre: string, ancho: number, tamano: number, medir: Medidor): NombrePartido {
  const limpio = nombre.replace(/\s+/g, ' ').trim()
  if (limpio === '' || medir(limpio, tamano) <= ancho) return { lineas: [limpio], tamano }
  const minimo = Math.max(1, Math.ceil((tamano * 70) / 100))
  for (let t = Math.floor(tamano); t >= minimo; t--) {
    if (t < tamano && medir(limpio, t) <= ancho) return { lineas: [limpio], tamano: t }
  }
  const palabras = limpio.split(' ')
  let primero = ''
  let i = 0
  while (i < palabras.length) {
    const prueba = primero === '' ? palabras[i] : `${primero} ${palabras[i]}`
    if (medir(prueba, minimo) > ancho) break
    primero = prueba
    i++
  }
  if (primero === '') {
    // Una sola palabra que no entra: se corta en dos mitades por letras.
    let n = limpio.length
    while (n > 1 && medir(limpio.slice(0, n), minimo) > ancho) n--
    return { lineas: [limpio.slice(0, n), recortarConPuntos(limpio.slice(n), ancho, minimo, medir)].filter((l) => l !== ''), tamano: minimo }
  }
  const resto = palabras.slice(i).join(' ')
  return { lineas: resto === '' ? [primero] : [primero, recortarConPuntos(resto, ancho, minimo, medir)], tamano: minimo }
}

/** Precio: nunca se parte; solo se achica la letra hasta que entre (no baja de `minimo`, que el servidor exige ≥ 8). */
export function achicarPrecio(texto: string, ancho: number, tamano: number, medir: Medidor, minimo = 8): number {
  let t = tamano
  while (t > minimo && medir(texto, t) > ancho) t--
  return Math.max(t, Math.min(minimo, tamano))
}

export interface Recuadro {
  x: number
  y: number
  width: number
  height: number
}

export interface Barra {
  x: number
  y: number
  width: number
  height: number
}

/**
 * Barras del EAN-13 o EAN-8 dentro del recuadro `codigo_barras`: módulo entero (≥ 1), centrado, una barra por
 * cada tramo seguido de módulos negros. Sin EAN válido o sin lugar para 1 punto por módulo, no hay barras.
 */
export function barrasEan(codigo: string | null | undefined, r: Recuadro): Barra[] {
  const mod = modulosEan(codigo)
  if (mod === null) return []
  const m = Math.floor(r.width / mod.length)
  if (m < 1 || r.height < 1) return []
  const x0 = r.x + Math.floor((r.width - m * mod.length) / 2)
  const barras: Barra[] = []
  let i = 0
  while (i < mod.length) {
    if (mod[i] !== '1') {
      i++
      continue
    }
    let j = i
    while (j < mod.length && mod[j] === '1') j++
    barras.push({ x: x0 + i * m, y: r.y, width: (j - i) * m, height: r.height })
    i = j
  }
  return barras
}

/** Las barras como texto SVG `<rect …/>` negros (para anexar al lado del recuadro). */
export function barrasASvg(barras: Barra[]): string {
  return barras.map((b) => `<rect x="${b.x}" y="${b.y}" width="${b.width}" height="${b.height}" fill="#000"/>`).join('')
}
