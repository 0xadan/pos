// U-007: guardar no mete un cartel que empuja la ficha; va «✓ Guardado» chico al lado del botón Guardar.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import AvisosFicha from './AvisosFicha.svelte'
import Guardado from './Guardado.svelte'

const txt = (h: string) => h.replace(/<!--[\s\S]*?-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()

describe('Guardado', () => {
  it('los avisos de arriba de la ficha no dibujan el de guardado', () => {
    const h = render(AvisosFicha, { props: { error: null, ok: 'Cambios guardados.', avisoFoto: null } as never }).body
    expect(h).not.toContain('Cambios guardados.')
  })
  it('«✓ Guardado» solo después de guardar', () => {
    const h = render(Guardado, { props: { visible: true, testid: 'producto-guardado' } }).body
    expect(txt(h)).toBe('✓ Guardado')
    expect(h).toContain('role="status"')
    expect(h).toContain('producto-guardado')
    expect(txt(render(Guardado, { props: { visible: false, testid: 'x' } }).body)).toBe('')
  })
})
