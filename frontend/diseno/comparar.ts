// T-DIS-01: comparación pixel a pixel de capturas (antes-1, antes-2, después)
// con máscara de ruido. Sin dependencias: PNG con node:zlib.
// Uso: node diseno/comparar.ts <antes1> <antes2> <despues> [mascaras.json]
import { readdirSync, readFileSync, existsSync } from 'node:fs'
import { join, dirname } from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { inflateSync } from 'node:zlib'

export interface Imagen {
  ancho: number
  alto: number
  rgba: Uint8Array
}
export interface Rect {
  x: number
  y: number
  ancho: number
  alto: number
  motivo: string
}
export type Mascaras = Record<string, Rect[]>
export interface Conjuntos {
  antes1: Map<string, Uint8Array>
  antes2: Map<string, Uint8Array>
  despues: Map<string, Uint8Array>
}
export interface ResultadoCaptura {
  nombre: string
  fuera: number
  porcentajeMascara: number
  primero: { x: number; y: number } | null
}
export interface Resultado {
  ok: boolean
  capturas: ResultadoCaptura[]
  errores: string[]
}
export const LADO_MOSAICO = 16

const FIRMA = [137, 80, 78, 71, 13, 10, 26, 10]

export function decodificarPNG(png: Uint8Array): Imagen {
  const buf = Buffer.from(png.buffer, png.byteOffset, png.byteLength)
  if (buf.length < 8 || FIRMA.some((b, i) => buf[i] !== b)) throw new Error('No es un PNG')
  let ancho = 0
  let alto = 0
  let canales = 0
  let paleta: Buffer | null = null
  let trns: Buffer | null = null
  let tipoColor = -1
  const idat: Buffer[] = []
  let p = 8
  while (p + 8 <= buf.length) {
    const len = buf.readUInt32BE(p)
    const tipo = buf.toString('ascii', p + 4, p + 8)
    const datos = buf.subarray(p + 8, p + 8 + len)
    if (tipo === 'IHDR') {
      ancho = datos.readUInt32BE(0)
      alto = datos.readUInt32BE(4)
      tipoColor = datos[9]!
      if (datos[8] !== 8 || datos[12] !== 0) throw new Error('PNG no soportado (solo 8 bits, sin entrelazado)')
      canales = { 0: 1, 2: 3, 3: 1, 4: 2, 6: 4 }[tipoColor] ?? 0
      if (!canales) throw new Error('PNG no soportado (tipo de color)')
    } else if (tipo === 'PLTE') paleta = datos
    else if (tipo === 'tRNS') trns = datos
    else if (tipo === 'IDAT') idat.push(datos)
    else if (tipo === 'IEND') break
    p += 12 + len
  }
  const crudo = inflateSync(Buffer.concat(idat))
  const fila = ancho * canales
  if (crudo.length !== (fila + 1) * alto) throw new Error('PNG corrupto (tamaño de datos)')
  const px = new Uint8Array(fila * alto)
  for (let y = 0; y < alto; y++) {
    const f = crudo[y * (fila + 1)]!
    const o = y * fila
    for (let i = 0; i < fila; i++) {
      const v = crudo[y * (fila + 1) + 1 + i]!
      const a = i >= canales ? px[o + i - canales]! : 0
      const b = y > 0 ? px[o - fila + i]! : 0
      const c = y > 0 && i >= canales ? px[o - fila + i - canales]! : 0
      let pred = 0
      if (f === 1) pred = a
      else if (f === 2) pred = b
      else if (f === 3) pred = (a + b) >> 1
      else if (f === 4) {
        const q = a + b - c
        const pa = Math.abs(q - a)
        const pb = Math.abs(q - b)
        const pc = Math.abs(q - c)
        pred = pa <= pb && pa <= pc ? a : pb <= pc ? b : c
      } else if (f !== 0) throw new Error(`Filtro de línea ${f} inválido`)
      px[o + i] = (v + pred) & 255
    }
  }
  if (tipoColor === 6) return { ancho, alto, rgba: px }
  const rgba = new Uint8Array(ancho * alto * 4)
  for (let i = 0; i < ancho * alto; i++) {
    let r: number, g: number, b: number, al = 255
    if (tipoColor === 2) [r, g, b] = [px[i * 3]!, px[i * 3 + 1]!, px[i * 3 + 2]!]
    else if (tipoColor === 0) r = g = b = px[i]!
    else if (tipoColor === 4) {
      r = g = b = px[i * 2]!
      al = px[i * 2 + 1]!
    } else {
      const k = px[i]!
      if (!paleta) throw new Error('PNG sin paleta')
      ;[r, g, b] = [paleta[k * 3]!, paleta[k * 3 + 1]!, paleta[k * 3 + 2]!]
      al = trns && k < trns.length ? trns[k]! : 255
    }
    rgba.set([r, g, b, al], i * 4)
  }
  return { ancho, alto, rgba }
}

function distintos(a: Imagen, b: Imagen, x: number, y: number): boolean {
  const i = (y * a.ancho + x) * 4
  return a.rgba[i] !== b.rgba[i] || a.rgba[i + 1] !== b.rgba[i + 1] || a.rgba[i + 2] !== b.rgba[i + 2] || a.rgba[i + 3] !== b.rgba[i + 3]
}

