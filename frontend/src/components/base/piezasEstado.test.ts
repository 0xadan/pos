// F-119 y F-114: las piezas de error bajo el campo y de «Cargando» dan las mismas etiquetas, clases y atributos que
// el marcado que reemplazan.
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import { createRawSnippet } from 'svelte'
import Campo from './Campo.svelte'
import Cargando from './Cargando.svelte'
import ErrorCampo from './ErrorCampo.svelte'

const frase = createRawSnippet(() => ({ render: () => '<b>Falta el PIN.</b>' }))
const clases = (html: string, etiqueta: string): string[] => (new RegExp(`<${etiqueta}[^>]* class="([^"]*)"`).exec(html)?.[1] ?? '').split(/\s+/).filter(Boolean).sort()
const juego = (s: string): string[] => s.split(' ').sort()

describe('ErrorCampo', () => {
  it('en párrafo, con id y data-testid', () => {
    const h = render(ErrorCampo, { props: { como: 'p', id: 'x-error', 'data-testid': 'x', children: frase } }).body
    expect(h).toContain('id="x-error"')
    expect(h).toContain('data-testid="x"')
    expect(h).toContain('role="alert"')
    expect(h).toContain('<svg')
    expect(h).toContain('<b>Falta el PIN.</b>')
    expect(clases(h, 'p')).toEqual(juego('m-0 flex items-center gap-1 text-minimo font-semibold text-error'))
  })

  it('en renglón y con la letra de detalle', () => {
    const h = render(ErrorCampo, { props: { detalle: true, icono: 14, class: '-mt-2', children: frase } }).body
    expect(clases(h, 'span')).toEqual(juego('-mt-2 flex items-center gap-1 text-detalle font-semibold text-error'))
    expect(h).toContain('width: 0.875rem')
  })

  it('Campo lo usa con el mismo resultado', () => {
    const h = render(Campo, { props: { rotulo: 'DNI', id: 'dni', error: 'Falta el DNI.' } }).body
    expect(h).toMatch(/<span(?=[^>]*id="dni-error")(?=[^>]*role="alert")[^>]*>/)
    expect(h).toContain('Falta el DNI.')
    expect(clases(h, 'span role="alert"')).toEqual(juego('flex items-center gap-1 text-minimo font-semibold text-error'))
  })
})

describe('Cargando', () => {
  it('«Cargando…» en un párrafo gris, con lo que se le pase', () => {
    const h = render(Cargando, { props: { class: 'py-6 text-center', role: 'status', 'data-testid': 't' } }).body
    expect(h).toContain('>Cargando…<')
    expect(h).toContain('role="status"')
    expect(h).toContain('data-testid="t"')
    expect(clases(h, 'p')).toEqual(juego('m-0 text-tinta-suave py-6 text-center'))
  })

  it('otro texto, en un renglón sin margen propio y sin rol', () => {
    const h = render(Cargando, { props: { como: 'span', texto: 'Cargando ventas…', class: 'text-control' } }).body
    expect(h).toContain('>Cargando ventas…<')
    expect(h).not.toContain('role=')
    expect(clases(h, 'span')).toEqual(juego('text-tinta-suave text-control'))
  })
})
