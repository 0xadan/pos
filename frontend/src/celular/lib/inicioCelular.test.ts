// T-AND1-02 tanda 5, CP-105, RF-91 (lámina 04d «Inicio»): Inicio no pide nada que traiga plata del negocio.
//
// Contrato (frontend/src/celular/lib/inicioCelular.ts):
//   cargarInicio(api: Pick<ApiCelular,'pedir'>): Promise<{ notas: NotaTurno[]; etiquetas: number }>
import { describe, expect, it } from 'vitest'
import { cargarInicio, cargarInicioEncargado } from './inicioCelular'

const etiqueta = (id: number) => ({
  id,
  producto_id: id,
  nombre: 'Yerba',
  motivo: 'MANUAL',
  estado: 'PENDIENTE',
  impresa_en: null,
  created_at: '2026-12-29T10:00:00.000Z',
  updated_at: '2026-12-29T10:00:00.000Z',
})

describe('datos de Inicio', () => {
  it('solo notas pendientes y etiquetas', async () => {
    const pedidos: string[] = []
    const r = await cargarInicio({
      pedir: async <T>(metodo: string, ruta: string): Promise<T> => {
        pedidos.push(`${metodo} ${ruta}`)
        if (ruta.startsWith('/api/notas-turno'))
          return { notas: [{ id: 1, texto: 'Llamar al sodero.', creada_por: 'Marta', creada_en: '2026-12-29T11:05:00.000Z', hecha: false, hecha_por: null, hecha_en: null }] } as T
        return [etiqueta(1), etiqueta(2)] as T
      },
    })
    expect(r.etiquetas).toBe(2)
    expect(r.notas.map((n) => n.texto)).toEqual(['Llamar al sodero.'])
    expect(pedidos.sort()).toEqual(['GET /api/etiquetas?estado=PENDIENTE', 'GET /api/notas-turno?estado=pendientes'])
  })
})

describe('Inicio común del Encargado (lámina 04f)', () => {
  it('etiquetas y lo que espera al Dueño; nunca notas, avisos ni ventas', async () => {
    const pedidos: string[] = []
    const r = await cargarInicioEncargado({
      pedir: async <T>(metodo: string, ruta: string): Promise<T> => {
        pedidos.push(`${metodo} ${ruta}`)
        if (ruta === '/api/celular/ofertas') return { ofertas: [{ id: 1 }, { id: 2 }] } as T
        if (ruta === '/api/celular/pedidos') throw new Error('todavía no')
        return [etiqueta(1)] as T
      },
    })
    expect(r).toEqual({ etiquetas: 1, ofertas: 2, pedidos: 0 })
    expect(pedidos.sort()).toEqual(['GET /api/celular/ofertas', 'GET /api/celular/pedidos', 'GET /api/etiquetas?estado=PENDIENTE'])
  })
})
