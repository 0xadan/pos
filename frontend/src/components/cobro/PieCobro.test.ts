// N-22 (RF-53): el botón de cobrar dice el mismo importe que se anota, con el recargo de la tarjeta.
import { describe, expect, it } from 'vitest'
import modal from '../ModalCobro.svelte?raw'
import pie from './PieCobro.svelte?raw'

describe('pie del cobro con recargo', () => {
  // N-22: ModalCobro no se puede montar acá (sin DOM); se mira qué total le pasa al pie.
  it('el total del botón incluye el recargo', () => {
    expect(modal).toContain('total={formatearPantalla(totalACobrarPreview)}')
  })
  // N-22: el nombre accesible ya lleva el total; no se repite en un texto aparte.
  it('no hay un segundo «Total a cobrar» escondido', () => {
    expect(pie).not.toContain('Total a cobrar')
  })
})
