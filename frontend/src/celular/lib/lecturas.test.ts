// T-AND1-02 tanda 2. RN-15 ADR 0145: lo que lee la cámara vale con dos lecturas iguales y el dígito verificador bien.
//
// Contrato (frontend/src/celular/lib/lecturas.ts):
//   type Formato = 'EAN13' | 'EAN8' | 'UPCA' | 'UPCE'
//   digitoValido(codigo: string, formato: Formato): boolean
//   crearLecturas(): {
//     ver(codigo: string, formato: Formato): string | null  // el código solo cuando hay que actuar
//     olvidar(): void                                       // al cerrar la hoja: el mismo código vuelve a valer
//   }
import { readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { describe, expect, it } from 'vitest'
import { crearLecturas, digitoValido, normalizar, type Formato } from './lecturas'

const COCA = '7790895000997'
const OREO = '7790040133402'

describe('dígito verificador', () => {
  it.each<[string, Formato]>([
    [COCA, 'EAN13'],
    ['96385074', 'EAN8'],
    ['036000291452', 'UPCA'],
    ['04252614', 'UPCE'], // se verifica sobre su UPC-A: 042100005264
  ])('%s %s es válido', (codigo, formato) => expect(digitoValido(codigo, formato)).toBe(true))

  it.each<[string, Formato]>([
    ['7790895000998', 'EAN13'],
    ['96385075', 'EAN8'],
    ['036000291453', 'UPCA'],
    ['04252615', 'UPCE'],
    ['779089500099', 'EAN13'], // corto
    ['77908950009a7', 'EAN13'],
    ['', 'EAN8'],
  ])('%s %s no es válido', (codigo, formato) => expect(digitoValido(codigo, formato)).toBe(false))
})

describe('dos lecturas iguales', () => {
  it('una sola no alcanza; la segunda igual entrega el código, y no se repite cuadro tras cuadro', () => {
    const l = crearLecturas()
    expect([l.ver(COCA, 'EAN13'), l.ver(COCA, 'EAN13'), l.ver(COCA, 'EAN13'), l.ver(COCA, 'EAN13')]).toEqual([null, COCA, null, null])
  })

  it('una distinta en el medio reinicia la cuenta', () => {
    const l = crearLecturas()
    expect([l.ver(COCA, 'EAN13'), l.ver(OREO, 'EAN13'), l.ver(COCA, 'EAN13'), l.ver(COCA, 'EAN13')]).toEqual([null, null, null, COCA])
  })

  it('una lectura con el verificador mal nunca sale, ni repetida', () => {
    const l = crearLecturas()
    expect([l.ver('7790895000998', 'EAN13'), l.ver('7790895000998', 'EAN13')]).toEqual([null, null])
  })

  it('otro producto después se entrega, y con «olvidar» vuelve a valer el mismo', () => {
    const l = crearLecturas()
    l.ver(COCA, 'EAN13')
    l.ver(COCA, 'EAN13')
    l.ver(OREO, 'EAN13')
    expect(l.ver(OREO, 'EAN13')).toBe(OREO)
    l.olvidar()
    l.ver(OREO, 'EAN13')
    expect(l.ver(OREO, 'EAN13')).toBe(OREO)
  })
})

// El lector de la caja manda el UPC-A de 12 y el UPC-E de 8; la cámara entrega los dos en 13 dígitos.
describe('UPC: lo que entrega la cámara, a la forma del lector de la caja', () => {
  it('UPC-A llega como EAN-13 con un cero adelante', () => {
    expect(normalizar('0036000291452', 'EAN13')).toEqual({ codigo: '036000291452', formato: 'UPCA' })
  })

  it.each([
    ['0012000003455', '01234505'],
    ['0012100003454', '01234514'],
    ['0012200003453', '01234523'],
    ['0012300000451', '01234531'],
    ['0012340000053', '01234543'],
    ['0012345000058', '01234558'],
    ['0012345000096', '01234596'],
    ['0042100005264', '04252614'],
  ])('UPC-E expandido %s vuelve a %s', (camara, caja) => {
    const n = normalizar(camara, 'UPCE')
    expect(n).toEqual({ codigo: caja, formato: 'UPCE' })
    expect(digitoValido(n.codigo, n.formato)).toBe(true)
  })

  it('un EAN-13 o un EAN-8 quedan como vinieron', () => {
    expect(normalizar(COCA, 'EAN13')).toEqual({ codigo: COCA, formato: 'EAN13' })
    expect(normalizar('96385074', 'EAN8')).toEqual({ codigo: '96385074', formato: 'EAN8' })
  })

  // Con el lector de verdad: si una versión nueva entrega otra forma, se ve acá.
  it('lo que entrega zxing de una imagen', async () => {
    const zx = await import('zxing-wasm/full')
    const wasm = readFileSync(createRequire(import.meta.url).resolve('zxing-wasm/full/zxing_full.wasm'))
    await zx.prepareZXingModule({ overrides: { wasmBinary: new Uint8Array(wasm).buffer }, fireImmediately: true })
    for (const [codigo, formato] of [
      ['036000291452', 'UPCA'],
      ['04252614', 'UPCE'],
    ] as const) {
      const { image } = await zx.writeBarcode(codigo, { format: formato, scale: 3 })
      const [r] = await zx.readBarcodes(image!, { formats: ['EAN13', 'EAN8', 'UPCA', 'UPCE'], maxNumberOfSymbols: 1 })
      expect(normalizar(r.text, r.format as Formato)).toEqual({ codigo, formato })
    }
  })
})
