import { describe, expect, it } from 'vitest'
import { botonAActivar, type BotonMirado } from './botonEnfocado'

function boton(o: { testid?: string; primario?: boolean; tabindex?: string; disabled?: boolean; enModal?: boolean; tag?: string } = {}): BotonMirado {
  return {
    tagName: o.tag ?? 'BUTTON',
    disabled: o.disabled,
    dataset: { testid: o.testid, primario: o.primario ? '' : undefined },
    getAttribute: (n) => (n === 'tabindex' ? (o.tabindex ?? null) : null),
    closest: () => (o.enModal === false ? null : {}),
    click: () => {},
  }
}

describe('botonAActivar (Enter con un botón enfocado en un modal)', () => {
  it('devuelve el botón común enfocado', () => {
    const b = boton()
    expect(botonAActivar(b)).toBe(b)
  })
  it('no toca el botón principal de confirmar', () => {
    expect(botonAActivar(boton({ testid: 'boton-confirmar-cobro' }))).toBeNull()
    expect(botonAActivar(boton({ primario: true }))).toBeNull()
  })
  it('ignora tabindex -1, deshabilitados, campos y botones fuera de un modal', () => {
    expect(botonAActivar(boton({ tabindex: '-1' }))).toBeNull()
    expect(botonAActivar(boton({ disabled: true }))).toBeNull()
    expect(botonAActivar(boton({ tag: 'INPUT' }))).toBeNull()
    expect(botonAActivar(boton({ enModal: false }))).toBeNull()
    expect(botonAActivar(null)).toBeNull()
  })
  it('«Confirmar a mano» es activable', () => {
    expect(botonAActivar(boton({ testid: 'boton-confirmar-a-mano' }))).not.toBeNull()
  })
})
