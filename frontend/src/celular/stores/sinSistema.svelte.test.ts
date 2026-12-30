// T-AND2-04. RF-95 RN-28 HU-24 CP-109 CP-112 CP-120 CP-122 @AND-2: vender sin conexión y pasar a la caja, con un almacén de
// memoria y la API falsa.
import { describe, expect, it } from 'vitest'
import { ErrorApi } from '../../lib/api'
import type { ApiCelular } from '../lib/apiCelular'
import type { Copia } from '../lib/copia'
import type { AlmacenVentas } from '../lib/ventasIDB'
import type { VentaGuardada } from '../lib/ventaSinSistema'
import { cobroSeguro } from '../lib/pasarSinSistema'
import { crearSinSistema, POR_TANDA, SIN_LUGAR, YA_MANDADA, type Revisada } from './sinSistema.svelte'

const PASAR = '/api/celular/ventas-sin-sistema/pasar'
const REVISAR = '/api/celular/ventas-sin-sistema/revisar'
const PENDIENTES = '/api/celular/ventas-sin-sistema/pendientes'
const HORA = new Date('2026-12-30T13:24:00.000Z')

const COPIA: Copia = {
  meta: { version: 2, cursor: null, rol: 'DUENO', cuando: 1000, entera: 1000 },
  productos: new Map([
    [1, { id: 1, nombre: 'Yerba', marca: null, tipo: 'NORMAL', categoria_id: 1, codigo_generico: null, plu: null, precio_centavos: 485_000, codigos: [{ codigo: '779', unidades_por_pack: 1, precio_pack_centavos: null }] }],
  ]),
  partes: {
    rubros: [],
    categorias: [],
    proveedores: [],
    ofertas: [],
    cuentas: [],
    clientes: [],
    vendedores: [
      { id: 1, nombre: 'Adán', rol: 'DUENO' },
      { id: 2, nombre: 'Marta', rol: 'CAJERO' },
    ],
    comoVende: { fiado: true, controlarLotes: false, agrupar: true, balanza: null },
  },
}

function memoria() {
  const m = { ventas: new Map<string, VentaGuardada>(), id: null as string | null, falla: false }
  const almacen: AlmacenVentas = {
    leer: async () => [...m.ventas.values()],
    guardar: async (vs) => {
      if (m.falla) throw new Error('QuotaExceededError')
      for (const v of vs) m.ventas.set(v.clave, v)
    },
    sacar: async (cs) => void cs.forEach((c) => m.ventas.delete(c)),
    celular: async (nuevo) => (m.id ??= nuevo()),
  }
  return { m, almacen }
}

interface Lote {
  ventas: { clave: string; cobro_recibido_id: number | null }[]
  anuladas: { cantidad: number; total_centavos: number }
  pin?: string
}

function armar(mem = memoria()) {
  const reloj = { t: HORA }
  const pedidos: { ruta: string; cuerpo: unknown }[] = []
  /** Lo que la caja ya tiene. */
  const enCaja = new Set<string>()
  const contesta = {
    pasar: (l: Lote): unknown => ({
      ventas: l.ventas.map((v) => {
        const estado = enCaja.has(v.clave) ? 'ya_pasada' : 'pasada'
        enCaja.add(v.clave)
        return { clave: v.clave, estado, unida: false, esperando: false }
      }),
    }),
    turno: true,
  }
  const pedir = async (_m: string, ruta: string, cuerpo?: unknown): Promise<unknown> => {
    pedidos.push({ ruta, cuerpo })
    if (ruta === PASAR) return contesta.pasar(cuerpo as Lote)
    if (ruta === REVISAR) {
      const ventas = (cuerpo as Lote).ventas.map((v) => ({ clave: v.clave, estado: 'lista', supera_limite: false, espera_cobro: false, precios: [], cobros: [] }))
      return { pide_pin: true, ventas }
    }
    if (ruta === '/api/celular/caja') return { turno_abierto: contesta.turno }
    if (ruta === PENDIENTES) return { ok: true }
    throw new Error(`no previsto: ${ruta}`)
  }
  let n = 0
  const s = crearSinSistema({ api: { pedir } as unknown as Pick<ApiCelular, 'pedir'>, copia: { datos: COPIA }, almacen: mem.almacen, nuevaClave: () => `k-${++n}-${Math.random()}`, ahora: () => reloj.t })
  const vender = async (unidades = 1) => {
    if (s.vendedor === null) s.elegirVendedor(COPIA.partes.vendedores[1])
    for (let i = 0; i < unidades; i++) await s.agregar(1)
    s.empezarACobrar()
    expect(await s.guardar({ medio: 'EFECTIVO', recibidoCentavos: 485_000 * unidades })).toBe(true)
    s.otraVenta()
    return s.guardadas.find((v) => v.lote.total_centavos === 485_000 * unidades)!.clave
  }
  return { s, m: mem.m, pedidos, contesta, enCaja, vender, reloj, de: (ruta: string) => pedidos.filter((p) => p.ruta === ruta).map((p) => p.cuerpo as Lote) }
}

