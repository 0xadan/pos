// RF-56 (T-PC5-04, tanda 1): acceso a la cámara. Todo falla hacia «sin cámara» (el panel ofrece Reintentar y
// Subir foto); la captura sale como JPEG de calidad 0,9; detener apaga la cámara.
import { describe, expect, it, vi } from 'vitest'
import { abrirCamara, capturarJPEG, detener } from './webcam'

const flujo = (pistas: Array<{ stop: () => void }>) => ({ getTracks: () => pistas }) as unknown as MediaStream

describe('abrirCamara', () => {
  it('devuelve el stream y pide solo video', async () => {
    const s = flujo([])
    const getUserMedia = vi.fn(async () => s)
    const r = await abrirCamara({ getUserMedia })
    expect(r).toEqual({ stream: s })
    const pedido = (getUserMedia.mock.calls[0] as unknown as [MediaStreamConstraints])[0]
    expect(pedido.audio).toBe(false)
    expect(pedido.video).toBeTruthy()
  })

  it('sin mediaDevices → sin_camara', async () => {
    expect(await abrirCamara(undefined)).toEqual({ error: 'sin_camara' })
  })

  it.each(['NotFoundError', 'NotAllowedError', 'NotReadableError', 'OverconstrainedError'])('%s → sin_camara', async (nombre) => {
    const getUserMedia = vi.fn(async () => {
      throw new DOMException('x', nombre)
    })
    expect(await abrirCamara({ getUserMedia })).toEqual({ error: 'sin_camara' })
  })

  it('cualquier otro rechazo también → sin_camara', async () => {
    expect(await abrirCamara({ getUserMedia: async () => Promise.reject(new Error('raro')) })).toEqual({ error: 'sin_camara' })
  })
})

describe('capturarJPEG', () => {
  it('dibuja el cuadro actual en un canvas del tamaño del video y pide JPEG a 0,9', async () => {
    const dibujar = vi.fn()
    const blob = new Blob([new Uint8Array([0xff, 0xd8])], { type: 'image/jpeg' })
    const canvas = {
      width: 0,
      height: 0,
      getContext: () => ({ drawImage: dibujar }),
      toBlob: (cb: (b: Blob | null) => void, tipo?: string, calidad?: number) => {
        expect(tipo).toBe('image/jpeg')
        expect(calidad).toBe(0.9)
        cb(blob)
      },
    }
    const video = { videoWidth: 640, videoHeight: 480 } as HTMLVideoElement
    expect(await capturarJPEG(video, () => canvas as unknown as HTMLCanvasElement)).toBe(blob)
    expect(canvas.width).toBe(640)
    expect(canvas.height).toBe(480)
    expect(dibujar).toHaveBeenCalledWith(video, 0, 0, 640, 480)
  })

  it('video sin cuadros (0×0) o toBlob nulo → null', async () => {
    const vacio = { width: 0, height: 0, getContext: () => ({ drawImage: vi.fn() }), toBlob: (cb: (b: Blob | null) => void) => cb(null) }
    expect(await capturarJPEG({ videoWidth: 0, videoHeight: 0 } as HTMLVideoElement, () => vacio as unknown as HTMLCanvasElement)).toBeNull()
    expect(await capturarJPEG({ videoWidth: 640, videoHeight: 480 } as HTMLVideoElement, () => vacio as unknown as HTMLCanvasElement)).toBeNull()
  })
})

describe('detener', () => {
  it('para todas las pistas', () => {
    const a = { stop: vi.fn() }
    const b = { stop: vi.fn() }
    detener(flujo([a, b]))
    expect(a.stop).toHaveBeenCalledTimes(1)
    expect(b.stop).toHaveBeenCalledTimes(1)
  })
})
