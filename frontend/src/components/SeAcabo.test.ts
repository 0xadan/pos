// RF-18, RF-30, RN-15 (T-NUE-136, láminas 0129-1 a -3): «Se acabó» en la búsqueda y en la consulta de precio.
// Los toques, el foco y el ticket van en e2e/se-acabo.spec.ts.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { FilaBusqueda } from '../lib/busqueda'
import PanelBusqueda from './PanelBusqueda.svelte'
import SeAcabo from './SeAcabo.svelte'

const limpio = (h: string): string => h.replace(/<!--[\s\S]*?-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const fila = (productoId: number, tipo: string): FilaBusqueda =>
  ({ productoId, nombre: `P${productoId}`, marca: null, tipo, precioVentaCentavos: 100, precioKgCentavos: 100, codigo: null, rubroNombre: 'Almacén', stockMilesimas: null }) as FilaBusqueda

describe('«Se acabó»', () => {
  it('sin anotar es un botón que no toma el foco (RN-15)', () => {
    const h = render(SeAcabo, { props: { productoId: 1, nombre: 'Yerba', anotado: null } }).body
    expect(limpio(h)).toBe('Se acabó')
    expect(h).toContain('tabindex="-1"')
  })

  it('anotado dice cuándo y ofrece «Quitar»', () => {
    const h = render(SeAcabo, { props: { productoId: 1, nombre: 'Yerba', anotado: { anotadoEn: new Date().toISOString(), usuarioNombre: 'Marta' } } }).body
    expect(limpio(h)).toBe('Anotado hoy Quitar')
  })

  it('en la búsqueda va en cada renglón, menos en los genéricos de precio libre', () => {
    const estado = { tipo: 'nombre' as const, texto: 'p', resultados: [fila(1, 'NORMAL'), fila(2, 'PESABLE'), fila(3, 'PRECIO_LIBRE')], seleccion: 0, hayMas: false, cargando: false, buscado: true, error: null }
    const h = render(PanelBusqueda, { props: { estado, onEscribir: () => {}, onElegir: () => {}, onCerrar: () => {} } }).body
    expect(h.match(/data-testid="se-acabo"/g)).toHaveLength(2)
  })
})
