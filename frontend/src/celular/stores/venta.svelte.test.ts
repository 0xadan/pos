// RF-23 @AND-1: lo que toca plata en la venta del celular (un solo cobro, «cargar a mano», varias transferencias).
import { afterEach, describe, expect, it } from 'vitest'
import { crearApiCelular } from '../lib/apiCelular'
import { crearVentaPendiente } from '../lib/ventaPendiente'
import { CANCELADA_PC, crearVenta, NO_SE_PUDO_CANCELAR } from './venta.svelte'

const json = (estado: number, cuerpo: unknown) => new Response(JSON.stringify(cuerpo), { status: estado })
const error = (estado: number, codigo: string) => json(estado, { error: { codigo, mensaje: codigo } })

const TOTAL = 300_000
const ventaJSON = (estado = 'EnCurso') => ({
  id: 41,
  numero_ticket: 7,
  turno_id: 1,
  estado,
  fecha_hora: '2026-12-29T10:00:00Z',
  total_bruto_centavos: TOTAL,
  ajustes_centavos: 0,
  total_final_centavos: TOTAL,
  unidades: 1,
  ultimo_item_id: 1,
  items: [
    { id: 1, producto_id: 3, tipo: 'PRODUCTO', descripcion: 'Yerba', cantidad_milesimas: 1000, unidades_por_pack: 1, precio_unitario_centavos: TOTAL, importe_centavos: TOTAL },
  ],
})
const cobroJSON = (candidatas: number[] = []) => ({
  venta_id: 41,
  numero: 1,
  estado: 'EsperandoPago',
  medio: 'TRANSFERENCIA',
  cuenta_cobro_id: 2,
  monto_centavos: TOTAL,
  vence_en: '2026-12-29T10:30:00Z',
  candidatas: candidatas.map((id) => ({ id, monto_centavos: TOTAL, creado: '2026-12-29T10:01:00Z' })),
})
const estado = (e: string) =>
  json(200, { venta_id: 41, numero_ticket: 7, estado: e, total_centavos: TOTAL, vuelto_centavos: 0, medio: 'TRANSFERENCIA' })

type Manejo = (cuerpo: Record<string, unknown> | undefined) => Response | 'sin_red'

const abiertas: Array<ReturnType<typeof crearVenta>> = []
afterEach(() => abiertas.splice(0).forEach((v) => v.reiniciar()))

function armar(rutas: Record<string, Manejo>) {
  const pedidos: Array<{ ruta: string; cuerpo: Record<string, unknown> | undefined }> = []
  const datos = new Map<string, string>()
  const base: Record<string, Manejo> = {
    'GET /api/celular/caja': () => json(200, { turno_abierto: true }),
    'GET /api/celular/cuentas-cobro': () => json(200, [{ id: 2, nombre: 'MP', admite_transferencia: true, busca_transferencia: true }]),
    'GET /api/caja/ticket': () => json(200, { venta: ventaJSON() }),
  }
  const api = crearApiCelular({
    alNoVinculado: () => {},
    fetch: (async (url: RequestInfo | URL, init?: RequestInit) => {
      const ruta = `${init?.method ?? 'GET'} ${String(url)}`
      const cuerpo = init?.body === undefined ? undefined : JSON.parse(String(init.body))
      pedidos.push({ ruta, cuerpo })
      const manejo = rutas[ruta] ?? base[ruta]
      if (!manejo) throw new Error('ruta sin armar: ' + ruta)
      const r = manejo(cuerpo)
      if (r === 'sin_red') throw new TypeError('sin red')
      return r
    }) as typeof fetch,
  })
  const pendiente = crearVentaPendiente({
    api,
    almacen: { getItem: (k) => datos.get(k) ?? null, setItem: (k, v) => void datos.set(k, v), removeItem: (k) => void datos.delete(k) },
  })
  const v = crearVenta({ api, pendiente })
  abiertas.push(v)
  return { v, pedidos, datos, cobrados: () => pedidos.filter((p) => p.ruta === 'POST /api/caja/ticket/cobrar') }
}

const INICIAR = 'POST /api/caja/ticket/cobro-transferencia'
const CANCELAR = 'POST /api/caja/ticket/cobro-qr/cancelar'
const VER = 'GET /api/caja/ticket/cobro-qr'
const COBRAR = 'POST /api/caja/ticket/cobrar'
const ESTADO = 'GET /api/celular/ventas/41'

async function esperando(rutas: Record<string, Manejo>, candidatas: number[] = []) {
  const t = armar({ [INICIAR]: () => json(200, { cobro: cobroJSON(candidatas) }), [VER]: () => json(200, { cobro: cobroJSON(candidatas) }), ...rutas })
  await t.v.entrar()
  t.v.medio = 'TRANSFERENCIA'
  await t.v.cobrar({ cuentaId: 2 })
  expect(t.v.fase).toBe('espera')
  return t
}

