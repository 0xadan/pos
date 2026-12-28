// HU-15 @PC-6 (parte de precio), RF-45: cliente de GET /api/productos/desactualizados (solo Dueño).
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClientePrecios, parsearDesactualizados, urlDesactualizados } from './preciosDesactualizadosApi'

const FILA = {
  producto_id: 7, nombre: 'Arroz Gallo Oro 1 kg', marca: 'Gallo', referencia: null, tipo: 'NORMAL', categoria_id: 3, categoria_nombre: 'Almacén',
  rubro_nombre: 'Almacén', precio_venta_centavos: 190000, precio_kg_centavos: null, precio_actualizado_en: '2026-11-03T12:00:00Z', dias_sin_cambio: 45,
}

describe('parsearDesactualizados', () => {
  it('mapea días, total y filas sin perder campos', () => {
    const r = parsearDesactualizados({ dias: 30, actualizado_antes_de: '2026-11-18T12:00:00Z', total: 14, productos: [FILA] })
    expect(r).toMatchObject({ dias: 30, actualizadoAntesDe: '2026-11-18T12:00:00Z', total: 14 })
    expect(r.productos[0]).toEqual({
      productoId: 7, nombre: 'Arroz Gallo Oro 1 kg', marca: 'Gallo', referencia: null, tipo: 'NORMAL', categoriaId: 3, categoriaNombre: 'Almacén',
      rubroNombre: 'Almacén', precioVentaCentavos: 190000, precioKgCentavos: null, precioActualizadoEn: '2026-11-03T12:00:00Z', diasSinCambio: 45, costoVariacionPb: null,
    })
  })
  it('un pesable trae el precio por kilo', () => {
    const r = parsearDesactualizados({ productos: [{ ...FILA, tipo: 'PESABLE', precio_venta_centavos: null, precio_kg_centavos: 960000 }] })
    expect(r.productos[0]).toMatchObject({ tipo: 'PESABLE', precioVentaCentavos: null, precioKgCentavos: 960000 })
  })
  it('sin lista da [] y un tipo raro queda NORMAL', () => {
    expect(parsearDesactualizados({ dias: 30, total: 0 }).productos).toEqual([])
    expect(parsearDesactualizados({ productos: [{ ...FILA, tipo: 'raro' }] }).productos[0].tipo).toBe('NORMAL')
    expect(parsearDesactualizados(null)).toMatchObject({ dias: 0, total: 0, productos: [] })
  })
})

describe('urlDesactualizados', () => {
  it('sin parámetros no manda query; con ellos, desde y límite', () => {
    expect(urlDesactualizados()).toBe('/api/productos/desactualizados')
    expect(urlDesactualizados(100, 100)).toBe('/api/productos/desactualizados?desde=100&limite=100')
    expect(urlDesactualizados(undefined, 1)).toBe('/api/productos/desactualizados?limite=1')
  })
})

describe('crearClientePrecios', () => {
  it('pide con GET y parsea', async () => {
    const f = vi.fn(async (..._a: unknown[]) => new Response(JSON.stringify({ dias: 7, total: 1, productos: [FILA] }), { status: 200, headers: { 'Content-Type': 'application/json' } }))
    const c = crearClientePrecios(crearApi({ fetch: f as unknown as typeof fetch }))
    const r = await c.obtener(0, 100)
    expect(r.dias).toBe(7)
    expect(f.mock.calls[0][0]).toBe('/api/productos/desactualizados?desde=0&limite=100')
    expect((f.mock.calls[0] as unknown as [string, RequestInit])[1].method).toBe('GET')
  })
  it('un 403 llega como ErrorApi con el mensaje del backend', async () => {
    const f = vi.fn(async () => new Response(JSON.stringify({ error: { codigo: 'sin_permiso', mensaje: 'Esto lo puede hacer solo el Dueño.' } }), { status: 403, headers: { 'Content-Type': 'application/json' } }))
    const c = crearClientePrecios(crearApi({ fetch: f as unknown as typeof fetch }))
    await expect(c.obtener()).rejects.toMatchObject({ estado: 403, codigo: 'sin_permiso' })
    await expect(c.obtener()).rejects.toBeInstanceOf(ErrorApi)
  })
})
