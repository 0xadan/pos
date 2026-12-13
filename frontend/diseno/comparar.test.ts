// T-DIS-01 Tanda 0: pruebas de comparar.ts (capturas antes/después, pixel a
// pixel con máscara de ruido). Casos (a)-(h) de «Capturas antes/después» del
// plan. PNG de 64x64 generados en memoria con node:zlib.
//
// Contrato que asumen estas pruebas (frontend/diseno/comparar.ts, aún no existe):
//
//   export interface Imagen { ancho: number; alto: number; rgba: Uint8Array }
//   export function decodificarPNG(png: Uint8Array): Imagen
//   export interface Rect { x: number; y: number; ancho: number; alto: number; motivo: string }
//   export type Mascaras = Record<string, Rect[]>          // por nombre de captura
//   export interface Conjuntos { antes1: Map<string, Uint8Array>; antes2: Map<string, Uint8Array>; despues: Map<string, Uint8Array> }
//   export interface ResultadoCaptura { nombre: string; fuera: number; porcentajeMascara: number; primero: { x: number; y: number } | null }
//   export interface Resultado { ok: boolean; capturas: ResultadoCaptura[]; errores: string[] }
//   export const LADO_MOSAICO = 16
//   export function compararConjuntos(c: Conjuntos, mascaras?: Mascaras): Resultado
//     // errores (mensajes con el nombre de la captura) si sobra o falta un archivo,
//     // si cambian las dimensiones; throw Error con «fuera de la imagen» si una
//     // entrada de mascaras no entra en la captura.
import { describe, expect, it } from 'vitest'
import { deflateSync, crc32 } from 'node:zlib'
import { compararConjuntos, decodificarPNG, LADO_MOSAICO, type Conjuntos, type Mascaras } from './comparar'

const L = 64

function base(): Uint8Array {
  const px = new Uint8Array(L * L * 4)
  for (let y = 0; y < L; y++)
    for (let x = 0; x < L; x++) {
      const i = (y * L + x) * 4
      px[i] = (x * 4) & 255
      px[i + 1] = (y * 4) & 255
      px[i + 2] = (x * y) & 255
      px[i + 3] = 255
    }
  return px
}

function chunk(tipo: string, datos: Uint8Array): Buffer {
  const t = Buffer.from(tipo, 'ascii')
  const len = Buffer.alloc(4)
  len.writeUInt32BE(datos.length)
  const crc = Buffer.alloc(4)
  crc.writeUInt32BE(crc32(Buffer.concat([t, datos])) >>> 0)
  return Buffer.concat([len, t, datos, crc])
}

function paeth(a: number, b: number, c: number): number {
  const p = a + b - c
  const pa = Math.abs(p - a)
  const pb = Math.abs(p - b)
  const pc = Math.abs(p - c)
  return pa <= pb && pa <= pc ? a : pb <= pc ? b : c
}

/** PNG RGBA 8 bits; `filtro` 0-4 aplicado a todas las líneas. */
function png(px: Uint8Array, ancho = L, alto = L, filtro = 0): Buffer {
  const fila = ancho * 4
  const crudo = Buffer.alloc((fila + 1) * alto)
  for (let y = 0; y < alto; y++) {
    crudo[y * (fila + 1)] = filtro
    for (let i = 0; i < fila; i++) {
      const v = px[y * fila + i]!
      const a = i >= 4 ? px[y * fila + i - 4]! : 0
      const b = y > 0 ? px[(y - 1) * fila + i]! : 0
      const c = y > 0 && i >= 4 ? px[(y - 1) * fila + i - 4]! : 0
      const pred = [0, a, b, (a + b) >> 1, paeth(a, b, c)][filtro]!
      crudo[y * (fila + 1) + 1 + i] = (v - pred) & 255
    }
  }
  const ihdr = Buffer.alloc(13)
  ihdr.writeUInt32BE(ancho, 0)
  ihdr.writeUInt32BE(alto, 4)
  ihdr[8] = 8
  ihdr[9] = 6
  return Buffer.concat([
    Buffer.from([137, 80, 78, 71, 13, 10, 26, 10]),
    chunk('IHDR', ihdr),
    chunk('IDAT', deflateSync(crudo)),
    chunk('IEND', new Uint8Array(0)),
  ])
}

function conPixel(px: Uint8Array, x: number, y: number): Uint8Array {
  const c = px.slice()
  c[(y * L + x) * 4] = (c[(y * L + x) * 4]! + 100) & 255
  return c
}

function conjuntos(antes1: Uint8Array, antes2: Uint8Array, despues: Uint8Array, nombre = 'caja-1366.png'): Conjuntos {
  return {
    antes1: new Map([[nombre, png(antes1)]]),
    antes2: new Map([[nombre, png(antes2)]]),
    despues: new Map([[nombre, png(despues)]]),
  }
}

