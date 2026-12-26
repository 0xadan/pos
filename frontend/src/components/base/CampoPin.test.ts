// El PIN mientras se envía queda de solo lectura, no deshabilitado: así recibe el foco si lo rechazan (RN-15, RN-21).
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import CampoPin from './CampoPin.svelte'

describe('CampoPin', () => {
  it('enviando: solo lectura y aria-disabled, sin `disabled`', () => {
    const h = render(CampoPin, { props: { disabled: true } }).body
    expect(h).toMatch(/ readonly/)
    expect(h).toContain('aria-disabled="true"')
    expect(h).not.toMatch(/ disabled(=""|\s|>)/)
  })

  it('libre: se puede escribir', () => {
    const h = render(CampoPin, { props: {} }).body
    expect(h).not.toContain('readonly')
    expect(h).not.toContain('aria-disabled=')
  })
})
