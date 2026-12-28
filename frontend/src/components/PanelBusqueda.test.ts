// RF-01, RF-27 (auditoría 2026-12-26, U-075): el campo dice qué busca cada tecla.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { EstadoBusquedaDatos } from '../stores/busqueda.svelte'
import PanelBusqueda from './PanelBusqueda.svelte'

const html = (tipo: EstadoBusquedaDatos['tipo']): string => {
  const estado: EstadoBusquedaDatos = { tipo, texto: '', resultados: [], seleccion: -1, hayMas: false, cargando: false, buscado: false, error: null }
  return render(PanelBusqueda, { props: { estado, onEscribir: () => {}, onElegir: () => {}, onCerrar: () => {} } }).body
}

describe('PanelBusqueda', () => {
  it('el campo dice qué busca cada tecla', () => {
    // «Buscá por nombre» es el texto de la lámina C-Busqueda.
    expect(html('nombre')).toContain('placeholder="Buscá por nombre"')
    expect(html('articulo')).toContain('placeholder="Nombre, marca o código"')
    expect(html('referencia')).toContain('placeholder="Código de referencia"')
  })

  // RF-31, RF-01 (U-084): sin resultados el alta se ofrece solo si la caja la pasa (Dueño) y se puede agregar.
  it('sin resultados ofrece «Crear producto» solo con el alta y la caja abierta', () => {
    const estado: EstadoBusquedaDatos = { tipo: 'articulo', texto: 'zzzz', resultados: [], seleccion: -1, hayMas: false, cargando: false, buscado: true, error: null }
    const vacio = (extra: { onCrearProducto?: () => void; soloLectura?: boolean }): string =>
      render(PanelBusqueda, { props: { estado, onEscribir: () => {}, onElegir: () => {}, onCerrar: () => {}, ...extra } }).body
    expect(vacio({ onCrearProducto: () => {} })).toContain('data-testid="crear-desde-busqueda"')
    expect(vacio({})).not.toContain('Crear producto')
    expect(vacio({ onCrearProducto: () => {}, soloLectura: true })).not.toContain('Crear producto')
  })
})
