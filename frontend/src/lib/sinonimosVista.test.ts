// RF-87, T-PC5-11: lógica de la pantalla de sinónimos (de tabla).
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from './api'
import type { ClienteSinonimos } from './sinonimosApi'
import { BORRADOR_VACIO, armarCuerpo, enviarAlta, errorDelServidor, normalizar, sentido, validarBorrador, type BorradorSinonimo } from './sinonimosVista'

const b = (p: Partial<BorradorSinonimo>): BorradorSinonimo => ({ ...BORRADOR_VACIO, ...p })

describe('normalizar (igual que NormalizarTexto del backend)', () => {
  it.each([
    ['Cloro', 'cloro'],
    ['  MAÍZ  ', 'maiz'],
    ['Ñoquis', 'noquis'],
    ['pingüino', 'pinguino'],
    ['agua   con\tgas', 'agua con gas'],
    ['a-1.5', 'a-1.5'],
    ['', ''],
    ['   ', ''],
  ])('%j → %j', (e, s) => expect(normalizar(e)).toBe(s))
})

describe('validarBorrador (textos del backend)', () => {
  const larga = 'a'.repeat(51)
  it.each([
    ['término vacío', b({ termino: '  ', equivalente: 'x' }), { campo: 'termino', mensaje: 'Falta la palabra.' }],
    ['término con espacio', b({ termino: 'agua lavandina', equivalente: 'x' }), { campo: 'termino', mensaje: 'Va una sola palabra.' }],
    ['término largo', b({ termino: larga, equivalente: 'x' }), { campo: 'termino', mensaje: 'Es muy larga la palabra de la palabra (hasta 50 letras).' }],
    ['equivalente vacío', b({ termino: 'cloro' }), { campo: 'equivalente', mensaje: 'Falta la palabra equivalente.' }],
    ['equivalente con espacio', b({ termino: 'cloro', equivalente: 'agua lavandina' }), { campo: 'equivalente', mensaje: 'Va una sola palabra.' }],
    ['equivalente largo', b({ termino: 'cloro', equivalente: larga }), { campo: 'equivalente', mensaje: 'Es muy larga la palabra de la palabra equivalente (hasta 50 letras).' }],
    ['iguales (normalizadas)', b({ termino: 'Maíz', equivalente: 'maiz' }), { campo: 'equivalente', mensaje: 'La palabra y su equivalente son la misma.' }],
    ['categoría sin elegir', b({ tipo: 'CATEGORIA', termino: 'fiambre' }), { campo: 'categoria', mensaje: 'Elegí la categoría.' }],
    ['categoría: término con espacio', b({ tipo: 'CATEGORIA', termino: 'a b', categoriaId: '2' }), { campo: 'termino', mensaje: 'Va una sola palabra.' }],
  ])('%s', (_n, borrador, esperado) => expect(validarBorrador(borrador)).toEqual(esperado))

  it('50 letras justas y borradores válidos pasan', () => {
    expect(validarBorrador(b({ termino: 'a'.repeat(50), equivalente: 'x' }))).toBeNull()
    expect(validarBorrador(b({ termino: 'cloro', equivalente: 'lavandina' }))).toBeNull()
    expect(validarBorrador(b({ tipo: 'CATEGORIA', termino: 'fiambre', categoriaId: '4' }))).toBeNull()
  })
})

describe('armarCuerpo', () => {
  it('PALABRA: normalizado, sin categoría', () => {
    expect(armarCuerpo(b({ termino: ' Cloro ', equivalente: 'Lavandina', ambosSentidos: false }))).toEqual({ termino: 'cloro', tipo: 'PALABRA', equivalente: 'lavandina', categoria_id: null, ambos_sentidos: false })
    expect(armarCuerpo(b({ termino: 'a', equivalente: 'b' })).ambos_sentidos).toBe(true)
  })
  it('CATEGORIA: sin equivalente y siempre un sentido', () => {
    expect(armarCuerpo(b({ tipo: 'CATEGORIA', termino: 'Fiambre', categoriaId: '4', equivalente: 'resto', ambosSentidos: true }))).toEqual({ termino: 'fiambre', tipo: 'CATEGORIA', equivalente: null, categoria_id: 4, ambos_sentidos: false })
  })
})

describe('sentido', () => {
  it('↔ y →, con nombre accesible', () => {
    expect(sentido(true)).toEqual({ simbolo: '↔', nombre: 'en los dos sentidos' })
    expect(sentido(false)).toEqual({ simbolo: '→', nombre: 'en un solo sentido' })
  })
})

describe('errorDelServidor: a qué campo va', () => {
  it.each([
    ['padre_inactivo', 'Esa categoría está dada de baja.', 'categoria'],
    ['no_existe', 'Esa categoría ya no existe.', 'categoria'],
    ['sinonimo_repetido', 'Ese sinónimo ya está cargado.', null],
    ['datos_invalidos', 'Va una sola palabra.', null],
  ])('%s', (codigo, mensaje, campo) => expect(errorDelServidor(new ErrorApi(codigo, mensaje, 400))).toEqual({ campo, mensaje }))
  it('sin conexión y errores raros', () => {
    expect(errorDelServidor(new ErrorApi('sin_conexion', 'x', 0)).mensaje).toBe('Sin conexión con el sistema.')
    expect(errorDelServidor(new Error('x'))).toEqual({ campo: null, mensaje: 'Algo falló. Probá de nuevo.' })
  })
})

describe('enviarAlta con API falsa', () => {
  const falsa = (crear: ClienteSinonimos['crear']): ClienteSinonimos => ({ listar: vi.fn(), crear, activar: vi.fn(), desactivar: vi.fn(), quitar: vi.fn() })
  it('local inválido no llama a la API', async () => {
    const crear = vi.fn()
    expect(await enviarAlta(falsa(crear), b({ termino: 'a b', equivalente: 'x' }))).toEqual({ ok: false, error: { campo: 'termino', mensaje: 'Va una sola palabra.' } })
    expect(crear).not.toHaveBeenCalled()
  })
  it('alta buena manda el cuerpo', async () => {
    const crear = vi.fn().mockResolvedValue({})
    expect(await enviarAlta(falsa(crear), b({ termino: 'Cloro', equivalente: 'lavandina' }))).toEqual({ ok: true })
    expect(crear).toHaveBeenCalledWith({ termino: 'cloro', tipo: 'PALABRA', equivalente: 'lavandina', categoria_id: null, ambos_sentidos: true })
  })
  it('409 de categoría dada de baja → campo categoría', async () => {
    const crear = vi.fn().mockRejectedValue(new ErrorApi('padre_inactivo', 'Esa categoría está dada de baja.', 409))
    expect(await enviarAlta(falsa(crear), b({ tipo: 'CATEGORIA', termino: 'f', categoriaId: '3' }))).toEqual({ ok: false, error: { campo: 'categoria', mensaje: 'Esa categoría está dada de baja.' } })
  })
  it('repetido → sin campo', async () => {
    const crear = vi.fn().mockRejectedValue(new ErrorApi('sinonimo_repetido', 'Ese sinónimo ya está cargado.', 409))
    expect(await enviarAlta(falsa(crear), b({ termino: 'a', equivalente: 'b' }))).toEqual({ ok: false, error: { campo: null, mensaje: 'Ese sinónimo ya está cargado.' } })
  })
})
