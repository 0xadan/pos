// T-PC4-07, tanda 2: aviso de saldo vencido en la banda del cliente de la caja. HU-07 @PC-4, RF-86, CP-63.
import { describe, expect, it } from 'vitest'
import type { Antiguedad, Cliente } from './clientesApi'
import { crearVencidoCaja, vencidoVisible, type EntradaVencidoCaja } from './vencidoCaja'

function ant(vencido: number): Antiguedad {
  return { tramo0a30Centavos: 0, tramo31a60Centavos: 0, tramoMas60Centavos: 0, vencidoCentavos: vencido, diasDeudaMasVieja: 40, deudaMasViejaDesde: '2026-11-01T12:00:00.000Z' }
}
function cli(vencido: number | null): Cliente {
  return { id: 7, antiguedad: vencido === null ? null : ant(vencido) } as unknown as Cliente
}
const base: EntradaVencidoCaja = { clienteId: 7, saldoCentavos: 600_000, cobroAbierto: false, ventaId: 1 }

function armar(respuestas: Array<Promise<Cliente> | Cliente | Error>) {
  const pedidos: number[] = []
  const vistos: Array<number | null> = []
  let i = 0
  const c = crearVencidoCaja({
    obtener: (id) => {
      pedidos.push(id)
      const r = respuestas[Math.min(i++, respuestas.length - 1)]
      if (r instanceof Error) return Promise.reject(r)
      return Promise.resolve(r)
    },
    alCambiar: (v) => vistos.push(v),
  })
  return { c, pedidos, vistos }
}
const vacio = () => new Promise((r) => setTimeout(r, 0))

describe('vencidoCaja (CP-63)', () => {
  it('pide al asignar y muestra el vencido', async () => {
    const { c, pedidos, vistos } = armar([cli(300_000)])
    c.actualizar(base)
    await vacio()
    expect(pedidos).toEqual([7])
    expect(vistos.at(-1)).toBe(300_000)
  })

  it('vuelve a pedir en los cuatro disparadores y no sin ellos', async () => {
    const { c, pedidos } = armar([cli(300_000)])
    c.actualizar(base)
    c.actualizar({ ...base }) // sin cambios
    await vacio()
    expect(pedidos.length).toBe(1)
    c.actualizar({ ...base, saldoCentavos: 700_000 }) // saldo
    await vacio()
    expect(pedidos.length).toBe(2)
    c.actualizar({ ...base, saldoCentavos: 700_000, cobroAbierto: true }) // abrir cobro
    await vacio()
    expect(pedidos.length).toBe(3)
    c.actualizar({ ...base, saldoCentavos: 700_000, cobroAbierto: false }) // cerrar cobro: no pide
    await vacio()
    expect(pedidos.length).toBe(3)
    c.actualizar({ ...base, saldoCentavos: 700_000, ventaId: 2 }) // retomar (Q)
    await vacio()
    expect(pedidos.length).toBe(4)
    c.actualizar({ ...base, saldoCentavos: 700_000, ventaId: 2, clienteId: 8 }) // id
    await vacio()
    expect(pedidos.length).toBe(5)
  })

  it('sin cliente o con error no muestra nada', async () => {
    const { c, pedidos, vistos } = armar([new Error('x')])
    c.actualizar(base)
    await vacio()
    expect(vistos.at(-1)).toBeNull()
    c.actualizar({ ...base, clienteId: null })
    expect(pedidos.length).toBe(1)
    expect(vistos.at(-1)).toBeNull()
  })

  it('descarta la respuesta vieja', async () => {
    let soltar1!: (c: Cliente) => void
    const lenta = new Promise<Cliente>((r) => (soltar1 = r))
    const { c, vistos } = armar([lenta, cli(100_000)])
    c.actualizar(base)
    c.actualizar({ ...base, saldoCentavos: 700_000 })
    await vacio()
    soltar1(cli(500_000))
    await vacio()
    expect(vistos).not.toContain(500_000)
    expect(vistos.at(-1)).toBe(100_000)
  })

  it('oculta si el vencido supera el saldo del ticket, o es cero o inválido', async () => {
    const a = armar([cli(900_000)])
    a.c.actualizar(base)
    await vacio()
    expect(a.vistos.at(-1)).toBeNull()
    const b = armar([cli(0)])
    b.c.actualizar(base)
    await vacio()
    expect(b.vistos.at(-1)).toBeNull()
    const d = armar([cli(null)])
    d.c.actualizar(base)
    await vacio()
    expect(d.vistos.at(-1)).toBeNull()
  })

  it('cambia el cliente con el pedido pendiente: el vencido del anterior se limpia ya', async () => {
    const { c, vistos } = armar([cli(300_000), new Promise<Cliente>(() => {})])
    c.actualizar(base)
    await vacio()
    expect(vistos.at(-1)).toBe(300_000)
    c.actualizar({ ...base, clienteId: 8 })
    expect(vistos.at(-1)).toBeNull()
  })

  it('cambia la venta (Q): se limpia ya; el saldo o abrir el cobro no parpadean', async () => {
    const { c, vistos } = armar([cli(300_000), new Promise<Cliente>(() => {})])
    c.actualizar(base)
    await vacio()
    c.actualizar({ ...base, saldoCentavos: 700_000 })
    c.actualizar({ ...base, saldoCentavos: 700_000, cobroAbierto: true })
    expect(vistos).toEqual([null, 300_000])
    c.actualizar({ ...base, saldoCentavos: 700_000, cobroAbierto: true, ventaId: 2 })
    expect(vistos.at(-1)).toBeNull()
  })

  it('descarta la respuesta vieja aunque rechace', async () => {
    let rechazar!: (e: Error) => void
    const lenta = new Promise<Cliente>((_, rej) => (rechazar = rej))
    const { c, vistos } = armar([lenta, cli(100_000)])
    c.actualizar(base)
    c.actualizar({ ...base, saldoCentavos: 700_000 })
    await vacio()
    expect(vistos.at(-1)).toBe(100_000)
    rechazar(new Error('x'))
    await vacio()
    expect(vistos.at(-1)).toBe(100_000)
  })
})

describe('vencidoVisible', () => {
  it('con vencido == saldo se muestra, con el valor exacto', () => {
    expect(vencidoVisible(600_000, 600_000)).toBe(600_000)
  })
  it('un centavo más que el saldo, cero o negativo: null', () => {
    expect(vencidoVisible(600_001, 600_000)).toBeNull()
    expect(vencidoVisible(0, 600_000)).toBeNull()
    expect(vencidoVisible(-1, 600_000)).toBeNull()
    expect(vencidoVisible(null, 600_000)).toBeNull()
  })
})
