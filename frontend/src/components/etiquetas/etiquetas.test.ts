// RF-13, RF-15, RF-16, RN-15 (T-DIS-18, propuesta 0061): HTML del servidor (svelte/server) de la pantalla «Etiquetas y
// carteles»; los clics, el lector y la impresión van en Playwright (e2e/etiquetas-y-carteles.spec.ts).
import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { render } from 'svelte/server'
import FilaElegible from './FilaElegible.svelte'
import PestanaEtiquetas from './PestanaEtiquetas.svelte'
import PestanaCarteles from './PestanaCarteles.svelte'
import type { ClienteEtiquetas } from '../../lib/etiquetasApi'
import type { ClienteModelosEtiqueta } from '../../lib/modelosEtiquetaApi'
import type { ClienteCarteles } from '../../lib/cartelesApi'

const leer = (ruta: string): string => readFileSync(new URL(ruta, import.meta.url), 'utf8')

describe('FilaElegible', () => {
  it('casilla, nombre, detalle, chip «Pendiente» y precio', () => {
    const h = render(FilaElegible, { props: { tildada: true, onAlternar: () => undefined, titulo: 'Yerba Mate 1 kg', detalle: 'Cambio de precio · antes $4.200', chip: 'Pendiente', precio: '$4.500' } }).body
    expect(h).toContain('Yerba Mate 1 kg')
    expect(h).toContain('antes $4.200')
    expect(h).toContain('Pendiente')
    expect(h).toContain('$4.500')
    expect(h).toMatch(/type="checkbox"[^>]*checked/)
  })
})

describe('pestañas', () => {
  it('Etiquetas: buscador, la indicación sin pendientes y el botón de imprimir apagado, sin frases fijas', () => {
    const h = render(PestanaEtiquetas, { props: { etiquetasApi: {} as ClienteEtiquetas, modelosApi: {} as ClienteModelosEtiqueta, productosApi: { listar: async () => [] } } }).body
    expect(h).toContain('Nombre o código')
    expect(h).toContain('No hay etiquetas pendientes.')
    expect(h).toContain('Elegí qué imprimir')
    expect(h).toMatch(/data-testid="etiquetas-imprimir"[^>]*disabled=""|disabled=""[^>]*data-testid="etiquetas-imprimir"/)
    expect(h).not.toContain('Elegí cuáles imprimir')
  })

  it('Carteles: buscador, «0 elegidas» y «Elegí una oferta…»; sin pendientes no ofrece «Quitar de la lista»', () => {
    const h = render(PestanaCarteles, { props: { cartelesApi: {} as ClienteCarteles, modelosApi: {} as never, ofertasApi: { listar: async () => [] } } }).body
    expect(h).toContain('Nombre de la oferta o código')
    expect(h).toContain('0 elegidas')
    expect(h).toContain('Elegí una oferta')
    expect(h).not.toContain('Quitar de la lista')
  })
})

describe('lo que reemplaza a las ventanas de antes', () => {
  it('la caja ya no tiene el modal de etiquetas y Alt+E lleva a la pantalla', () => {
    const caja = leer('../../views/CajaPC.svelte')
    expect(caja).not.toContain('ModalEtiquetas')
    expect(caja).toContain("abrir_etiquetas: () => irA(hrefGestion('etiquetas'))")
  })

  it('Ofertas ya no abre modales de cartel ni tiene «Lista de ofertas» en la cabecera', () => {
    const lista = leer('../ofertas/ListaOfertas.svelte')
    expect(lista).not.toContain('ModalCartel')
    expect(lista).not.toContain('lista-de-ofertas')
    expect(leer('../../views/Ofertas.svelte')).toContain('pedirCartelesDeOfertas')
    expect(leer('../ofertas/FichaOferta.svelte')).toContain('pedirCartelesDeOfertas([oferta.id])')
  })

  it('Productos: «Etiquetas · N» navega a #/etiquetas', () => {
    expect(leer('../../views/Productos.svelte')).toContain("href: hrefGestion('etiquetas')")
  })

  it('el lector se ignora con diálogo abierto o fuera de «Etiquetas» (RN-15)', () => {
    const v = leer('../../views/Etiquetas.svelte')
    expect(v).toContain("if (hayDialogo() || pestana !== 'etiquetas' || etiquetas === undefined) audio.error()")
  })
})
