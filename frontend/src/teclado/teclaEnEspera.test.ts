// RF-20, RN-15: F apretada mientras la caja carga no se pierde.
import { describe, expect, it } from 'vitest'
import { ACCIONES_QUE_ESPERAN, crearTeclaEnEspera, type TeclaApretada } from './teclaEnEspera'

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
    ['Ctrl', t('f', { ctrlKey: true }), false],
  ])('%s descarta la anterior', (_n, ev, rafaga) => {
    const e = crearTeclaEnEspera()
    e.anotar(t('f'), false)
    e.anotar(ev, rafaga)
    expect(e.tomar()).toBeNull()
  })

  // Auditoría 2026-12-26, N-29: Alt+T apretada recién abierta la caja se perdía sin sonido. Un atajo con Alt también
  // espera (y reemplaza a la tecla anterior); Ctrl y Meta siguen sin guardarse.
  it('un atajo con Alt se guarda y reemplaza a la anterior', () => {
    const e = crearTeclaEnEspera()
    e.anotar(t('f'), false)
    e.anotar(t('t', { altKey: true }), false)
    const ev = e.tomar()
    expect(ev).toMatchObject({ key: 't', altKey: true })
    expect(e.tomar()).toBeNull()
  })

  it('un atajo con Alt que llega en una ráfaga del lector no se guarda', () => {
    const e = crearTeclaEnEspera()
    e.anotar(t('t', { altKey: true }), true)
    expect(e.tomar()).toBeNull()
  })

  it('solo esperan las acciones que andan con o sin turno y no tocan el ticket', () => {
    expect([...ACCIONES_QUE_ESPERAN].sort()).toEqual(['abrir_consultar_ventas', 'abrir_etiquetas', 'abrir_informe_ventas', 'abrir_modal', 'abrir_operador'])
  })

  it.each([
    [3000, 'f'],
    [3001, undefined],
  ])('a los %i ms entrega %s (vence a los 3 s)', (ms, esperada) => {
    let ahora = 0
    const e = crearTeclaEnEspera(() => ahora)
    e.anotar(t('f'), false)
    ahora = ms
    expect(e.tomar()?.key).toBe(esperada)
  })

  it('descartar (clic, modal o campo de texto) la olvida', () => {
    const e = crearTeclaEnEspera()
    e.anotar(t('f'), false)
    e.descartar()
    expect(e.tomar()).toBeNull()
  })
})
