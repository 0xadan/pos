// RF-16, CP-73 (ADR 0068, plan T-PC5-03; lámina P-Carteles): el HTML del panel «Cómo sale» y de su pie en cada estado.
// Sin librería de componentes ni DOM, se prueba lo que genera Svelte en el servidor (`render` de svelte/server), como
// ComprobantesVenta.test.ts; los clics y la impresión real van en Playwright (e2e/carteles.spec.ts).
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import PanelCartel from './PanelCartel.svelte'
import PieCartel from './PieCartel.svelte'
import ContadorCopias from './ContadorCopias.svelte'
import type { ClienteCarteles, Partes } from '../../lib/cartelesApi'
import type { ModeloCartelConSvg } from '../../lib/modelosCartelApi'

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
  vigencia: { desde: '2026-12-14T03:00:00Z', hasta: '2099-12-19T03:00:00Z', dias: 5, dias_semana: [], solo_hoy: false, texto: 'Hasta el sábado' },
  modelos: {
    vertical: ['precio_gigante', 'semana', 'estrella'],
    horizontal: ['precio_gigante', 'semana', 'estrella'],
    tira: [],
    a4: ['precio', 'porcentaje'],
  },
}
const SUBIDO: ModeloCartelConSvg = { id: 3, nombre: 'Mi estrella', alto_px: 800, activo: true, marcas: ['precio'], tiene_codigo_barras: false, svg: '<svg/>' }

const API = {} as ClienteCarteles
const html = (props: Partial<Parameters<typeof PanelCartel>[1]> = {}): string =>
  render(PanelCartel, { props: { api: API, ids: [5], vistaId: 5, cargaInicial: [PARTES], ...props } }).body
const apagado = (h: string, testid: string): boolean => new RegExp(`disabled=""[^>]*data-testid="${testid}"|data-testid="${testid}"[^>]*disabled=""`).test(h)

describe('PanelCartel', () => {
  it('sin nada elegido: lo dice y apaga Imprimir', () => {
    const h = html({ ids: [], vistaId: null, cargaInicial: [] })
    expect(h).toContain('Elegí una oferta para ver su cartel.')
    expect(apagado(h, 'cartel-imprimir')).toBe(true)
  })

  // 0161 punto 19 (U-135): la vista previa usa el alto libre del panel.
  it('la vista previa crece con el panel', () => {
    const clases = html().match(/class="([^"]*)" data-testid="cartel-vista"/)![1].split(/\s+/)
    expect(clases).toEqual(expect.arrayContaining(['flex-1', 'min-h-48']))
    expect(clases).not.toContain('h-76')
  })

  it('404: «Esa oferta no existe.», sin Reintentar y Imprimir apagado', () => {
    const h = html({ cargaInicial: [], errorInicial: { mensaje: 'Esa oferta no existe.', reintentar: false } })
    expect(h).toContain('Esa oferta no existe.')
    expect(h).not.toContain('Reintentar')
    expect(apagado(h, 'cartel-imprimir')).toBe(true)
  })

  it('500: «Algo falló. Probá de nuevo.» con Reintentar', () => {
    const h = html({ cargaInicial: [], errorInicial: { mensaje: 'Algo falló. Probá de nuevo.', reintentar: true } })
    expect(h).toContain('Algo falló. Probá de nuevo.')
    expect(h).toContain('Reintentar')
  })

  it('Mostrador (el de arranque): los cuatro «Dónde va», modelos, copias en el botón y sin PDF', () => {
    const h = html({ copias: { 5: 3 } })
    for (const m of ['gondola', 'mostrador', 'estante', 'vidriera']) expect(h).toContain(`data-testid="cartel-medio-${m}"`)
    expect(h).toContain('Vidriera A4')
    for (const n of ['Precio gigante', 'De la semana', 'Estrella']) expect(h).toContain(n)
    expect(h).toContain('Imprimir 3 carteles')
    expect(apagado(h, 'cartel-guardar-pdf')).toBe(true)
    expect(apagado(h, 'cartel-por-hoja')).toBe(true)
    expect(apagado(h, 'cartel-medio-estante')).toBe(true)
    expect(h).toContain('molde-80-vertical')
  })

  it('RF-16 (T-DIS-14, ADR 0078): en la Epson suma los modelos subidos después de los fijos', () => {
    const h = html({ subidos: [SUBIDO] })
    expect(h).toContain('Mi estrella')
    expect(h.indexOf('Estrella')).toBeLessThan(h.indexOf('Mi estrella'))
  })

  it('una venta cruzada abre en Vidriera con «Destacar», orientación y PDF, sin los modelos subidos', () => {
    const cruzada: Partes = { ...PARTES, tipo: 'CRUZADA', modelos: { vertical: [], horizontal: [], tira: [], a4: ['porcentaje', 'condicion'] }, precio_centavos: null, antes_centavos: null, ahorro_centavos: null, porcentaje: null, cada_una_centavos: null, condicion: '2ª unidad', descuento_pb: 5000, banda: 'PROMO' }
    const h = html({ cargaInicial: [cruzada], subidos: [SUBIDO] })
    expect(h).toContain('En la hoja A4')
    expect(h).toContain('Destacar')
    expect(h).toContain('Vertical')
    expect(h).toContain('Horizontal')
    expect(h).not.toContain('Mi estrella')
    expect(apagado(h, 'cartel-guardar-pdf')).toBe(false)
    expect(apagado(h, 'cartel-medio-mostrador')).toBe(true)
    expect(apagado(h, 'cartel-medio-vidriera')).toBe(false)
  })

  it('varias ofertas: las que no salen en ese medio se avisan y no se cuentan', () => {
    const otra: Partes = { ...PARTES, oferta_id: 6, titulo: 'Hamburguesas + pan', modelos: { vertical: [], horizontal: [], tira: [], a4: ['porcentaje'] } }
    const h = html({ ids: [5, 6], cargaInicial: [PARTES, otra] })
    expect(h).toContain('Imprimir 1 cartel')
    expect(h).toContain('No sale en este cartel: Hamburguesas + pan.')
  })
})

