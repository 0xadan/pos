// Portapapeles y red de «Publicar» (RF-57, HU-11). El entorno se inyecta para probarlo sin navegador; nada tira:
// cualquier falla es `false` y el modal avisa.
export interface EntornoPortapapeles {
  clipboard?: { write(items: unknown[]): Promise<void>; writeText(t: string): Promise<void> }
  ClipboardItem?: new (datos: Record<string, Blob>) => unknown
}

function entornoReal(): EntornoPortapapeles {
  const g = globalThis as unknown as { navigator?: { clipboard?: EntornoPortapapeles['clipboard'] }; ClipboardItem?: EntornoPortapapeles['ClipboardItem'] }
  return { clipboard: g.navigator?.clipboard, ClipboardItem: g.ClipboardItem }
}

export async function copiarImagen(blob: Blob, entorno: EntornoPortapapeles = entornoReal()): Promise<boolean> {
  const { clipboard, ClipboardItem } = entorno
  if (!clipboard || !ClipboardItem) return false
  try {
    await clipboard.write([new ClipboardItem({ 'image/png': blob })])
    return true
  } catch {
    return false
  }
}

export async function copiarTexto(texto: string, entorno: EntornoPortapapeles = entornoReal()): Promise<boolean> {
  if (!entorno.clipboard) return false
  try {
    await entorno.clipboard.writeText(texto)
    return true
  } catch {
    return false
  }
}

export function hayInternet(entorno: { onLine?: boolean } = globalThis.navigator): boolean {
  return entorno?.onLine !== false
}

/** Avisa `true` en «online» y `false` en «offline». Devuelve la baja. */
export function suscribirRed(alCambiar: (enLinea: boolean) => void, objetivo: EventTarget = window): () => void {
  const enLinea = () => alCambiar(true)
  const sinLinea = () => alCambiar(false)
  objetivo.addEventListener('online', enLinea)
  objetivo.addEventListener('offline', sinLinea)
  return () => {
    objetivo.removeEventListener('online', enLinea)
    objetivo.removeEventListener('offline', sinLinea)
  }
}
