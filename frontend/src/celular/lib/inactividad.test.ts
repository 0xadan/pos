// T-AND1-01 tanda 4. RF-26 P1: la app se bloquea sola a los 15 minutos sin tocarla. Lo que llega por el WebSocket no es
// uso.
//
// Contrato (frontend/src/celular/lib/inactividad.ts):
//   crearInactividad({ objetivo: EventTarget, alVencer }) → { empezar(), detener() }
//   Con setTimeout y Date.now. Uso: 'pointerdown' y 'keydown' en objetivo. 'visibilitychange' revisa la hora (el celular
//   frena los temporizadores de una app en segundo plano) y no cuenta como uso.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { crearInactividad } from './inactividad'

const MIN = 60_000

function armar() {
  const objetivo = new EventTarget()
  const alVencer = vi.fn()
  const i = crearInactividad({ objetivo, alVencer })
  const pasa = (ms: number) => vi.advanceTimersByTime(ms)
  const toca = (tipo: string) => void objetivo.dispatchEvent(new Event(tipo))
  return { i, alVencer, pasa, toca }
}

describe('bloqueo a los 15 minutos sin uso', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-12-29T13:00:00Z'))
  })
  afterEach(() => void vi.useRealTimers())

  it('no a las 14:59; sí a las 15:00, una sola vez', () => {
    const { i, alVencer, pasa } = armar()
    i.empezar()
    pasa(15 * MIN - 1_000)
    expect(alVencer).not.toHaveBeenCalled()
    pasa(1_000)
    expect(alVencer).toHaveBeenCalledTimes(1)
    pasa(60 * MIN)
    expect(alVencer).toHaveBeenCalledTimes(1)
  })

  it.each(['pointerdown', 'keydown'])('«%s» arranca la cuenta de nuevo', (tipo) => {
    const { i, alVencer, pasa, toca } = armar()
    i.empezar()
    pasa(14 * MIN)
    toca(tipo)
    pasa(15 * MIN - 1_000)
    expect(alVencer).not.toHaveBeenCalled()
    pasa(1_000)
    expect(alVencer).toHaveBeenCalledTimes(1)
  })

  it('los avisos del WebSocket no cuentan como uso', () => {
    const { i, alVencer, pasa, toca } = armar()
    i.empezar()
    pasa(14 * MIN)
    toca('message')
    toca('online')
    pasa(1 * MIN)
    expect(alVencer).toHaveBeenCalledTimes(1)
  })

  it('volver del segundo plano pasados 15 minutos bloquea en el momento', () => {
    const { i, alVencer, toca } = armar()
    i.empezar()
    vi.setSystemTime(new Date('2026-12-29T13:16:00Z'))
    toca('visibilitychange')
    expect(alVencer).toHaveBeenCalledTimes(1)
  })

  it('volver antes no bloquea ni arranca de nuevo', () => {
    const { i, alVencer, pasa, toca } = armar()
    i.empezar()
    pasa(10 * MIN)
    toca('visibilitychange')
    expect(alVencer).not.toHaveBeenCalled()
    pasa(5 * MIN)
    expect(alVencer).toHaveBeenCalledTimes(1)
  })

  it('detenido (entró un Cajero o salió) no vence, y tocar no lo reactiva', () => {
    const { i, alVencer, pasa, toca } = armar()
    i.empezar()
    i.detener()
    toca('pointerdown')
    pasa(60 * MIN)
    expect(alVencer).not.toHaveBeenCalled()
  })
})