describe('cargar a mano', () => {
  it('corta la búsqueda, confirma que no se cobró y recién ahí cobra una vez', async () => {
    const t = await esperando({
      [CANCELAR]: () => json(200, { cobro: { ...cobroJSON(), estado: 'Cancelado' } }),
      [ESTADO]: () => estado('EnCurso'),
      [COBRAR]: () => json(200, { venta: ventaJSON('Confirmada'), vuelto_centavos: 0 }),
    })
    t.v.abrirAMano(2)
    await t.v.cargarAMano('9876')
    expect(t.v.fase).toBe('hecha')
    const orden = t.pedidos.map((p) => p.ruta)
    expect(orden.indexOf(CANCELAR)).toBeLessThan(orden.indexOf(ESTADO))
    expect(orden.indexOf(ESTADO)).toBeLessThan(orden.indexOf(COBRAR))
    expect(t.cobrados()).toHaveLength(1)
    expect(t.cobrados()[0].cuerpo).toMatchObject({ venta_id: 41, total_centavos: TOTAL, pin: '9876' })
    expect([...t.datos.values()].join()).not.toContain('9876')
  })

  it('con una transferencia que llegó, no se carga a mano', async () => {
    const t = await esperando({}, [9])
    t.v.abrirAMano(2)
    expect(await t.v.cargarAMano('9876')).toBeNull()
    expect(t.v.manual).toBeNull()
    expect(t.pedidos.some((p) => p.ruta === CANCELAR)).toBe(false)
    expect(t.cobrados()).toHaveLength(0)
  })

  it('si la búsqueda no se pudo cortar, no cobra', async () => {
    const t = await esperando({ [CANCELAR]: () => 'sin_red', [ESTADO]: () => estado('EsperandoPago') })
    t.v.abrirAMano(2)
    expect(await t.v.cargarAMano('9876')).toMatchObject({ ok: false, mensaje: NO_SE_PUDO_CANCELAR })
    expect(t.cobrados()).toHaveLength(0)
  })

  it('sin saber cómo quedó, no cobra', async () => {
    const t = await esperando({ [CANCELAR]: () => 'sin_red', [ESTADO]: () => 'sin_red' })
    t.v.abrirAMano(2)
    await t.v.cargarAMano('9876')
    expect(t.v.fase).toBe('corte')
    expect(t.cobrados()).toHaveLength(0)
  })

  it('si el pago ya había cerrado la venta, muestra la venta hecha', async () => {
    const t = await esperando({ [CANCELAR]: () => error(409, 'sin_cobro'), [ESTADO]: () => estado('Confirmada') })
    t.v.abrirAMano(2)
    await t.v.cargarAMano()
    expect(t.v.fase).toBe('hecha')
    expect(t.cobrados()).toHaveLength(0)
  })

  it('con un PIN malo se reintenta sin volver a cancelar', async () => {
    let intentos = 0
    const t = await esperando({
      [CANCELAR]: () => json(200, { cobro: { ...cobroJSON(), estado: 'Cancelado' } }),
      [ESTADO]: () => estado('EnCurso'),
      [COBRAR]: () => (++intentos === 1 ? error(403, 'pin_incorrecto') : json(200, { venta: ventaJSON('Confirmada'), vuelto_centavos: 0 })),
    })
    t.v.abrirAMano(2)
    expect(await t.v.cargarAMano('1111')).toMatchObject({ ok: false, codigo: 'pin_incorrecto' })
    expect(t.v.manual).not.toBeNull()
    await t.v.cargarAMano('9876')
    expect(t.v.fase).toBe('hecha')
    expect(t.pedidos.filter((p) => p.ruta === CANCELAR)).toHaveLength(1)
  })
})

describe('transferencias', () => {
  it('con varias no se confirma ninguna sin tocarla', async () => {
    const t = await esperando({}, [7, 8])
    expect(t.v.elegida).toBeNull()
    await t.v.confirmar()
    expect(t.pedidos.some((p) => p.ruta.endsWith('/confirmar'))).toBe(false)
    t.v.elegida = 8
    expect(t.v.elegida).toBe(8)
  })

  it('con una sola viene elegida', async () => {
    const t = await esperando({}, [7])
    expect(t.v.elegida).toBe(7)
  })
})

it('la venta que canceló la PC se avisa al cobrar', async () => {
  const t = armar({ [COBRAR]: () => error(409, 'ticket_vacio'), [ESTADO]: () => estado('Cancelada') })
  await t.v.entrar()
  await t.v.cobrar()
  expect(t.v.aviso).toBe(CANCELADA_PC)
  expect(t.v.ticket).toBeNull()
  expect(t.v.fase).toBe('libre')
})

