// RF-16, CP-73 (ADR 0068, plan T-PC5-03; T-DIS-18): el HTML del panel de un cartel, del lote y de su pie en cada estado. Sin librería de
// componentes ni DOM, se prueba lo que genera Svelte en el servidor (`render` de svelte/server), como
// ComprobantesVenta.test.ts; los clics y la impresión real van en Playwright (e2e/carteles.spec.ts, Tanda 3).
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import PanelCartelUno from './PanelCartelUno.svelte'
import PieCartel from './PieCartel.svelte'
import ContadorCopias from './ContadorCopias.svelte'
import PanelCartelesLote from './PanelCartelesLote.svelte'
import ImprimirListaOfertas from './ImprimirListaOfertas.svelte'
import type { ClienteCarteles, Partes } from '../../lib/cartelesApi'
import type { CargaCartel } from '../../lib/cartelesModal'

const PARTES: Partes = {
  oferta_id: 5,
  version: '0123456789abcdef',
  tipo: 'CANTIDAD',
  estado: 'ACTIVA',
  vigente_ahora: true,
  titulo: 'Coca-Cola 2,25 L',
  banda: 'LLEVANDO 3',
  comercio: 'Almacén Don José',
  productos: [
    { producto_id: 1, nombre: 'Coca-Cola 2,25 L', cantidad_milesimas: 1000, pesable: false, presentacion: 'Botella de 2,25 L', codigo_barras: '7790895000997', precio_normal_centavos: 100000, importe_centavos: 100000 },
  ],
  precio_centavos: 420000,
  antes_centavos: 450000,
  ahorro_centavos: 30000,
  porcentaje: 6,
  cada_una_centavos: 140000,
  condicion: null,
  descuento_centavos: null,
  descuento_pb: null,
  precio_unidad: null,
  vigencia: { desde: '2026-12-14T03:00:00Z', hasta: '2026-12-19T03:00:00Z', dias: 5, solo_hoy: false, texto: 'Hasta el sábado' },
  modelos: {
    vertical: ['precio_gigante', 'semana', 'estrella'],
    horizontal: ['precio_gigante', 'semana', 'estrella'],
    tira: [],
    a4: ['precio', 'porcentaje'],
  },
}

const API = {} as ClienteCarteles
const html = (carga: CargaCartel): string => render(PanelCartelUno, { props: { api: API, ofertaId: 5, cargaInicial: carga } }).body

describe('PanelCartelUno', () => {
  it('cargando: «Cargando…», «Dónde va» y Imprimir apagado', () => {
    const h = html({ estado: 'cargando' })
    expect(h).toContain('Cargando…')
    expect(h).toContain('Dónde va')
    expect(h).toMatch(/data-testid="cartel-imprimir"[^>]*disabled=""|disabled=""[^>]*data-testid="cartel-imprimir"/)
  })

  it('404: «Esa oferta no existe.», sin Reintentar y Imprimir apagado', () => {
    const h = html({ estado: 'error', mensaje: 'Esa oferta no existe.', reintentar: false })
    expect(h).toContain('Esa oferta no existe.')
    expect(h).not.toContain('Reintentar')
    expect(h).toMatch(/data-testid="cartel-imprimir"[^>]*disabled=""|disabled=""[^>]*data-testid="cartel-imprimir"/)
  })

  it('500: «Algo falló. Probá de nuevo.» con Reintentar', () => {
    const h = html({ estado: 'error', mensaje: 'Algo falló. Probá de nuevo.', reintentar: true })
    expect(h).toContain('Algo falló. Probá de nuevo.')
    expect(h).toContain('Reintentar')
  })

  it('Mostrador (el de arranque): «1 de 1», galería, Copias, sin Guardar PDF', () => {
    const h = html({ estado: 'listo', partes: PARTES })
    expect(h).toContain('1 de 1')
    expect(h).toContain('Mostrador')
        expect(h).toContain('Precio gigante')
    expect(h).toContain('Estrella')
    expect(h).toContain('De la semana')
    expect(h).toContain('Copias')
    expect(h).not.toContain('Guardar PDF')
    expect(h).not.toContain('Por hoja')
    expect(h).toContain('molde-80-vertical')
  })

  it('una venta cruzada abre en Vidriera con «Por hoja», «Destacar» y «Guardar PDF», sin Copias', () => {
    const cruzada: Partes = { ...PARTES, tipo: 'CRUZADA', modelos: { vertical: [], horizontal: [], tira: [], a4: ['porcentaje', 'condicion'] }, precio_centavos: null, antes_centavos: null, ahorro_centavos: null, porcentaje: null, cada_una_centavos: null, condicion: '2ª unidad', descuento_pb: 5000, banda: 'PROMO' }
    const h = html({ estado: 'listo', partes: cruzada })
    expect(h).toContain('Por hoja')
    expect(h).toContain('Destacar')
    expect(h).toContain('Guardar PDF')
    expect(h).toContain('Vertical')
    expect(h).toContain('Horizontal')
    expect(h).not.toContain('Copias')
    // Góndola, Mostrador y Estante apagados
    expect(h).toMatch(/disabled=""[^>]*data-testid="cartel-medio-mostrador"/)
    expect(h).not.toMatch(/disabled=""[^>]*data-testid="cartel-medio-vidriera"/)
  })
})

