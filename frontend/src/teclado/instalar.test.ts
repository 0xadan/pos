// RNF-16 y CP-46 (parte automatizable): el bloqueo se instala en fase de
// captura sobre la ventana, cancela lo que decide bloqueo.ts y no corta la
// propagación (la tecla tiene que seguir llegando a la página). Hueco 5a:
// menú contextual (clic derecho / toque largo), arrastrar, gestos y zoom con
// Ctrl+rueda o pellizco del panel táctil. Plan T-PC1-08 (b), "instalar:
// preventDefault en captura", y nota 2 del orquestador (destino de eventos
// inyectable, sin jsdom). T-PC1-08 (b).
//
// Contrato que asumen estas pruebas (frontend/src/teclado/instalar.ts):
//
//   export interface DestinoEventos {
//     addEventListener(tipo: string, fn: (ev: Event) => void, opciones?: boolean | AddEventListenerOptions): void
//     removeEventListener(tipo: string, fn: (ev: Event) => void, opciones?: boolean | EventListenerOptions): void
//   }
//   export interface TecladoBloqueable { lock(teclas?: string[]): Promise<void>; unlock?(): void }
//   export function instalarBloqueo(op?: {
//     destino?: DestinoEventos              // por defecto window
//     teclado?: TecladoBloqueable | null    // por defecto navigator.keyboard (si existe)
//   }): () => void                          // desinstala
//
// Eventos: keydown y keyup (según decidir), contextmenu, dragstart y
// gesturestart (siempre), wheel solo con Ctrl. Todos con capture: true; wheel
// además con passive: false (Chromium trata como pasivos los de rueda en
// window y ahí preventDefault no hace nada).
import { describe, expect, it, vi } from 'vitest'
import { instalarBloqueo, type DestinoEventos, type TecladoBloqueable } from './instalar'

type Oyente = { tipo: string; fn: (ev: Event) => void; opciones?: boolean | AddEventListenerOptions }

class DestinoFalso implements DestinoEventos {
  oyentes: Oyente[] = []
  quitados: Oyente[] = []
  addEventListener(tipo: string, fn: (ev: Event) => void, opciones?: boolean | AddEventListenerOptions): void {
    this.oyentes.push({ tipo, fn, opciones })
  }
  removeEventListener(tipo: string, fn: (ev: Event) => void, opciones?: boolean | EventListenerOptions): void {
    this.quitados.push({ tipo, fn, opciones })
    this.oyentes = this.oyentes.filter((o) => !(o.tipo === tipo && o.fn === fn && captura(o.opciones) === captura(opciones)))
  }
  de(tipo: string): Oyente[] {
    return this.oyentes.filter((o) => o.tipo === tipo)
  }
  disparar(tipo: string, datos: Record<string, unknown> = {}) {
    const ev = {
      type: tipo,
      key: '',
      altKey: false,
      ctrlKey: false,
      shiftKey: false,
      metaKey: false,
      ...datos,
      preventDefault: vi.fn(),
      stopPropagation: vi.fn(),
      stopImmediatePropagation: vi.fn(),
    }
    for (const o of this.de(tipo)) o.fn(ev as unknown as Event)
    return ev
  }
}

function captura(o?: boolean | EventListenerOptions): boolean {
  return typeof o === 'boolean' ? o : !!o?.capture
}

function armar(teclado: TecladoBloqueable | null = null) {
  const d = new DestinoFalso()
  const desinstalar = instalarBloqueo({ destino: d, teclado })
  return { d, desinstalar }
}

const TIPOS = ['keydown', 'keyup', 'contextmenu', 'dragstart', 'gesturestart', 'wheel']

describe('instalar: listeners en captura', () => {
  it('registra un listener por tipo, todos en fase de captura', () => {
    const { d } = armar()
    for (const tipo of TIPOS) {
      const os = d.de(tipo)
      expect(os, tipo).toHaveLength(1)
      expect(captura(os[0].opciones), `${tipo} en captura`).toBe(true)
    }
  })

  it('wheel no es pasivo (si no, preventDefault no frena el zoom)', () => {
    const { d } = armar()
    const o = d.de('wheel')[0].opciones
    expect(typeof o).toBe('object')
    expect((o as AddEventListenerOptions).passive).toBe(false)
  })
})

