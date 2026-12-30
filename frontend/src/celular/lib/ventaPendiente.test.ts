// T-AND1-02 tanda 4. RF-23 (riesgo R3, ajuste 9): si se corta al cobrar, el celular averigua si la venta quedó hecha
// antes de dejar cobrar de nuevo.
//
// Contrato (frontend/src/celular/lib/ventaPendiente.ts):
//   type Medio = 'EFECTIVO' | 'TRANSFERENCIA' | 'QR' | 'FIADO'
//   interface DatosVenta { ventaId: number; totalCentavos: number; medio: Medio }
//   type Resultado =
//     | { paso: 'respondio'; respuesta: unknown }        // el pedido de cobro contestó bien
//     | { paso: 'hecha'; ventaId; numeroTicket; totalCentavos; vueltoCentavos; medio }
//     | { paso: 'esperando'; medio: Medio }              // vuelve a la espera del cobro
//     | { paso: 'cobrar_de_nuevo'; ventaId: number; totalCentavos: number }
//     | { paso: 'cancelada' } | { paso: 'no_encontrada' } | { paso: 'no_se_sabe' }
//   crearVentaPendiente({ api: Pick<ApiCelular, 'pedir'>, almacen: Pick<Storage, 'getItem' | 'setItem' | 'removeItem'> }): {
//     cobrar(venta: DatosVenta, pedido: { ruta: string; cuerpo: object }): Promise<Resultado>  // agrega venta_id y total_centavos
//     comprobar(): Promise<Resultado | null>             // null: no hay nada pendiente
//     pendiente(): DatosVenta | null                     // mientras no sea null, la pantalla no ofrece «Cobrar»
//   }
//   Un rechazo claro (pin_requerido, pin_incorrecto) sale como el ErrorApi, sin consultar.
import { afterEach, describe, expect, it, vi } from 'vitest'
import { crearApiCelular } from './apiCelular'
import { crearVentaPendiente } from './ventaPendiente'

type Respuesta = Response | 'sin_red' | 'colgado'
const json = (estado: number, cuerpo: unknown) => new Response(JSON.stringify(cuerpo), { status: estado })
const error = (estado: number, codigo: string, mensaje = 'x') => json(estado, { error: { codigo, mensaje } })

function almacenFalso() {
  const datos = new Map<string, string>()
  return {
    datos,
    getItem: (k: string) => datos.get(k) ?? null,
    setItem: (k: string, v: string) => void datos.set(k, v),
    removeItem: (k: string) => void datos.delete(k),
  }
}

function armar(respuestas: Respuesta[], almacen = almacenFalso()) {
  const pedidos: Array<{ metodo: string; url: string; cuerpo: Record<string, unknown> | undefined; guardado: string }> = []
  const api = crearApiCelular({
    alNoVinculado: () => {},
    fetch: (async (url: RequestInfo | URL, init?: RequestInit) => {
      pedidos.push({
        metodo: init?.method ?? 'GET',
        url: String(url),
        cuerpo: init?.body === undefined ? undefined : JSON.parse(String(init.body)),
        guardado: [...almacen.datos.values()].join(),
      })
      const r = respuestas.shift()
      if (r === undefined) throw new Error('pedido de más: ' + String(url))
      if (r === 'sin_red') throw new TypeError('sin red')
      if (r === 'colgado') {
        return new Promise<Response>((_, no) => init?.signal?.addEventListener('abort', () => no(new DOMException('corte', 'AbortError'))))
      }
      return r
    }) as typeof fetch,
  })
  return { v: crearVentaPendiente({ api, almacen }), pedidos, almacen, respuestas }
}