const sinRed = () => {
  throw new ErrorApi('sin_conexion', 'x', 0)
}

describe('vender', () => {
  it('HU-24: la venta en efectivo queda guardada con su hora, a nombre de quien se eligió sin PIN (CP-120)', async () => {
    const { s, m, vender } = armar()
    await vender()
    const [v] = m.ventas.values()
    expect(v.lote).toMatchObject({ hora: HORA.toISOString(), usuario_id: 2, sin_comprobar: true, medio: 'EFECTIVO', total_centavos: 485_000, recibido_centavos: 485_000 })
    expect(v.lote.renglones).toHaveLength(1)
    expect(s.ticket).toBeNull()
    expect(s.resumen).toMatchObject({ cantidad: 1, totalCentavos: 485_000 })
  })
  it('quien ya entró con PIN vende a su nombre; elegir otro lo deja sin comprobar', () => {
    const { s } = armar()
    s.fijarOperador({ usuarioId: 2, nombre: 'Marta', rol: 'CAJERO' })
    expect(s.vendedor).toEqual({ id: 2, nombre: 'Marta', sinComprobar: false })
    s.elegirVendedor(COPIA.partes.vendedores[0])
    expect(s.vendedor).toEqual({ id: 1, nombre: 'Adán', sinComprobar: true })
    s.elegirVendedor(COPIA.partes.vendedores[1])
    expect(s.vendedor?.sinComprobar).toBe(false)
    // Se bloqueó: ya no hay nadie comprobado.
    s.fijarOperador(null)
    expect(s.vendedor).toBeNull()
    s.fijarOperador({ usuarioId: 9, nombre: 'Raúl', rol: 'ENCARGADO' })
    expect(s.vendedor).toBeNull()
  })
  it('si vuelve la conexión con el ticket a medias, la venta sigue siendo de quien la empezó', async () => {
    const { s, m } = armar()
    s.elegirVendedor(COPIA.partes.vendedores[0])
    await s.agregar(1)
    s.fijarOperador({ usuarioId: 2, nombre: 'Marta', rol: 'CAJERO' })
    expect(s.vendedor).toEqual({ id: 1, nombre: 'Adán', sinComprobar: true })
    await s.guardar({ medio: 'EFECTIVO', recibidoCentavos: 485_000 })
    expect([...m.ventas.values()][0].lote).toMatchObject({ usuario_id: 1, sin_comprobar: true })
  })
  it('la hora es la de abrir «Cobrar», y vuelve a contar si cambia el ticket', async () => {
    const { s, m, reloj } = armar()
    s.elegirVendedor(COPIA.partes.vendedores[1])
    await s.agregar(1)
    s.empezarACobrar()
    reloj.t = new Date(HORA.getTime() + 60_000)
    s.empezarACobrar()
    await s.guardar({ medio: 'EFECTIVO', recibidoCentavos: 485_000 })
    expect([...m.ventas.values()][0].lote.hora).toBe(HORA.toISOString())
    await s.agregar(1)
    s.empezarACobrar()
    reloj.t = new Date(HORA.getTime() + 120_000)
    await s.agregar(1)
    s.empezarACobrar()
    await s.guardar({ medio: 'EFECTIVO', recibidoCentavos: 970_000 })
    expect([...m.ventas.values()][1].lote.hora).toBe(reloj.t.toISOString())
  })
  it('si no se puede guardar, el ticket sigue; al probar de nuevo queda una sola', async () => {
    const { s, m } = armar()
    s.elegirVendedor(COPIA.partes.vendedores[1])
    await s.agregar(1)
    m.falla = true
    expect(await s.guardar({ medio: 'EFECTIVO', recibidoCentavos: 485_000 })).toBe(false)
    expect(s.error).toBe(SIN_LUGAR)
    expect(s.ticket?.totalFinalCentavos).toBe(485_000)
    expect(s.hecha).toBeNull()
    m.falla = false
    // Dos toques seguidos.
    const [a, b] = await Promise.all([1, 2].map(() => s.guardar({ medio: 'EFECTIVO', recibidoCentavos: 485_000 })))
    expect([a, b]).toEqual([true, false])
    expect(m.ventas.size).toBe(1)
  })
  it('no guarda un pago incompleto ni sin saber quién vende', async () => {
    const { s, m } = armar()
    await s.agregar(1)
    expect(await s.guardar({ medio: 'EFECTIVO', recibidoCentavos: 485_000 })).toBe(false)
    s.elegirVendedor(COPIA.partes.vendedores[1])
    expect(await s.guardar({ medio: 'EFECTIVO', recibidoCentavos: 484_999 })).toBe(false)
    expect(await s.guardar({ medio: 'QR' })).toBe(false)
    expect(m.ventas.size).toBe(0)
  })
  it('una cargada por error queda, no suma y no se manda; sí se informa', async () => {
    const { s, m, vender, de } = armar()
    const mal = await vender()
    await vender(2)
    expect(await s.marcarPorError(mal)).toBe(true)
    expect(m.ventas.get(mal)?.por_error).toBe(true)
    expect(s.resumen).toMatchObject({ cantidad: 1, totalCentavos: 970_000 })
    await s.pasar('1234')
    expect(de(PASAR)[0].ventas).toHaveLength(1)
    expect(de(PASAR)[0].anuladas).toEqual({ cantidad: 1, total_centavos: 485_000 })
    expect(m.ventas.size).toBe(0)
  })
})

