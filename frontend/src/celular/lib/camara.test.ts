// T-AND1-02 tanda 2. ADR 0145: el lector usa su propio .wasm, la cámara se apaga al ocultar la app y sin permiso se
// avisa para ofrecer «Escribir el código».
//
// Contrato (frontend/src/celular/lib/camara.ts):
//   ubicarWasm(archivo: string, prefijo: string): string   // el locateFile que se le pasa a zxing-wasm
//   crearCamara({ pedirVideo, documento }): {
//     encender(): Promise<'encendida' | 'sin_permiso' | 'sin_camara'>
//     apagar(): void
//   }
//   pedirVideo: () => Promise<{ getTracks(): { stop(): void }[] }>   // getUserMedia
//   documento: EventTarget con visibilityState
import { describe, expect, it, vi } from 'vitest'
import { crearCamara, ubicarWasm } from './camara'

describe('el .wasm propio', () => {
  it('sale del mismo origen, nunca de un CDN', () => {
    const url = ubicarWasm('zxing_reader.wasm', 'https://fastly.jsdelivr.net/npm/zxing-wasm@3.1.9/dist/reader/')
    expect(url).toMatch(/\.wasm$/)
    expect(url).not.toMatch(/jsdelivr|^https?:|^\/\//)
  })

  it('lo que no es .wasm queda como venía', () => {
    expect(ubicarWasm('otro.js', '/assets/')).toBe('/assets/otro.js')
  })
})

function armar(falla?: string) {
  const paradas: number[] = []
  const documento = Object.assign(new EventTarget(), { visibilityState: 'visible' })
  const pedirVideo = vi.fn(async () => {
    if (falla) throw new DOMException('no', falla)
    const n = pedirVideo.mock.calls.length
    return { getTracks: () => [{ stop: () => void paradas.push(n) }] }
  })
  const ocultar = () => {
    documento.visibilityState = 'hidden'
    documento.dispatchEvent(new Event('visibilitychange'))
  }
  return { camara: crearCamara({ pedirVideo, documento }), paradas, ocultar, pedirVideo }
}

describe('cámara', () => {
  it('al ocultar la app se apaga', async () => {
    const { camara, paradas, ocultar } = armar()
    expect(await camara.encender()).toBe('encendida')
    expect(paradas).toEqual([])
    ocultar()
    expect(paradas).toEqual([1])
  })

  it('al cerrar la pantalla se apaga, una sola vez', async () => {
    const { camara, paradas, ocultar } = armar()
    await camara.encender()
    camara.apagar()
    ocultar()
    expect(paradas).toEqual([1])
  })

  it('cerrada mientras Android preguntaba el permiso: no queda prendida', async () => {
    const { camara, paradas } = armar()
    const pedido = camara.encender()
    camara.apagar()
    await pedido
    expect(paradas).toEqual([1])
  })

  it.each([
    ['NotAllowedError', 'sin_permiso'],
    ['NotFoundError', 'sin_camara'],
  ])('%s: %s', async (falla, quiero) => {
    expect(await armar(falla).camara.encender()).toBe(quiero)
  })
})