const venta = { ventaId: 41, totalCentavos: 1_567_650, medio: 'EFECTIVO' as const }
const COBRAR = '/api/caja/ticket/cobrar'
const efectivo = { ruta: COBRAR, cuerpo: { pagos: [{ medio: 'EFECTIVO', monto_centavos: 1_567_650 }] } }
const estado = (e: string) =>
  json(200, { venta_id: 41, numero_ticket: 1042, estado: e, total_centavos: 1_567_650, vuelto_centavos: 432_350, medio: 'EFECTIVO' })
const confirmada = () => json(200, { venta: { id: 41, estado: 'Confirmada' }, vuelto_centavos: 432_350 })

afterEach(() => void vi.useRealTimers())

describe('cobrar', () => {
  it('guarda venta_id y total antes del POST, los manda siempre y al contestar no queda nada', async () => {
    const { v, pedidos } = armar([confirmada()])
    const r = await v.cobrar(venta, efectivo)
    expect(r).toMatchObject({ paso: 'respondio', respuesta: { vuelto_centavos: 432_350 } })
    expect(pedidos).toHaveLength(1)
    expect(pedidos[0]).toMatchObject({ metodo: 'POST', url: COBRAR, cuerpo: { venta_id: 41, total_centavos: 1_567_650, pagos: efectivo.cuerpo.pagos } })
    expect(pedidos[0].guardado).toContain('41')
    expect(pedidos[0].guardado).toContain('1567650')
    expect(v.pendiente()).toBeNull()
  })

  it('nunca guarda el PIN', async () => {
    const { v, pedidos, almacen } = armar(['sin_red', 'sin_red'])
    await v.cobrar(venta, { ruta: COBRAR, cuerpo: { ...efectivo.cuerpo, pin: '987654' } })
    expect(pedidos[0].cuerpo).toMatchObject({ pin: '987654' })
    expect(pedidos.map((p) => p.guardado).join() + [...almacen.datos.values()].join()).not.toContain('987654')
  })

  it('el cobro espera 15 s antes de darlo por cortado', async () => {
    vi.useFakeTimers()
    const { v, pedidos } = armar(['colgado', estado('Confirmada')])
    const fin = v.cobrar(venta, efectivo)
    await vi.advanceTimersByTimeAsync(14_999)
    expect(pedidos).toHaveLength(1)
    await vi.advanceTimersByTimeAsync(1)
    expect((await fin).paso).toBe('hecha')
  })

  it('una venta que espera el pago con QR sigue pendiente', async () => {
    const { v } = armar([json(200, { cobro: { estado: 'EsperandoPago' } })])
    const r = await v.cobrar({ ...venta, medio: 'QR' }, { ruta: '/api/caja/ticket/cobro-qr', cuerpo: { cuenta_cobro_id: 2 } })
    expect(r.paso).toBe('respondio')
    expect(v.pendiente()).toEqual({ ...venta, medio: 'QR' })
  })

  it.each([
    [409, 'pin_requerido'],
    [403, 'pin_incorrecto'],
  ])('un rechazo claro (%i %s) no consulta y deja cobrar', async (http, codigo) => {
    const { v, pedidos } = armar([error(http, codigo)])
    await expect(v.cobrar(venta, efectivo)).rejects.toMatchObject({ codigo })
    expect(pedidos).toHaveLength(1)
    expect(v.pendiente()).toBeNull()
  })

  it.each([
    ['sin señal', 'sin_red' as const],
    ['falla del servidor', () => error(500, 'error_interno')],
    ['ticket vacío', () => error(409, 'ticket_vacio')],
    ['ticket modificado', () => error(409, 'ticket_modificado')],
  ])('ante un error dudoso (%s) consulta antes de ofrecer «Cobrar»', async (_que, falla) => {
    const { v, pedidos } = armar([typeof falla === 'function' ? falla() : falla, estado('Confirmada')])
    expect((await v.cobrar(venta, efectivo)).paso).toBe('hecha')
    expect(pedidos[1]).toMatchObject({ metodo: 'GET', url: '/api/celular/ventas/41' })
    expect(v.pendiente()).toBeNull()
  })
})

