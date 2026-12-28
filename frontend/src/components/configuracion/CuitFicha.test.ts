// Propuesta 0161, punto 24: «Punto de venta» se edita solo en «Conexión con ARCA», y se guarda con el mismo pedido.
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import CuitFicha from './CuitFicha.svelte'
import { crearClienteFiscal } from '../../lib/fiscalApi'
import { validarFormFiscal } from '../../lib/fiscalVista'
import type { Api } from '../../lib/api'

function html(estado: string): string {
  const props = {
    c: { cuit: '20123456786', razonSocial: 'Almacén' },
    f: { cuit: '20123456786', domicilio: '', inicioActividades: '', iibb: '', puntoVenta: 3, categoria: 'B', probadoEn: null, certificado: { estado, vence: '2027-12-01T00:00:00Z', cargadoEn: '2026-12-01T00:00:00Z', diasRestantes: 20 } },
    tope: null,
    fiscal: {},
    admin: {},
    pedirPin: vi.fn(),
    recargar: vi.fn(),
    rubros: vi.fn(),
    onResultado: vi.fn(),
  }
  return render(CuitFicha, { props: props as never }).body
}

describe('Ficha del CUIT: el punto de venta', () => {
  it.each(['VIGENTE', 'POR_VENCER', 'VENCIDO', 'SIN_CERTIFICADO'])('con certificado %s hay un solo campo, arriba de «Tope y proyección»', (estado) => {
    const h = html(estado)
    const tope = h.indexOf('data-testid="cuit-tope"')
    expect(h.match(/>Punto de venta</g)).toHaveLength(1)
    expect(h.indexOf('>Punto de venta<')).toBeLessThan(tope)
    expect(h.slice(0, tope)).toMatch(/<input[^>]*value="3"/)
  })

  it('el cuerpo del pedido no cambia', async () => {
    const pedir = vi.fn().mockResolvedValue({})
    const r = validarFormFiscal({ domicilio: 'Calle 1', inicioActividades: '', iibb: '', puntoVenta: '4', categoria: 'B' })
    if (!r.ok) throw new Error('inválido')
    await crearClienteFiscal({ pedir } as unknown as Api)
      .guardarDatos('20123456786', r.datos, '1234')
      .catch(() => {})
    expect(pedir.mock.calls[0].slice(0, 2)).toEqual(['PUT', '/api/fiscal/cuits/20123456786'])
    expect(pedir.mock.calls[0][2]).toEqual({ domicilio: 'Calle 1', inicio_actividades: '', iibb: '', punto_venta: 4, categoria: 'B', pin: '1234' })
  })
})
