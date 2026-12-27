// «Deshacer» el descarte de un ticket en espera no sale dos veces con un doble clic.
import { describe, expect, it, vi } from 'vitest'

const recuperar = vi.hoisted(() => vi.fn(() => new Promise<void>((r) => setTimeout(r, 5))))
vi.mock('../lib/descartarEsperaApi', () => ({ descartarEnEspera: vi.fn(async () => {}), recuperarDescartado: recuperar }))
vi.mock('./espera.svelte', () => ({ espera: { cargar: vi.fn(async () => {}) } }))
vi.mock('./sesion.svelte', () => ({ api: {} }))
vi.mock('../lib/audio', () => ({ crearAudioWeb: () => ({ error: () => {} }) }))

import { descarteEspera } from './descarteEspera.svelte'

describe('descarteEspera.deshacer', () => {
  it('doble clic: un solo pedido', async () => {
    descarteEspera.preguntar({ id: 7, fechaHora: '2026-12-23T12:00:00Z', totalFinalCentavos: 1000 } as never)
    descarteEspera.elegir('OTRO' as never)
    await descarteEspera.confirmar()
    await Promise.all([descarteEspera.deshacer(), descarteEspera.deshacer()])
    expect(recuperar).toHaveBeenCalledTimes(1)
    expect(descarteEspera.descartado).toBeNull()
  })
})

// F-019 (auditoría 2026-12-26): el «Deshacer» se va cuando ya no se puede recuperar (10 minutos o cambió el turno).
describe('descarteEspera: cuándo se va el aviso', () => {
  const descartar = async (): Promise<void> => {
    descarteEspera.preguntar({ id: 8, fechaHora: '2026-12-27T12:00:00Z', totalFinalCentavos: 1000 } as never)
    descarteEspera.elegir('OTRO' as never)
    await descarteEspera.confirmar()
  }

  it('a los 10 minutos', async () => {
    vi.useFakeTimers()
    try {
      await descartar()
      vi.advanceTimersByTime(10 * 60_000 - 1)
      expect(descarteEspera.descartado).not.toBeNull()
      vi.advanceTimersByTime(1)
      expect(descarteEspera.descartado).toBeNull()
    } finally {
      vi.useRealTimers()
    }
  })

  it('al cerrar la caja (cambia el turno)', async () => {
    descarteEspera.alCambiarTurno(3)
    await descartar()
    descarteEspera.alCambiarTurno(3)
    expect(descarteEspera.descartado).not.toBeNull()
    descarteEspera.alCambiarTurno(null)
    expect(descarteEspera.descartado).toBeNull()
  })
})
