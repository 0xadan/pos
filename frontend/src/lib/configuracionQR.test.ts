// T-PC2-03 decisión 6: vencimiento del QR en segundos en Configuración.
// RF-08, RNF-10 @PC-2. Mínimo 30 s (Mercado Pago).
import { describe, expect, it } from 'vitest'
import { segundosAVencimiento, textoValorFlag, vencimientoASegundos } from './configuracionVista'

describe('mp_qr_vencimiento', () => {
  it.each([
    ['PT10M', '600'],
    ['PT30S', '30'],
    ['PT1H1M1S', '3661'],
  ])('%s se muestra como %s segundos', (v, s) => {
    expect(vencimientoASegundos(v)).toBe(s)
  })
  it.each([
    ['30', 'PT30S'],
    [' 600 ', 'PT600S'],
    ['29', null],
    ['', null],
    ['1,5', null],
    ['-60', null],
  ])('"%s" se guarda como %s', (t, v) => {
    expect(segundosAVencimiento(t)).toBe(v)
  })
  it('los valores existentes se siguen mostrando', () => {
    expect(textoValorFlag('mp_qr_vencimiento', 'PT10M')).toBe('10 minutos')
  })
})
