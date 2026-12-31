// T-AND1-02 tanda 5, CP-105, RF-91 (lámina 04d «Inicio»): Inicio no pide nada que traiga plata del negocio.
//
// Contrato (frontend/src/celular/lib/inicioCelular.ts):
//   cargarInicio(api, hoy): Promise<{ notas: NotaTurno[]; etiquetas: number; vencen: { cantidad; vencidos } }>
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

const producto = (id: number, vence_el: string) => ({
  id, referencia: null, nombre: `Yogur ${id}`, marca: null, categoria_id: 1, proveedor_id: null, tipo: 'NORMAL', codigo_generico: null, plu: null,
  precio_venta_centavos: 100_000, precio_kg_centavos: null, margen_estimado_pb: null, precio_actualizado_en: '2026-12-01T10:00:00.000Z', activo: true,
  created_at: '2026-12-01T10:00:00.000Z', updated_at: '2026-12-01T10:00:00.000Z', deleted_at: null, foto_url: null, contenido_milesimas: null,
  unidad_contenido: null, stock_milesimas: null, vence_el,
})

describe('datos de Inicio', () => {
  it('solo notas pendientes, etiquetas y cuántos vencen (RF-79)', async () => {
    const pedidos: string[] = []
    const r = await cargarInicio({
      pedir: async <T>(metodo: string, ruta: string): Promise<T> => {
        pedidos.push(`${metodo} ${ruta}`)
        if (ruta.startsWith('/api/notas-turno'))
          return { notas: [{ id: 1, texto: 'Llamar al sodero.', creada_por: 'Marta', creada_en: '2026-12-29T11:05:00.000Z', hecha: false, hecha_por: null, hecha_en: null }] } as T
        if (ruta.startsWith('/api/productos')) return [producto(1, '2026-12-31'), producto(2, '2026-12-28'), producto(3, '2026-12-30')] as T
        return [etiqueta(1), etiqueta(2)] as T
      },
    }, '2026-12-30')
    expect(r.vencen).toEqual({ cantidad: 3, vencidos: 1 })
    expect(r.etiquetas).toBe(2)
    expect(r.notas.map((n) => n.texto)).toEqual(['Llamar al sodero.'])
    expect(pedidos.sort()).toEqual(['GET /api/etiquetas?estado=PENDIENTE', 'GET /api/notas-turno?estado=pendientes', 'GET /api/productos?revisar=por_vencer'])
  })
  it('si falla solo lo que vence, las notas y las etiquetas se ven igual', async () => {
    const r = await cargarInicio({
      pedir: async <T>(_metodo: string, ruta: string): Promise<T> => {
        if (ruta.startsWith('/api/productos')) throw new Error('no se pudo')
        return (ruta.startsWith('/api/notas-turno') ? { notas: [] } : [etiqueta(1)]) as T
      },
    })
    expect(r).toEqual({ notas: [], etiquetas: 1, vencen: undefined })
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
