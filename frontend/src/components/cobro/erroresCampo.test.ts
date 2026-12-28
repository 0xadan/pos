// RF-77 RN-09 (auditoría 2026-12-26, U-097): el error de la marca y el del documento salen debajo de su campo.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import { errorDelNumero } from '../../lib/fiscalCobro'
import { errorMarcaTarjeta, nuevoTramo } from '../../lib/tramosCobro'
import PanelTarjeta from './PanelTarjeta.svelte'
import { createRawSnippet } from 'svelte'

const valores = { marca: '', cuotas: '1', recargoPct: '0', lote: '', cupon: '' }
const tarjeta = (extra: Record<string, unknown>): string =>
  render(PanelTarjeta, {
    props: {
      tramoId: 1, integrada: false, enviando: false, manual: null, valores, recargoTexto: '$0', totalTexto: '$1.000',
      hayPoint: false, onModo: () => {}, onCampo: () => {}, cuenta: createRawSnippet(() => ({ render: () => '<span></span>' })), ...extra,
    },
  }).body

describe('marca de la tarjeta', () => {
  it('sin marca, el error apunta al campo Marca de ese pago', () => {
    expect(errorMarcaTarjeta({ ...nuevoTramo(4, 'TARJETA', 2), marca: '  ' })).toEqual({
      mensaje: 'Ingresá la marca de la tarjeta.',
      selector: '[data-tramo="4"] [data-campo="marca"]',
    })
    expect(errorMarcaTarjeta({ ...nuevoTramo(4, 'TARJETA', 2), marca: 'Visa' })).toBeNull()
    expect(errorMarcaTarjeta(nuevoTramo(5, 'QR', 2))).toBeNull()
  })

  it('el panel lo muestra debajo del campo, marcado como inválido', () => {
    const html = tarjeta({ errorMarca: 'Ingresá la marca de la tarjeta.' })
    expect(html).toMatch(/aria-invalid="true"[^>]*data-campo="marca"|data-campo="marca"[^>]*aria-invalid="true"/)
    expect(html).toContain('id="cobro-tarjeta-marca-1-error"')
    expect(html).toContain('Ingresá la marca de la tarjeta.')
  })

  // RF-53, CP-99 (pedido del Dueño, 2026-12-28): a mano se cargan la marca y las cuotas, nada más.
  it('no pide los últimos 4; lote y cupón, solo si se controlan los lotes', () => {
    const sin = tarjeta({})
    expect(sin).toContain('Marca')
    expect(sin).toContain('Cuotas')
    for (const campo of ['Lote', 'Cupón', 'Últimos 4']) expect(sin).not.toContain(campo)
    const con = tarjeta({ controlarLotes: true })
    expect(con).toContain('Lote')
    expect(con).toContain('Cupón')
    expect(con).not.toContain('Últimos 4')
    expect(con.match(/data-campo="marca"/g)).toHaveLength(1)
  })
})

describe('errorDelNumero (venta grande)', () => {
  it('lo del documento va debajo de Número y no en la franja', () => {
    for (const m of ['Pedí DNI, CUIT o CUIL del cliente.', 'Revisá el documento del cliente.']) {
      expect(errorDelNumero(m, null)).toEqual({ campo: m, franja: false })
    }
  })

  it('el detalle del número mal escrito gana', () => {
    expect(errorDelNumero('Revisá el documento del cliente.', 'El DNI lleva 7 u 8 números.')).toEqual({ campo: 'El DNI lleva 7 u 8 números.', franja: false })
    expect(errorDelNumero(null, 'El DNI lleva 7 u 8 números.')).toEqual({ campo: 'El DNI lleva 7 u 8 números.', franja: false })
  })

  it('cualquier otro error sigue en la franja', () => {
    expect(errorDelNumero('Sin conexión con el sistema.', null)).toEqual({ campo: null, franja: true })
    expect(errorDelNumero(null, null)).toEqual({ campo: null, franja: false })
  })
})
