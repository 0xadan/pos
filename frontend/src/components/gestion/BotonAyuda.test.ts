// T-DIS-19 (RNF-10, ADR 0028): el «?» junto al título (boceto «Menos texto»): el texto explicativo no se ve hasta tocarlo.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import BotonAyuda from './BotonAyuda.svelte'
import CabeceraGestion from './CabeceraGestion.svelte'

describe('BotonAyuda', () => {
  it('arranca cerrado: botón de 44 px con aria-expanded="false" y sin el texto', () => {
    const h = render(BotonAyuda, { props: { texto: 'Texto de ayuda.' } }).body
    expect(h).toContain('aria-expanded="false"')
    expect(h).toContain('aria-controls=')
    expect(h).toContain('h-[2.75em] w-[2.75em]')
    expect(h).not.toContain('Texto de ayuda.')
  })
  it('la cabecera con `ayuda` muestra el botón y no escribe el texto', () => {
    const h = render(CabeceraGestion, { props: { titulo: 'Cobros recibidos', ayuda: 'Plata que entró.' } }).body
    expect(h).toContain('data-testid="ayuda-gestion"')
    expect(h).not.toContain('Plata que entró.')
  })
  it('sin `ayuda` no hay botón', () => {
    expect(render(CabeceraGestion, { props: { titulo: 'Clientes' } }).body).not.toContain('ayuda-gestion')
  })
})
