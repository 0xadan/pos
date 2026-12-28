// T-PC5-12 tanda 1 (HU-11 @PC-5, RF-85, RN-25, RN-17, CP-61): lista de combos sugeridos, HTML inicial con svelte/server.
import { render } from 'svelte/server'
import { describe, expect, it, vi } from 'vitest'
import { mapearSugerencias } from '../../lib/combosApi'
import type { ClienteCombosApi } from '../../lib/combosApi'
import fixture from '../../lib/fixtures/combos.json'
import CombosSugeridos, { type InicialCombos } from './CombosSugeridos.svelte'

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const cliente = { sugerencias: vi.fn(), aceptar: vi.fn(), resultado: vi.fn() } as unknown as ClienteCombosApi
const dibujar = (inicial: InicialCombos) => render(CombosSugeridos, { props: { cliente, inicial } }).body
const listo = (): InicialCombos => ({ estado: 'listo', lista: mapearSugerencias(fixture) })

describe('CombosSugeridos con datos', () => {
  const h = dibujar(listo())
  it('título, período del backend y las 7 filas con sus textos', () => {
    const t = texto(h)
    // La pestaña ya lo dice: el panel no repite el título, solo lo lleva de rótulo.
    expect(h).toContain('aria-label="Ideas: se llevan juntos"')
    expect(t).not.toContain('Ideas: se llevan juntos')
    expect(t).toContain('deja un borrador: no activa nada.')
    expect(t).toContain('Se llevan juntos Cuántas veces Cuánto podés rebajar Armar la oferta')
    expect(h.match(/data-testid="combo-fila"/g)).toHaveLength(7)
    expect(t).toContain('35 de 120 ventas')
    expect(t).toContain('31 de 412 ventas')
    expect(t).toContain('$1.150')
  })
  it('«No da para rebajar» apagado; dos «Ver oferta» y cuatro «Armar la oferta»', () => {
    expect(h).toMatch(/<button[^>]*\sdisabled=""[^>]*data-testid="combo-sin-margen"|<button[^>]*data-testid="combo-sin-margen"[^>]*\sdisabled=""/)
    expect(h.match(/data-testid="combo-ver"/g)).toHaveLength(2)
    expect(h.match(/data-testid="combo-crear"/g)).toHaveLength(4)
    expect(h).toContain('href="#/ofertas/7"')
    expect(h).toContain('href="#/ofertas/9"')
  })
  it('«Ya está en otra oferta» y «Costo estimado»; la frase del servidor no se muestra', () => {
    const t = texto(h)
    expect(t).toContain('Ya está en otra oferta')
    expect(t).toContain('Costo estimado')
    expect(h.match(/data-testid="combo-insignia"/g)).toHaveLength(2)
    expect(t).not.toContain('Sin margen para un descuento seguro')
    expect(h).not.toContain('accesskey')
  })
})

describe('CombosSugeridos: estados', () => {
  it('cargando: «Cargando…»', () => {
    expect(texto(dibujar({ estado: 'cargando' }))).toContain('Cargando…')
  })
  it('vacío: todavía no hay ventas suficientes', () => {
    const h = dibujar({ estado: 'listo', lista: { ...mapearSugerencias(fixture), sugerencias: [] } })
    expect(texto(h)).toContain('Todavía no hay ventas suficientes para sugerir ideas. Volvé en unos días.')
    expect(h).toContain('data-testid="combos-vacio"')
  })
  it('error: sin tabla, aviso y «Reintentar»', () => {
    const h = dibujar({ estado: 'error' })
    expect(texto(h)).toContain('No se pudieron cargar los combos sugeridos. Reintentar')
    expect(h).not.toContain('tabla-combos')
  })
  it('borrador creado: aviso con «Ver oferta» y ✕, y la fila pasa a «Ver oferta»', () => {
    const h = dibujar({ ...listo(), aviso: { tono: 'exito', texto: 'Borrador creado.', verId: 31 }, creadas: { '3,4>5': 31 } })
    expect(texto(h)).toContain('Borrador creado.')
    expect(h).toContain('data-testid="combos-ver-creada"')
    expect(h).toContain('aria-label="Cerrar aviso"')
    expect(h.match(/data-testid="combo-ver"/g)).toHaveLength(3)
    expect(h.match(/data-testid="combo-crear"/g)).toHaveLength(3)
  })
  it('solapada: aviso de error con el mensaje tal cual, sin ✕ ni botón', () => {
    const m = '"Yerba Mate Playadito 1 kg" ya está en la oferta "Combo mate: yerba + azúcar a $5.500". Revisala en Ofertas.'
    const h = dibujar({ ...listo(), aviso: { tono: 'error', texto: m } })
    expect(texto(h)).toContain(m)
    expect(h).not.toContain('Cerrar aviso')
    expect(h).not.toContain('combos-actualizar')
  })
  it('vencida: aviso con «Actualizar»', () => {
    const h = dibujar({ ...listo(), aviso: { tono: 'error', texto: 'Esa sugerencia ya no sale de las ventas. Actualizá los combos sugeridos.', actualizar: true } })
    expect(h).toContain('data-testid="combos-actualizar"')
    expect(texto(h)).toContain('Actualizar')
  })
})
