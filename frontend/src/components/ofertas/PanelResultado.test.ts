// T-PC5-12 tanda 1 (RF-85 b, RN-25, RN-17, RN-26, HU-11 @PC-5): panel «Resultado», HTML inicial con svelte/server.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import { ErrorApi } from '../../lib/api'
import { mapearResultado } from '../../lib/combosApi'
import fixture from '../../lib/fixtures/resultadoOferta.json'
import PanelResultado, { type EstadoPanel } from './PanelResultado.svelte'

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const dibujar = (estado: EstadoPanel) => render(PanelResultado, { props: { estado } }).body
const listo = (k: keyof typeof fixture): EstadoPanel => ({ tipo: 'listo', resultado: mapearResultado(fixture[k]) })

describe('PanelResultado', () => {
  it('parcial: renglones, lo que va dejando y el margen real contra el mínimo', () => {
    const h = dibujar(listo('parcial'))
    expect(texto(h)).toContain('Ventas 12 Vendido $73.200 Costo real $62.400 Ganancia $10.800')
    expect(texto(h)).toContain('Va dejando (parcial) $10.150')
    expect(texto(h)).toContain('La caja la ofreció 31 veces y la aceptaron 12.')
    expect(texto(h)).toContain('Margen real')
    expect(h).toContain('data-bajo-piso="false"')
  })
  it('final: «La oferta dejó (final)» con costo estimado', () => {
    const t = texto(dibujar(listo('final')))
    expect(t).toContain('La oferta dejó (final) $14.150')
    expect(t).toContain('Costo estimado $76.000')
    expect(t).toContain('Con costo estimado.')
  })
  it('bajo el piso: lo dice con texto, no solo color', () => {
    const h = dibujar(listo('bajoPiso'))
    expect(h).toContain('data-bajo-piso="true"')
    expect(texto(h)).toContain('menos que tu mínimo')
  })
  it('sin comisión: aviso con el mensaje y «Cargar comisiones» a Configuración', () => {
    const h = dibujar(listo('sinComision'))
    expect(texto(h)).toContain('La cuenta «Almacén MP» no tiene comisión de QR cargada: se toma como cero.')
    expect(texto(h)).toContain('Cargar comisiones')
    expect(h).toContain('href="#/configuracion/cuentas-de-cobro"')
  })
  it('comisión estimada: «≈» y la aclaración', () => {
    const t = texto(dibujar(listo('estimada')))
    expect(t).toContain('≈ $1.800')
    expect(t).toContain('comisión estimada.')
  })
  it('sin ventas: «Todavía no se vendió con esta oferta.»', () => {
    expect(texto(dibujar(listo('sinVentas')))).toBe('Cómo le fue Todavía no se vendió con esta oferta.')
  })
  it('error 500: «Algo falló. Probá de nuevo.» con «Reintentar»', () => {
    const h = dibujar({ tipo: 'error', error: new ErrorApi('error_interno', 'x', 500) })
    expect(texto(h)).toContain('Algo falló. Probá de nuevo.')
    expect(h).toContain('data-testid="res-reintentar"')
  })
  it('borrador sin resultado: mensaje tal cual y sin botón', () => {
    const m = 'Esa oferta todavía es un borrador: no tiene resultado.'
    const h = dibujar({ tipo: 'error', error: new ErrorApi('oferta_sin_resultado', m, 409) })
    expect(texto(h)).toContain(m)
    expect(h).not.toContain('res-reintentar')
  })
  it('cargando: «Cargando…»', () => {
    expect(texto(dibujar({ tipo: 'cargando' }))).toBe('Cómo le fue Cargando…')
  })
})
