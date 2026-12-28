// T-PC6-04, tanda 2. RF-19, RN-05, RN-15 (dibujos CajaBusquedaStock*, CajaBusquedaSinStock): botón «Stock» en el
// pie de la búsqueda solo si el elegido controla stock; apretado, insignia neutra en el elegido.
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import PanelBusqueda from './PanelBusqueda.svelte'
import type { FilaBusqueda } from '../lib/busqueda'
import type { EstadoBusquedaDatos } from '../stores/busqueda.svelte'

function fila(id: number, nombre: string, extra: Partial<FilaBusqueda> = {}): FilaBusqueda {
  return {
    productoId: id, nombre, marca: null, tipo: 'UNITARIO', precioVentaCentavos: 450000, precioKgCentavos: null,
    codigoGenerico: null, plu: null, referencia: null, codigo: String(id), codigoExacto: false, unidadesPorPack: 1,
    precioPackCentavos: null, rubroNombre: 'Almacén', categoriaNombre: 'Yerba', controlaStockEfectivo: false,
    stockMilesimas: null, ...extra,
  } as FilaBusqueda
}

function estado(resultados: FilaBusqueda[], seleccion: number): EstadoBusquedaDatos {
  return { tipo: 'articulo', texto: 'yerba', resultados, seleccion, hayMas: false, cargando: false, buscado: true, error: null }
}

const html = (e: EstadoBusquedaDatos, verStock: boolean) =>
  render(PanelBusqueda, { props: { estado: e, onEscribir: () => {}, onElegir: () => {}, verStock, onAlternarStock: () => {}, onCerrar: () => {}, teclaStock: 'Alt+S' } }).body

const CON = fila(1, 'Yerba Playadito 1 kg', { controlaStockEfectivo: true, stockMilesimas: 12000 })
const SIN = fila(2, 'Yerba Taragüí 1 kg')

describe('PanelBusqueda: stock (RF-19)', () => {
  it('sin control en el elegido no hay botón ni insignia', () => {
    const h = html(estado([CON, SIN], 1), true)
    expect(h).not.toContain('data-testid="boton-stock"')
    expect(h).not.toContain('Stock 12')
  })

  it('con control y sin apretar: botón «Stock» con Alt+S, sin hundir y sin insignia', () => {
    const h = html(estado([CON, SIN], 0), false)
    expect(h).toContain('data-testid="boton-stock"')
    expect(h).toContain('aria-pressed="false"')
    expect(h).toContain('Alt+S')
    expect(h).not.toContain('insignia-stock')
  })

  it('ADR 0028: se puede cerrar con un botón', () => {
    expect(html(estado([CON], 0), false)).toContain('data-testid="cerrar-busqueda"')
  })

  it('apretado: botón hundido e insignia «Stock 12 unidades» en el elegido', () => {
    const h = html(estado([CON, SIN], 0), true)
    expect(h).toContain('aria-pressed="true"')
    expect(h).toContain('Stock 12 unidades')
  })

  it('pesable en kg y negativo con «−» (sin rojo)', () => {
    const kg = fila(3, 'Jamón', { tipo: 'PESABLE', controlaStockEfectivo: true, stockMilesimas: 3250 })
    expect(html(estado([kg], 0), true)).toContain('Stock 3,250 kg')
    const neg = fila(4, 'Yerba', { controlaStockEfectivo: true, stockMilesimas: -3000 })
    const h = html(estado([neg], 0), true)
    expect(h).toContain('Stock −3 unidades')
    expect(h).not.toMatch(/insignia-stock[^>]*error/)
  })

  it('la insignia solo va en el elegido', () => {
    const otro = fila(5, 'Otra', { controlaStockEfectivo: true, stockMilesimas: 5000 })
    const h = html(estado([CON, otro], 0), true)
    expect(h).toContain('Stock 12 unidades')
    expect(h).not.toContain('Stock 5 unidades')
  })
})
