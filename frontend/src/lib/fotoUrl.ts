// Regla única de la ruta de foto de un producto (RF-56): módulo puro, sin cliente HTTP, para que la caja
// (lib/panel.ts) no arrastre el cliente de fotos.

/** Solo rutas propias de la foto: `/api/productos/<id>/foto` con o sin `?v=…`. Cualquier otra cosa es null. */
export function fotoUrlPropia(v: unknown): string | null {
  return typeof v === 'string' && /^\/api\/productos\/[1-9][0-9]*\/foto(\?v=[A-Za-z0-9]+)?$/.test(v) ? v : null
}
