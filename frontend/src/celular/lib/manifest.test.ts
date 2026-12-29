// T-AND1-01 tanda 4. RF-23: lo que Chrome pide para instalar la app (01b-investigacion §4). Lee los archivos reales de
// frontend/public/celular.
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'

const PUBLICO = new URL('../../../public/', import.meta.url)
const leer = (ruta: string) => readFileSync(new URL(ruta, PUBLICO))

interface Icono {
  src: string
  sizes: string
  type: string
  purpose?: string
}

const manifest = () =>
  JSON.parse(leer('celular/manifest.webmanifest').toString('utf8')) as {
    name: string
    short_name?: string
    start_url: string
    scope?: string
    display: string
    prefer_related_applications?: boolean
    icons: Icono[]
  }

describe('manifest de la app del celular', () => {
  it('nombre, arranque en «/» y sin barra del navegador', () => {
    const m = manifest()
    expect(m.name).toBe('El Molino')
    expect(m.start_url).toBe('/')
    expect(m.scope ?? '/').toBe('/')
    expect(m.display).toBe('standalone')
    expect(m.prefer_related_applications ?? false).toBe(false)
  })

  it.each([
    ['/celular/icono-192.png', 192, 'any'],
    ['/celular/icono-512.png', 512, 'any'],
    ['/celular/icono-maskable-512.png', 512, 'maskable'],
  ])('%s: declarado y es un PNG de %i px', (src, lado, proposito) => {
    const icono = manifest().icons.find((i) => i.src === src)
    expect(icono).toMatchObject({ sizes: `${lado}x${lado}`, type: 'image/png' })
    expect(icono?.purpose ?? 'any').toBe(proposito)
    const png = leer(src.slice(1))
    expect(png.subarray(1, 4).toString('latin1')).toBe('PNG')
    expect([png.readUInt32BE(16), png.readUInt32BE(20)]).toEqual([lado, lado])
  })
})
