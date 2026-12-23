// Conexión del detector del lector con el DOM (RN-15, plan T-PC1-11 "DOM").
// Oyente de keydown en captura sobre la ventana: no demora ninguna tecla.
//   - Con 'inicio' guarda el contexto de la caja (contexto(): el modo en que
//     arrancó la ráfaga) y el campo con foco, su valor y su selección (lo que
//     había antes de que la ráfaga empezara a escribir).
//   - Con 'rafaga' marca el evento: la caja no lo ejecuta como comando
//     (protección para códigos con letras). Si el foco pasó a otro campo (la
//     primera letra abrió la Búsqueda o cerró la ayuda), guarda también ese
//     campo antes de que la tecla escriba.
//   - Con 'lectura' corta el Enter (preventDefault + stopImmediatePropagation),
//     devuelve cada campo tocado a como estaba (dispara 'input' y 'change'
//     para los bindings de Svelte) y avisa con alLeer(codigo, contexto). Qué
//     se hace con la lectura lo decide la caja según el modo en que arrancó
//     (teclado/modos.ts).
// La ráfaga no se corta cuando una tecla cambia de modo: la lectura llega
// entera (revisión ronda 1, hallazgo 1).
// Se prueba con Playwright (Vitest corre sin DOM). T-PC1-11.
import { flushSync } from 'svelte'
import { DetectorLector } from './lector'

type Campo = HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement

interface Snapshot {
  el: Campo
  valor: string
  inicio: number | null
  fin: number | null
}

const deRafaga = new WeakSet<Event>()

/** La tecla llegó a menos del umbral del carácter anterior: no es un comando. */
export function esDeRafaga(ev: Event): boolean {
  return deRafaga.has(ev)
}

function campoConFoco(): Campo | null {
  const el = document.activeElement
  if (el instanceof HTMLTextAreaElement || el instanceof HTMLInputElement || el instanceof HTMLSelectElement) return el
  return null
}

function tomar(el: Campo): Snapshot {
  if (el instanceof HTMLSelectElement) return { el, valor: el.value, inicio: null, fin: null }
  let inicio: number | null = null
  let fin: number | null = null
  try {
    inicio = el.selectionStart
    fin = el.selectionEnd
  } catch {
    // Tipos de campo sin selección.
  }
  return { el, valor: el.value, inicio, fin }
}

function restaurar(s: Snapshot): void {
  if (!s.el.isConnected) return
  if (s.el.value !== s.valor) {
    s.el.value = s.valor
    s.el.dispatchEvent(new Event('input', { bubbles: true }))
    s.el.dispatchEvent(new Event('change', { bubbles: true }))
  }
  if (!(s.el instanceof HTMLSelectElement) && s.inicio !== null && s.fin !== null) {
    try {
      s.el.setSelectionRange(s.inicio, s.fin)
    } catch {
      // Tipos de campo sin selección.
    }
  }
}

export interface OpcionesLectorDom<C> {
  /** lector_umbral_ms vigente (se consulta en cada tecla). */
  umbralMs: () => number
  /** Estado de la caja al empezar la ráfaga (antes de que su primera tecla actúe). */
  contexto: () => C
  alLeer: (codigo: string, contexto: C) => void
  destino?: Window
}

export function instalarLector<C>(op: OpcionesLectorDom<C>): () => void {
  const destino = op.destino ?? window
  let umbral = op.umbralMs()
  let detector = new DetectorLector({ umbralMs: umbral })
  let snapshots: Snapshot[] = []
  let contexto: C | null = null

  function guardarFoco(): void {
    const el = campoConFoco()
    if (el !== null && !snapshots.some((s) => s.el === el)) snapshots.push(tomar(el))
  }

  function alTeclear(ev: KeyboardEvent): void {
    const u = op.umbralMs()
    if (u !== umbral) {
      umbral = u
      detector = new DetectorLector({ umbralMs: u })
    }
    const r = detector.procesar(ev)
    if (r.tipo === 'inicio') {
      snapshots = []
      contexto = op.contexto()
      guardarFoco()
    } else if (r.tipo === 'rafaga') {
      deRafaga.add(ev)
      guardarFoco()
    } else if (r.tipo === 'lectura') {
      ev.preventDefault()
      ev.stopImmediatePropagation()
      const ss = snapshots
      const ctx = contexto ?? op.contexto()
      snapshots = []
      contexto = null
      for (const s of ss.reverse()) restaurar(s)
      // Los campos controlados tienen que ver la vuelta atrás antes de recibir la lectura: sin esto, escribir en el
      // mismo campo el mismo código que tipeó la ráfaga no vuelve a tocar el DOM y queda vacío.
      flushSync()
      op.alLeer(r.codigo, ctx)
    } else if (ev.key !== 'Shift') {
      snapshots = []
      contexto = null
    }
  }

  destino.addEventListener('keydown', alTeclear, { capture: true })
  return () => destino.removeEventListener('keydown', alTeclear, { capture: true })
}
