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
  it('parcial: cifra, insignia, renglones y «Solo el producto ofrecido»', () => {
    const h = dibujar(listo('parcial'))
    expect(texto(h)).toContain('Va dejando $10.150 … Parcial')
    expect(texto(h)).toContain('Avisos aceptados 12 de 31 Ventas 12 Vendido $73.200 Costo real $62.400 Ganancia $10.800 Margen mínimo $9.360 Comisiones − $650')
    expect(texto(h)).toContain('Solo el producto ofrecido − $710')
    expect(h).toContain('data-bajo-piso="false"')
    expect(h).not.toContain('aria-label="estimada"')
  })
  it('final: «La oferta dejó», «✓ Final», «Costo estimado» en insignia y renglón', () => {
    const t = texto(dibujar(listo('final')))
    expect(t).toContain('La oferta dejó $14.150 ✓ Final Costo estimado Ventas 38 Vendido $91.200 Costo estimado $76.000 Ganancia $15.200 Margen mínimo $11.400 Comisiones − $1.050')
  })
  it('bajo el piso: caja ámbar con «! Bajo el piso» (texto, no solo color)', () => {
    const h = dibujar(listo('bajoPiso'))
    expect(h).toContain('data-bajo-piso="true"')
    expect(h).toContain('bg-aviso-fondo')
    expect(texto(h)).toContain('Va dejando ! Bajo el piso $11.100')
    expect(texto(h)).not.toContain('Solo el producto ofrecido')
  })
  it('sin comisión: aviso ámbar con el mensaje y «Cargar comisiones» a Configuración', () => {
    const h = dibujar(listo('sinComision'))
    expect(texto(h)).toContain('La cuenta «Almacén MP» no tiene comisión de QR cargada: se toma como cero. Cargar comisiones')
    expect(h).toContain('href="#/configuracion/cuentas-de-cobro"')
  })
  it('comisión estimada: «≈» con aria-label="estimada" e insignia', () => {
    const h = dibujar(listo('estimada'))
    expect(h).toContain('aria-label="estimada"')
    expect(texto(h)).toContain('≈ $1.800')
    expect(texto(h)).toContain('Comisión estimada')
  })
  it('sin ventas: solo «Todavía no tuvo ventas.»', () => {
    const t = texto(dibujar(listo('sinVentas')))
    expect(t).toBe('Todavía no tuvo ventas.')
  })
  it('error 500: «Algo falló. Probá de nuevo.» con «Reintentar»', () => {
    const h = dibujar({ tipo: 'error', error: new ErrorApi('error_interno', 'x', 500) })
    expect(texto(h)).toContain('Algo falló. Probá de nuevo. Reintentar')
  })
  it('borrador sin resultado: mensaje tal cual y sin botón', () => {
    const m = 'Esa oferta todavía es un borrador: no tiene resultado.'
    const h = dibujar({ tipo: 'error', error: new ErrorApi('oferta_sin_resultado', m, 409) })
    expect(texto(h)).toContain(m)
    expect(h).not.toContain('res-reintentar')
  })
  it('cargando: «Cargando…»', () => {
    expect(texto(dibujar({ tipo: 'cargando' }))).toBe('Cargando…')
  })
})
