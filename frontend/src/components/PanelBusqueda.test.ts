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
})
