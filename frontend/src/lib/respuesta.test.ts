// F-102: validadores de las respuestas de la API, con las variantes de cada cliente.
import { describe, expect, it } from 'vitest'
import { ErrorApi, MENSAJE_GENERICO } from './api'
import { exigirId, fallarRespuesta, validadores } from './respuesta'

function error(f: () => unknown): { codigo: string; mensaje: string; estado: number } {
  try {
    f()
  } catch (e) {
    if (e instanceof ErrorApi) return { codigo: e.codigo, mensaje: e.message, estado: e.estado }
    throw e
  }
  throw new Error('no falló')
}
const malArmada = (estado: number) => ({ codigo: 'error_interno', mensaje: MENSAJE_GENERICO, estado })

describe('validadores', () => {
  const v = validadores()
  it('invalido: estado 200 de entrada, 0 si el cliente lo pide', () => {
    expect(error(() => v.entero('1'))).toEqual(malArmada(200))
    expect(error(() => validadores({ estado: 0 }).entero('1'))).toEqual(malArmada(0))
    expect(error(fallarRespuesta)).toEqual(malArmada(200))
  })
  it('objeto y lista', () => {
    expect(v.objeto({ a: 1 })).toEqual({ a: 1 })
    for (const x of [null, undefined, 1, 'a', []]) expect(() => v.objeto(x)).toThrow(ErrorApi)
    expect(v.lista([1])).toEqual([1])
    for (const x of [null, undefined, {}]) expect(() => v.lista(x)).toThrow(ErrorApi)
    const laxa = validadores({ listaNulaVacia: true })
    expect(laxa.lista(null)).toEqual([])
    expect(laxa.lista(undefined)).toEqual([])
    expect(() => laxa.lista({})).toThrow(ErrorApi)
  })
  it('entero: seguro; enteroDesde con mínimo; como `.map(entero)` no toma el índice de mínimo', () => {
    expect(v.entero(-3)).toBe(-3)
    for (const x of [1.5, Number.NaN, 2 ** 53, '1', null]) expect(() => v.entero(x)).toThrow(ErrorApi)
    expect([0, 0, 0].map(v.entero)).toEqual([0, 0, 0])
    expect(v.enteroDesde(0, 0)).toBe(0)
    expect(() => v.enteroDesde(-1, 0)).toThrow(ErrorApi)
  })
  it('texto: acepta el vacío salvo que el cliente no', () => {
    expect(v.texto('')).toBe('')
    expect(() => v.texto(null)).toThrow(ErrorApi)
    expect(() => validadores({ sinTextoVacio: true }).texto('')).toThrow(ErrorApi)
    expect(validadores({ sinTextoVacio: true }).textoONulo('')).toBe('')
  })
  it('booleano', () => {
    expect(v.booleano(false)).toBe(false)
    expect(() => v.booleano(0)).toThrow(ErrorApi)
  })
  it('…ONulo: el ausente rompe salvo que el cliente lo tome como nulo', () => {
    expect(v.enteroONulo(null)).toBeNull()
    expect(v.textoONulo(null)).toBeNull()
    expect(v.opcional(v.booleano)(null)).toBeNull()
    expect(() => v.enteroONulo(undefined)).toThrow(ErrorApi)
    expect(() => v.textoONulo(undefined)).toThrow(ErrorApi)
    const a = validadores({ ausenteEsNulo: true })
    expect(a.enteroONulo(undefined)).toBeNull()
    expect(a.textoONulo(undefined)).toBeNull()
    expect(a.textoONulo('x')).toBe('x')
    expect(() => a.enteroONulo('1')).toThrow(ErrorApi)
  })
})

describe('exigirId', () => {
  it('entero mayor a cero; si no, datos_invalidos sin salir a la red', () => {
    expect(() => exigirId(1)).not.toThrow()
    for (const n of [0, -1, 1.5, Number.NaN]) {
      expect(error(() => exigirId(n))).toEqual({ codigo: 'datos_invalidos', mensaje: 'Ese número no es válido.', estado: 0 })
    }
    expect(error(() => exigirId(0, 'Ese cliente no es válido.')).mensaje).toBe('Ese cliente no es válido.')
  })
})
