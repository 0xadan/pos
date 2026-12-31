// T-AND3-03. RF-79: lo último visto queda en memoria, y se va cuando entra otra persona.
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import { ErrorApi, type Api } from '../../lib/api'
import InicioDueno from '../componentes/InicioDueno.svelte'
import ElDia from '../vistas/ElDia.svelte'
import { crearTablero } from './tablero.svelte'

const ganancias = vi.hoisted(() => ({ valor: null as unknown }))
vi.mock('../lib/tableroCelular', async (original) => ({
  ...(await original<typeof import('../lib/tableroCelular')>()),
  pedirGanancia: async () => {
    if (ganancias.valor instanceof Error) throw ganancias.valor
    return ganancias.valor
  },
}))

const dia = (hoy: number) => ({ hasta: '2026-12-30T11:10:00.000Z', hoy_centavos: hoy, ayer_centavos: 0, ventas: 2, medios: [], turno: null, ultimo_cierre: null, topes: [] })
const cosas: Record<string, unknown> = { '/api/etiquetas?estado=PENDIENTE': [], '/api/salud/avisos': { avisos: [] }, '/api/cobros-recibidos': { cobros: [], cuentas: [] }, '/api/clientes': { clientes: [] } }

function armar() {
  const respuestas: Record<string, unknown> = { ...cosas, '/api/celular/tablero': dia(5_000) }
  const api = {
    pedir: async (_m: string, ruta: string) => {
      const r = await respuestas[ruta]
      if (r === undefined || r instanceof Error) throw r ?? new ErrorApi('error_interno', 'No se pudo.', 500)
      return r
    },
  } as unknown as Api
  const reloj = { ahora: new Date('2026-12-30T11:10:00.000Z') }
  return { respuestas, reloj, tablero: crearTablero(api, () => reloj.ahora) }
}
const ver = (tablero: ReturnType<typeof crearTablero>, franja: 'conectado' | 'sin_red' = 'conectado') => render(InicioDueno, { props: { tablero, franja, reintentar: () => {} } }).body

describe('tablero', () => {
  it('todo contestó y no hay nada: «Todo al día»', async () => {
    const { tablero } = armar()
    await tablero.cargarInicio()
    const h = ver(tablero)
    for (const t of ['Vendido hoy · 2 ventas', '$50,00', 'La caja está cerrada', 'Nada pendiente. Todo al día.']) expect(h).toContain(t)
  })
  it('algo no contestó: no dice que está todo al día', async () => {
    const { respuestas, tablero } = armar()
    delete respuestas['/api/salud/avisos']
    await tablero.cargarInicio()
    const h = ver(tablero)
    expect(h).toContain('No se pudo revisar todo.')
    expect(h).not.toContain('Todo al día')
  })
  it('sin conexión queda lo último, con su hora', async () => {
    const { respuestas, tablero } = armar()
    await tablero.cargarInicio()
    for (const k of Object.keys(respuestas)) respuestas[k] = new ErrorApi('sin_conexion', 'Sin conexión.', 0)
    await tablero.cargarInicio()
    const h = ver(tablero, 'sin_red')
    for (const t of ['visto a las 08:10', '$50,00']) expect(h).toContain(t)
    for (const t of ['Todo al día', 'Probar de nuevo']) expect(h).not.toContain(t)
  })
  it('sin conexión queda también la ganancia; si el día es nuevo y ella no contestó, no se muestra la vieja', async () => {
    const { respuestas, tablero } = armar()
    const rentabilidad = new ErrorApi('sin_conexion', 'Sin conexión.', 0)
    ganancias.valor = { centavos: 1_200, sinCosto: 0 }
    await tablero.cargarDia()
    expect(tablero.ganancia).toEqual({ centavos: 1_200, sinCosto: 0 })
    ganancias.valor = rentabilidad
    respuestas['/api/celular/tablero'] = rentabilidad
    await tablero.cargarDia()
    expect(tablero.ganancia).toEqual({ centavos: 1_200, sinCosto: 0 })
    respuestas['/api/celular/tablero'] = dia(9_000)
    await tablero.cargarDia()
    expect([tablero.dia?.hoyCentavos, tablero.ganancia]).toEqual([9_000, null])
  })
  it('lo visto ayer, mirado hoy sin conexión, no dice «hoy»', async () => {
    const { respuestas, tablero, reloj } = armar()
    await tablero.cargarInicio()
    reloj.ahora = new Date('2026-12-31T11:00:00.000Z')
    for (const k of Object.keys(respuestas)) respuestas[k] = new ErrorApi('sin_conexion', 'Sin conexión.', 0)
    await tablero.cargarInicio()
    const h = ver(tablero, 'sin_red')
    expect(h).toContain('Vendido el 30/12 · visto a las 08:10')
    expect(h).not.toContain('Vendido hoy')
    const d = render(ElDia, { props: { tablero, franja: 'sin_red', volver: '#/inicio' } }).body
    for (const t of ['Vendido el 30/12', 'El día anterior a esa hora, nada']) expect(d).toContain(t)
    expect(d).not.toContain('Vendido hoy')
  })
  it('entró otra persona: se borra, y lo que contesta tarde no vuelve', async () => {
    const { respuestas, tablero } = armar()
    await tablero.cargarInicio()
    let contestar = (_: unknown): void => {}
    respuestas['/api/celular/tablero'] = new Promise((r) => (contestar = r))
    const tarde = tablero.cargarInicio()
    tablero.olvidar()
    contestar(dia(9_000))
    await tarde
    expect([tablero.dia, tablero.resolver, tablero.ganancia, tablero.visto]).toEqual([null, null, null, null])
  })
})
