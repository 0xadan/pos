// RF-56, RN-29 (T-AND3-01): la foto rápida, sin pantalla.
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../../lib/api'
import { crearAnotaciones } from '../stores/anotaciones.svelte'
import { leToca, titulo, type Anotacion } from './anotaciones'
import type { Rol } from './apiCelular'
import { crearFotosCelular, falloDeFondo, recortar, rutaDeFoto, SE_CORTO_FONDO } from './fotoRapida'

const HORA = '2026-12-30T12:40:00.000Z'
const ADAN = { id: 1, nombre: 'Adán' }
const JPG = new Blob(['x'], { type: 'image/jpeg' })
const YERBA = { id: 7, nombre: 'Yerba' }

describe('el recorte es lo que se ve dentro del recuadro', () => {
  it('video más ancho que la pantalla: le sobra a los costados', () => {
    // Escala 1: se ven 400 de los 1600 de ancho, desde el 600.
    expect(recortar({ ancho: 1600, alto: 800 }, { ancho: 400, alto: 800 }, { x: 50, y: 250, lado: 300 })).toEqual({ x: 650, y: 250, lado: 300 })
  })
  it('video más alto que la pantalla, y al doble de tamaño', () => {
    // Escala 0,5: 1000 × 2000 se ve de 500 × 1000, y sobran 100 arriba y 100 abajo.
    expect(recortar({ ancho: 1000, alto: 2000 }, { ancho: 500, alto: 800 }, { x: 50, y: 200, lado: 400 })).toEqual({ x: 100, y: 600, lado: 800 })
  })
  it('nunca se sale del video', () => {
    expect(recortar({ ancho: 300, alto: 300 }, { ancho: 300, alto: 300 }, { x: -20, y: 40, lado: 400 })).toEqual({ x: 0, y: 0, lado: 300 })
  })
})

describe('por dónde sube', () => {
  const a = { clave: 'k-1', hora: HORA, quien: ADAN }
  it('la de un producto, con su clave, su hora y quién', () => {
    expect(rutaDeFoto({ ...a, tipo: 'FOTO', datos: { producto_id: 7 } })).toBe('/api/celular/productos/7/foto?clave=k-1&hora=2026-12-30T12%3A40%3A00.000Z&usuario=1')
    expect(rutaDeFoto({ ...a, quien: null, tipo: 'FOTO', datos: { producto_id: 7 } })).not.toContain('usuario')
  })
  it('la de una boleta sigue por la suya', () => expect(rutaDeFoto({ ...a, tipo: 'COMPRA_FOTO', datos: { pedido_id: 5 } })).toBe('/api/celular/compras/5/fotos'))
})

it('la sube solo el Dueño, y la ve cualquiera en «Datos en el celular»', () => {
  const foto: Anotacion = { clave: 'k', tipo: 'FOTO', hora: HORA, quien: ADAN, nombre: 'Yerba', datos: { producto_id: 7 } }
  expect((['DUENO', 'CAJERO', 'ENCARGADO'] as const).map((rol) => leToca(foto, { usuarioId: 1, rol }))).toEqual([true, false, false])
  expect(titulo(foto, null)).toBe('Foto de Yerba')
})

describe('guardar y quitar el fondo', () => {
  let disco: Map<string, Anotacion>
  let rol: Rol | null
  const subirFoto = vi.fn<(a: Anotacion) => Promise<void>>()
  const pedir = vi.fn()
  const traer = vi.fn()

  function armar() {
    let n = 0
    const cola = crearAnotaciones({
      api: { pedir },
      almacen: { leer: async () => [], guardar: async (a) => void disco.set(a.clave, a), sacar: async (cs) => cs.forEach((c) => disco.delete(c)) },
      nuevaClave: () => `k-${++n}`,
      autor: () => ADAN,
      sube: () => (rol === null ? null : { usuarioId: 1, rol }),
      subirFoto,
    })
    return { cola, fotos: crearFotosCelular({ api: { pedir, fetch: traer }, cola }) }
  }
  beforeEach(() => {
    disco = new Map()
    rol = 'DUENO'
    subirFoto.mockReset().mockResolvedValue(undefined)
    pedir.mockReset()
    traer.mockReset()
  })

  it('con conexión dice que está guardada recién cuando la PC contestó', async () => {
    const { fotos } = armar()
    subirFoto.mockImplementation(async (a) => expect(disco.get(a.clave)?.foto).toBe(JPG))
    expect(await fotos.guardar(YERBA, JPG)).toBe('guardada')
    expect(subirFoto).toHaveBeenCalledTimes(1)
    expect(disco.size).toBe(0)
  })

  it('sin conexión queda anotada, y dos del mismo producto suben en orden', async () => {
    const { cola, fotos } = armar()
    rol = null
    expect(await fotos.guardar(YERBA, JPG)).toBe('anotada')
    expect(fotos.porSubir(7)).toBe(true)
    await fotos.guardar(YERBA, new Blob(['y']))
    expect(subirFoto).not.toHaveBeenCalled()
    rol = 'DUENO'
    await cola.subir()
    expect(subirFoto.mock.calls.map(([a]) => a.clave)).toEqual(['k-1', 'k-2'])
    expect([disco.size, fotos.porSubir(7)]).toEqual([0, false])
  })

  it('si se corta la respuesta queda anotada y se repite con la misma clave (CP-114)', async () => {
    const { cola, fotos } = armar()
    subirFoto.mockRejectedValueOnce(new ErrorApi('sin_conexion', 'x', 0))
    expect(await fotos.guardar(YERBA, JPG)).toBe('anotada')
    await cola.subir()
    expect(subirFoto.mock.calls.map(([a]) => a.clave)).toEqual(['k-1', 'k-1'])
  })

  it('una que la PC rechaza se dice ahí mismo y no queda en la cola', async () => {
    const { cola, fotos } = armar()
    subirFoto.mockRejectedValueOnce(new ErrorApi('padre_inactivo', 'El producto está dado de baja.', 409))
    await expect(fotos.guardar(YERBA, JPG)).rejects.toThrow('El producto está dado de baja.')
    expect(cola.todas).toEqual([])
  })

  it.each([
    [new ErrorApi('sin_conexion', 'x', 0), SE_CORTO_FONDO],
    [new ErrorApi('tope_quitar_fondo', 'Llegaste al tope de fondos quitados de hoy. Probá mañana.', 429), 'Llegaste al tope de fondos quitados de hoy. Probá mañana. Queda la original.'],
    [new ErrorApi('ya_sin_fondo', 'Esta foto ya no tiene fondo.', 409), 'Esta foto ya no tiene fondo.'],
    [new ErrorApi('interno', 'Algo falló.', 500), 'No se pudo quitar el fondo. Queda la original.'],
    [new Error('otro'), 'No se pudo quitar el fondo. Queda la original.'],
  ])('si no se pudo quitar el fondo: %s', (e, texto) => expect(falloDeFondo(e)).toBe(texto))

  it('si no hay foto guardada no le pide nada a la IA', async () => {
    const { fotos } = armar()
    pedir.mockRejectedValue(new ErrorApi('sin_conexion', 'x', 0))
    await expect(fotos.quitarFondo(7)).rejects.toThrow()
    expect(pedir.mock.calls.map((c) => c[0])).toEqual(['GET'])
  })
})
