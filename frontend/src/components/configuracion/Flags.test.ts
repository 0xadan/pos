// T-PC4-07, tanda 3. RF-86, HU-07 @PC-4 (dibujo ConfigOpcionesPlazo): campo «Plazo de pago del fiado (días)»
// en Opciones. Se prueba el HTML inicial (`render` de svelte/server); guardar con PIN, el error de rango y que
// la ficha del cliente muestre el general nuevo van en Playwright (e2e/configuracion.spec.ts).
//
// Contrato de Flags.svelte (tanda 3):
//   - si `fiado_plazo_dias` es editable en el catálogo, un bloque data-testid="flag-fiado_plazo_dias" con la
//     etiqueta «Plazo de pago del fiado (días)» y un campo id="flag-plazo-fiado" con el valor guardado;
//   - si no está en el catálogo editable, no se dibuja el campo.
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import Flags from './Flags.svelte'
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
}

function flags(editables: string[], valores: Record<string, unknown> = VALORES): Configuracion['flags'] {
  const catalogo: FlagCatalogo[] = Object.keys(VALORES).map((clave) => ({
    clave,
    etapa: 'PC-1',
    editable: editables.includes(clave),
    aplica: 'instante',
  }))
  return { huella: 'h1', pendienteReinicio: false, valores, catalogo }
}

const html = (f: Configuracion['flags']) => render(Flags, { props: { flags: f, guardar: vi.fn() } }).body

describe('Flags: plazo de pago del fiado (RF-86, ConfigOpcionesPlazo)', () => {
  it('muestra la etiqueta exacta y el valor guardado (30)', () => {
    const h = html(flags(['fiado_plazo_dias', 'fiado_enabled']))
    const bloque = h.match(/data-testid="flag-fiado_plazo_dias"[\s\S]*?<\/div>/)
    expect(bloque, h).not.toBeNull()
    expect(bloque![0]).toContain('Plazo de pago del fiado (días)')
    const campo = h.match(/<input[^>]*id="flag-plazo-fiado"[^>]*>/)
    expect(campo, h).not.toBeNull()
    expect(campo![0]).toContain('value="30"')
    expect(campo![0]).toContain('inputmode="numeric"')
  })

  it('muestra otro valor guardado (45)', () => {
    const h = html(flags(['fiado_plazo_dias'], { ...VALORES, fiado_plazo_dias: 45 }))
    expect(h.match(/<input[^>]*id="flag-plazo-fiado"[^>]*>/)![0]).toContain('value="45"')
  })

  it('no dibuja el campo si el plazo no es editable', () => {
    const h = html(flags(['fiado_enabled']))
    expect(h).not.toContain('id="flag-plazo-fiado"')
  })

  it('arranca sin el error de rango', () => {
    const h = html(flags(['fiado_plazo_dias']))
    expect(h).not.toContain('flag-plazo-fiado-error')
  })
})
