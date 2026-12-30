// RF-78 CP-106 CP-107 (T-AND2-03): las compras encargadas guardadas en el celular, con la cola de verdad.
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../../lib/api'
import type { Anotacion } from '../lib/anotaciones'
import type { Operador } from '../lib/apiCelular'
import { gastado, type Compra } from '../lib/compra'
import { crearAnotaciones } from './anotaciones.svelte'
import { crearCompras } from './compras.svelte'

const MARTA: Operador = { usuarioId: 2, nombre: 'Marta', rol: 'CAJERO', compras: true }
const LUCAS: Operador = { usuarioId: 3, nombre: 'Lucas', rol: 'CAJERO' }
const item = (id: number) => ({
  id, producto_id: id * 10, descripcion: `Producto ${id}`, tipo: 'NORMAL', rubro_nombre: 'Almacén', motivo: 'SE_ACABO', cantidad_milesimas: 24_000, unidades_por_bulto: 12, piezas: null, ultimo_costo_centavos: 241_000, respuesta: null,
})
const cruda = (id = 5) => ({
  pedido_id: id, proveedor_nombre: 'Maxiconsumo', comprador_id: 2, comprador_nombre: 'Marta', mandado_por: 'Adán', mandado_en: `2026-12-30T10:0${id}:00.000Z`, incluye_costos: true, tope_centavos: 25_000_000, efectivo_centavos: 0, consultar_desde_pb: 1000, fotos_subidas: 0, renglones: [item(1), item(2)],
})

let disco: Compra[]
let cola: Map<string, Anotacion>
let quien: Operador | null
let colaLlena: boolean
let n: number
let compras: unknown[]
let pedir: ReturnType<typeof vi.fn>
const subirFoto = vi.fn()

async function abrir() {
  const anotaciones = crearAnotaciones({
    api: { pedir } as never,
    almacen: {
      leer: async () => [...cola.values()],
      guardar: async (a) => {
        if (colaLlena) throw new Error('sin lugar')
        cola.set(a.clave, a)
      },
      sacar: async (cs) => cs.forEach((c) => cola.delete(c)),
    },
    nuevaClave: () => `k-${++n}`,
    autor: () => null,
    sube: () => quien,
    subirFoto,
    alDescartar: (a) => c.alDescartar(a),
  })
  const c = crearCompras({ api: { pedir } as never, almacen: { leer: async () => disco, guardar: async (l) => void (disco = [...l]) }, anotaciones })
  await c.abrir(anotaciones.abrir())
  return { c, anotaciones }
}
async function conCompra() {
  const x = await abrir()
  x.c.fijarOperador(MARTA)
  await x.c.actualizar()
  return x
}
const asentar = () => new Promise((r) => setTimeout(r, 0))
const llevado = { resultado: 'LLEVADO' as const, cantidad: 24_000, precioBulto: 2_950_000 }
const enviadas = () => pedir.mock.calls.filter((x) => x[0] === 'POST').flatMap((x) => x[2].anotaciones)

beforeEach(() => {
  disco = []
  cola = new Map()
  quien = MARTA
  colaLlena = false
  n = 0
  compras = [cruda()]
  subirFoto.mockReset().mockResolvedValue(undefined)
  pedir = vi.fn(async (m: string, _r: string, c?: { anotaciones: { clave: string }[] }) => (m === 'GET' ? { compras } : { resultados: c!.anotaciones.map((a) => ({ clave: a.clave, estado: 'APLICADA' })) }))
})

