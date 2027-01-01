// T-AND2-01, RF-24 RF-95 RN-28 CP-105: las reglas de la copia, con un almacén de memoria y la API falsa.
import { describe, expect, it } from 'vitest'
import { ErrorApi } from '../../lib/api'
import type { ApiCelular } from '../lib/apiCelular'
import { ENTERA_CADA_MS, type AlmacenCopia, type Cambio, type CatalogoBajado, type Copia, type ProductoCopia } from '../lib/copia'
import { crearCopia } from './copia.svelte'

const CATALOGO = '/api/celular/copia/catalogo'
const producto = (id: number, precio: number, costo?: number): ProductoCopia => ({
  id,
  nombre: `Producto ${id}`,
  marca: null,
  tipo: 'NORMAL',
  categoria_id: 1,
  codigo_generico: null,
  plu: null,
  precio_centavos: precio,
  codigos: [],
  ...(costo === undefined ? {} : { costo_centavos: costo }),
})
const bajado = (productos: ProductoCopia[], extra: Partial<CatalogoBajado> = {}): CatalogoBajado => ({
  cursor: 'c1',
  completa: true,
  productos,
  borrados: [],
  rubros: [],
  categorias: [],
  proveedores: [],
  control: { productos: productos.length, codigos: 0, suma_precios_centavos: productos.reduce((s, p) => s + (p.precio_centavos ?? 0), 0) },
  ...extra,
})

function memoria() {
  const m = { copia: null as Copia | null, falla: false, borrados: 0, escrituras: 0 }
  const almacen: AlmacenCopia = {
    leer: async () => m.copia,
    escribir: async (c: Cambio) => {
      if (m.falla) throw new Error('QuotaExceededError')
      m.escrituras++
      const productos = new Map(c.vaciar ? [] : m.copia?.productos)
      for (const id of c.sacar) productos.delete(id)
      for (const p of c.poner) productos.set(p.id, p)
      m.copia = { meta: c.meta, partes: c.partes, productos }
    },
    borrar: async () => {
      m.borrados++
      m.copia = null
    },
  }
  return { m, almacen }
}

function armar(op: { m?: ReturnType<typeof memoria>; ahora?: () => Date } = {}) {
  const { m, almacen } = op.m ?? memoria()
  const pedidos: string[] = []
  const contesta = new Map<string, () => unknown>([
    [CATALOGO, () => bajado([producto(1, 100, 60), producto(2, 200, 90)])],
    ['/api/celular/copia/ofertas', () => ({ ofertas: [] })],
    ['/api/celular/copia/cuentas', () => ({ cuentas: [] })],
    ['/api/celular/personas', () => ({ personas: [{ id: 1, nombre: 'Adán', rol: 'DUENO' }, { id: 2, nombre: 'Marta', rol: 'CAJERO' }, { id: 3, nombre: 'Raúl', rol: 'ENCARGADO' }] })],
    ['/api/celular/caja', () => ({ turno_abierto: true, fiado_habilitado: false, controlar_lotes: true, agrupar_escaneos: true, balanza: null })],
    ['/api/celular/copia/clientes', () => ({ clientes: [{ id: 3, nombre: 'Marta', queda_centavos: null }] })],
  ])
  const pedir = async (_m: string, ruta: string) => {
    pedidos.push(ruta)
    const f = contesta.get(ruta)
    if (!f) throw new Error(`no previsto: ${ruta}`)
    return f()
  }
  const copia = crearCopia({ api: { pedir } as unknown as Pick<ApiCelular, 'pedir'>, almacen, ahora: op.ahora ?? (() => new Date(5000)) })
  return { copia, m, pedidos, contesta }
}

async function delDueno() {
  const a = armar()
  await a.copia.abrir(false)
  a.copia.entro('DUENO')
  await a.copia.actualizar()
  return a
}

