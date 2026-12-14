// T-DIS-06 tanda 0 (relevamiento §(a) y §(c); guía §2.1 y §3; HU-04, RNF-10): piezas del marco de gestión.
// HTML inicial con `render` de svelte/server (como ExportarPLU.test.ts); los clics y la navegación van en
// Playwright (e2e/gestion-marco.spec.ts).
import { createRawSnippet } from 'svelte'
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import { SECCIONES_CONFIGURACION, hrefSeccionConfiguracion } from '../../lib/gestion'
import BarraGestion from './BarraGestion.svelte'
import CabeceraGestion from './CabeceraGestion.svelte'
import FilaGestion from './FilaGestion.svelte'
import Insignia from './Insignia.svelte'
import SubNavegacion from './SubNavegacion.svelte'
import TablaGestion from './TablaGestion.svelte'
import TarjetaResumen from './TarjetaResumen.svelte'

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const fragmento = (html: string) => createRawSnippet(() => ({ render: () => html }))

describe('BarraGestion', () => {
  it('«Volver a la caja», las seis pantallas en orden y «Sesión: Dueño»; la activa con aria-current', () => {
    const h = render(BarraGestion, { props: { activa: 'clientes', contadores: { cobros: 0, facturacion: 0 } } }).body
    expect(texto(h)).toBe(
      'Volver a la caja Productos Clientes Compras Cobros recibidos Facturación pendiente Configuración Sesión: Dueño',
    )
    expect(h).toContain('href="#/"')
    const activos = [...h.matchAll(/<a[^>]*aria-current="page"[^>]*>/g)]
    expect(activos).toHaveLength(1)
    expect(activos[0][0]).toContain('href="#/clientes"')
    expect(activos[0][0]).toContain('bg-tinta')
  })

  it('contadores: azul en Cobros recibidos, ámbar en Facturación pendiente; con 0 no se ven', () => {
    const h = render(BarraGestion, { props: { activa: 'productos', contadores: { cobros: 2, facturacion: 3 } } }).body
    const cobros = h.match(/<span[^>]*data-testid="contador-nav-cobros-recibidos"[^>]*>(\d+)<\/span>/)
    const fact = h.match(/<span[^>]*data-testid="contador-nav-facturacion-pendiente"[^>]*>(\d+)<\/span>/)
    expect(cobros?.[1]).toBe('2')
    expect(cobros?.[0]).toContain('bg-info-fondo')
    expect(fact?.[1]).toBe('3')
    expect(fact?.[0]).toContain('bg-aviso-fondo')
    const sin = render(BarraGestion, { props: { activa: 'productos', contadores: { cobros: 0, facturacion: 1 } } }).body
    expect(sin).not.toContain('contador-nav-cobros-recibidos')
    expect(sin).toContain('contador-nav-facturacion-pendiente')
  })
})

describe('CabeceraGestion', () => {
  it('h1 con subtítulo', () => {
    const h = render(CabeceraGestion, { props: { titulo: 'Productos', subtitulo: '4.012 productos' } }).body
    expect(h).toMatch(/<h1[^>]*>Productos<\/h1>/)
    expect(texto(h)).toBe('Productos 4.012 productos')
  })
  it('miga: enlaces en los pasos anteriores y el último como página actual', () => {
    const h = render(CabeceraGestion, {
      props: { titulo: 'Categorías y rubros', miga: [{ texto: 'Productos', href: '#/productos' }, { texto: 'Categorías y rubros' }] },
    }).body
    expect(texto(h)).toBe('Categorías y rubros Productos › Categorías y rubros')
    expect(h).toMatch(/<a[^>]*href="#\/productos"[^>]*>Productos<\/a>/)
    expect(h).toMatch(/aria-current="page"[^>]*>Categorías y rubros</)
  })
})

describe('SubNavegacion (Configuración)', () => {
  it('las 12 secciones como enlaces, la activa marcada', () => {
    const items = SECCIONES_CONFIGURACION.map((s) => ({ ...s, href: hrefSeccionConfiguracion(s.id) }))
    const h = render(SubNavegacion, { props: { items, activa: 'impresora' } }).body
    expect([...h.matchAll(/<a /g)]).toHaveLength(12)
    expect(h).toMatch(/<a[^>]*href="#\/configuracion\/impresora"[^>]*aria-current="page"|<a[^>]*aria-current="page"[^>]*href="#\/configuracion\/impresora"/)
    expect(h).toContain('aria-label="Secciones"')
  })
})

describe('TablaGestion y FilaGestion', () => {
  it('cabecera con las columnas y filas con la misma grilla', () => {
    const columnas = 'grid-cols-[9.375em_1fr]'
    const h = render(TablaGestion, {
      props: {
        columnas,
        etiqueta: 'Productos',
        encabezados: [{ texto: 'Código' }, { texto: 'Precio', alinear: 'derecha' }],
        children: fragmento('<div role="row">fila</div>'),
      },
    }).body
    expect(h).toContain('role="table"')
    expect(h).toContain('aria-label="Productos"')
    expect([...h.matchAll(/role="columnheader"/g)]).toHaveLength(2)
    expect(h).toMatch(/text-right[^"]*"[^>]*>Precio/)
    expect(h).toContain(columnas)
    expect(h).toContain('fila')
  })
  it('vacía: muestra el vacío y conserva la cabecera', () => {
    const h = render(TablaGestion, {
      props: { columnas: 'grid-cols-[1fr]', etiqueta: 'x', encabezados: [{ texto: 'Nombre' }], vacia: true, vacio: fragmento('<p>Sin datos</p>') },
    }).body
    expect(texto(h)).toBe('Nombre Sin datos')
  })
  it('fila elegible: se llega con Tab y marca la elegida', () => {
    const h = render(FilaGestion, { props: { columnas: 'grid-cols-[1fr]', elegida: true, onElegir: () => {}, children: fragmento('<span>a</span>') } }).body
    expect(h).toContain('tabindex="0"')
    expect(h).toContain('aria-selected="true"')
    expect(h).toContain('bg-seleccion')
  })
})

describe('Insignia y TarjetaResumen', () => {
  it('la insignia lleva el texto (nunca solo color) y la clase de su familia', () => {
    const h = render(Insignia, { props: { tono: 'exito', texto: '✓ Al día' } }).body
    expect(h).toContain('insignia-exito')
    expect(texto(h)).toBe('✓ Al día')
  })
  it('tarjeta de resumen: rótulo, cifra y tono', () => {
    const h = render(TarjetaResumen, { props: { rotulo: 'Debe', cifra: '$12.500', tono: 'aviso' } }).body
    expect(texto(h)).toBe('Debe $12.500')
    expect(h).toContain('bg-aviso-fondo')
  })
})
