// RF-14 RF-16 RF-30 RF-63 RN-06 RN-18 RN-25 CP-88 @PC-5 HU-11, propuesta 0130 (T-NUE-135): lo que se ve de una oferta por
// kilo (láminas 0130-1 a -4). HTML de svelte/server; el recorrido va en e2e/ofertas-kilo.spec.ts.
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import BotonProducto from './caja/BotonProducto.svelte'
import CajaTicket from './caja/CajaTicket.svelte'
import ModalPesable from './ModalPesable.svelte'
import PanelBusqueda from './PanelBusqueda.svelte'
import Simulador from './ofertas/Simulador.svelte'
import PanelResultado from './ofertas/PanelResultado.svelte'
import { mapearResultado } from '../lib/combosApi'
import fixture from '../lib/fixtures/resultadoOferta.json'

const noop = (): void => {}
const texto = (h: string): string => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const TOMATE = {
  posicion: null, productoId: 9, nombre: 'Tomate redondo', tipo: 'PESABLE' as const, codigoGenerico: null, plu: 305, precioVentaCentavos: null, precioKgCentavos: 240_000,
  categoriaId: 4, categoriaNombre: 'Verdulería', rubroId: 4, rubroNombre: 'Verdulería', activo: true, fotoUrl: null, precioOfertaCentavos: 190_000, ofertaId: 7,
}

describe('caja (lámina 0130-3)', () => {
  it('el botón dice «Oferta», el normal tachado y el de oferta', () => {
    const h = render(BotonProducto, { props: { producto: TOMATE, onElegir: noop } }).body
    expect(texto(h)).toBe('V Tomate redondo Oferta $2.400/kg $1.900/kg 305')
    expect(h).toMatch(/<s[^>]*>\$2\.400\/kg/)
    expect(texto(render(BotonProducto, { props: { producto: { ...TOMATE, precioOfertaCentavos: null }, onElegir: noop } }).body)).toBe('V Tomate redondo $2.400/kg 305')
  })
  it('en fiambrería se tacha solo el importe: con los 100 g no entra en un renglón', () => {
    const h = render(BotonProducto, { props: { producto: { ...TOMATE, nombre: 'Jamón cocido', rubroNombre: 'Fiambrería', precioKgCentavos: 1_490_000, precioOfertaCentavos: 1_190_000 }, onElegir: noop } }).body
    expect(texto(h)).toBe('F Jamón cocido Oferta $1.490 $1.190/100 g 305')
  })
  it('la búsqueda, igual, también por unidad', () => {
    const fila = { productoId: 1, nombre: 'Coca-Cola 2,25 L', marca: null, tipo: 'NORMAL', precioVentaCentavos: 395_000, precioKgCentavos: null, precioOfertaCentavos: 350_000, codigoGenerico: null, plu: null, referencia: null, codigo: '1', codigoExacto: false, unidadesPorPack: 1, precioPackCentavos: null, rubroNombre: 'Almacén', categoriaNombre: '', controlaStockEfectivo: false, stockMilesimas: null }
    const h = render(PanelBusqueda, { props: { estado: { tipo: 'articulo', texto: 'coca', resultados: [fila], seleccion: 0, hayMas: false, cargando: false, buscado: true, error: null } as never, onEscribir: noop, onElegir: noop, onCerrar: noop } }).body
    expect(texto(h)).toContain('Oferta $3.950 $3.500')
    expect(h).toMatch(/<s[^>]*>\$3\.950/)
  })
  it('el renglón del ticket lleva la palabra «Oferta»', () => {
    const base = { productoId: 9, descripcion: 'Tomate redondo', unidadesPorPack: 1 }
    const items = [
      { ...base, id: 1, tipo: 'PESABLE' as const, cantidadMilesimas: 640, precioUnitarioCentavos: 190_000, importeCentavos: 121_600, ofertaId: 7, ofertaTipo: 'PRECIO' as const },
      { ...base, id: 2, tipo: 'PRODUCTO' as const, descripcion: 'Yerba', cantidadMilesimas: 1000, precioUnitarioCentavos: 100_000, importeCentavos: 100_000 },
    ]
    const h = render(CajaTicket, { props: { items, venta: { items, ultimoItemId: 1, unidades: 2 } as never, seleccionadoId: null, enviando: false, teclaBorrar: 'Supr', onSeleccionarItem: noop, onQuitarItem: noop, onSumarItem: noop, onRestarItem: noop } }).body
    expect(h.match(/data-testid="item-oferta"/g)).toHaveLength(1)
    expect(texto(h)).toContain('0,640 kg Tomate redondo Oferta')
    expect(texto(h)).toContain('$1.900 el kilo $1.216')
  })
})

