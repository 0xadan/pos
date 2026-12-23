// Categorías y rubros (RF-40, RN-21): el Cajero la ve de solo lectura (sin márgenes ni botones que cambian algo) y lo que el
// backend todavía no tiene (color, «Botón en la caja», «Borrar rubro») no se dibuja. HTML del servidor (svelte/server).
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import { PENDIENTE } from '../../lib/pendientesProductos'
import type { Categoria, ClienteProductos, Rubro } from '../../lib/productosApi'
import RubrosCategorias from './RubrosCategorias.svelte'

const txt = (h: string) => h.replace(/<!--[\s\S]*?-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const rubros: Rubro[] = [{ id: 1, nombre: 'Almacén', activo: true }]
const categorias: Categoria[] = [{ id: 1, rubroId: 1, nombre: 'General', margenObjetivoPb: 3000, activo: true, controlaStock: false }]
const vista = (p: { soloLectura?: boolean; elegido?: number | 'nuevo' | null }): string =>
  render(RubrosCategorias, { props: { productosApi: {} as ClienteProductos, rubros, categorias, elegido: 1, alCambiar: async () => {}, stockActivo: false, duenoVerificado: false, ...p } }).body

describe('RubrosCategorias para el Cajero (RN-21)', () => {
  it('ve el rubro y sus categorías pero sin margen, Guardar, Agregar, «Nuevo rubro» ni campos', () => {
    const h = vista({ soloLectura: true })
    expect(txt(h)).toContain('General')
    expect(h).not.toContain('Margen')
    expect(h).not.toContain('rubro-guardar')
    expect(h).not.toContain('categoria-agregar')
    expect(h).not.toContain('rubro-nuevo')
    expect(h).not.toContain('id="rubro-nombre"')
    expect(h).not.toContain('Nombre de la categoría')
    expect(h).not.toContain('Margen sugerido')
  })
  it('el alta de rubro no se abre: queda el panel vacío', () => {
    const h = vista({ soloLectura: true, elegido: 'nuevo' })
    expect(h).toContain('panel-vacio-rubro')
    expect(h).not.toContain('form-rubro-nuevo')
  })
  it('el Dueño sí ve margen, Guardar, Agregar y «Nuevo rubro»', () => {
    const h = vista({})
    expect(h).toContain('Margen')
    expect(h).toContain('rubro-guardar')
    expect(h).toContain('categoria-agregar')
    expect(h).toContain('rubro-nuevo')
  })
})

describe('RubrosCategorias: lo que no tiene backend no se dibuja', () => {
  it('sin color, «Botón en la caja» ni «Borrar rubro» mientras estén pendientes', () => {
    expect(PENDIENTE.colorRubro).toBe(false)
    expect(PENDIENTE.borrarRubro).toBe(false)
    const h = vista({})
    expect(h).not.toContain('rubro-color-rotulo')
    expect(h).not.toContain('rubro-boton-caja')
    expect(h).not.toContain('Botón en la caja')
    expect(h).not.toContain('rubro-mas')
  })
})
