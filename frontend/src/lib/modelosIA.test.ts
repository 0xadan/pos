// T-NUE-156 (RF-82): la parte pura de elegir el modelo de la IA.
import { describe, expect, it } from 'vitest'
import { ErrorApi } from './api'
import { cambioModelos, campoConError, fallaDeLista, filtrarModelos } from './modelosIA'

const LISTA = [
  { id: 'gemini-3.5-flash', nombre: 'Gemini 3.5 Flash' },
  { id: 'gemini-3.5-pro', nombre: 'Gemini 3.5 Pro' },
]
const VIGENTES = { texto: 'gemini-3.5-flash', imagen: 'gemini-nano-banana-3' }
const error = (codigo: string, mensaje = 'x') => new ErrorApi(codigo, mensaje, 422)

describe('filtrarModelos', () => {
  it('sin nada escrito están todos; si no, los que coinciden por nombre o identificador', () => {
    expect(filtrarModelos(LISTA, '')).toHaveLength(2)
    expect(filtrarModelos(LISTA, ' PRO ').map((m) => m.id)).toEqual(['gemini-3.5-pro'])
    expect(filtrarModelos(LISTA, '3.5-fl').map((m) => m.id)).toEqual(['gemini-3.5-flash'])
    expect(filtrarModelos(LISTA, 'claude')).toEqual([])
  })
})

describe('cambioModelos', () => {
  it('solo manda lo que cambió, sin espacios', () => {
    expect(cambioModelos(VIGENTES, { ...VIGENTES, texto: ' gemini-3.5-pro ' })).toEqual({ modelo_texto: 'gemini-3.5-pro' })
    expect(cambioModelos(VIGENTES, { texto: 'a', imagen: 'b' })).toEqual({ modelo_texto: 'a', modelo_imagen: 'b' })
  })

  it('sin cambios o con un campo vacío no hay nada para guardar', () => {
    expect(cambioModelos(VIGENTES, VIGENTES)).toBeNull()
    expect(cambioModelos(VIGENTES, { ...VIGENTES, imagen: '  ' })).toBeNull()
  })
})

describe('fallaDeLista', () => {
  it.each([
    ['ia_sin_clave', 'Falta cargar la clave. Escribí el nombre.', 'candado', false],
    ['ia_no_disponible', 'Sin internet. Escribí el nombre.', 'sin-internet', true],
    ['sin_conexion', 'Sin internet. Escribí el nombre.', 'sin-internet', true],
    ['ia_clave_rechazada', 'No se pudo ver la lista. Escribí el nombre.', 'atencion', true],
    ['ia_respuesta_invalida', 'No se pudo ver la lista. Escribí el nombre.', 'atencion', true],
    ['ia_desactivada', 'No se pudo ver la lista. Escribí el nombre.', 'atencion', true],
  ])('%s', (codigo, texto, icono, reintentar) => {
    expect(fallaDeLista(error(codigo))).toEqual({ texto, icono, reintentar })
  })
})

describe('campoConError', () => {
  const dos = { modelo_texto: 'a', modelo_imagen: 'b' }
  it('marca el campo del modelo que falló', () => {
    expect(campoConError(error('modelo_no_existe', 'El modelo de imágenes no existe. No se cambió nada.'), dos)).toBe('imagen')
    expect(campoConError(error('modelo_no_sirve', 'Ese modelo de texto no sirve para el sistema.'), dos)).toBe('texto')
    expect(campoConError(error('modelo_invalido'), { modelo_imagen: 'b b' })).toBe('imagen')
    expect(campoConError(error('modelo_invalido'), dos)).toBe('ambos')
  })

  it('las otras fallas no marcan ninguno', () => {
    for (const codigo of ['ia_no_disponible', 'modelo_sin_cupo', 'modelo_ocupado', 'ia_respuesta_invalida']) {
      expect(campoConError(error(codigo), dos)).toBeNull()
    }
  })
})
