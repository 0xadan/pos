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
  it('cabecera, miga y las 7 filas con sus textos', () => {
    const t = texto(h)
    expect(t).toContain('Combos sugeridos Ofertas › Combos sugeridos Volver a la lista')
    expect(t).toContain('Combo Tickets · 90 días Máximo seguro Propuesto')
    expect(h.match(/data-testid="combo-fila"/g)).toHaveLength(7)
    expect(t).toContain('35 de 120 · 29,2 %')
    expect(t).toContain('31 de 412 · 7,5 %')
    expect(t).toContain('$1.150')
    expect(t).toContain('$575')
  })
  it('«Sin margen» apagado con «$0» y «—»; dos «Ver oferta» y cuatro «Crear borrador»', () => {
    expect(h).toMatch(/<button[^>]*disabled[^>]*data-testid="combo-sin-margen"|<button[^>]*data-testid="combo-sin-margen"[^>]*disabled/)
    expect(h.match(/data-testid="combo-ver"/g)).toHaveLength(2)
    expect(h.match(/data-testid="combo-crear"/g)).toHaveLength(4)
    expect(h).toContain('href="#/ofertas/7"')
    expect(h).toContain('href="#/ofertas/9"')
  })
  it('insignias «Ya está en otra oferta» y «Costo estimado»; la frase del servidor no se muestra', () => {
    const t = texto(h)
    expect(t).toContain('Ya está en otra oferta')
    expect(t).toContain('Costo estimado')
    expect(h.match(/data-testid="combo-insignia"/g)).toHaveLength(2)
    expect(t).not.toContain('Combo mate')
    expect(t).not.toContain('Sin margen para un descuento seguro')
  })
  it('botones de fila de 44 y sin atajos', () => {
    expect(h).toContain('boton-fila')
    expect(h).not.toContain('accesskey')
  })
})

describe('CombosSugeridos: estados', () => {
  it('cargando: encabezados y «Cargando…»', () => {
    const t = texto(dibujar({ estado: 'cargando' }))
    expect(t).toContain('Combo Tickets · 90 días Máximo seguro Propuesto')
    expect(t).toContain('Cargando…')
  })
  it('vacío: «Todavía no hay combos para sugerir.»', () => {
    const h = dibujar({ estado: 'listo', lista: { ...mapearSugerencias(fixture), sugerencias: [] } })
    expect(texto(h)).toContain('Todavía no hay combos para sugerir.')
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
    expect(texto(h)).toContain(m.replaceAll('"', '"'))
    expect(h).not.toContain('Cerrar aviso')
    expect(h).not.toContain('combos-actualizar')
  })
  it('vencida: aviso con «Actualizar»', () => {
    const h = dibujar({ ...listo(), aviso: { tono: 'error', texto: 'Esa sugerencia ya no sale de las ventas. Actualizá los combos sugeridos.', actualizar: true } })
    expect(h).toContain('data-testid="combos-actualizar"')
    expect(texto(h)).toContain('Actualizar')
  })
})
