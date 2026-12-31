import { describe, expect, it } from 'vitest'
import { cantidadEnPacks, textoLlego, textoPacks } from './packs'

describe('cantidades en packs (RF-18, RF-90)', () => {
  it('entra justo: se muestra en packs; si no, en unidades', () => {
    expect(cantidadEnPacks(48_000, 6, 'NORMAL')).toEqual({ numero: '8', enPacks: true })
    expect(textoPacks(6_000, 6, 'NORMAL')).toBe('1 pack')
    expect(textoPacks(13_000, 6, 'NORMAL')).toBe('13 u.')
    expect(textoPacks(12_000, 1, 'NORMAL')).toBe('12 u.')
  })
  it('lo pesable va en kilos', () => {
    expect(textoPacks(4_500, 1, 'PESABLE')).toBe('4,5 kg')
    expect(cantidadEnPacks(0, 6, 'NORMAL')).toEqual({ numero: '0', enPacks: false })
  })
  it('lo que llegó de lo pedido y cuánto faltó (RF-98, CP-117)', () => {
    const r = (esperadaMilesimas: number, recibidaMilesimas: number, unidadesPorPack = 8) => ({ esperadaMilesimas, recibidaMilesimas, unidadesPorPack })
    expect(textoLlego(r(16_000, 16_000), 'NORMAL')).toEqual({ tono: 'listo', texto: '2 packs' })
    expect(textoLlego(r(16_000, 24_000), 'NORMAL')).toEqual({ tono: 'listo', texto: '3 packs' })
    expect(textoLlego(r(16_000, 8_000), 'NORMAL')).toEqual({ tono: 'atencion', texto: '1 pack · faltó 1' })
    expect(textoLlego(r(32_000, 8_000), 'NORMAL')).toEqual({ tono: 'atencion', texto: '1 pack · faltaron 3' })
    expect(textoLlego(r(16_000, 12_000), 'NORMAL')).toEqual({ tono: 'atencion', texto: '12 u. · faltó 4 u.' })
    expect(textoLlego(r(20_000, 12_000), 'NORMAL')).toEqual({ tono: 'atencion', texto: '12 u. · faltó 1 pack' })
    expect(textoLlego(r(16_000, 0), 'NORMAL')).toEqual({ tono: 'atencion', texto: 'No llegó' })
    expect(textoLlego(r(8_000, 7_500, 1), 'PESABLE')).toEqual({ tono: 'atencion', texto: '7,5 kg · faltó 500 g' })
  })
})
