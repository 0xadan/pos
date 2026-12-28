// RF-28 (propuesta 0160-8): con un solo cargo alcanza la tabla; el resumen vuelve con más cargos o si paga de más.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import TablaQueSePaga from './TablaQueSePaga.svelte'

const fila = (movimientoId: number, debiaCentavos: number, pagaCentavos: number) => ({
  movimientoId, fechaHora: '2026-12-01T12:00:00Z', tipo: 'CARGO', ventaNumeroTicket: 10 + movimientoId,
  debiaCentavos, pagaCentavos, quedaCentavos: debiaCentavos - pagaCentavos,
})
const html = (filas: ReturnType<typeof fila>[], deudaCentavos: number, montoCentavos: number) =>
  render(TablaQueSePaga, { props: { previa: { filas } as never, deudaCentavos, montoCentavos } }).body.replace(/<!--[^>]*-->/g, '')
const celdas = (h: string) => [...h.matchAll(/role="cell"[^>]*>([^<]*)</g)].map((m) => m[1]).slice(1)

describe('qué se paga', () => {
  it('un solo cargo: solo la tabla, con lo que queda', () => {
    const h = html([fila(1, 1_840_050, 1_000_000)], 1_840_050, 1_000_000)
    expect(celdas(h)).toEqual(['$18.400,50', '$10.000', '$8.400,50'])
    expect(h).not.toContain('Debe ahora')
    expect(h).not.toContain('cc-va-a-deber')
  })

  it('dos cargos: vuelve el resumen', () => {
    const h = html([fila(1, 500_000, 500_000), fila(2, 300_000, 200_000)], 800_000, 700_000)
    expect(h).toMatch(/data-testid="cc-cliente-debe">\$8\.000</)
    expect(h).toContain('−$7.000')
    expect(h).toMatch(/data-testid="cc-va-a-deber">\$1\.000</)
  })

  it('paga de más: vuelve el resumen con «Queda a favor»', () => {
    const h = html([fila(1, 500_000, 500_000)], 500_000, 620_000)
    expect(h).toContain('Queda a favor')
    expect(h).toMatch(/data-testid="cc-va-a-deber">\$1\.200</)
  })
})
