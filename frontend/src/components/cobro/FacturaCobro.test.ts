// RN-04 (propuesta 0161-11): la casilla del cobro se llama igual que en el ticket, «Pedir factura».
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import FacturaCobro from './FacturaCobro.svelte'

const html = render(FacturaCobro, {
  props: { estado: 'si', titulo: '', texto: 'Factura C por $6.700.', pedir: { marcada: true, enviando: false, tecla: 'C', onCambiar: () => {} } },
}).body

describe('FacturaCobro', () => {
  it('dice «Pedir factura» y, marcada, solo la factura con su importe', () => {
    expect(html).toContain('Pedir factura')
    expect(html).not.toContain('Hacer factura')
    expect(html).toContain('Factura C por $6.700.')
    expect(html).not.toContain('<b></b>')
  })
})
