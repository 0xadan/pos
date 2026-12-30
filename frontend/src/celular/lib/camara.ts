// La cámara del escáner (ADR 0145): zxing-wasm con su .wasm servido por la propia app, y apagada al ocultarla.
import wasmUrl from 'zxing-wasm/reader/zxing_reader.wasm?url'
import { normalizar, type Formato } from './lecturas'

export function ubicarWasm(archivo: string, prefijo: string): string {
  return archivo.endsWith('.wasm') ? wasmUrl : prefijo + archivo
}

interface Pista {
  stop(): void
}

export interface Flujo {
  getTracks(): Pista[]
}

export type EstadoCamara = 'encendida' | 'sin_permiso' | 'sin_camara'

export function crearCamara<F extends Flujo>(op: {
  pedirVideo: () => Promise<F>
  documento: EventTarget & { visibilityState: string }
}) {
  let flujo: F | null = null
  // Cada apagado invalida el pedido que todavía no volvió (Android preguntando el permiso).
  let pedido = 0

  const parar = (f: F) => f.getTracks().forEach((t) => t.stop())
  const alOcultar = () => {
    if (op.documento.visibilityState === 'hidden') apagar()
  }
  function apagar(): void {
    pedido++
    op.documento.removeEventListener('visibilitychange', alOcultar)
    if (flujo !== null) parar(flujo)
    flujo = null
  }

  return {
    async encender(): Promise<EstadoCamara> {
      apagar()
      const mio = pedido
      let nuevo: F
      try {
        nuevo = await op.pedirVideo()
      } catch (e) {
        const nombre = (e as { name?: string }).name
        return nombre === 'NotAllowedError' || nombre === 'SecurityError' ? 'sin_permiso' : 'sin_camara'
      }
      if (mio !== pedido || op.documento.visibilityState === 'hidden') {
        parar(nuevo)
        return 'encendida'
      }
      flujo = nuevo
      op.documento.addEventListener('visibilitychange', alOcultar)
      return 'encendida'
    },
    apagar,
    flujo: (): F | null => flujo,
  }
}

/** Lee los códigos de un cuadro. El lector (y su .wasm) se cargan recién la primera vez. */
export async function leerCuadro(cuadro: ImageData): Promise<{ codigo: string; formato: Formato } | null> {
  const { prepareZXingModule, readBarcodes } = await import('zxing-wasm/reader')
  await prepareZXingModule({ overrides: { locateFile: ubicarWasm }, fireImmediately: true })
  const [r] = await readBarcodes(cuadro, { formats: ['EAN13', 'EAN8', 'UPCA', 'UPCE'], maxNumberOfSymbols: 1 })
  return r ? normalizar(r.text, r.format as Formato) : null
}
