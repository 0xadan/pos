// Enter con un botón enfocado dentro de un modal: acciona ese botón y no confirma el modal
// (si no, «Identificar cliente» + Enter registraba el cobro sin receptor). Los botones que no
// toman foco (tabindex="-1", como el segmentado) y el botón principal quedan afuera.
export interface BotonMirado {
  tagName: string
  disabled?: boolean
  dataset: { testid?: string; primario?: string }
  getAttribute(nombre: string): string | null
  closest(selector: string): unknown
  click(): void
}

export function botonAActivar<T extends BotonMirado>(activo: T | null): T | null {
  if (activo === null || activo.tagName !== 'BUTTON') return null
  if (activo.disabled === true) return null
  if (activo.getAttribute('tabindex') === '-1') return null
  if (activo.closest('[role="dialog"]') === null) return null
  if (activo.dataset.primario !== undefined) return null
  const id = activo.dataset.testid ?? ''
  if (id.startsWith('boton-confirmar') && id !== 'boton-confirmar-a-mano') return null
  return activo
}