describe('recuadro de peso (lámina 0130-4)', () => {
  const abrir = (extra: object): string =>
    texto(render(ModalPesable, { props: { producto: { productoId: 9, nombre: 'Tomate redondo', plu: 305, precioKgCentavos: 240_000, rubroNombre: 'Verdulería', ...extra }, onConfirmar: noop, onCancelar: noop, onEditar: noop } }).body)
  it('arriba dice el precio de oferta y el de antes, y lo aclara abajo', () => {
    const t = abrir({ precioOfertaCentavos: 190_000 })
    expect(t).toContain('$1.900 el kilo · Oferta, antes $2.400')
    expect(t).toContain('Los gramos y el importe se calculan con el precio de oferta.')
  })
  it('con un nombre largo se corta el nombre, no el precio ni la palabra «Oferta»', () => {
    const h = render(ModalPesable, { props: { producto: { productoId: 9, nombre: 'Jamón crudo estacionado Paladini', plu: 305, precioKgCentavos: 2_490_000, precioOfertaCentavos: 1_990_000, rubroNombre: 'Fiambrería' }, onConfirmar: noop, onCancelar: noop, onEditar: noop } }).body
    expect(h).toMatch(/<span[^>]*truncate[^>]*>Jamón crudo estacionado Paladini</)
    expect(h).toMatch(/<span[^>]*shrink-0[^>]*>\$19\.900 el kilo · Oferta, antes \$24\.900</)
  })
  it('sin oferta, como siempre', () => {
    const t = abrir({ precioOfertaCentavos: null })
    expect(t).toContain('$2.400 el kilo')
    expect(t).not.toContain('ferta')
  })
})

describe('ficha de la oferta (lámina 0130-1)', () => {
  const ev = { precioNormalCentavos: 240_000, precioOfertaCentavos: 190_000, descuentoCentavos: 50_000, costoTotalCentavos: 130_000, costoEstimado: false, margenCentavos: 60_000, margenPb: 4615, margenSinOfertaCentavos: 110_000, margenRequeridoCentavos: 19_500, cumplePiso: true, descuentoMaximoSeguroCentavos: 90_500, ventasExtraCada100: 84, noAlcanza: false }
  it('«¿Conviene?» habla de kilos', () => {
    const t = texto(render(Simulador, { props: { evaluacion: ev, tipo: 'PRECIO', pesable: true, ritmo: { vendiaPorDia: 12_500, necesitaPorDia: 22_917 }, vendePorDia: 18_714 } }).body)
    expect(t).toContain('$600 por kilo')
    expect(t).toContain('$1.100 por kilo')
    expect(t).toContain('Venías vendiendo 12,5 kg por día')
    expect(t).toContain('Hoy no conviene: vendés 18,7 kg por día y necesitás 22,9.')
  })
  it('por unidad sigue «por unidad»', () => {
    expect(texto(render(Simulador, { props: { evaluacion: ev, tipo: 'PRECIO' } }).body)).toContain('$600 por unidad')
  })
  it('«Cómo le fue» cuenta kilos', () => {
    const r = mapearResultado({ ...fixture.final, vendidas_milesimas: 131_000, vendidas_por_dia_milesimas: 18_714, antes_por_dia_milesimas: 12_500, dias: 7 })
    const t = texto(render(PanelResultado, { props: { estado: { tipo: 'listo', resultado: r }, pesable: true, necesitaPorDia: 22_914 } }).body)
    expect(t).toContain('Vendidos en 7 días 131 kg · 18,7 por día')
    expect(t).toContain('Antes de la oferta 12,5 kg por día')
    expect(t).toContain('faltan 4,2 kg por día.')
  })
})
