// T-PC6-04, tanda 4 (RF-19, RN-05): «Control de stock» pasa a «Se pueden cambiar».
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import PreciosStock from './PreciosStock.svelte'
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
// La llave vive en «Fiado, precios y stock».
const html = (f: Configuracion['flags']) => render(PreciosStock, { props: { flags: f, guardar: vi.fn() } }).body
const prendida = (h: string) => h.match(/data-testid="flag-stock_control_global"[\s\S]*?aria-checked="(true|false)"/)?.[1]

describe('Flags: control de stock (RF-19, RN-05)', () => {
  it('editable: llave «Controlar el stock» prendida', () => {
    const h = html(flags(true))
    expect(h).toContain('Controlar el stock')
    expect(prendida(h)).toBe('true')
  })
  it('editable y apagado: llave apagada', () => {
    expect(prendida(html(flags(true, false)))).toBe('false')
  })
  // 0161 punto 23 (U-062)
  it('el texto de abajo dice lo que pasa según esté prendido o apagado', () => {
    const si = html(flags(true))
    expect(si).toContain('Descuenta en cada venta y avisa cuando falta.')
    expect(si).not.toContain('Apagado, no se descuenta')
    const no = html(flags(true, false))
    expect(no).toContain('Apagado, no se descuenta ni se avisa de faltantes.')
    expect(no).not.toContain('Descuenta en cada venta')
  })
  it('no editable: no hay llave', () => {
    expect(html(flags(false))).not.toContain('flag-stock_control_global')
  })
})