describe('después del corte', () => {
  const casos: Array<[string, () => Respuesta, object, boolean]> = [
    ['Confirmada', () => estado('Confirmada'), { paso: 'hecha', ventaId: 41, numeroTicket: 1042, totalCentavos: 1_567_650, vueltoCentavos: 432_350, medio: 'EFECTIVO' }, false],
    ['EsperandoPago', () => estado('EsperandoPago'), { paso: 'esperando', medio: 'EFECTIVO' }, true],
    ['EnCurso', () => estado('EnCurso'), { paso: 'cobrar_de_nuevo', ventaId: 41, totalCentavos: 1_567_650 }, false],
    ['Cancelada', () => estado('Cancelada'), { paso: 'cancelada' }, false],
    ['404', () => error(404, 'venta_no_encontrada', 'No encontramos esa venta.'), { paso: 'no_encontrada' }, false],
    ['sin señal', () => 'sin_red', { paso: 'no_se_sabe' }, true],
    ['falla del servidor', () => error(500, 'error_interno'), { paso: 'no_se_sabe' }, true],
  ]

  it.each(casos)('%s', async (_que, consulta, resultado, sigue) => {
    const { v } = armar(['sin_red', consulta()])
    expect(await v.cobrar(venta, efectivo)).toMatchObject(resultado)
    expect(v.pendiente()).toEqual(sigue ? venta : null)
  })

  it('sin saberlo no manda otro cobro: vuelve a consultar', async () => {
    const { v, pedidos } = armar(['sin_red', 'sin_red', 'sin_red'])
    await v.cobrar(venta, efectivo)
    expect((await v.cobrar(venta, efectivo)).paso).toBe('no_se_sabe')
    expect(pedidos.filter((p) => p.metodo === 'POST')).toHaveLength(1)
  })

  it('cerrar y volver a abrir la app no lo olvida', async () => {
    const primera = armar(['sin_red', 'sin_red'])
    await primera.v.cobrar(venta, efectivo)

    const otra = armar([estado('Confirmada')], primera.almacen)
    expect(otra.v.pendiente()).toEqual(venta)
    expect((await otra.v.comprobar())?.paso).toBe('hecha')
    expect(await otra.v.comprobar()).toBeNull()
    expect(otra.pedidos).toHaveLength(1)
  })
})

// revisor-pruebas T4, T8 y T9.
describe('un solo pedido de cobro', () => {
  it('dos «Cobrar» a la vez mandan uno, y comprobar mientras tanto no consulta', async () => {
    vi.useFakeTimers()
    const { v, pedidos } = armar(['colgado', estado('Confirmada'), estado('Confirmada')])
    const uno = v.cobrar(venta, efectivo)
    const dos = v.cobrar(venta, efectivo)
    const tres = v.comprobar()
    await vi.advanceTimersByTimeAsync(0)
    expect(pedidos).toHaveLength(1)
    await vi.advanceTimersByTimeAsync(15_000)
    expect([(await uno).paso, (await dos).paso, (await tres)?.paso]).toEqual(['hecha', 'hecha', 'hecha'])
    expect(pedidos.map((p) => p.metodo)).toEqual(['POST', 'GET'])
  })

  it('si no se puede guardar, no sale el cobro', async () => {
    const lleno = almacenFalso()
    lleno.setItem = () => {
      throw new Error('sin lugar')
    }
    const { v, pedidos } = armar([confirmada()], lleno)
    await expect(v.cobrar(venta, efectivo)).rejects.toMatchObject({ codigo: 'sin_guardar' })
    expect(pedidos).toHaveLength(0)
  })

  it.each(['DevueltaParcial', 'Anulada'])('una venta «%s» también se cobró', async (e) => {
    const { v } = armar(['sin_red', estado(e)])
    expect((await v.cobrar(venta, efectivo)).paso).toBe('hecha')
    expect(v.pendiente()).toBeNull()
  })
})
