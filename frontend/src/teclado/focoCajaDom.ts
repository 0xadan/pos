// Cableado de focoCaja.ts con el DOM (T-DIS-15). Tres formas de que la caja no dependa del cursor:
//   - al soltar el puntero en una zona sin función, al perder el foco (focusout sin destino) y al volver a la
//     ventana, el foco vuelve al campo de la caja (Código, o el buscador con la Búsqueda abierta);
//   - si igual llega una tecla imprimible con el foco fuera de un campo, el foco pasa al campo ANTES de que el
//     navegador la entregue: el mismo evento escribe una sola vez (no se reenvía ni se crea otra tecla);
//   - todo se apaga con un modal, un menú o un cobro abierto (`activo()`) o con un diálogo en el DOM (RN-15).
// Se instala ANTES que el lector (lectorDom): su oyente de captura corre primero y el detector ve ya el campo con foco,
// así el primer carácter de una ráfaga no queda dentro del valor «de antes». Se prueba con Playwright.
import { debeRecuperarFoco, teclaParaCampo } from './focoCaja'

export interface OpcionesFocoCaja {
  /** Turno abierto y sin modal, menú ni cobro (la caja está en Escaneo o Búsqueda a secas). */
  activo: () => boolean
  /** Pone el foco en Código (o en el buscador). */
  enfocar: () => void
}

const INTERACTIVOS = 'a, button, input, textarea, select, summary, label, [contenteditable], [role="button"], [role="option"], [role="menuitem"], [role="tab"]'

export function instalarFocoCaja(op: OpcionesFocoCaja): () => void {
  const hayDialogo = (): boolean => document.querySelector('[role="dialog"], [aria-modal="true"]') !== null

  function recuperar(): void {
    // Después del cambio de foco: lo que quedó es lo que cuenta.
    setTimeout(() => {
      if (!op.activo() || hayDialogo()) return
      if (debeRecuperarFoco(document.activeElement)) op.enfocar()
    }, 0)
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.defaultPrevented || !op.activo() || hayDialogo()) return
    if (teclaParaCampo(ev, document.activeElement)) op.enfocar()
  }
  function alSoltar(ev: PointerEvent): void {
    if (ev.target instanceof Element && ev.target.closest(INTERACTIVOS) !== null) return
    const sel = document.getSelection()
    if (sel !== null && !sel.isCollapsed) return
    recuperar()
  }
  function alPerderFoco(ev: FocusEvent): void {
    if (ev.relatedTarget === null) recuperar()
  }
  function alVolver(): void {
    if (document.visibilityState === 'visible') recuperar()
  }

  window.addEventListener('keydown', alTeclear, { capture: true })
  document.addEventListener('pointerup', alSoltar)
  document.addEventListener('focusout', alPerderFoco)
  window.addEventListener('focus', alVolver)
  document.addEventListener('visibilitychange', alVolver)
  return () => {
    window.removeEventListener('keydown', alTeclear, { capture: true })
    document.removeEventListener('pointerup', alSoltar)
    document.removeEventListener('focusout', alPerderFoco)
    window.removeEventListener('focus', alVolver)
    document.removeEventListener('visibilitychange', alVolver)
  }
}
