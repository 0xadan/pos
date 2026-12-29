// T-AND1-01 tanda 4. RF-23 CP-103 P1: el QR abre «/#vincular=123456». El código se lee y se saca de la barra de
// direcciones antes de mandarlo.
//
// Contrato (frontend/src/celular/lib/enlace.ts):
//   tomarCodigo(ubicacion: { hash, pathname, search }, historial: { replaceState }): string | null  // síncrona
//   limpiarCodigo(texto): string        // solo números, hasta 6
//   puedeVincular(codigo, nombre): boolean
import { describe, expect, it, vi } from 'vitest'
import { limpiarCodigo, puedeVincular, tomarCodigo } from './enlace'

const ubicacion = (hash: string) => ({ hash, pathname: '/', search: '' })

describe('código del enlace', () => {
  it('lo lee y ya lo borró de la dirección al devolverlo', () => {
    const replaceState = vi.fn()
    expect(tomarCodigo(ubicacion('#vincular=123456'), { replaceState })).toBe('123456')
    expect(replaceState).toHaveBeenCalledTimes(1)
    expect(replaceState.mock.calls[0][2]).toBe('/')
  })

  it('conserva los ceros de adelante', () => {
    expect(tomarCodigo(ubicacion('#vincular=004021'), { replaceState: vi.fn() })).toBe('004021')
  })

  it.each(['#vincular=12345', '#vincular=1234567', '#vincular=abcdef', '#vincular='])('«%s» no sirve, pero igual se borra', (hash) => {
    const replaceState = vi.fn()
    expect(tomarCodigo(ubicacion(hash), { replaceState })).toBeNull()
    expect(replaceState).toHaveBeenCalledTimes(1)
  })

  it.each(['', '#/', '#/mas', '#otra=123456'])('«%s» no es un enlace para vincular: no toca la dirección', (hash) => {
    const replaceState = vi.fn()
    expect(tomarCodigo(ubicacion(hash), { replaceState })).toBeNull()
    expect(replaceState).not.toHaveBeenCalled()
  })
})

describe('el campo del código y el botón «Vincular»', () => {
  it.each([
    ['482 913', '482913'],
    [' 482-913 ', '482913'],
    ['48a2', '482'],
    ['48291399', '482913'],
    ['', ''],
  ])('«%s» queda «%s»', (escrito, quiero) => {
    expect(limpiarCodigo(escrito)).toBe(quiero)
  })

  it('apagado hasta que estén los 6 números y el nombre', () => {
    expect(puedeVincular('482 913', 'Celular de Marta')).toBe(true)
    expect(puedeVincular('48291', 'Celular de Marta')).toBe(false)
    expect(puedeVincular('482913', '   ')).toBe(false)
    expect(puedeVincular('', '')).toBe(false)
  })
})
