// RF-13, RF-15, RF-16, RN-15 (T-DIS-18, propuesta 0061): HTML del servidor (svelte/server) de la pantalla «Etiquetas y
// carteles»; los clics, el lector y la impresión van en Playwright (e2e/etiquetas-y-carteles.spec.ts).
import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { render } from 'svelte/server'
import { NAV_GESTION } from '../../lib/gestion'
import PestanaEtiquetas from './PestanaEtiquetas.svelte'
import PestanaCarteles from './PestanaCarteles.svelte'
import type { ClienteEtiquetas } from '../../lib/etiquetasApi'
import type { ClienteModelosEtiqueta } from '../../lib/modelosEtiquetaApi'
import type { ClienteCarteles } from '../../lib/cartelesApi'

const leer = (ruta: string): string => readFileSync(new URL(ruta, import.meta.url), 'utf8')

describe('pestañas', () => {
  it('Etiquetas: el buscador, la cola, «Cómo salen» y el botón de imprimir apagado', () => {
    const h = render(PestanaEtiquetas, { props: { etiquetasApi: {} as ClienteEtiquetas, modelosApi: {} as ClienteModelosEtiqueta, productosApi: { listar: async () => [] } } }).body
    expect(h).toContain('Escaneá o buscá un producto para sumar su etiqueta')
    expect(h).toContain('Sumar por categoría…')
    // El número lo dice la pestaña y «cuántas marcadas», el botón de imprimir.
    expect(h).toContain('En la cola')
    expect(h).not.toContain('Para imprimir · 0')
    expect(h).not.toContain('Etiquetas marcadas')
    expect(h).toContain('Cómo salen')
    expect(h).toContain('Elegí qué imprimir')
    expect(h).toMatch(/data-testid="etiquetas-imprimir"[^>]*disabled=""|disabled=""[^>]*data-testid="etiquetas-imprimir"/)
    expect(h).not.toContain('Vaciar la cola')
  })

  it('Carteles: las dos cabeceras y «Elegí una oferta…»; sin cola no hay «Quitar»', () => {
    const h = render(PestanaCarteles, { props: { cartelesApi: {} as ClienteCarteles, modelosApi: {} as never, ofertasApi: { listar: async () => [] } } }).body
    expect(h).toContain('Carteles de oferta')
    expect(h).toContain('Lista de todas las ofertas')
    expect(h).toContain('Cómo sale')
    expect(h).toContain('Elegí una oferta')
    expect(h).not.toContain('data-testid="carteles-quitar"')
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

  it('a Etiquetas se llega desde el menú lateral (Productos ya no repite el botón)', () => {
    expect(NAV_GESTION.find((i) => i.id === 'etiquetas')?.href).toBe('#/etiquetas')
  })

  it('el lector se ignora con diálogo abierto o fuera de «Etiquetas» (RN-15)', () => {
    const v = leer('../../views/Etiquetas.svelte')
    expect(v).toContain("if (hayDialogo() || pestana !== 'etiquetas' || etiquetas === undefined) audio.error()")
  })
})

// 0161 punto 14 (U-030): «Vigentes» una sola vez, en la tarjeta.
describe('Ofertas: sin la píldora «Vigentes»', () => {
  it('los filtros son Todas, Borradores y Terminadas; la tarjeta filtra igual', () => {
    const lista = leer('../ofertas/ListaOfertas.svelte')
    const filtros = lista.match(/const FILTROS = \[[\s\S]*?\] as const/)![0]
    expect(filtros).not.toContain('Vigentes')
    expect(filtros).toContain("nombre: 'Borradores'")
    expect(lista).toContain("tarjeta('activas', 'Vigentes'")
    expect(lista).toContain("filtro === 'activas' ? null : filtro")
  })
})