function compararUna(nombre: string, a1: Imagen, a2: Imagen, d: Imagen, rects: Rect[]): ResultadoCaptura {
  const { ancho, alto } = a1
  for (const r of rects)
    if (r.x < 0 || r.y < 0 || r.ancho <= 0 || r.alto <= 0 || r.x + r.ancho > ancho || r.y + r.alto > alto)
      throw new Error(`Máscara de ${nombre} fuera de la imagen (${r.motivo}): ${r.x},${r.y} ${r.ancho}x${r.alto} en ${ancho}x${alto}`)
  const tx = Math.ceil(ancho / LADO_MOSAICO)
  const ty = Math.ceil(alto / LADO_MOSAICO)
  const ruido = new Uint8Array(tx * ty)
  for (let y = 0; y < alto; y++)
    for (let x = 0; x < ancho; x++)
      if (distintos(a1, a2, x, y)) ruido[Math.floor(y / LADO_MOSAICO) * tx + Math.floor(x / LADO_MOSAICO)] = 1
  const mosaico = ruido.slice()
  for (let j = 0; j < ty; j++)
    for (let i = 0; i < tx; i++)
      if (ruido[j * tx + i]) {
        if (i > 0) mosaico[j * tx + i - 1] = 1
        if (i < tx - 1) mosaico[j * tx + i + 1] = 1
        if (j > 0) mosaico[(j - 1) * tx + i] = 1
        if (j < ty - 1) mosaico[(j + 1) * tx + i] = 1
      }
  const mascara = new Uint8Array(ancho * alto)
  for (let y = 0; y < alto; y++)
    for (let x = 0; x < ancho; x++)
      if (mosaico[Math.floor(y / LADO_MOSAICO) * tx + Math.floor(x / LADO_MOSAICO)]) mascara[y * ancho + x] = 1
  for (const r of rects) for (let y = r.y; y < r.y + r.alto; y++) for (let x = r.x; x < r.x + r.ancho; x++) mascara[y * ancho + x] = 1
  let fuera = 0
  let enMascara = 0
  let primero: { x: number; y: number } | null = null
  for (let y = 0; y < alto; y++)
    for (let x = 0; x < ancho; x++) {
      if (mascara[y * ancho + x]) enMascara++
      else if (distintos(a1, d, x, y)) {
        fuera++
        primero ??= { x, y }
      }
    }
  return { nombre, fuera, porcentajeMascara: (enMascara * 100) / (ancho * alto), primero }
}

export function compararConjuntos(c: Conjuntos, mascaras: Mascaras = {}): Resultado {
  const errores: string[] = []
  const capturas: ResultadoCaptura[] = []
  const nombres = new Set([...c.antes1.keys(), ...c.antes2.keys(), ...c.despues.keys()])
  for (const nombre of [...nombres].sort()) {
    const faltan = (['antes1', 'antes2', 'despues'] as const).filter((k) => !c[k].has(nombre))
    if (faltan.length) {
      errores.push(`${nombre}: falta en ${faltan.join(', ')}`)
      continue
    }
    const [a1, a2, d] = [c.antes1, c.antes2, c.despues].map((m) => decodificarPNG(m.get(nombre)!)) as [Imagen, Imagen, Imagen]
    if (a1.ancho !== a2.ancho || a1.alto !== a2.alto || a1.ancho !== d.ancho || a1.alto !== d.alto) {
      errores.push(`${nombre}: dimensiones distintas (${a1.ancho}x${a1.alto}, ${a2.ancho}x${a2.alto}, ${d.ancho}x${d.alto})`)
      continue
    }
    const r = compararUna(nombre, a1, a2, d, mascaras[nombre] ?? [])
    capturas.push(r)
    if (r.fuera > 0) errores.push(`${nombre}: ${r.fuera} px fuera de máscara (primero en ${r.primero!.x},${r.primero!.y})`)
  }
  return { ok: errores.length === 0, capturas, errores }
}

function leerCarpeta(dir: string): Map<string, Uint8Array> {
  const m = new Map<string, Uint8Array>()
  for (const f of readdirSync(dir, { recursive: true, encoding: 'utf8' }).sort())
    if (f.endsWith('.png')) m.set(f, readFileSync(join(dir, f)))
  return m
}

function main(args: string[]): number {
  const [a1, a2, d, mj] = args
  if (!a1 || !a2 || !d) {
    console.error('Uso: comparar <antes1> <antes2> <despues> [mascaras.json]')
    return 2
  }
  const ruta = mj ?? join(dirname(fileURLToPath(import.meta.url)), 'mascaras.json')
  const mascaras: Mascaras = existsSync(ruta) ? JSON.parse(readFileSync(ruta, 'utf8')) : {}
  let r: Resultado
  try {
    r = compararConjuntos({ antes1: leerCarpeta(a1), antes2: leerCarpeta(a2), despues: leerCarpeta(d) }, mascaras)
  } catch (e) {
    console.error((e as Error).message)
    return 1
  }
  for (const c of r.capturas)
    console.log(`${c.fuera === 0 ? 'OK ' : 'MAL'} ${c.nombre}: fuera=${c.fuera} mascara=${c.porcentajeMascara.toFixed(2)}%${c.porcentajeMascara > 5 ? ' (>5%: revisar a ojo)' : ''}`)
  for (const e of r.errores) console.error(e)
  console.log(`${r.capturas.length} capturas, ${r.errores.length} errores: ${r.ok ? 'VERDE' : 'ROJO'}`)
  return r.ok ? 0 : 1
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) process.exit(main(process.argv.slice(2)))
