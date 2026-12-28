// «Mostrar el QR» de una factura en el visor del cliente (RF-55, C-Visor-factura). La caja y el visor son dos
// ventanas de la misma PC: se avisan por BroadcastChannel, sin pasar por el backend. El visor contesta «mostrado»
// para que la caja anote la entrega digital solo si de verdad se vio.

export interface FacturaVisor {
  urlQr: string
  /** «Factura C 0003-00001912». */
  titulo: string
  montoCentavos: number
}

const CANAL = 'pos-visor-factura'
export const ESPERA_VISOR_MS = 1200

type Mensaje = { tipo: 'factura'; factura: FacturaVisor } | { tipo: 'mostrada' }

/** Pide al visor que muestre la factura. `false` si no hay visor abierto que conteste. */
export function mostrarEnVisor(factura: FacturaVisor, esperaMs: number = ESPERA_VISOR_MS): Promise<boolean> {
  if (typeof BroadcastChannel === 'undefined') return Promise.resolve(false)
  const canal = new BroadcastChannel(CANAL)
  return new Promise((resolver) => {
    const terminar = (visto: boolean): void => {
      clearTimeout(temporizador)
      canal.close()
      resolver(visto)
    }
    const temporizador = setTimeout(() => terminar(false), esperaMs)
    canal.onmessage = (ev: MessageEvent<Mensaje>) => {
      if (ev.data?.tipo === 'mostrada') terminar(true)
    }
    canal.postMessage({ tipo: 'factura', factura } satisfies Mensaje)
  })
}

/** Del lado del visor. `puede` dice si está en condiciones de mostrarla (no apagado ni sin conexión). */
export function escucharFacturas(puede: () => boolean, alLlegar: (f: FacturaVisor) => void): () => void {
  if (typeof BroadcastChannel === 'undefined') return () => {}
  const canal = new BroadcastChannel(CANAL)
  canal.onmessage = (ev: MessageEvent<Mensaje>) => {
    if (ev.data?.tipo !== 'factura' || !puede()) return
    alLlegar(ev.data.factura)
    canal.postMessage({ tipo: 'mostrada' } satisfies Mensaje)
  }
  return () => canal.close()
}
