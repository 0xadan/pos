// HU-04, RNF-10: menú y subnavegación de Configuración del marco de gestión.
// HTML inicial con `render` de svelte/server (como ExportarPLU.test.ts); los clics y la navegación van en
// Playwright (e2e/gestion-marco.spec.ts).
import { type ComponentProps } from 'svelte'
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import { NAV_GESTION, SECCIONES_CONFIGURACION, hrefSeccionConfiguracion } from '../../lib/gestion'
import MenuLateral from '../base/MenuLateral.svelte'
import SubNavegacion from './SubNavegacion.svelte'

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()

const ITEMS = [{ id: 'caja', texto: 'Caja', href: '#/', grupo: 'vender', testid: 'volver-a-la-caja' }, ...NAV_GESTION]
const menu = (props: Partial<ComponentProps<typeof MenuLateral>> = {}) => render(MenuLateral, { props: { items: ITEMS, activa: 'productos', marca: 'El Molino', ...props } }).body

describe('MenuLateral', () => {
  it('el local, las doce secciones en cinco grupos y quién opera; la activa con aria-current y en amarillo', () => {
    const h = menu({ activa: 'clientes', usuario: 'Ana · Cajero', detalle: 'Turno desde las 08:02' })
    expect(texto(h)).toBe('El Molino Caja Hoy Productos Ofertas Etiquetas Clientes Compras Cobros Facturas Informes Asistente Configuración Ana · Cajero Turno desde las 08:02')
    expect(h.match(/bg-menu-linea/g)).toHaveLength(4)
    expect(h).toContain('href="#/"')
    const activos = [...h.matchAll(/<a[^>]*aria-current="page"[^>]*>/g)]
    expect(activos).toHaveLength(1)
    expect(activos[0][0]).toContain('href="#/clientes"')
    expect(activos[0][0]).toContain('bg-amarillo')
  })

  it('aviso con número (Cobros): en blanco; con 0 no se ve', () => {
    const h = menu({ avisos: { 'cobros-recibidos': { valor: 2, tipo: 'numero' } } })
    const cobros = h.match(/<span[^>]*data-testid="contador-nav-cobros-recibidos"[^>]*>(\d+)<\/span>/)
    expect(cobros?.[1]).toBe('2')
    expect(cobros?.[0]).toContain('bg-white')
    expect(menu({ avisos: { 'cobros-recibidos': { valor: 0, tipo: 'numero' } } })).not.toContain('contador-nav-')
  })

  // CP-60 (Ofertas bajo el piso), RF-43 (pagos por vencer) y facturas pendientes: ícono, con el número para lectores.
  it('aviso con ícono: hay algo para resolver y el número queda como texto', () => {
    for (const id of ['ofertas', 'compras', 'facturacion-pendiente']) {
      const h = menu({ avisos: { [id]: { valor: 3, tipo: 'icono' } } })
      const trozo = h.slice(h.indexOf(`contador-nav-${id}`))
      expect(trozo).toContain('text-menu-aviso')
      expect(texto(h)).toContain('3')
    }
  })
})

describe('SubNavegacion (Configuración)', () => {
  const items = SECCIONES_CONFIGURACION.map((s) => ({ ...s, href: hrefSeccionConfiguracion(s.id) }))

  it('las 10 secciones como enlaces, la activa marcada', () => {
    const h = render(SubNavegacion, { props: { items, activa: 'fiado' } }).body
    expect([...h.matchAll(/<a /g)]).toHaveLength(10)
    expect(h).toMatch(/<a[^>]*href="#\/configuracion\/fiado"[^>]*aria-current="page"|<a[^>]*aria-current="page"[^>]*href="#\/configuracion\/fiado"/)
    expect(h).toContain('aria-label="Secciones"')
    expect(h).not.toContain('-marca')
  })

  it('marca la sección que tiene algo para resolver, con su cantidad', () => {
    const h = render(SubNavegacion, { props: { items, activa: 'fiado', marcas: { facturacion: { cantidad: 2 } } } }).body
    expect([...h.matchAll(/data-testid="[^"]*-facturacion-marca"/g)]).toHaveLength(1)
    expect(h).toMatch(/-facturacion-marca"[\s\S]*?2/)
  })
})
