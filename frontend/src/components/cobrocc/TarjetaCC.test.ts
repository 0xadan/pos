// RF-21 RF-77 (auditoría 2026-12-26, U-097 en el cobro de cuenta): la marca que falta se dice debajo de su campo.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import { errorTarjetaCC, MENSAJE_SIN_MARCA } from '../../lib/cobro'
import TarjetaCC from './TarjetaCC.svelte'

const datos = { marca: '', cuotas: '1', lote: '', cupon: '' }

describe('tarjeta en el cobro de cuenta', () => {
  it('sin marca pide la marca; con lotes, después pide lote y cupón', () => {
    expect(errorTarjetaCC({ ...datos, marca: '  ' }, false)).toBe(MENSAJE_SIN_MARCA)
    expect(errorTarjetaCC(datos, true)).toBe(MENSAJE_SIN_MARCA)
    expect(errorTarjetaCC({ ...datos, marca: 'Visa' }, true)).toBe('Completá marca, lote y cupón de la tarjeta.')
    expect(errorTarjetaCC({ ...datos, marca: 'Visa' }, false)).toBeNull()
  })

  it('el error va en el campo Marca, marcado como inválido', () => {
    const html = render(TarjetaCC, { props: { ...datos, controlarLotes: false, enviando: false, errorMarca: MENSAJE_SIN_MARCA, onCampo: () => {} } }).body
    expect(html).toMatch(/id="cc-marca"[^>]*aria-invalid="true"/)
    expect(html).toContain('id="cc-marca-error"')
    expect(html).toContain(MENSAJE_SIN_MARCA)
  })
})