describe('PieCartel', () => {
  const pie = (p: Parameters<typeof PieCartel>[1]['pie']): string => render(PieCartel, { props: { pie: p } }).body
  it('impreso', () => {
    expect(pie({ tipo: 'impreso' })).toContain('✓ Impreso')
  })
  it('en cola', () => {
    const h = pie({ tipo: 'en_cola', mensaje: 'La impresora no responde.' })
    expect(h).toContain('! En cola')
    expect(h).toContain('La impresora no responde.')
  })
  it.each([
    'La oferta cambió. Revisá el cartel.',
    'Esa oferta no está activa o ya venció.',
    'Esto lo puede hacer solo el Dueño.',
    'Hay 20 carteles en la cola. Imprimí o descartá alguno.',
    'El cartel es demasiado largo.',
  ])('error: %s', (mensaje) => {
    const h = pie({ tipo: 'error', mensaje })
    expect(h).toContain(mensaje)
    expect(h).toContain('✕')
  })
  it('vacío: sin texto', () => {
    expect(pie({ tipo: 'vacio' })).not.toContain('Impreso')
  })
})

describe('ContadorCopias', () => {
  const contador = (copias: number): string => render(ContadorCopias, { props: { copias, onCambiar: () => undefined } }).body
  it('en 1 el − está apagado y el + no', () => {
    const h = contador(1)
    expect(h).toMatch(/aria-label="Menos"[^>]*disabled=""/)
    expect(h).not.toMatch(/aria-label="Más"[^>]*disabled=""/)
  })
  it('en 10 el + está apagado y el − no', () => {
    const h = contador(10)
    expect(h).toMatch(/aria-label="Más"[^>]*disabled=""/)
    expect(h).not.toMatch(/aria-label="Menos"[^>]*disabled=""/)
    expect(h).toContain('>10<')
  })
})

describe('lote y lista', () => {
  it('el lote arranca cargando, con «Dónde va» y el botón apagado', () => {
    const h = render(PanelCartelesLote, { props: { api: API, ids: [1, 2, 3] } }).body
    expect(h).toContain('Dónde va')
    expect(h).toContain('Cargando…')
    expect(h).toContain('Imprimir carteles')
    expect(h).toMatch(/data-testid="cartel-imprimir"[^>]*disabled=""|disabled=""[^>]*data-testid="cartel-imprimir"/)
  })
  it('«Imprimir lista de ofertas» es un botón de la pestaña, sin ventana', () => {
    const h = render(ImprimirListaOfertas, { props: { api: API } }).body
    expect(h).toContain('Imprimir lista de ofertas')
    expect(h).not.toContain('role="dialog"')
  })
})
