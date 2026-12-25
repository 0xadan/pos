// RF-20, RN-15: F apretada mientras la caja carga no se pierde.
import { describe, expect, it } from 'vitest'
import { crearTeclaEnEspera, type TeclaApretada } from './teclaEnEspera'

const t = (key: string, o: Partial<TeclaApretada> = {}): TeclaApretada => ({ key, altKey: false, ctrlKey: false, metaKey: false, repeat: false, ...o })

describe('tecla en espera', () => {
  it('guarda la letra y la entrega una sola vez', () => {
    const e = crearTeclaEnEspera()
    e.anotar(t('f'), false)
    e.anotar(t('Shift'), false)
    expect(e.tomar()?.key).toBe('f')
    expect(e.tomar()).toBeNull()
  })

  it.each([
    ['Esc', t('Escape'), false],
    ['una ráfaga del lector', t('7'), true],
    ['un atajo con Alt', t('v', { altKey: true }), false],
    ['Ctrl', t('f', { ctrlKey: true }), false],
  ])('%s descarta la anterior', (_n, ev, rafaga) => {
    const e = crearTeclaEnEspera()
    e.anotar(t('f'), false)
    e.anotar(ev, rafaga)
    expect(e.tomar()).toBeNull()
  })
})
