// HU-11, U-061, U-152, U-030 (T-PC5-01): la oferta terminada no muestra lo que ya no sirve, una ganancia negativa se dice
// «Perdés» y el botón del cartel se llama igual en los dos lugares. Sin DOM (`render` de svelte/server).
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import { formNuevo } from '../../lib/ofertasVista'
import type { EvaluacionOferta } from '../../lib/ofertasApi'
import ProductosOferta from './ProductosOferta.svelte'
import Simulador from './Simulador.svelte'
import ficha from './FichaOferta.svelte?raw'

const texto = (h: string) => h.replace(/<!--[\s\S]*?-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()

const EV: EvaluacionOferta = {
  precioNormalCentavos: 100_000,
  precioOfertaCentavos: 70_000,
  descuentoCentavos: 30_000,
  costoTotalCentavos: 75_000,
  costoEstimado: false,
  margenCentavos: -5_000,
  margenPb: -714,
  margenSinOfertaCentavos: 25_000,
  margenRequeridoCentavos: 7_500,
  cumplePiso: false,
  descuentoMaximoSeguroCentavos: 17_500,
  ventasExtraCada100: null,
  noAlcanza: false,
}

const simulador = (extra: Record<string, unknown> = {}) => texto(render(Simulador, { props: { evaluacion: EV, tipo: 'PRECIO', ...extra } as never }).body)

describe('ganancia negativa (U-152)', () => {
  it('dice «Perdés con la oferta» y $50, sin «-$»', () => {
    const t = simulador()
    expect(t).toContain('Perdés con la oferta $50 por unidad')
    expect(t).not.toContain('-$')
    expect(t).not.toContain('Ganás con la oferta')
  })
  it('sin la oferta también', () => {
    expect(simulador({ evaluacion: { ...EV, margenSinOfertaCentavos: -1_000 } })).toContain('Perdés sin la oferta $10 por unidad')
  })
})

describe('oferta terminada (U-061)', () => {
  it('el simulador no dice si conviene', () => {
    const t = simulador({ terminada: true })
    expect(t).not.toContain('No conviene')
    expect(t).not.toContain('margen mínimo')
    expect(t).toContain('Perdés con la oferta')
  })

  it('los productos no muestran «Sacar»', () => {
    const form = { ...formNuevo(null, '2026-12-27'), items: [{ productoId: 1, rol: 'ITEM' as const, cantidad: '1', nombre: 'Coca' }] }
    const h = (soloLectura: boolean) =>
      render(ProductosOferta, { props: { form, tipo: 'PRECIO', info: {}, deshabilitado: true, soloLectura, productosApi: { listar: async () => [] }, onElegir: () => {}, onQuitar: () => {} } as never }).body
    expect(h(true)).not.toContain('Sacar')
    // Con ventas (no terminada) la lámina sí lo dibuja, apagado.
    expect(h(false)).toContain('oferta-producto-quitar')
    // Sin poder sumar nada, no queda el buscador a la vista.
    expect(h(false)).not.toContain('Escaneá o buscá')
  })
})

describe('el cartel de la oferta tiene un solo nombre (U-030)', () => {
  it('no queda ningún «Imprimir cartel»', () => {
    expect(ficha).not.toContain('>Imprimir cartel<')
    // Uno solo, en «Cómo le fue»: el del encabezado aparecía y desaparecía.
    expect(ficha.match(/>Hacer el cartel</g)).toHaveLength(1)
  })
})

// Las fichas del grupo cargan sus datos al montar (sin DOM no se pueden dibujar): se comprueba que usan el mismo texto.
describe('grupos de precio (U-152)', () => {
  it('la ficha y la ventana de grupo nuevo no escriben «Ganás» fijo', async () => {
    const fichaGrupo = (await import('../productos/FichaGrupoPrecio.svelte?raw')).default
    const nuevo = (await import('../productos/ModalGrupoNuevo.svelte?raw')).default
    for (const fuente of [fichaGrupo, nuevo]) {
      expect(fuente).toContain('gananciaVisible(ganancia)')
      expect(fuente).not.toMatch(/· Ganás \{|<dt>Ganás<\/dt>/)
    }
  })
})

describe('oferta vencida', () => {
  it('como la terminada: sin «Sacar» ni veredicto', () => {
    expect(ficha).toContain('const terminada = $derived(soloLectura || (oferta !== null && yaTermino(oferta, new Date())))')
    expect(ficha).toContain('soloLectura={terminada}')
    expect(ficha).toContain('{terminada}')
  })
})