describe('sin conexión', () => {
  it('CP-106: responde, se cierra la app, sigue ahí y sube una sola vez', async () => {
    const { c } = await conCompra()
    quien = null
    await c.responder(5, c.ver(5)!.renglones[0], llevado)
    expect(gastado(c.ver(5)!)).toBe(5_900_000)
    await asentar()

    const otra = await abrir()
    expect(gastado(otra.c.lista[0])).toBe(5_900_000)
    quien = MARTA
    await otra.anotaciones.subir()
    await otra.anotaciones.subir()
    expect(enviadas()).toEqual([
      { clave: 'k-1', tipo: 'COMPRA_RESPUESTA', hora: expect.any(String), usuario_id: 2, pedido_id: 5, item_id: 1, resultado: 'LLEVADO', cantidad_milesimas: 24_000, unidades_por_bulto: 12, precio_bulto_centavos: 2_950_000 },
    ])
    // La bajada que venía en camino todavía no la trae.
    otra.c.fijarOperador(MARTA)
    await otra.c.actualizar()
    expect(gastado(otra.c.ver(5)!)).toBe(5_900_000)
  })
  it('si el celular no puede guardar, falla y no queda como respondido', async () => {
    const { c } = await conCompra()
    colaLlena = true
    await expect(c.responder(5, c.ver(5)!.renglones[0], llevado)).rejects.toMatchObject({ codigo: 'sin_lugar' })
    expect(c.ver(5)!.renglones[0].respuesta).toBeNull()
  })
  it('sin red queda lo que había', async () => {
    const { c } = await conCompra()
    pedir.mockRejectedValue(new ErrorApi('sin_conexion', '', 0))
    await c.actualizar()
    expect(c.lista).toHaveLength(1)
  })
})

describe('de quién es (CP-107)', () => {
  it('al entrar otra persona se borra del celular; lo respondido sigue en la cola y lo sube solo Marta', async () => {
    const { c, anotaciones } = await conCompra()
    await c.responder(5, c.ver(5)!.renglones[0], llevado)
    quien = LUCAS
    c.fijarOperador(LUCAS)
    await asentar()
    expect([c.lista, disco]).toEqual([[], []])
    await anotaciones.subir()
    expect(enviadas()).toEqual([])
    quien = MARTA
    c.fijarOperador(MARTA)
    await c.actualizar()
    expect(gastado(c.ver(5)!)).toBe(5_900_000)
  })
  it('sin el permiso no se pide nada', async () => {
    const { c } = await abrir()
    c.fijarOperador(LUCAS)
    await c.actualizar()
    expect(pedir).not.toHaveBeenCalled()
  })
  it('lo que se pidió para una persona no se guarda si ya entró otra', async () => {
    const { c } = await abrir()
    c.fijarOperador(MARTA)
    const p = c.actualizar()
    c.fijarOperador(LUCAS)
    await p
    expect(c.lista).toEqual([])
  })
  it('el bloqueo no la borra; salir, sí', async () => {
    const { c } = await conCompra()
    c.fijarOperador(null)
    await asentar()
    expect(c.lista).toHaveLength(1)
    c.salio()
    await asentar()
    expect([c.lista, disco]).toEqual([[], []])
  })
})

describe('leer lo guardado', () => {
  const guardada = async (): Promise<Compra[]> => {
    await conCompra()
    await asentar()
    pedir.mockReset().mockRejectedValue(new ErrorApi('sin_conexion', '', 0))
    return disco
  }
  const nueva = () => {
    let soltar = () => {}
    const c = crearCompras({
      api: { pedir } as never,
      almacen: { leer: () => new Promise((si) => (soltar = () => si(disco))), guardar: async (l) => void (disco = [...l]) },
      anotaciones: { anotar: async () => 'k', todas: [] },
    })
    return { c, soltar: () => soltar() }
  }

  it('abrir y salir enseguida no deja las compras guardadas', async () => {
    expect(await guardada()).toHaveLength(1)
    const { c, soltar } = nueva()
    const abierta = c.abrir(Promise.resolve())
    c.salio()
    soltar()
    await abierta
    await asentar()
    expect([c.lista, disco]).toEqual([[], []])
  })
  it('al salir se vacía lo guardado aunque no se haya podido leer', async () => {
    const guardar = vi.fn(async () => {})
    const c = crearCompras({ api: { pedir } as never, almacen: { leer: () => Promise.reject(new Error('rota')), guardar }, anotaciones: { anotar: async () => 'k', todas: [] } })
    await c.abrir(Promise.resolve())
    c.salio()
    await asentar()
    expect(guardar).toHaveBeenCalledWith([])
  })
  it.each(['antes', 'después'])('sin red aparece aunque se sepa quién está %s de empezar a leer', async (cuando) => {
    await guardada()
    const { c, soltar } = nueva()
    if (cuando === 'antes') c.fijarOperador(MARTA)
    const abierta = c.abrir(Promise.resolve())
    if (cuando === 'después') c.fijarOperador(MARTA)
    soltar()
    await abierta
    await asentar()
    expect(c.lista.map((x) => x.id)).toEqual([5])
  })
  it.each(['antes', 'después'])('y si es otra persona %s de empezar a leer, se borra', async (cuando) => {
    await guardada()
    const { c, soltar } = nueva()
    if (cuando === 'antes') c.fijarOperador(LUCAS)
    const abierta = c.abrir(Promise.resolve())
    if (cuando === 'después') c.fijarOperador(LUCAS)
    soltar()
    await abierta
    await asentar()
    expect([c.lista, disco]).toEqual([[], []])
  })
  it('una bajada en vuelo no vuelve a guardar después de salir', async () => {
    const { c } = await conCompra()
    let contestar = () => {}
    pedir.mockImplementationOnce(() => new Promise((si) => (contestar = () => si({ compras }))))
    const bajada = c.actualizar()
    await asentar()
    c.salio()
    await asentar()
    contestar()
    await bajada
    await asentar()
    expect([c.lista, disco]).toEqual([[], []])
  })
})

