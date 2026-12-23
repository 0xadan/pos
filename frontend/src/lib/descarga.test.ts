// Descarga de archivos del backend (RF-89, RF-76): el aviso de «descargado» solo sale si el fetch anduvo.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from './api'
import { descargarArchivo } from './descarga'

describe('descargarArchivo', () => {
  it('usa el nombre de Content-Disposition y, sin él, el de por defecto', async () => {
    const con = vi.fn(async () => new Response('a;b', { status: 200, headers: { 'Content-Disposition': 'attachment; filename="control-2026-12-01-a-2026-12-07.csv"' } }))
    const r = await descargarArchivo(con as unknown as typeof fetch, '/x', 'control.csv')
    expect(r.nombre).toBe('control-2026-12-01-a-2026-12-07.csv')
    expect(await r.blob.text()).toBe('a;b')
    const sin = vi.fn(async () => new Response('a;b', { status: 200 }))
    expect((await descargarArchivo(sin as unknown as typeof fetch, '/x', 'control.csv')).nombre).toBe('control.csv')
  })

  it('con 500 o sin red tira ErrorApi (nunca devuelve un archivo)', async () => {
    const f500 = vi.fn(async () => new Response(JSON.stringify({ error: { codigo: 'x', mensaje: 'Falló.' } }), { status: 500 }))
    await expect(descargarArchivo(f500 as unknown as typeof fetch, '/x', 'a.csv')).rejects.toMatchObject({ estado: 500, message: 'Falló.' })
    const sinRed = vi.fn(async () => {
      throw new TypeError('network')
    })
    await expect(descargarArchivo(sinRed as unknown as typeof fetch, '/x', 'a.csv')).rejects.toBeInstanceOf(ErrorApi)
  })
})