describe('comparar capturas (T-DIS-01)', () => {
  it('(a) capturas idénticas: 0 píxeles fuera de máscara y ok', () => {
    const b = base()
    const r = compararConjuntos(conjuntos(b, b, b))
    expect(r.ok).toBe(true)
    expect(r.errores).toEqual([])
    expect(r.capturas).toHaveLength(1)
    expect(r.capturas[0]!.nombre).toBe('caja-1366.png')
    expect(r.capturas[0]!.fuera).toBe(0)
  })

  it('(b) 1 px distinto fuera de máscara: falla y reporta la coordenada', () => {
    const b = base()
    const r = compararConjuntos(conjuntos(b, b, conPixel(b, 40, 20)))
    expect(r.ok).toBe(false)
    expect(r.capturas[0]!.fuera).toBe(1)
    expect(r.capturas[0]!.primero).toEqual({ x: 40, y: 20 })
  })

  it('(c) 1 px distinto dentro de máscara (antes-1 vs antes-2 difieren ahí): pasa', () => {
    const b = base()
    const ruido = conPixel(b, 40, 20) // antes-2 tiene ruido en (40,20)
    const r = compararConjuntos(conjuntos(b, ruido, conPixel(b, 40, 20)))
    expect(r.ok).toBe(true)
    expect(r.capturas[0]!.fuera).toBe(0)
    expect(r.capturas[0]!.porcentajeMascara).toBeGreaterThan(0)
  })

  it('(c2) máscara de mascaras.json: rectángulo justificado cubre el píxel', () => {
    const b = base()
    const m: Mascaras = { 'caja-1366.png': [{ x: 40, y: 20, ancho: 1, alto: 1, motivo: 'reloj' }] }
    const r = compararConjuntos(conjuntos(b, b, conPixel(b, 40, 20)), m)
    expect(r.ok).toBe(true)
  })

  it('(d) mosaico vecino cubierto; el segundo vecino ya no', () => {
    const b = base()
    // ruido en el mosaico (1,1) = x 16..31, y 16..31
    const ruido = conPixel(b, 20, 20)
    // píxel en el mosaico vecino (2,1): x 32..47 -> cubierto
    const r1 = compararConjuntos(conjuntos(b, ruido, conPixel(b, 35, 20)))
    expect(r1.ok).toBe(true)
    // mosaico (3,1): a dos mosaicos de distancia -> no cubierto
    const r2 = compararConjuntos(conjuntos(b, ruido, conPixel(b, 50, 20)))
    expect(r2.ok).toBe(false)
    expect(r2.capturas[0]!.primero).toEqual({ x: 50, y: 20 })
    expect(LADO_MOSAICO).toBe(16)
  })

  it('(e) archivo de más o de menos: falla con el nombre', () => {
    const b = base()
    const c = conjuntos(b, b, b)
    c.despues.set('extra-1920.png', png(b))
    const rMas = compararConjuntos(c)
    expect(rMas.ok).toBe(false)
    expect(rMas.errores.join('\n')).toContain('extra-1920.png')

    const c2 = conjuntos(b, b, b)
    c2.despues.delete('caja-1366.png')
    const rMenos = compararConjuntos(c2)
    expect(rMenos.ok).toBe(false)
    expect(rMenos.errores.join('\n')).toContain('caja-1366.png')
  })

  it('(f) dimensiones distintas: falla', () => {
    const b = base()
    const c = conjuntos(b, b, b)
    c.despues.set('caja-1366.png', png(new Uint8Array(L * 32 * 4).fill(255), L, 32))
    const r = compararConjuntos(c)
    expect(r.ok).toBe(false)
    expect(r.errores.join('\n')).toContain('caja-1366.png')
  })

  it.each([0, 1, 2, 3, 4])('(g) PNG con filtro de línea %i se decodifica igual', (filtro) => {
    const b = base()
    const img = decodificarPNG(png(b, L, L, filtro))
    expect(img.ancho).toBe(L)
    expect(img.alto).toBe(L)
    expect(Array.from(img.rgba)).toEqual(Array.from(b))
  })

  it('(h) mascaras.json con rectángulo fuera de la imagen: error claro', () => {
    const b = base()
    const m: Mascaras = { 'caja-1366.png': [{ x: 60, y: 10, ancho: 10, alto: 4, motivo: 'reloj' }] }
    expect(() => compararConjuntos(conjuntos(b, b, b), m)).toThrow(/fuera de la imagen/)
    expect(() => compararConjuntos(conjuntos(b, b, b), m)).toThrow(/caja-1366\.png/)
  })
})
