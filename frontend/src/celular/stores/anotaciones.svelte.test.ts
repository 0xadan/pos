// RN-29, CP-114, CP-115 (T-AND2-05): la cola de lo que se anotó sin conexión.
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../../lib/api'
import type { Anotacion } from '../lib/anotaciones'
import type { Rol } from '../lib/apiCelular'
import { crearAnotaciones } from './anotaciones.svelte'

const HORA = '2026-12-30T12:40:00.000Z'
const MARTA = { id: 2, nombre: 'Marta' }
type Enviada = { clave: string; tipo: string; hora: string }

let disco: Map<string, Anotacion>
let rol: Rol | null
let yo: number
let pedir: ReturnType<typeof vi.fn>
let n: number
let discoLleno: boolean
const alCortar = vi.fn()

const abrir = async () => {
  const q = crearAnotaciones({
    api: { pedir } as never,
    almacen: {
      leer: async () => [...disco.values()],
      guardar: async (a) => {
        if (discoLleno) throw new Error('sin lugar')
        disco.set(a.clave, a)
      },
      sacar: async (cs) => cs.forEach((c) => disco.delete(c)),
    },
    nuevaClave: () => `k-${++n}`,
    autor: () => MARTA,
    sube: () => (rol === null ? null : { usuarioId: yo, rol }),
    alCortar,
    ahora: () => new Date(HORA),
  })
  await q.abrir()
  return q
}
const enviadas = (i: number): Enviada[] => pedir.mock.calls[i][2].anotaciones
const todas = (estado: string, motivo?: string) => async (_m: string, _r: string, c: { anotaciones: Enviada[] }) => ({ resultados: c.anotaciones.map((a) => ({ clave: a.clave, estado, motivo })) })
const etiqueta = (id = 7) => ({ tipo: 'ETIQUETA' as const, nombre: 'Yerba', datos: { producto_id: id } })
const corte = new ErrorApi('sin_conexion', 'x', 0)

beforeEach(() => {
  disco = new Map()
  rol = 'CAJERO'
  yo = 2
  n = 0
  discoLleno = false
  pedir = vi.fn(todas('APLICADA'))
  alCortar.mockClear()
})

describe('anotar', () => {
  it('la guarda en el celular con su clave, su hora y quién', async () => {
    rol = null
    const q = await abrir()
    expect(await q.anotar(etiqueta())).toBe('k-1')
    expect([...disco.values()]).toEqual([{ clave: 'k-1', tipo: 'ETIQUETA', hora: HORA, quien: MARTA, nombre: 'Yerba', datos: { producto_id: 7 } }])
    expect(q.porSubir).toHaveLength(1)
    expect([q.tiene('ETIQUETA', 7), q.tiene('FALTANTE', 7), q.tiene('ETIQUETA', 8)]).toEqual([true, false, false])
    await q.subir()
    expect(pedir).not.toHaveBeenCalled()
  })
  it('RF-18: vale el último nivel anotado, y deshacerlo vuelve al anterior', async () => {
    rol = null
    const q = await abrir()
    expect(q.nivelAnotado(7)).toBeNull()
    await q.anotar({ tipo: 'FALTANTE', nombre: 'Yerba', datos: { producto_id: 7 } })
    expect(q.nivelAnotado(7)).toBe('ACABADO')
    const clave = await q.anotar({ tipo: 'FALTANTE', nombre: 'Yerba', datos: { producto_id: 7, nivel: 'POCO' } })
    expect([q.nivelAnotado(7), q.nivelAnotado(8)]).toEqual(['POCO', null])
    await q.deshacer(clave)
    expect(q.nivelAnotado(7)).toBe('ACABADO')
  })
  it('una rechazada no cuenta como el nivel anotado', async () => {
    const q = await abrir()
    await q.anotar({ tipo: 'FALTANTE', nombre: 'Yerba', datos: { producto_id: 7, nivel: 'POCO' } })
    pedir.mockImplementation(todas('RECHAZADA'))
    await q.subir()
    expect([q.rechazadas.length, q.nivelAnotado(7)]).toEqual([1, null])
  })
  it('si el celular no la pudo guardar, falla y no dice que está', async () => {
    const q = await abrir()
    discoLleno = true
    await expect(q.anotar(etiqueta())).rejects.toThrow('No quedó anotado')
    expect(q.porSubir).toHaveLength(0)
  })
  it('se puede deshacer hasta que sale', async () => {
    const q = await abrir()
    expect(await q.deshacer(await q.anotar(etiqueta()))).toBe(true)
    expect(disco.size).toBe(0)
    pedir.mockRejectedValueOnce(corte)
    const clave = await q.anotar(etiqueta())
    await q.subir()
    // No se sabe si llegó.
    expect(await q.deshacer(clave)).toBe(false)
    expect(disco.size).toBe(1)
  })
})