describe('PieCartel', () => {
  const pie = (p: Parameters<typeof PieCartel>[1]['pie']): string => render(PieCartel, { props: { pie: p } }).body
  it('impreso', () => {
    expect(pie({ tipo: 'impreso' })).toContain('Impreso')
  })
  it('en cola', () => {
    const h = pie({ tipo: 'en_cola', mensaje: 'La impresora no responde.' })
    expect(h).toContain('En cola')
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
    expect(h).toContain('role="alert"')
  })
  it('vacío: sin texto', () => {
    expect(pie({ tipo: 'vacio' })).not.toContain('Impreso')
  })
})

describe('ContadorCopias', () => {
  const contador = (copias: number): string => render(ContadorCopias, { props: { copias, onCambiar: () => undefined } }).body
  const boton = (h: string, nombre: string): string => new RegExp(`<button[^>]*aria-label="${nombre}"[^>]*>`).exec(h)?.[0] ?? ''
  it('en 1 el − está apagado y el + no', () => {
    const h = contador(1)
    expect(boton(h, 'Menos copias')).toContain(' disabled=""')
    expect(boton(h, 'Más copias')).not.toContain('disabled=""')
  })
  it('en 10 el + está apagado y el − no', () => {
    const h = contador(10)
    expect(boton(h, 'Más copias')).toContain(' disabled=""')
    expect(boton(h, 'Menos copias')).not.toContain('disabled=""')
    expect(h).toContain('>10<')
  })
})

describe('PanelCartel: por qué «Guardar como PDF» está apagado (U-092)', () => {
  it('fuera de la Vidriera lo dice a la vista, no solo en el title', () => {
    expect(html().replace(/<[^>]+>/g, ' ')).toContain('El PDF es para la hoja de la vidriera (A4).')
    const cruzada: Partes = { ...PARTES, tipo: 'CRUZADA', modelos: { vertical: [], horizontal: [], tira: [], a4: ['porcentaje'] } }
    expect(html({ cargaInicial: [cruzada] }).replace(/<[^>]+>/g, ' ')).not.toContain('El PDF es para la hoja')
  })
})
