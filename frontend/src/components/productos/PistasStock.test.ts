// RF-19, U-088: el stock se prende en tres niveles (ADR 0071); cada uno dice dónde están los otros.
import { render } from 'svelte/server'
import { describe, expect, it, vi } from 'vitest'
import ModalControlStock from './ModalControlStock.svelte'
import RubrosCategorias from './RubrosCategorias.svelte'
import PistaStock from './PistaStock.svelte'
import { stockGlobal } from '../../stores/stockGlobal.svelte'

vi.hoisted(() => {
  Object.assign(globalThis, { location: { hash: '#/productos/1' } })
})

const txt = (h: string) => h.replace(/<!--[\s\S]*?-->/g, '').replace(/<[^>]+>/g, '').replace(/\s+/g, ' ')

describe('pistas de los tres niveles del stock', () => {
  it('en Configuración: por categoría y por producto, con enlace', () => {
    const h = render(PistaStock, { props: { nivel: 'general' } }).body
    expect(txt(h)).toContain('También se elige por categoría en Categorías y rubros y por producto en Productos.')
    expect(h).toContain('href="#/productos/categorias"')
    expect(h).toContain('href="#/productos"')
  })
  it('en la ventana del producto: el general (frase de la lámina) y la categoría', () => {
    const modal = () => render(ModalControlStock, { props: { nombre: 'Coca', control: 'categoria', categoria: null, onGuardar: () => {}, onCerrar: () => {} } }).body
    stockGlobal.fijar(false)
    const h = modal()
    expect(txt(h)).toContain('El control de stock está apagado en Configuración: esto no tiene efecto.')
    expect(h).toContain('href="#/configuracion/fiado"')
    expect(h).toContain('href="#/productos/categorias"')
    // Prendido no se dice nada: parecería que algo anda mal.
    stockGlobal.fijar(true)
    expect(txt(modal())).not.toContain('apagado')
  })
  it('en Rubros y categorías: el general y el producto; apagado, lo dice', () => {
    const vista = (stockActivo: boolean, soloLectura = false) =>
      render(RubrosCategorias, {
        props: { productosApi: {} as never, rubros: [{ id: 1, nombre: 'Almacén', activo: true }], categorias: [], elegido: 1, alCambiar: async () => {}, stockActivo, soloLectura, duenoVerificado: true },
      }).body
    expect(txt(vista(true))).toContain('El stock se prende para todo el local en Configuración y se puede cambiar en cada producto.')
    expect(vista(true)).toContain('href="#/configuracion/fiado"')
    expect(txt(vista(false))).toContain('El control de stock está apagado en Configuración.')
    expect(vista(false, true)).not.toContain('href="#/configuracion/fiado"')
  })
})