describe('cuándo se baja', () => {
  const bajadas = () => pedir.mock.calls.filter((x) => x[0] === 'GET').length
  it('no antes de `minimo` desde la anterior', async () => {
    const { c } = await conCompra()
    await c.actualizar(60_000)
    expect(bajadas()).toBe(1)
    await c.actualizar()
    expect(bajadas()).toBe(2)
  })
  it('con una en vuelo no sale otra', async () => {
    const { c } = await abrir()
    c.fijarOperador(MARTA)
    await Promise.all([c.actualizar(), c.actualizar()])
    expect(bajadas()).toBe(1)
  })
})

describe('terminar', () => {
  it('marca lo que falta, manda lo gastado y sale de la lista', async () => {
    const { c } = await conCompra()
    await c.responder(5, c.ver(5)!.renglones[0], llevado)
    await c.faltantesNoHabia(5)
    expect(c.ver(5)!.renglones.map((r) => r.respuesta?.resultado)).toEqual(['LLEVADO', 'NO_HABIA'])
    await c.terminar(5)
    expect(c.lista).toEqual([])
    expect([...cola.values()].at(-1)).toMatchObject({ tipo: 'COMPRA_TERMINADA', datos: { pedido_id: 5, gastado_centavos: 5_900_000 }, quien: { id: 2, nombre: 'Marta' } })
  })
  it('la más vieja va primero', async () => {
    compras = [cruda(7), cruda(5)]
    const { c } = await conCompra()
    expect(c.lista.map((x) => x.id)).toEqual([5, 7])
  })
})

describe('la foto de la boleta', () => {
  const foto = new Blob(['x'], { type: 'image/jpeg' })
  it('sube después de lo demás y se va de la cola', async () => {
    const { c, anotaciones } = await conCompra()
    await c.sacarFoto(5, foto)
    await c.terminar(5)
    subirFoto.mockImplementation(async () => expect(enviadas()).toHaveLength(1))
    await anotaciones.subir()
    expect(subirFoto).toHaveBeenCalledTimes(1)
    expect(subirFoto.mock.calls[0][0]).toMatchObject({ datos: { pedido_id: 5 }, foto })
    expect(cola.size).toBe(0)
  })
  it('si se corta o falla la PC, queda; si la rechaza, dice por qué y al descartarla no se cuenta más', async () => {
    const { c, anotaciones } = await conCompra()
    await c.sacarFoto(5, foto)
    for (const e of [new ErrorApi('sin_conexion', '', 0), new ErrorApi('error_interno', '', 500)]) {
      subirFoto.mockRejectedValueOnce(e)
      await anotaciones.subir()
      expect(anotaciones.porSubir).toHaveLength(1)
    }
    subirFoto.mockRejectedValueOnce(new ErrorApi('boleta_invalida', 'Eso no es una foto. Sacala de nuevo.', 400))
    await anotaciones.subir()
    expect(anotaciones.rechazadas[0].motivo).toBe('Eso no es una foto. Sacala de nuevo.')
    expect(c.ver(5)!.fotos).toBe(1)
    await anotaciones.descartar(anotaciones.rechazadas[0].clave)
    expect(c.ver(5)!.fotos).toBe(0)
  })
})