describe('pasar a la caja', () => {
  it('CP-109: se corta después de entrar y se manda igual: no se repite y salen del celular', async () => {
    const { s, m, vender, contesta, enCaja, de } = armar()
    await vender()
    const bien = contesta.pasar
    contesta.pasar = (l) => {
      bien(l)
      return sinRed()
    }
    expect(await s.pasar('1234')).toEqual({ ok: true })
    expect(s.seCorto).toBe(true)
    expect(m.ventas.size).toBe(1)
    contesta.pasar = bien
    await s.pasar('1234')
    const [a, b] = de(PASAR)
    expect(b.ventas).toEqual(a.ventas)
    expect(enCaja.size).toBe(1)
    expect(s.resultado).toMatchObject({ entraron: [], yaEstaban: [expect.anything()], quedaron: [] })
    expect(m.ventas.size).toBe(0)
    expect(s.seCorto).toBe(false)
  })
  it('lo que se mandó y no se sabe si entró no se puede marcar por error', async () => {
    const { s, m, vender, contesta } = armar()
    const clave = await vender()
    contesta.pasar = sinRed
    await s.pasar('1234')
    expect(await s.marcarPorError(clave)).toBe(false)
    expect(s.error).toBe(YA_MANDADA)
    expect(m.ventas.get(clave)?.por_error).toBe(false)
  })
  it('CP-112: con el PIN mal no entra nada, siguen guardadas y se pueden marcar', async () => {
    const { s, m, vender, contesta } = armar()
    const clave = await vender()
    contesta.pasar = () => {
      throw new ErrorApi('pin_incorrecto', 'x', 403, { intentos_restantes: 3 })
    }
    expect(await s.pasar('9999')).toEqual({ ok: false, codigo: 'pin_incorrecto', mensaje: 'Ese PIN no es. Quedan 3 intentos.' })
    expect(s.resultado).toBeNull()
    expect(m.ventas.get(clave)?.mandada).toBe(false)
    expect(await s.marcarPorError(clave)).toBe(true)
  })
  it('un rechazo posterior al corte no libera lo que quizás ya entró', async () => {
    const { s, m, vender, contesta } = armar()
    const clave = await vender()
    contesta.pasar = sinRed
    await s.pasar('1234')
    contesta.pasar = () => {
      throw new ErrorApi('sin_turno', 'x', 409)
    }
    await s.pasar('1234')
    expect(s.cajaCerrada).toBe(true)
    expect(m.ventas.get(clave)?.mandada).toBe(true)
  })
  it('la que la caja rechaza queda en el celular con el motivo; las demás salen', async () => {
    const { s, m, vender, contesta } = armar()
    const mal = await vender()
    await vender(2)
    contesta.pasar = (l) => ({
      ventas: l.ventas.map((v) =>
        v.clave === mal ? { clave: v.clave, estado: 'rechazada', motivo: 'No cierra.', unida: false, esperando: false } : { clave: v.clave, estado: 'pasada', unida: false, esperando: true },
      ),
    })
    await s.pasar('1234')
    expect(s.resultado).toMatchObject({ entraron: [{ lote: { total_centavos: 970_000 } }], esperan: [{ lote: { total_centavos: 970_000 } }], quedaron: [{ motivo: 'No cierra.' }] })
    expect([...m.ventas.keys()]).toEqual([mal])
    expect(m.ventas.get(mal)?.mandada).toBe(false)
  })
  it('si no se puede anotar que se va a mandar, no se manda', async () => {
    const { s, m, vender, de } = armar()
    await vender()
    m.falla = true
    await s.pasar('1234')
    expect(de(PASAR)).toHaveLength(0)
    expect(s.seCorto).toBe(false)
    expect(s.errorPasar).toBe('No se pudo guardar. Probá de nuevo.')
  })
  it('más de 200 van en tandas y las cargadas por error se informan una vez', async () => {
    const { s, m, vender, de } = armar()
    const base = m.ventas.get(await vender())!
    for (let i = 0; i < POR_TANDA; i++) m.ventas.set(`z-${i}`, { ...base, clave: `z-${i}`, lote: { ...base.lote, clave: `z-${i}` } })
    m.ventas.set('mal', { ...base, clave: 'mal', por_error: true })
    await s.pasar('1234')
    expect(de(PASAR).map((l) => l.ventas.length)).toEqual([POR_TANDA, 1])
    expect(de(PASAR).map((l) => l.anuladas.cantidad)).toEqual([1, 0])
    expect(s.resultado?.entraron).toHaveLength(POR_TANDA + 1)
    expect(m.ventas.size).toBe(0)
  })
  it('manda el cobro que se eligió', async () => {
    const { s, vender, de } = armar()
    const clave = await vender()
    s.elegirCobro(clave, 77)
    await s.pasar('1234')
    expect(de(PASAR)[0].ventas[0].cobro_recibido_id).toBe(77)
  })
  it('revisar dice si pide PIN y si la caja está cerrada; no escribe nada', async () => {
    const { s, m, vender, contesta } = armar()
    await vender()
    contesta.turno = false
    await s.revisar()
    expect(s.revision?.pidePin).toBe(true)
    expect(s.cajaCerrada).toBe(true)
    expect(m.ventas.size).toBe(1)
  })
  it('un solo cobro después de la venta es el que se une solo; uno anterior se elige', () => {
    const cobro = (id: number, fecha: string) => ({ id, fecha, monto_centavos: 1, facturado: false })
    const v = { lote: { hora: HORA.toISOString() } } as VentaGuardada
    const con = (...cobros: Revisada['cobros']) => cobroSeguro(v, cobros)?.id
    const antes = cobro(1, '2026-12-30T13:20:00.000Z')
    expect(con(antes)).toBeUndefined()
    expect(con(antes, cobro(2, '2026-12-30T13:25:00.000Z'))).toBe(2)
    expect(con(cobro(2, '2026-12-30T13:25:00.000Z'), cobro(3, '2026-12-30T13:26:00.000Z'))).toBeUndefined()
  })
})

describe('avisarle a la PC (RN-28.9)', () => {
  it('avisa lo que falta pasar una vez por cambio, siempre con el mismo nombre de celular', async () => {
    const mem = memoria()
    const { s, vender, pedidos } = armar(mem)
    await vender()
    await s.avisar()
    await s.avisar()
    const avisos = () => pedidos.filter((p) => p.ruta === PENDIENTES).map((p) => p.cuerpo as { celular: string; ventas: object[] })
    expect(avisos()).toHaveLength(1)
    expect(avisos()[0].ventas).toEqual([{ clave: expect.any(String), hora: HORA.toISOString(), total_centavos: 485_000, cuenta_cobro_id: null }])
    // CP-122: lo dieron de baja y se vinculó de nuevo; las ventas y el nombre siguen.
    s.olvidarAviso()
    await s.avisar()
    const otra = armar(mem)
    await otra.s.abrir()
    await otra.s.avisar()
    expect(otra.s.resumen.cantidad).toBe(1)
    expect(new Set([...avisos(), otra.pedidos.at(-1)!.cuerpo as { celular: string }].map((a) => a.celular)).size).toBe(1)
    await s.pasar('1234')
    await s.avisar()
    expect(avisos().at(-1)!.ventas).toEqual([])
  })
})
