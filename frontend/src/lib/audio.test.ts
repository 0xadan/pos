// RF-31 (sonidos diferenciados: error/código inexistente y pago aprobado) y
// RNF-03 (offline primero, sin red ni URLs externas, compatible con CSP
// default-src 'self'). Plan T-PC1-10.
//
// Contrato que asumen estas pruebas (frontend/src/lib/audio.ts):
//
//   export interface ReproductorAudio {
//     error(): void
//     ok(): void
//   }
//   export interface AudioContextMinimo { ... } // Web Audio API mínimo
//   export function crearAudioFalso(): ReproductorAudio & {
//     readonly llamadas: ReadonlyArray<'error' | 'ok'>
//     readonly errores: number
//     readonly oks: number
//     limpiar(): void
//   }
//   export function crearAudioWeb(crearContexto?: () => AudioContextMinimo | null): ReproductorAudio
import { readFileSync } from 'node:fs'
import { describe, expect, it, vi } from 'vitest'
import { crearAudioFalso, crearAudioWeb, type AudioContextMinimo } from './audio'

describe('audio: crearAudioFalso', () => {
  it('audio: crearAudioFalso registra error y ok', () => {
    const audio = crearAudioFalso()
    expect(audio.llamadas).toEqual([])
    expect(audio.errores).toBe(0)
    expect(audio.oks).toBe(0)

    audio.error()
    audio.ok()
    audio.error()
    expect(audio.llamadas).toEqual(['error', 'ok', 'error'])
    expect(audio.errores).toBe(2)
    expect(audio.oks).toBe(1)

    audio.limpiar()
    expect(audio.llamadas).toEqual([])
    expect(audio.errores).toBe(0)
    expect(audio.oks).toBe(0)
  })
})

describe('audio: crearAudioWeb', () => {
  it('audio: crearAudioWeb usa AudioContext local y tolera ausencia', () => {
    const frecuenciasError: number[] = []
    const frecuenciasOk: number[] = []
    let capturar: number[] = []

    const ctxFalso: AudioContextMinimo = {
      currentTime: 0,
      destination: {},
      createOscillator: () => ({
        type: 'sine',
        frequency: {
          setValueAtTime: vi.fn((f: number) => {
            capturar.push(f)
          }),
        },
        connect: vi.fn(),
        start: vi.fn(),
        stop: vi.fn(),
      }),
      createGain: () => ({
        gain: {
          setValueAtTime: vi.fn(),
          exponentialRampToValueAtTime: vi.fn(),
        },
        connect: vi.fn(),
      }),
    }

    const web = crearAudioWeb(() => ctxFalso)
    capturar = frecuenciasError
    web.error()
    capturar = frecuenciasOk
    web.ok()

    expect(frecuenciasError.length).toBeGreaterThan(0)
    expect(frecuenciasOk.length).toBeGreaterThan(0)
    // Sonidos diferenciados (RF-31).
    expect(frecuenciasError).not.toEqual(frecuenciasOk)

    // Tolera navegador sin AudioContext o error al instanciar/reproducir.
    const sinAudio = crearAudioWeb(() => null)
    expect(() => {
      sinAudio.error()
      sinAudio.ok()
    }).not.toThrow()

    const bloqueado = crearAudioWeb(() => {
      throw new Error('autoplay bloqueado')
    })
    expect(() => {
      bloqueado.error()
      bloqueado.ok()
    }).not.toThrow()

    // Sin fetch ni URLs externas (offline / CSP 'self').
    const fuente = readFileSync(new URL('./audio.ts', import.meta.url), 'utf8')
    expect(fuente).not.toMatch(/https?:\/\//i)
    expect(fuente).not.toContain('fetch(')
  })
})