describe('actualizar', () => {
  it('la primera es entera; la siguiente pide desde el cursor y aplica la baja (Acepta)', async () => {
    const { copia, pedidos, contesta, m } = await delDueno()
    expect(copia.productos).toBe(2)
    contesta.set(`${CATALOGO}?desde=c1`, () => bajado([], { completa: false, borrados: [2], cursor: 'c2', control: { productos: 1, codigos: 0, suma_precios_centavos: 100 } }))
    await copia.actualizar()
    expect(pedidos.filter((p) => p.startsWith(CATALOGO))).toEqual([CATALOGO, `${CATALOGO}?desde=c1`])
    expect(copia.ficha(2)).toBeNull()
    expect([...m.copia!.productos.keys()]).toEqual([1])
    expect(copia.cuando).toEqual(new Date(5000))
  })
  it('si el control no da, baja todo de nuevo', async () => {
    const { copia, pedidos, contesta } = await delDueno()
    contesta.set(`${CATALOGO}?desde=c1`, () => bajado([], { completa: false, control: { productos: 2, codigos: 0, suma_precios_centavos: 350 } }))
    contesta.set(CATALOGO, () => bajado([producto(1, 100), producto(2, 250)], { cursor: 'c3' }))
    await copia.actualizar()
    expect(pedidos.at(-1)).toBe(CATALOGO)
    expect(copia.ficha(2)?.precio).toBe(250)
  })
  it('una entera saca del celular lo que ya no existe', async () => {
    const { copia, contesta, m } = await delDueno()
    contesta.set(`${CATALOGO}?desde=c1`, () => bajado([], { completa: false, control: { productos: 1, codigos: 0, suma_precios_centavos: 100 } }))
    contesta.set(CATALOGO, () => bajado([producto(1, 100)]))
    await copia.actualizar()
    expect([...m.copia!.productos.keys()]).toEqual([1])
  })
  it('una vez por día baja todo: el control no ve un nombre o un costo viejo', async () => {
    const reloj = { hora: 5000 }
    const { copia, pedidos, contesta } = armar({ ahora: () => new Date(reloj.hora) })
    contesta.set(`${CATALOGO}?desde=c1`, () => bajado([], { completa: false, control: { productos: 2, codigos: 0, suma_precios_centavos: 300 } }))
    copia.entro('DUENO')
    await copia.actualizar()
    reloj.hora += ENTERA_CADA_MS - 1
    await copia.actualizar()
    reloj.hora += 1
    await copia.actualizar()
    expect(pedidos.filter((p) => p.startsWith(CATALOGO))).toEqual([CATALOGO, `${CATALOGO}?desde=c1`, CATALOGO])
  })
  it('si falla una parte queda la anterior entera y se dice, también si se cortó', async () => {
    const { copia, contesta, m } = await delDueno()
    const antes = m.copia
    contesta.set(`${CATALOGO}?desde=c1`, () => bajado([producto(1, 999)], { completa: false }))
    for (const codigo of ['sin_conexion', 'error_interno']) {
      contesta.set('/api/celular/copia/ofertas', () => {
        throw new ErrorApi(codigo, 'x', 0)
      })
      await copia.actualizar()
      expect(copia.fallo).toBe('error')
    }
    expect(m.copia).toBe(antes)
    expect(copia.ficha(1)?.precio).toBe(100)
    expect(copia.actualizando).toBe(false)
  })
  it('dos a la vez son una', async () => {
    const { copia, pedidos } = armar()
    copia.entro('CAJERO')
    await Promise.all([copia.actualizar(), copia.actualizar()])
    expect(pedidos.filter((p) => p === CATALOGO)).toHaveLength(1)
  })
  it('sin nadie adentro no pide nada; el Encargado no pide cuentas ni clientes', async () => {
    const { copia, pedidos } = armar()
    await copia.actualizar()
    expect(pedidos).toEqual([])
    copia.entro('ENCARGADO')
    await copia.actualizar()
    expect(pedidos).toEqual([CATALOGO, '/api/celular/copia/ofertas'])
  })
  it('sin lugar para guardar lo dice, sigue con lo bajado y la próxima baja todo', async () => {
    const { copia, m, pedidos } = armar()
    m.falla = true
    copia.entro('CAJERO')
    await copia.actualizar()
    expect(copia.fallo).toBe('sin_lugar')
    expect(copia.ficha(1)?.precio).toBe(100)
    m.falla = false
    await copia.actualizar()
    expect(pedidos.filter((p) => p.startsWith(CATALOGO))).toEqual([CATALOGO, CATALOGO])
    expect(copia.fallo).toBeNull()
    expect(m.copia?.productos.size).toBe(2)
  })
})

