// Origin que el proxy de Vite (make dev) manda al backend. El backend exige
// Host y Origin exactos (ProtegerOrigen, ADR 0003/0010). Solo se reescribe si
// falta o si es exactamente el de Vite (http://127.0.0.1:5173); cualquier
// otro Origin (incluido uno vacío o repetido) se deja tal cual para que el
// backend responda 403. Así el proxy no anula ProtegerOrigen en desarrollo
// (revisión ronda 1, ítem 1). Pura, sin Node ni DOM. T-PC1-08.

export const ORIGEN_VITE = 'http://127.0.0.1:5173'
export const ORIGEN_BACKEND = 'http://127.0.0.1:7070'

/**
 * Origin a poner en el pedido al backend, o null si hay que dejar el que vino.
 * `actual` es la cabecera tal como llegó del navegador (undefined si falta;
 * arreglo si vino repetida).
 */
export function origenParaBackend(actual: string | string[] | undefined, backend = ORIGEN_BACKEND): string | null {
  if (actual === undefined) return backend
  if (actual === ORIGEN_VITE) return backend
  return null
}

export interface PedidoProxy {
  setHeader(nombre: string, valor: string): void
}

export interface PedidoEntrante {
  headers: Record<string, string | string[] | undefined>
}

/** Para proxyReq / proxyReqWs: reescribe Origin solo si corresponde. */
export function ajustarOrigen(saliente: PedidoProxy, entrante: PedidoEntrante, backend = ORIGEN_BACKEND): void {
  const nuevo = origenParaBackend(entrante.headers.origin, backend)
  if (nuevo !== null) saliente.setHeader('origin', nuevo)
}