describe('instalar: preventDefault', () => {
  it.each([
    ['F5', {}],
    ['F12', {}],
    ['F7', {}],
    ['r', { ctrlKey: true }],
    ['e', { altKey: true }],
    ['Alt', { altKey: true }],
  ])('keydown y keyup de %s bloqueada → preventDefault, sin cortar la propagación', (key, mods) => {
    const { d } = armar()
    for (const tipo of ['keydown', 'keyup']) {
      const ev = d.disparar(tipo, { key, ...mods })
      expect(ev.preventDefault, `${tipo} ${key}`).toHaveBeenCalled()
      expect(ev.stopPropagation).not.toHaveBeenCalled()
      expect(ev.stopImmediatePropagation).not.toHaveBeenCalled()
    }
  })

  it.each(['a', '1', '*', 'Enter', 'Escape', 'Delete', 'ArrowUp', ' '])('keydown y keyup de "%s" → no se cancela', (key) => {
    const { d } = armar()
    for (const tipo of ['keydown', 'keyup']) {
      const ev = d.disparar(tipo, { key })
      expect(ev.preventDefault, `${tipo} ${key}`).not.toHaveBeenCalled()
      expect(ev.stopPropagation).not.toHaveBeenCalled()
    }
  })

  it.each(['contextmenu', 'dragstart', 'gesturestart'])('%s → preventDefault siempre', (tipo) => {
    const { d } = armar()
    expect(d.disparar(tipo).preventDefault).toHaveBeenCalled()
  })

  it('wheel con Ctrl (zoom, también el pellizco del panel táctil) → preventDefault', () => {
    const { d } = armar()
    expect(d.disparar('wheel', { ctrlKey: true, deltaY: -100 }).preventDefault).toHaveBeenCalled()
  })

  it('wheel sin Ctrl (desplazar la lista) → no se cancela', () => {
    const { d } = armar()
    expect(d.disparar('wheel', { deltaY: 100 }).preventDefault).not.toHaveBeenCalled()
  })
})

describe('instalar: Keyboard Lock', () => {
  it('llama a navigator.keyboard.lock() si existe', () => {
    const lock = vi.fn(async () => {})
    armar({ lock })
    expect(lock).toHaveBeenCalledTimes(1)
  })

  it('si lock() rechaza (no está en pantalla completa) no queda un rechazo sin manejar ni tira', async () => {
    const rechazos: unknown[] = []
    const alRechazo = (r: unknown) => rechazos.push(r)
    process.on('unhandledRejection', alRechazo)
    try {
      const lock = vi.fn(() => Promise.reject(new Error('requiere pantalla completa')))
      expect(() => armar({ lock })).not.toThrow()
      await new Promise((r) => setTimeout(r, 0))
      await new Promise((r) => setTimeout(r, 0))
      expect(rechazos).toEqual([])
    } finally {
      process.off('unhandledRejection', alRechazo)
    }
  })

  it('si lock() tira en el acto, tampoco falla la instalación', () => {
    const lock = vi.fn(() => {
      throw new Error('no soportado')
    })
    const d = new DestinoFalso()
    expect(() => instalarBloqueo({ destino: d, teclado: { lock } })).not.toThrow()
    expect(d.de('keydown')).toHaveLength(1)
  })

  it('sin teclado (null) o sin navigator.keyboard (Node, WebKitGTK) no falla', () => {
    expect(() => armar(null)).not.toThrow()
    const d = new DestinoFalso()
    expect(() => instalarBloqueo({ destino: d })).not.toThrow()
    expect(d.de('keydown')).toHaveLength(1)
  })
})

describe('instalar: desinstalar', () => {
  it('quita todos los listeners (misma función y misma fase) y es idempotente', () => {
    const { d, desinstalar } = armar()
    expect(d.oyentes).toHaveLength(TIPOS.length)
    desinstalar()
    expect(d.oyentes).toEqual([])
    expect(() => desinstalar()).not.toThrow()
    // Después de desinstalar ya no cancela nada.
    expect(d.disparar('keydown', { key: 'F5' }).preventDefault).not.toHaveBeenCalled()
  })

  it('libera el Keyboard Lock si se puede', () => {
    const unlock = vi.fn()
    const { desinstalar } = armar({ lock: vi.fn(async () => {}), unlock })
    desinstalar()
    expect(unlock).toHaveBeenCalled()
  })
})

// T-DIS-06, revisión F4: el bloqueo cancela Alt+V siempre; los modales tienen que distinguir esa cancelación de la de
// otro oyente que ya usó la tecla (teclado/volver.teclaUsada).
describe('bloqueadaPorNavegador', () => {
  it('marca solo los eventos que canceló el bloqueo', async () => {
    const { bloqueadaPorNavegador } = await import('./instalar')
    const d = new DestinoFalso()
    const quitar = instalarBloqueo({ destino: d, teclado: null })
    const altV = d.disparar('keydown', { key: 'v', altKey: true })
    const letra = d.disparar('keydown', { key: 'a' })
    expect(altV.preventDefault).toHaveBeenCalled()
    expect(bloqueadaPorNavegador(altV as unknown as Event)).toBe(true)
    expect(bloqueadaPorNavegador(letra as unknown as Event)).toBe(false)
    quitar()
  })
})