describe('de quién es (RF-95, CP-105)', () => {
  const costoGuardado = (m: { copia: Copia | null }) => [...m.copia!.productos.values()].some((p) => 'costo_centavos' in p)

  it('el Dueño ve el costo; al entrar un Cajero se borra del celular aunque no haya conexión', async () => {
    const { copia, m } = await delDueno()
    expect(copia.ficha(1)?.costo).toBe(60)
    copia.entro('CAJERO')
    expect(copia.ficha(1)?.costo).toBeNull()
    await copia.abrir(false)
    expect(costoGuardado(m)).toBe(false)
    expect(copia.productos).toBe(2)
  })
  it('RN-30: la calculadora sin conexión, solo con la copia del Dueño', async () => {
    const { copia } = await delDueno()
    expect(copia.conCostos).toBe(true)
    for (const rol of ['ENCARGADO', 'CAJERO'] as const) {
      const otra = armar().copia
      expect(otra.conCostos).toBe(false)
      otra.entro(rol)
      await otra.actualizar()
      expect(otra.hay).toBe(true)
      expect(otra.conCostos).toBe(false)
    }
    copia.salio()
    expect(copia.conCostos).toBe(false)
  })
  it('al salir el Dueño, igual', async () => {
    const { copia, m } = await delDueno()
    copia.salio()
    expect(copia.ficha(1)?.costo).toBeNull()
    await copia.abrir(false)
    expect(costoGuardado(m)).toBe(false)
  })
  it('al abrir la app sin conexión: con el Dueño como último se ve; si no, se limpia', async () => {
    const antes = await delDueno()
    const { m, almacen } = memoria()
    m.copia = antes.m.copia
    const deNuevo = armar({ m: { m, almacen } })
    await deNuevo.copia.abrir(true)
    expect(deNuevo.copia.ficha(1)?.costo).toBe(60)
    const otra = armar({ m: { m, almacen } })
    await otra.copia.abrir(false)
    expect(otra.copia.ficha(1)?.costo).toBeNull()
    expect(costoGuardado(m)).toBe(false)
  })
  it('lo que pidió el Dueño no se guarda si mientras tanto entró un Cajero', async () => {
    const { copia, m, contesta } = armar()
    let contestar!: (c: CatalogoBajado) => void
    contesta.set(CATALOGO, () => new Promise((si) => (contestar = si)))
    copia.entro('DUENO')
    const pedido = copia.actualizar()
    await new Promise((r) => setTimeout(r))
    copia.entro('CAJERO')
    contestar(bajado([producto(1, 100, 60)]))
    await pedido
    expect(m.copia).toBeNull()
    expect(copia.hay).toBe(false)
  })
  it.each(['salio', 'borrar'] as const)('lo que pidió el Dueño no se guarda si mientras tanto pasó «%s»', async (que) => {
    const { copia, m, contesta, pedidos } = armar()
    let contestar!: (c: CatalogoBajado) => void
    contesta.set(CATALOGO, () => new Promise((si) => (contestar = si)))
    copia.entro('DUENO')
    const pedido = copia.actualizar()
    await new Promise((r) => setTimeout(r))
    void copia[que]()
    contestar(bajado([producto(1, 100, 60)]))
    await pedido
    expect(m.copia).toBeNull()
    expect(copia.hay).toBe(false)
    const antes = pedidos.length
    await copia.actualizar()
    expect(pedidos).toHaveLength(antes)
  })
  it('el que entra no espera la bajada del que salió', async () => {
    const { copia, contesta } = armar()
    let cortar!: (e: Error) => void
    contesta.set(CATALOGO, () => new Promise((_, no) => (cortar = no)))
    copia.entro('DUENO')
    const vieja = copia.actualizar()
    await new Promise((r) => setTimeout(r))
    copia.entro('CAJERO')
    let contestar!: (c: CatalogoBajado) => void
    contesta.set(CATALOGO, () => new Promise((si) => (contestar = si)))
    const nueva = copia.actualizar()
    cortar(new Error('se cortó'))
    await vieja
    expect(copia.actualizando).toBe(true)
    expect(copia.fallo).toBeNull()
    await new Promise((r) => setTimeout(r))
    contestar(bajado([producto(1, 100)]))
    await nueva
    expect(copia.productos).toBe(1)
    expect(copia.actualizando).toBe(false)
  })
  it('sale el Dueño y entra un Cajero: se limpia una sola vez y queda sin costos', async () => {
    const { copia, m } = await delDueno()
    const antes = m.escrituras
    copia.salio()
    copia.entro('CAJERO')
    await copia.actualizar()
    expect(m.escrituras - antes).toBe(2) // la limpieza y la copia del Cajero
  })
  it('si no se pueden sacar los costos, se borra la copia', async () => {
    const { copia, m } = await delDueno()
    m.falla = true
    copia.entro('CAJERO')
    await copia.actualizar()
    expect(m.borrados).toBe(1)
    expect(m.copia).toBeNull()
  })
  it('la baja borra todo (RN-28)', async () => {
    const { copia, m } = await delDueno()
    await copia.borrar()
    expect(m.copia).toBeNull()
    expect(copia.hay).toBe(false)
    expect(copia.listar('')).toEqual([])
  })

  it('RF-95: guarda quién puede vender (sin el Encargado) y cómo vende la caja', async () => {
    const { copia, m } = armar()
    copia.entro('CAJERO')
    await copia.actualizar()
    expect(m.copia?.partes.vendedores).toEqual([
      { id: 1, nombre: 'Adán', rol: 'DUENO' },
      { id: 2, nombre: 'Marta', rol: 'CAJERO' },
    ])
    expect(m.copia?.partes.comoVende).toEqual({ fiado: false, controlarLotes: true, agrupar: true, balanza: null })
    expect(copia.datos).not.toBeNull()
  })
})

// RF-95 RN-31 T-NUE-158.
describe('las ofertas que sin sistema no se aplican', () => {
  it('se guardan en la copia aparte de las que sí', async () => {
    const { copia, contesta, m } = armar()
    const no = { id: 7, titulo: 'Escalera', vigencia_desde: '2026-12-01T03:00:00.000Z', vigencia_hasta: '2027-01-06T02:59:59.999Z', dias_semana: [] }
    contesta.set('/api/celular/copia/ofertas', () => ({ ofertas: [], no_aplican: [no] }))
    copia.entro('CAJERO')
    await copia.actualizar()
    expect(m.copia?.partes.no_aplican).toEqual([no])
    expect(m.copia?.partes.ofertas).toEqual([])
  })
})
