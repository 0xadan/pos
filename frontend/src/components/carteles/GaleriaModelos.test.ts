// RF-16 (T-DIS-14, ADR 0078): la galería del cartel suma los modelos subidos por el Dueño en la Epson (no en la
// Vidriera) y «Dónde va» son cuatro botones. HTML del servidor (svelte/server), como PanelCartel.test.ts.
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import GaleriaModelos from './GaleriaModelos.svelte'
import TarjetaDondeVa from './TarjetaDondeVa.svelte'
import type { Partes } from '../../lib/cartelesApi'
import type { ModeloCartelConSvg } from '../../lib/modelosCartelApi'

const PARTES: Partes = {
  oferta_id: 5,
  version: '0123456789abcdef',
  tipo: 'PRECIO',
  estado: 'ACTIVA',
  vigente_ahora: true,
  titulo: 'Aceite',
  banda: '',
  comercio: 'Almacén',
  productos: [{ producto_id: 1, nombre: 'Aceite', cantidad_milesimas: 1000, pesable: false, presentacion: null, codigo_barras: null, precio_normal_centavos: 450000, importe_centavos: 450000 }],
  precio_centavos: 399000,
  antes_centavos: 450000,
  ahorro_centavos: 51000,
  porcentaje: 11,
  cada_una_centavos: null,
  condicion: null,
  descuento_centavos: null,
  descuento_pb: null,
  precio_unidad: null,
  vigencia: { desde: '2026-12-14T03:00:00Z', hasta: '2026-12-19T03:00:00Z', dias: 5, solo_hoy: false, texto: 'Hasta el sábado' },
  modelos: { vertical: ['precio_gigante'], horizontal: ['precio_gigante'], tira: [], a4: ['precio'] },
}

const SUBIDO: ModeloCartelConSvg = { id: 3, nombre: 'Mi estrella', alto_px: 800, activo: true, marcas: ['precio'], tiene_codigo_barras: false, svg: '<svg/>' }

const galeria = (medio: 'mostrador' | 'vidriera', elegido: string | null = null): string =>
  render(GaleriaModelos, { props: { partes: PARTES, medio, elegido, onElegir: () => undefined, subidos: [SUBIDO] } }).body

describe('GaleriaModelos con modelos subidos', () => {
  it('en la Epson aparecen después de los fijos, con su nombre', () => {
    const h = galeria('mostrador')
    expect(h).toContain('data-testid="cartel-modelo-precio_gigante"')
    expect(h).toContain('data-testid="cartel-modelo-subido:3"')
    expect(h).toContain('Mi estrella')
    expect(h.indexOf('cartel-modelo-precio_gigante')).toBeLessThan(h.indexOf('cartel-modelo-subido:3'))
  })
  it('elegido, queda marcado', () => {
    expect(galeria('mostrador', 'subido:3')).toMatch(/aria-pressed="true"[^>]*data-testid="cartel-modelo-subido:3"/)
  })
  it('en la Vidriera (A4) no', () => {
    expect(galeria('vidriera')).not.toContain('subido:3')
  })
  it('«Dónde va» son cuatro botones y apaga los medios sin modelo', () => {
    const h = render(TarjetaDondeVa, { props: { elegido: 'mostrador', disponibles: ['mostrador', 'vidriera'], onElegir: () => undefined } }).body
    for (const m of ['gondola', 'mostrador', 'estante', 'vidriera']) expect(h).toContain(`data-testid="cartel-medio-${m}"`)
    expect(h).toMatch(/disabled=""[^>]*data-testid="cartel-medio-gondola"/)
    expect(h).not.toMatch(/disabled=""[^>]*data-testid="cartel-medio-vidriera"/)
    expect(h).toContain('Vidriera A4')
  })
})
