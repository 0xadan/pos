// Categorías y rubros (RF-40, RN-21): el Cajero la ve de solo lectura (sin márgenes ni botones que cambian algo) y lo que el
// color del rubro (afuera a propósito) no se dibuja. HTML del servidor (svelte/server).
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { Categoria, ClienteProductos, Rubro } from '../../lib/productosApi'
import RubrosCategorias from './RubrosCategorias.svelte'

const txt = (h: string) => h.replace(/<!--[\s\S]*?-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const rubros: Rubro[] = [{ id: 1, nombre: 'Almacén', activo: true }]
const categorias: Categoria[] = [{ id: 1, rubroId: 1, nombre: 'General', margenObjetivoPb: 3000, activo: true, controlaStock: false }]
const vista = (p: { soloLectura?: boolean; elegido?: number | 'nuevo' | null }): string =>
  render(RubrosCategorias, { props: { productosApi: {} as ClienteProductos, rubros, categorias, elegido: 1, alCambiar: async () => {}, stockActivo: false, duenoVerificado: false, ...p } }).body

describe('RubrosCategorias para el Cajero (RN-21)', () => {
  it('ve el rubro y sus categorías pero sin margen, Guardar, Borrar, «Rubro nuevo» ni campos', () => {
    const h = vista({ soloLectura: true })
    expect(txt(h)).toContain('General')
    expect(h).not.toContain('Margen')
    expect(h).not.toContain('rubro-guardar')
    expect(h).not.toContain('categoria-agregar')
    expect(h).not.toContain('rubro-nuevo')
    expect(h).not.toContain('id="rubro-nombre"')
    expect(h).not.toContain('Nombre de la categoría')
    expect(h).not.toContain('Margen sugerido')
    expect(h).not.toContain('rubro-borrar')
    expect(h).not.toContain('Botón en la caja')
    expect(h).not.toContain('Sugerir categorías')
  })
  it('el alta de rubro no se abre: queda el panel vacío', () => {
    const h = vista({ soloLectura: true, elegido: 'nuevo' })
    expect(h).toContain('panel-vacio-rubro')
    expect(h).not.toContain('form-rubro-nuevo')
  })
  it('el Dueño sí ve margen, «Botón en la caja», Borrar, el formulario y «Rubro nuevo»', () => {
    const h = vista({})
    expect(h).toContain('Margen')
    expect(h).toContain('Botón en la caja')
    // 0161 punto 15: sin el resumen del rubro todavía no se sabe si se puede borrar, así que no hay botón.
    expect(h).not.toContain('rubro-borrar-1')
    expect(h).toContain('categoria-form')
    expect(h).toContain('rubro-nuevo')
    // RF-62: pedir categorías a la IA no depende de volver a importar.
    expect(h).toContain('Sugerir categorías')
  })
})

describe('RubrosCategorias: el color del rubro queda afuera', () => {
  it('no dibuja selector de color', () => {
    const h = vista({})
    expect(h).not.toContain('rubro-color-rotulo')
    expect(h).not.toContain('type="color"')
  })
})

// U-048: el botón está sobre las categorías y cambia el nombre del rubro; lo tiene que decir.
describe('RubrosCategorias: cambiar el nombre (U-048)', () => {
  it('dice que es el del rubro', () => {
    expect(txt(vista({}))).toContain('Cambiar nombre del rubro')
  })
})
