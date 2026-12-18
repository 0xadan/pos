// RF-16 (ADR 0068): conversión a PNG de 1 bit, puras. Plan T-PC5-03, Tanda 1.
import { inflateSync } from 'node:zlib'
import { describe, expect, it } from 'vitest'
import { aplanarYUmbral, crc32, empaquetar1Bit, girar90, pngGris1Bit } from './cartelesRaster'

const px = (r: number, g: number, b: number, a = 255) => [r, g, b, a]

describe('RF-16 umbral', () => {
  it('gris 127 → negro y 128 → blanco', () => {
    expect([...aplanarYUmbral(px(127, 127, 127), 1, 1)]).toEqual([0])
    expect([...aplanarYUmbral(px(128, 128, 128), 1, 1)]).toEqual([1])
  })
  it('usa los pesos 299/587/114', () => {
    // verde puro: 587·255/1000 = 149 → blanco; azul puro: 114·255/1000 = 29 → negro
    expect([...aplanarYUmbral([...px(0, 255, 0), ...px(0, 0, 255)], 2, 1)]).toEqual([1, 0])
  })
  it('alfa sobre blanco: transparente = blanco, nunca negro', () => {
    expect([...aplanarYUmbral(px(0, 0, 0, 0), 1, 1)]).toEqual([1])
    expect([...aplanarYUmbral(px(0, 0, 0, 128), 1, 1)]).toEqual([0]) // gris 127
    expect([...aplanarYUmbral(px(0, 0, 0, 127), 1, 1)]).toEqual([1]) // gris 128
    expect([...aplanarYUmbral(px(0, 0, 0, 255), 1, 1)]).toEqual([0])
  })
  it('rgba corto falla', () => {
    expect(() => aplanarYUmbral([0, 0, 0, 255], 2, 1)).toThrow()
  })
})

describe('empaquetar1Bit', () => {
  it('576 puntos entran en 72 bytes por fila; primer punto negro → 0x7F (0 = negro)', () => {
    const p = new Uint8Array(576).fill(1)
    p[0] = 0
    const f = empaquetar1Bit(p, 576, 1)
    expect(f.length).toBe(72)
    expect(f[0]).toBe(0x7f)
    expect(f[1]).toBe(0xff)
  })
  it('fila de 3508 puntos rellena a 439 bytes, con relleno blanco', () => {
    const p = new Uint8Array(3508 * 2) // todo negro
    const f = empaquetar1Bit(p, 3508, 2)
    expect(f.length).toBe(439 * 2)
    expect(f[0]).toBe(0x00)
    expect(f[438]).toBe(0x0f) // 3508 = 438·8 + 4: 4 puntos negros y 4 de relleno blanco
    expect(f[439 + 438]).toBe(0x0f)
  })
})

describe('girar90', () => {
  it('2 × 3 pasa a 3 × 2 y la esquina de arriba a la izquierda queda arriba a la derecha', () => {
    // 0 1
    // 1 1
    // 1 1  (un solo negro, arriba a la izquierda)
    const g = girar90(Uint8Array.from([0, 1, 1, 1, 1, 1]), 2, 3)
    expect([g.ancho, g.alto]).toEqual([3, 2])
    expect([...g.puntos]).toEqual([1, 1, 0, 1, 1, 1])
  })
  it('cuatro giros devuelven el original', () => {
    const o = Uint8Array.from([0, 1, 1, 0, 1, 0])
    let g: { puntos: Uint8Array; ancho: number; alto: number } = { puntos: o, ancho: 3, alto: 2 }
    for (let i = 0; i < 4; i++) g = girar90(g.puntos, g.ancho, g.alto)
    expect([...g.puntos]).toEqual([...o])
    expect([g.ancho, g.alto]).toEqual([3, 2])
  })
})

describe('crc32', () => {
  it("crc32('IEND') = 0xAE426082", () => {
    expect(crc32('IEND')).toBe(0xae426082)
    expect(crc32(new TextEncoder().encode('IEND'))).toBe(0xae426082)
  })
})

describe('pngGris1Bit', () => {
  it('firma, IHDR (ancho, alto, profundidad 1, color 0) y filas con filtro 0', async () => {
    const ancho = 10
    const alto = 2
    const puntos = new Uint8Array(ancho * alto).fill(1)
    puntos[0] = 0
    puntos[ancho + 9] = 0
    const png = await pngGris1Bit(puntos, ancho, alto)
    expect([...png.subarray(0, 8)]).toEqual([137, 80, 78, 71, 13, 10, 26, 10])
    const vista = new DataView(png.buffer, png.byteOffset)
    expect(vista.getUint32(8)).toBe(13)
    expect(new TextDecoder().decode(png.subarray(12, 16))).toBe('IHDR')
    expect(vista.getUint32(16)).toBe(ancho)
    expect(vista.getUint32(20)).toBe(alto)
    expect(png[24]).toBe(1)
    expect(png[25]).toBe(0)
    expect(png[28]).toBe(0) // sin entrelazado
    expect(vista.getUint32(29)).toBe(crc32(png.subarray(12, 29)))
    const largoIdat = vista.getUint32(33)
    expect(new TextDecoder().decode(png.subarray(37, 41))).toBe('IDAT')
    const crudo = inflateSync(png.subarray(41, 41 + largoIdat))
    // 2 bytes por fila (10 puntos) + el byte de filtro
    expect([...crudo]).toEqual([0, 0x7f, 0xff, 0, 0xff, 0xbf])
    expect(vista.getUint32(41 + largoIdat)).toBe(crc32(png.subarray(37, 41 + largoIdat)))
    expect([...png.subarray(png.length - 12)]).toEqual([0, 0, 0, 0, 0x49, 0x45, 0x4e, 0x44, 0xae, 0x42, 0x60, 0x82])
  })
  it('un cartel de 576 × 1200 todo blanco pesa muy poco', async () => {
    const png = await pngGris1Bit(new Uint8Array(576 * 1200).fill(1), 576, 1200)
    expect(png.length).toBeLessThan(2000)
  })
})
