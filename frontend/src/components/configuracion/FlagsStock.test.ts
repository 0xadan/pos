// T-PC6-04, tanda 4 (RF-19, RN-05; boceto ConfigOpcionesStock): «Control de stock» pasa a «Se pueden cambiar».
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import PreciosStock from './PreciosStock.svelte'
import FlagsSoloLectura from './FlagsSoloLectura.svelte'
import { soloLecturaDe } from './flagsComun'
import type { Configuracion, FlagCatalogo } from '../../lib/configuracionApi'

const VALORES = {
  fiado_enabled: true,
  agrupar_escaneos: true,
  ia_module_enabled: false,
  mp_integracion_enabled: false,
  terminales: ['manual'],
  mp_qr_vencimiento: '10m',
  redondeo_precio_multiplo_centavos: 0,
  lector_umbral_ms: 50,
  mas_usados: { cantidad: 16, dias: 7 },
  fiado_plazo_dias: 30,
  busqueda: { tolerante: true, dias_mas_vendidos: 30 },
  stock_control_global: true,
}

function flags(editable: boolean, valor = true): Configuracion['flags'] {
  const catalogo: FlagCatalogo[] = Object.keys(VALORES).map((clave) => ({
    clave,
    etapa: 'PC-6',
    editable: clave === 'stock_control_global' ? editable : false,
    aplica: 'instante',
  }))
  return { huella: 'h1', pendienteReinicio: false, valores: { ...VALORES, stock_control_global: valor }, catalogo }
}
// T-DIS-10: la casilla vive en «Precios y stock»; lo de solo lectura lo dibuja FlagsSoloLectura.
const html = (f: Configuracion['flags']) =>
  render(PreciosStock, { props: { flags: f, guardar: vi.fn() } }).body +
  render(FlagsSoloLectura, { props: { flags: f, claves: soloLecturaDe(f, 'precios-y-stock') } }).body

describe('Flags: control de stock (RF-19, RN-05)', () => {
  it('editable: casilla «Control de stock» marcada, fuera de «Solo lectura»', () => {
    const h = html(flags(true))
    const b = h.match(/data-testid="flag-stock_control_global"[\s\S]*?<\/label>/)
    expect(b, h).not.toBeNull()
    expect(b![0]).toContain('Control de stock')
    expect(b![0]).toMatch(/type="checkbox"[^>]*checked|checked[^>]*type="checkbox"/)
    expect(h).not.toMatch(/flag-stock_control_global[^>]*><span[^>]*>Control de stock/)
  })
  it('editable y apagado: casilla sin marcar', () => {
    const b = html(flags(true, false)).match(/data-testid="flag-stock_control_global"[\s\S]*?<\/label>/)!
    expect(b[0]).not.toMatch(/checked/)
  })
  it('no editable: sigue en solo lectura', () => {
    const h = html(flags(false))
    expect(h).not.toMatch(/<input[^>]*type="checkbox"[^>]*>\s*Control de stock/)
    expect(h).toContain('Solo lectura')
  })
})
