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