describe('subir', () => {
  it('CP-114 si se pierde la respuesta, repite lo mismo con la misma clave, también al reabrir la app', async () => {
    const q = await abrir()
    await q.anotar(etiqueta())
    pedir.mockRejectedValueOnce(corte)
    await q.subir()
    expect(alCortar).toHaveBeenCalledOnce()
    expect(disco.size).toBe(1)
    pedir.mockImplementation(todas('REPETIDA'))
    const otra = await abrir()
    await otra.subir()
    expect(enviadas(1)).toEqual(enviadas(0))
    expect(enviadas(0)).toEqual([{ clave: 'k-1', tipo: 'ETIQUETA', hora: HORA, usuario_id: 2, producto_id: 7 }])
    expect(disco.size).toBe(0)
    expect(otra.porSubir).toHaveLength(0)
  })
  it('CP-115 una rechazada queda con su motivo, no se manda sola y se reintenta o descarta', async () => {
    const q = await abrir()
    await q.anotar(etiqueta())
    pedir.mockImplementation(todas('RECHAZADA', 'El producto está dado de baja.'))
    await q.subir()
    expect(q.rechazadas.map((a) => a.motivo)).toEqual(['El producto está dado de baja.'])
    expect(disco.get('k-1')?.motivo).toBe('El producto está dado de baja.')
    await q.subir()
    expect(pedir).toHaveBeenCalledTimes(1)
    await q.reintentar('k-1')
    expect(enviadas(1)).toEqual(enviadas(0))
    expect(q.rechazadas).toHaveLength(1)
    await q.descartar('k-1')
    expect([disco.size, q.rechazadas.length]).toEqual([0, 0])
  })
  it('descartar no saca una que todavía no se mandó', async () => {
    const q = await abrir()
    await q.descartar(await q.anotar(etiqueta()))
    expect(disco.size).toBe(1)
  })
  it('un error de la PC en una la deja para después; las otras salen', async () => {
    const q = await abrir()
    await q.anotar(etiqueta(1))
    await q.anotar(etiqueta(2))
    pedir.mockResolvedValueOnce({ resultados: [{ clave: 'k-1', estado: 'FALLO' }, { clave: 'k-2', estado: 'APLICADA' }] })
    await q.subir()
    expect([...disco.keys()]).toEqual(['k-1'])
    expect(q.porSubir).toHaveLength(1)
  })
  it('manda de a 50 y, si se corta en el medio, no repite lo que ya entró', async () => {
    const q = await abrir()
    for (let i = 0; i < 120; i++) await q.anotar(etiqueta(i))
    pedir.mockImplementationOnce(todas('APLICADA')).mockRejectedValueOnce(corte)
    await q.subir()
    expect(q.porSubir).toHaveLength(70)
    await q.subir()
    expect([0, 1, 2, 3].map((i) => enviadas(i).length)).toEqual([50, 50, 50, 20])
    expect(disco.size).toBe(0)
    expect(q.enviando).toBe(0)
  })
  it.each([
    ['CAJERO', ['NOTA', 'ETIQUETA']],
    ['ENCARGADO', ['ETIQUETA']],
    ['DUENO', ['COSTO_VISTO', 'NOTA', 'ETIQUETA']],
  ] as const)('RN-24 RN-30 con %s adentro suben %s', async (r, tipos) => {
    rol = r
    const q = await abrir()
    await q.anotar({ tipo: 'COSTO_VISTO', nombre: 'Aceite', datos: { producto_id: 7, proveedor_id: 3, unidades_por_pack: 12, precio_pack_centavos: 2_640_000 } })
    await q.anotar({ tipo: 'NOTA', nombre: 'Hola', datos: { texto: 'Hola' } })
    await q.anotar(etiqueta())
    await q.subir()
    expect(enviadas(0).map((a) => a.tipo)).toEqual(tipos)
    expect(q.porSubir).toHaveLength(3 - tipos.length)
  })
  it('lo que se anota mientras sube sale en el envío siguiente', async () => {
    const q = await abrir()
    await q.anotar(etiqueta(1))
    let soltar = () => {}
    pedir.mockImplementationOnce((_m, _r, c) => new Promise((si) => (soltar = () => si({ resultados: c.anotaciones.map((a: Enviada) => ({ clave: a.clave, estado: 'APLICADA' })) }))))
    const primera = q.subir()
    await vi.waitFor(() => expect(q.enviando).toBe(1))
    await q.anotar(etiqueta(2))
    const segunda = q.subir()
    soltar()
    await Promise.all([primera, segunda])
    expect(pedir.mock.calls.map((_, i) => enviadas(i).map((a) => a.clave))).toEqual([['k-1'], ['k-2']])
  })
  it.each([null, 'CAJERO'] as const)('si a mitad de camino pasa a %s, corta ahí', async (otro) => {
    rol = 'DUENO'
    const q = await abrir()
    for (let i = 0; i < 60; i++) await q.anotar(etiqueta(i))
    pedir.mockImplementationOnce(async (m, r, c) => {
      rol = otro
      return todas('APLICADA')(m, r, c)
    })
    await q.subir()
    expect(pedir).toHaveBeenCalledTimes(1)
    expect(q.porSubir).toHaveLength(10)
  })
  it('si cambia la persona en medio del envío, aunque tenga el mismo rol, no sigue con lo de la anterior', async () => {
    const q = await abrir()
    for (let i = 0; i < 60; i++) await q.anotar(etiqueta(i))
    pedir.mockImplementationOnce(async (m, r, c) => {
      yo = 4
      return todas('APLICADA')(m, r, c)
    })
    await q.subir()
    expect(pedir).toHaveBeenCalledTimes(1)
    expect(q.porSubir).toHaveLength(10)
  })
  it('una foto que recibe 401 queda en la cola, sin rechazo', async () => {
    const q = crearAnotaciones({
      api: { pedir } as never,
      almacen: { leer: async () => [], guardar: async (a) => void disco.set(a.clave, a), sacar: async (cs) => cs.forEach((c) => disco.delete(c)) },
      nuevaClave: () => 'f-1',
      autor: () => MARTA,
      sube: () => ({ usuarioId: 2, rol: 'CAJERO' }),
      subirFoto: async () => {
        throw new ErrorApi('sin_operador', 'Poné tu PIN.', 401)
      },
    })
    await q.anotar({ tipo: 'COMPRA_FOTO', nombre: 'Maxiconsumo', datos: { pedido_id: 5 }, foto: new Blob(['x']) })
    await q.subir()
    expect([q.porSubir.length, q.rechazadas.length, disco.size]).toEqual([1, 0, 1])
  })
  const conFotos = (subirFoto: (a: Anotacion) => Promise<void>) =>
    crearAnotaciones({
      api: { pedir } as never,
      almacen: { leer: async () => [], guardar: async (a) => void disco.set(a.clave, a), sacar: async (cs) => cs.forEach((c) => disco.delete(c)) },
      nuevaClave: () => `f-${++n}`,
      autor: () => MARTA,
      sube: () => ({ usuarioId: 1, rol: 'DUENO' }),
      subirFoto,
    })
  const fotoDe = (id: number) => ({ tipo: 'FOTO' as const, nombre: 'Yerba', datos: { producto_id: id }, foto: new Blob(['x']) })
  it('con la llave vencida (403 sin_operador) la foto espera el PIN: no se rechaza', async () => {
    const q = conFotos(async () => {
      throw new ErrorApi('sin_operador', 'Poné tu PIN.', 403)
    })
    await q.anotar(fotoDe(7))
    await q.subir()
    expect([q.porSubir.length, q.rechazadas.length, disco.size]).toEqual([1, 0, 1])
  })
  it('si falla la primera foto de un producto, la segunda la espera: la última sacada es la que queda', async () => {
    const entraron: string[] = []
    let falla = true
    const q = conFotos(async (a) => {
      if (a.datos.producto_id === 7 && falla) {
        falla = false
        throw new ErrorApi('foto_no_guardada', 'x', 500)
      }
      entraron.push(a.clave)
    })
    const [vieja, nueva, otra] = [await q.anotar(fotoDe(7)), await q.anotar(fotoDe(7)), await q.anotar(fotoDe(8))]
    await q.subir()
    expect(entraron).toEqual([otra])
    await q.subir()
    expect(entraron).toEqual([otra, vieja, nueva])
  })
  it('una que se deshace mientras salen las primeras 50 no se manda', async () => {
    const q = await abrir()
    for (let i = 0; i < 51; i++) await q.anotar(etiqueta(i))
    pedir.mockImplementationOnce(async (m, r, c) => {
      expect(await q.deshacer('k-51')).toBe(true)
      return todas('APLICADA')(m, r, c)
    })
    await q.subir()
    expect(pedir).toHaveBeenCalledTimes(1)
    expect(disco.size).toBe(0)
  })
  it('al abrir la app espera a leer lo guardado, y no pisa lo que se anotó mientras tanto', async () => {
    const vieja: Anotacion = { clave: 'v-1', tipo: 'ETIQUETA', hora: HORA, quien: MARTA, nombre: 'Yerba', datos: { producto_id: 1 } }
    let soltar = () => {}
    const q = crearAnotaciones({
      api: { pedir } as never,
      almacen: { leer: () => new Promise((si) => (soltar = () => si([vieja]))), guardar: async () => {}, sacar: async () => {} },
      nuevaClave: () => 'n-1',
      autor: () => MARTA,
      sube: () => (rol === null ? null : { usuarioId: yo, rol }),
    })
    void q.abrir()
    await q.anotar(etiqueta(2))
    const subida = q.subir()
    soltar()
    await subida
    expect(enviadas(0).map((a) => a.clave)).toEqual(['v-1', 'n-1'])
  })
})
