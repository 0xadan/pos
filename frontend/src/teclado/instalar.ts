// Instala el bloqueo de atajos del navegador y de gestos (RNF-16, hueco 5a).
// Oyentes en fase de captura sobre la ventana: cancelan (preventDefault) lo
// que decide bloqueo.ts sin cortar la propagación, así la tecla sigue
// llegando a la página. Además: menú contextual (clic derecho / toque largo),
// arrastrar, gestos de WebKit y zoom con Ctrl+rueda o pellizco del panel
// táctil. Si existe, pide Keyboard Lock (Chromium en pantalla completa) para
// quedarse con teclas que el navegador se reserva. Se instala una vez en
// main.ts. Destino y teclado inyectables para probar sin DOM. T-PC1-08 (b).

import { decidir } from './bloqueo'

export interface DestinoEventos {
  addEventListener(tipo: string, fn: (ev: Event) => void, opciones?: boolean | AddEventListenerOptions): void
  removeEventListener(tipo: string, fn: (ev: Event) => void, opciones?: boolean | EventListenerOptions): void
}

export interface TecladoBloqueable {
  lock(teclas?: string[]): Promise<void>
  unlock?(): void
}

export interface OpcionesBloqueo {
  /** Por defecto, window. */
  destino?: DestinoEventos
  /** Por defecto, navigator.keyboard si existe; null: no usar Keyboard Lock. */
  teclado?: TecladoBloqueable | null
}

type Oyente = { tipo: string; fn: (ev: Event) => void; opciones: AddEventListenerOptions }

function tecladoDelNavegador(): TecladoBloqueable | null {
  const nav = (globalThis as { navigator?: { keyboard?: TecladoBloqueable } }).navigator
  return nav?.keyboard && typeof nav.keyboard.lock === 'function' ? nav.keyboard : null
}

const bloqueadas = new WeakSet<Event>()

/**
 * El bloqueo canceló este evento (p. ej. Alt+V siempre). Para que un modal distinga «otro oyente ya usó la tecla»
 * de esta cancelación (teclado/volver.teclaUsada). T-DIS-06, revisión F4.
 */
export function bloqueadaPorNavegador(ev: Event): boolean {
  return bloqueadas.has(ev)
}

function alTeclear(ev: Event): void {
  if (decidir(ev as KeyboardEvent) === 'bloquear') {
    bloqueadas.add(ev)
    ev.preventDefault()
  }
}

function cancelar(ev: Event): void {
  ev.preventDefault()
}

function alRodar(ev: Event): void {
  if ((ev as WheelEvent).ctrlKey) ev.preventDefault()
}

export function instalarBloqueo(op: OpcionesBloqueo = {}): () => void {
  const destino: DestinoEventos = op.destino ?? window
  const teclado = op.teclado === undefined ? tecladoDelNavegador() : op.teclado

  const oyentes: Oyente[] = [
    { tipo: 'keydown', fn: alTeclear, opciones: { capture: true } },
    { tipo: 'keyup', fn: alTeclear, opciones: { capture: true } },
    { tipo: 'contextmenu', fn: cancelar, opciones: { capture: true } },
    { tipo: 'dragstart', fn: cancelar, opciones: { capture: true } },
    { tipo: 'gesturestart', fn: cancelar, opciones: { capture: true } },
    // Chromium trata como pasivos los oyentes de rueda en window: sin
    // passive: false, preventDefault no frena el zoom.
    { tipo: 'wheel', fn: alRodar, opciones: { capture: true, passive: false } },
  ]
  for (const o of oyentes) destino.addEventListener(o.tipo, o.fn, o.opciones)

  if (teclado) {
    try {
      // Sin pantalla completa rechaza: no es un error, el bloqueo por
      // preventDefault sigue andando.
      void Promise.resolve(teclado.lock()).catch(() => {})
    } catch {
      // Navegadores sin soporte real: se sigue sin Keyboard Lock.
    }
  }

  let instalado = true
  return () => {
    if (!instalado) return
    instalado = false
    for (const o of oyentes) destino.removeEventListener(o.tipo, o.fn, { capture: true })
    try {
      teclado?.unlock?.()
    } catch {
      // Nada que liberar.
    }
  }
}
