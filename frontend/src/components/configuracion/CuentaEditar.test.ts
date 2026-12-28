// RF-07 (M103): sin ningún CUIT activo no se puede crear una cuenta de cobro. La ventana tiene que decirlo y ofrecer
// cargarlo ahí mismo. El recorrido con clics (CUIT, vuelta a la cuenta y PIN) va en e2e/configuracion.spec.ts.
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import CuentaEditar from './CuentaEditar.svelte'
import type { CuitMonotributo } from '../../lib/cuentasApi'

const CUIT = { cuit: '20123456786', razonSocial: 'Almacén', activo: true } as CuitMonotributo

const html = (cuits: CuitMonotributo[]) =>
  render(CuentaEditar, { props: { cuits, admin: {}, recargar: vi.fn(), pedirPin: vi.fn(), onCerrar: vi.fn() } as never }).body

describe('CuentaEditar sin CUIT que facture (RF-07, M103)', () => {
  it('sin ningún CUIT: avisa y ofrece cargarlo, sin el formulario', () => {
    const h = html([])
    expect(h).toContain('Primero cargá el CUIT que factura.')
    expect(h).toContain('data-testid="cuenta-cargar-cuit"')
    expect(h).not.toContain('Negocio que factura')
  })

  it('con todos dados de baja: dice dónde reactivarlos', () => {
    const h = html([{ ...CUIT, activo: false }])
    expect(h).toContain('data-testid="cuenta-cargar-cuit"')
    expect(h).toContain('Reactivá uno en «Facturación y tope»')
  })

  it('con un CUIT activo: el formulario de siempre', () => {
    const h = html([CUIT])
    expect(h).toContain('Negocio que factura')
    expect(h).not.toContain('data-testid="cuenta-cargar-cuit"')
  })
})

// Auditoría 2026-12-26, U-079: la cuenta recién agregada ya queda elegida; el renglón pedía elegirla.
describe('CuentaEditar: qué pasa al agregarla', () => {
  it('dice que queda elegida, no que haya que elegirla', () => {
    const h = html([CUIT])
    expect(h).not.toContain('elegila en la lista')
    expect(h).toContain('Al agregarla queda elegida, lista para conectarla con Mercado Pago.')
  })
})
