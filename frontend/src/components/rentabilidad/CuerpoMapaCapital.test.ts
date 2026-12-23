// T-PC6-04, tanda 4 (RF-22, RN-17, RN-05; bocetos MapaProductosInmovilizado*): columna «Capital parado».
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { EstadoMapa } from '../../lib/rentabilidad'
import type { MapaProductos, ProductoMapa } from '../../lib/rentabilidadApi'
import CuerpoMapa from './CuerpoMapa.svelte'

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()

function prod(id: number, nombre: string, cap: number | null, est = false): ProductoMapa {
  return {
    productoId: id, nombre, categoria: 'INMOVILIZADO', tickets: 1, montoCentavos: 380000, netaCentavos: 114000,
    gananciaTipo: 'real', margenNetoPb: 3000, margenSobreCostoPb: 3000, cantidadMilesimas: 1000, unidad: 'u', stockMilesimas: 2000, capitalParadoCentavos: cap, capitalEstimado: est,
  } as unknown as ProductoMapa
}
const estado = (ps: ProductoMapa[]): EstadoMapa => ({ tipo: 'listo', mapa: { productos: ps, avisos: [] } as unknown as MapaProductos, dias: 30 })
const dibujar = (e: EstadoMapa, grupo = 'INMOVILIZADO', extra: Record<string, unknown> = { controlStock: true }) =>
  render(CuerpoMapa, { props: { estado: e, grupo, onGrupo() {}, onReintentar() {}, onCargarComisiones() {}, ...extra } as never }).body

describe('CuerpoMapa: capital parado', () => {
  const ps = [prod(1, 'Palmitos', 4560000), prod(2, 'Aceto', 3150000, true), prod(3, 'Té', null)]
  it('Inmovilizado con importes: columna, ≈ en estimado, — en null, sin total', () => {
    const t = texto(dibujar(estado(ps)))
    expect(t).toContain('Margen Capital parado')
    expect(t).toContain('$45.600')
    expect(t).toContain('≈ $31.500')
    expect(t).toMatch(/Té 1 \$3.800 \$1.140 30 % —$/)
    expect(t).not.toMatch(/total/i)
  })
  it('otro grupo: sin columna', () => {
    expect(texto(dibujar(estado([{ ...prod(1, 'Palmitos', 100), categoria: 'ESTRELLA' }]), 'ESTRELLA'))).not.toContain('Capital parado')
  })
  it('Inmovilizado sin ningún importe: sin columna', () => {
    expect(texto(dibujar(estado([prod(1, 'Té', null)])))).not.toContain('Capital parado')
  })
  it('control global apagado: sin columna', () => {
    expect(texto(dibujar(estado(ps), 'INMOVILIZADO', { controlStock: false }))).not.toContain('Capital parado')
  })
})
