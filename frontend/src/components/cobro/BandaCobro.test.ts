// Lámina K-Mixto: «monto exacto» va en dos renglones para que el importe entre en la franja.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import BandaCobro from './BandaCobro.svelte'

const html = (nota: string) => render(BandaCobro, { props: { rotulo: 'A cobrar ahora · parte 2', importe: '$20.632,50', nota } }).body

describe('BandaCobro', () => {
  it('«monto exacto» se parte en dos renglones; las otras notas, no', () => {
    expect(html('monto exacto')).toMatch(/w-min[^"]*">monto exacto</)
    expect(html('11 artículos')).toMatch(/whitespace-nowrap[^"]*">11 artículos</)
  })
})
