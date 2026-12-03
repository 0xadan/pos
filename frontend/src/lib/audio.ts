// Sonidos locales de caja (RF-31, RNF-03): tonos sintetizados con Web Audio API
// sin archivos remotos ni peticiones de red (compatible con CSP default-src 'self').
// Plan T-PC1-10.

export interface ReproductorAudio {
  error(): void
  ok(): void
}

export interface AudioContextMinimo {
  readonly currentTime: number
  readonly destination: unknown
  readonly state?: string
  resume?: () => Promise<void> | void
  createOscillator(): {
    type: string
    frequency: { setValueAtTime(valor: number, tiempo: number): void }
    connect(destino: unknown): void
    start(tiempo?: number): void
    stop(tiempo?: number): void
  }
  createGain(): {
    gain: {
      setValueAtTime(valor: number, tiempo: number): void
      exponentialRampToValueAtTime(valor: number, tiempo: number): void
    }
    connect(destino: unknown): void
  }
}

export function crearAudioFalso(): ReproductorAudio & {
  readonly llamadas: ReadonlyArray<'error' | 'ok'>
  readonly errores: number
  readonly oks: number
  limpiar(): void
} {
  const historial: Array<'error' | 'ok'> = []
  return {
    get llamadas() {
      return historial
    },
    get errores() {
      let n = 0
      for (const x of historial) if (x === 'error') n++
      return n
    },
    get oks() {
      let n = 0
      for (const x of historial) if (x === 'ok') n++
      return n
    },
    error() {
      historial.push('error')
    },
    ok() {
      historial.push('ok')
    },
    limpiar() {
      historial.length = 0
    },
  }
}

function contextoPorDefecto(): AudioContextMinimo | null {
  const g = globalThis as {
    AudioContext?: new () => AudioContextMinimo
    webkitAudioContext?: new () => AudioContextMinimo
  }
  const Ctor = g.AudioContext ?? g.webkitAudioContext
  if (typeof Ctor !== 'function') return null
  return new Ctor()
}

function emitirTono(
  ctx: AudioContextMinimo,
  forma: string,
  notas: ReadonlyArray<{ freq: number; inicio: number; duracion: number; ganancia: number }>,
): void {
  if (ctx.state === 'suspended' && typeof ctx.resume === 'function') {
    void Promise.resolve(ctx.resume()).catch(() => {})
  }
  const base = ctx.currentTime
  for (const n of notas) {
    const osc = ctx.createOscillator()
    const gain = ctx.createGain()
    osc.type = forma
    osc.frequency.setValueAtTime(n.freq, base + n.inicio)
    gain.gain.setValueAtTime(n.ganancia, base + n.inicio)
    gain.gain.exponentialRampToValueAtTime(0.001, base + n.inicio + n.duracion)
    osc.connect(gain)
    gain.connect(ctx.destination)
    osc.start(base + n.inicio)
    osc.stop(base + n.inicio + n.duracion)
  }
}

export function crearAudioWeb(crearContexto: () => AudioContextMinimo | null = contextoPorDefecto): ReproductorAudio {
  let ctx: AudioContextMinimo | null = null

  function obtenerContexto(): AudioContextMinimo | null {
    if (ctx !== null) return ctx
    try {
      ctx = crearContexto()
      return ctx
    } catch {
      return null
    }
  }

  return {
    error() {
      const c = obtenerContexto()
      if (c === null) return
      try {
        emitirTono(c, 'sawtooth', [
          { freq: 220, inicio: 0, duracion: 0.11, ganancia: 0.12 },
          { freq: 165, inicio: 0.12, duracion: 0.14, ganancia: 0.12 },
        ])
      } catch {
        // Sin soporte real o bloqueado por políticas de reproducción.
      }
    },
    ok() {
      const c = obtenerContexto()
      if (c === null) return
      try {
        emitirTono(c, 'sine', [
          { freq: 880, inicio: 0, duracion: 0.08, ganancia: 0.1 },
          { freq: 1320, inicio: 0.08, duracion: 0.11, ganancia: 0.1 },
        ])
      } catch {
        // Sin soporte real o bloqueado por políticas de reproducción.
      }
    },
  }
}