it('cortado el cobro y sin saber, no sale otro', async () => {
  const t = armar({ [COBRAR]: () => 'sin_red', [ESTADO]: () => 'sin_red' })
  await t.v.entrar()
  await t.v.cobrar()
  expect(t.v.fase).toBe('corte')
  await t.v.cobrar()
  expect(t.cobrados()).toHaveLength(1)
})

// T-AND1-02 (C4, C5, M2).
describe('el ticket que ya no está', () => {
  const vacio = () => json(200, { venta: null })

  it('si quedó cobrado tarde, se dice', async () => {
    let cobrado = false
    const a = armar({
      'GET /api/caja/ticket': () => (cobrado ? vacio() : json(200, { venta: ventaJSON() })),
      [ESTADO]: () => estado('Confirmada'),
    })
    await a.v.entrar()
    cobrado = true
    await a.v.entrar()
    expect(a.v.aviso).toBe('Esa venta quedó cobrada.')
  })

  it('la hoja «Cargar a mano» no vuelve con otro ticket', async () => {
    let otro = false
    const a = armar({
      'GET /api/caja/ticket': () => json(200, { venta: otro ? { ...ventaJSON(), id: 42 } : ventaJSON() }),
      [ESTADO]: () => estado('Cancelada'),
    })
    await a.v.entrar()
    a.v.abrirAMano(2)
    await a.v.entrar()
    expect(a.v.manual).not.toBeNull()
    otro = true
    await a.v.entrar()
    expect(a.v.manual).toBeNull()
  })

  it.each(['falta_receptor', 'rubro_no_habilitado', 'rubro_no_habilitado_c'])('«%s» dice cómo seguir', async (codigo) => {
    const a = armar({ [COBRAR]: () => error(409, codigo), [ESTADO]: () => estado('EnCurso') })
    await a.v.entrar()
    await a.v.cobrar()
    expect(a.v.error).toBe(`${codigo} Cancelá la venta y cobrala en la PC.`)
  })
})

// T-AND1-02, F4: ajustes a las láminas.
describe('PIN del Dueño que no es', () => {
  const conPin = (detalle: object) =>
    armar({ [COBRAR]: () => json(403, { error: { codigo: 'pin_incorrecto', mensaje: 'PIN incorrecto.', ...detalle } }) })

  it.each([
    [{ intentos_restantes: 3 }, 'Ese PIN no es. Quedan 3 intentos.'],
    [{ intentos_restantes: 1 }, 'Ese PIN no es. Queda 1 intento.'],
    [{}, 'Ese PIN no es.'],
  ])('%j', async (detalle, mensaje) => {
    const a = conPin(detalle)
    await a.v.entrar()
    expect(await a.v.cobrar({ pin: '1111' })).toMatchObject({ ok: false, codigo: 'pin_incorrecto', mensaje })
  })
})

describe('sin turno', () => {
  it('se dice que la caja está cerrada, sin el error rojo', async () => {
    const a = armar({
      'GET /api/celular/caja': () => json(200, { turno_abierto: false }),
      'GET /api/caja/ticket': () => error(409, 'sin_turno'),
    })
    await a.v.entrar()
    expect(a.v.turnoAbierto).toBe(false)
    expect(a.v.error).toBeNull()
  })
})

describe('el ticket que canceló la PC', () => {
  it('con «Cargar a mano» abierta y sin ticket nuevo, la hoja se cierra y se avisa', async () => {
    let cancelado = false
    const a = armar({
      'GET /api/caja/ticket': () => json(200, { venta: cancelado ? null : ventaJSON() }),
      [ESTADO]: () => estado('Cancelada'),
    })
    await a.v.entrar()
    a.v.abrirAMano(2)
    cancelado = true
    await a.v.entrar()
    expect(a.v.manual).toBeNull()
    expect(a.v.aviso).toBe('La caja canceló esta venta')
  })
})

describe('el aviso de un pago tardío descubierto al escanear', () => {
  const sumar = 'POST /api/caja/ticket/items/1/sumar'
  async function descubierto() {
    const a = armar({
      [sumar]: () => json(200, { venta: { ...ventaJSON(), id: 42 } }),
      [ESTADO]: () => estado('Confirmada'),
    })
    await a.v.entrar()
    await a.v.sumar(1)
    expect(a.v.aviso).toBe('Esa venta quedó cobrada.')
    return a
  }

  it('el escaneo siguiente no lo borra si todavía no se vio', async () => {
    const a = await descubierto()
    await a.v.sumar(1)
    expect(a.v.aviso).toBe('Esa venta quedó cobrada.')
  })

  it('una vez visto en el ticket, lo borra lo siguiente que se toque', async () => {
    const a = await descubierto()
    a.v.avisoVisto()
    await a.v.sumar(1)
    expect(a.v.aviso).toBeNull()
  })
})
