// RF-57 HU-11 @PC-5 T-PC5-02: portapapeles y red, con el entorno inyectado (nunca el navegador real).
//
// Contrato (lib/publicar/portapapeles.ts):
//   export interface EntornoPortapapeles {
//     clipboard?: { write(items: unknown[]): Promise<void>; writeText(t: string): Promise<void> }
//     ClipboardItem?: new (datos: Record<string, Blob>) => unknown
//   }
//   export function copiarImagen(blob: Blob, entorno?: EntornoPortapapeles): Promise<boolean>   // por defecto navigator/globalThis
//   export function copiarTexto(texto: string, entorno?: EntornoPortapapeles): Promise<boolean>
//   export function hayInternet(entorno?: { onLine?: boolean }): boolean                         // por defecto navigator
//   export function suscribirRed(alCambiar: (enLinea: boolean) => void, objetivo?: EventTarget): () => void  // por defecto window; devuelve «desuscribir»
import { describe, expect, it, vi } from 'vitest'
import { copiarImagen, copiarTexto, hayInternet, suscribirRed } from './portapapeles'

class ItemFalso {
  constructor(readonly datos: Record<string, Blob>) {}
}

const png = () => new Blob([new Uint8Array([137, 80, 78, 71])], { type: 'image/png' })

describe('copiarImagen (RF-57)', () => {
  it('escribe un ClipboardItem con image/png y devuelve true', async () => {
    const write = vi.fn(async (_: unknown[]) => {})
    const b = png()
    expect(await copiarImagen(b, { clipboard: { write, writeText: async () => {} }, ClipboardItem: ItemFalso })).toBe(true)
    expect(write).toHaveBeenCalledTimes(1)
    const items = write.mock.calls[0][0] as ItemFalso[]
    expect(items).toHaveLength(1)
    expect(Object.keys(items[0].datos)).toEqual(['image/png'])
    expect(items[0].datos['image/png']).toBe(b)
  })
  it('sin clipboard o sin ClipboardItem → false, sin tirar', async () => {
    expect(await copiarImagen(png(), {})).toBe(false)
    expect(await copiarImagen(png(), { clipboard: { write: async () => {}, writeText: async () => {} } })).toBe(false)
    expect(await copiarImagen(png(), { ClipboardItem: ItemFalso })).toBe(false)
  })
  it('el portapapeles rechaza → false', async () => {
    const write = vi.fn(async () => {
      throw new DOMException('no permitido', 'NotAllowedError')
    })
    expect(await copiarImagen(png(), { clipboard: { write, writeText: async () => {} }, ClipboardItem: ItemFalso })).toBe(false)
  })
})

describe('copiarTexto (RF-57)', () => {
  it('escribe el texto tal cual (con salto de línea) y devuelve true', async () => {
    const writeText = vi.fn(async (_: string) => {})
    const t = '¡Oferta! 2 Yogures Tregar 900ml a $3.500\nVálido del 18/12 al 20/12.'
    expect(await copiarTexto(t, { clipboard: { write: async () => {}, writeText } })).toBe(true)
    expect(writeText).toHaveBeenCalledWith(t)
  })
  it('sin clipboard → false; rechazo → false', async () => {
    expect(await copiarTexto('hola', {})).toBe(false)
    const writeText = vi.fn(async () => {
      throw new Error('rechazado')
    })
    expect(await copiarTexto('hola', { clipboard: { write: async () => {}, writeText } })).toBe(false)
  })
})

describe('hayInternet y suscribirRed (HU-11 sin internet)', () => {
  it('hayInternet refleja onLine', () => {
    expect(hayInternet({ onLine: true })).toBe(true)
    expect(hayInternet({ onLine: false })).toBe(false)
  })
  it('suscribirRed avisa false en «offline» y true en «online»; desuscribir corta los avisos', () => {
    const objetivo = new EventTarget()
    const avisos: boolean[] = []
    const desuscribir = suscribirRed((v) => avisos.push(v), objetivo)
    objetivo.dispatchEvent(new Event('offline'))
    objetivo.dispatchEvent(new Event('online'))
    expect(avisos).toEqual([false, true])
    desuscribir()
    objetivo.dispatchEvent(new Event('offline'))
    expect(avisos).toEqual([false, true])
  })
})
