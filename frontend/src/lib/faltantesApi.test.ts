// RF-18, RF-30, HU-14, CP-87 (T-NUE-136): cliente y textos de «Se acabó».
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteFaltantes, diaAnotado, textoAnotado, textoFueraDelBorrador } from './faltantesApi'

const MARCA = { producto_id: 12, anotado_en: '2026-12-24T12:00:00.000Z', usuario_id: 2, usuario_nombre: 'Marta' }

function clienteCon(estado: number, cuerpo?: unknown) {
  const fetch = vi.fn(async (_ruta: string, _init?: RequestInit) => new Response(cuerpo === undefined ? null : JSON.stringify(cuerpo), { status: estado }))
  return { fetch, cliente: crearClienteFaltantes(crearApi({ fetch: fetch as unknown as typeof globalThis.fetch })) }
}

describe('cliente de «Se acabó» (RF-18, CP-87)', () => {
  it('lista las marcas vigentes', async () => {
    const { cliente, fetch } = clienteCon(200, [MARCA])
    expect(await cliente.listar()).toEqual([{ productoId: 12, anotadoEn: MARCA.anotado_en, usuarioNombre: 'Marta', nivel: 'ACABADO' }])
    expect(fetch.mock.calls[0][0]).toBe('/api/faltantes')
  })

  it('anota sin cuerpo (ni PIN, ni motivo, ni cantidad) y quita con DELETE', async () => {
    const a = clienteCon(201, MARCA)
    expect((await a.cliente.anotar(12)).usuarioNombre).toBe('Marta')
    expect(a.fetch.mock.calls[0][0]).toBe('/api/productos/12/faltante')
    expect(a.fetch.mock.calls[0][1]).toMatchObject({ method: 'POST' })
    expect(a.fetch.mock.calls[0][1]?.body).toBeUndefined()
    const q = clienteCon(204)
    await q.cliente.quitar(12)
    expect(q.fetch.mock.calls[0]).toMatchObject(['/api/productos/12/faltante', { method: 'DELETE' }])
  })

  it('RF-18: «Queda poco» va con su nivel y vuelve con él', async () => {
    const { cliente, fetch } = clienteCon(201, { ...MARCA, nivel: 'POCO' })
    expect((await cliente.anotar(12, 'POCO')).nivel).toBe('POCO')
    expect(JSON.parse(String(fetch.mock.calls[0][1]?.body))).toEqual({ nivel: 'POCO' })
  })

  it('una respuesta que no se entiende es un error, no una marca rota', async () => {
    await expect(clienteCon(200, [{ ...MARCA, anotado_en: 'ayer' }]).cliente.listar()).rejects.toBeInstanceOf(ErrorApi)
    await expect(clienteCon(200, {}).cliente.listar()).rejects.toBeInstanceOf(ErrorApi)
  })
})

describe('textos', () => {
  it('«Anotado hoy» o «Anotado el 24/12», en hora de Buenos Aires', () => {
    // 01:30 UTC del 25 todavía es 24 en Buenos Aires.
    expect(textoAnotado('2026-12-25T01:30:00Z', new Date('2026-12-25T02:59:00Z'))).toBe('Anotado hoy')
    expect(textoAnotado('2026-12-25T01:30:00Z', new Date('2026-12-25T03:00:00Z'))).toBe('Anotado el 24/12')
  })

  it('cuántos anotados le faltan al borrador', () => {
    expect(textoFueraDelBorrador(0)).toBeNull()
    expect(textoFueraDelBorrador(1)).toBe('1 anotado no está en el borrador.')
    expect(textoFueraDelBorrador(2)).toBe('2 anotados no están en el borrador.')
  })
})

describe('diaAnotado, en hora de Buenos Aires', () => {
  it.each([
    ['2026-12-25T02:59:00Z', 'hoy'],
    ['2026-12-25T03:00:00Z', 'ayer'],
    ['2026-12-26T03:00:00Z', '24/12'],
  ])('mirado %s → %s', (ahora, quiero) => expect(diaAnotado('2026-12-25T01:30:00Z', new Date(ahora))).toBe(quiero))
})
