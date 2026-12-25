// T-PC4-07, tanda 3. RF-86, HU-07 @PC-4 (dibujo ConfigOpcionesPlazo): campo «Plazo de pago del fiado (días)»
// en la sección «Fiado» (antes Opciones). Se prueba el HTML inicial (`render` de svelte/server); guardar con PIN, el error de rango y que
// la ficha del cliente muestre el general nuevo van en Playwright (e2e/configuracion.spec.ts).
//
// Contrato de Flags.svelte (tanda 3):
//   - si `fiado_plazo_dias` es editable en el catálogo, un bloque data-testid="flag-fiado_plazo_dias" con la
//     etiqueta «Plazo de pago del fiado (días)» y un campo id="flag-plazo-fiado" con el valor guardado;
//   - si no está en el catálogo editable, no se dibuja el campo.
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import Fiado from './Fiado.svelte'
import FlagsCaja from './FlagsCaja.svelte'
import PreciosStock from './PreciosStock.svelte'
import { parsearDiasMasVendidos } from '../../lib/configuracionVista'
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
  precio_desactualizado_dias: 30,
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

const html = (f: Configuracion['flags']) => render(Fiado, { props: { flags: f, guardar: vi.fn() } }).body
const htmlCaja = (f: Configuracion['flags']) => render(FlagsCaja, { props: { flags: f, guardar: vi.fn() } }).body
const htmlPrecios = (f: Configuracion['flags']) => render(PreciosStock, { props: { flags: f, guardar: vi.fn() } }).body
// El fiado está en Fiado.svelte, la búsqueda en FlagsCaja.svelte y el precio en PreciosStock.svelte (que incluye Fiado).

describe('Flags: plazo de pago del fiado (RF-86, ConfigOpcionesPlazo)', () => {
  it('muestra la etiqueta exacta y el valor guardado (30)', () => {
    const h = html(flags(['fiado_plazo_dias', 'fiado_enabled']))
    const bloque = h.match(/data-testid="flag-fiado_plazo_dias"[\s\S]*?<\/div>/)
    expect(bloque, h).not.toBeNull()
    expect(bloque![0]).toContain('Plazo general para pagar')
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

describe('Flags: búsqueda tolerante (RF-87, ConfigOpcionesBusqueda)', () => {
  const prendida = (h: string) => h.match(/data-testid="flag-busqueda"[\s\S]*?aria-checked="(true|false)"/)?.[1]

  it('muestra el campo de días con el valor guardado y la llave prendida', () => {
    const h = htmlCaja(flags(['busqueda'], { ...VALORES, busqueda: { tolerante: true, dias_mas_vendidos: 45 } }))
    expect(h).toContain('Ordenar por lo más vendido en')
    expect(h.match(/<input[^>]*id="flag-busqueda-dias"[^>]*>/)![0]).toContain('value="45"')
    expect(prendida(h)).toBe('true')
  })

  it('la llave sale apagada si está apagada', () => {
    const h = htmlCaja(flags(['busqueda'], { ...VALORES, busqueda: { tolerante: false, dias_mas_vendidos: 30 } }))
    expect(prendida(h)).toBe('false')
  })

  it('no dibuja nada si no es editable', () => {
    const h = htmlCaja(flags(['fiado_enabled']))
    expect(h).not.toContain('flag-busqueda-dias')
  })

  it('rango 1 a 365, solo enteros', () => {
    for (const [t, v] of [['1', 1], ['365', 365], [' 30 ', 30], ['0', null], ['366', null], ['', null], ['1,5', null], ['-3', null], ['abc', null]] as const) {
      expect(parsearDiasMasVendidos(t), t).toBe(v)
    }
  })
})

describe('Flags: precio desactualizado (RF-45, HU-15, ConfigOpcionesPrecio)', () => {
  it('muestra el rótulo exacto, la ayuda y el valor guardado', () => {
    const h = htmlPrecios(flags(['precio_desactualizado_dias'], { ...VALORES, precio_desactualizado_dias: 45 }))
    const bloque = h.match(/data-testid="flag-precio_desactualizado_dias"[\s\S]*?<\/div>/)
    expect(bloque, h).not.toBeNull()
    expect(bloque![0]).toContain('Avisar precio sin cambiar a los')
    const campo = h.match(/<input[^>]*id="flag-precio-dias"[^>]*>/)
    expect(campo, h).not.toBeNull()
    expect(campo![0]).toContain('value="45"')
    expect(campo![0]).toContain('inputmode="numeric"')
    expect(h).not.toContain('Días para precio desactualizado')
  })

  it('no dibuja el campo si no es editable', () => {
    expect(htmlPrecios(flags(['fiado_enabled']))).not.toContain('id="flag-precio-dias"')
  })
})

describe('Flags: aviso de retiro (RF-20, HU-18, propuesta 0135)', () => {
  const con = (centavos: number, dueno = true) => {
    const f = flags(['busqueda'], { ...VALORES, efectivo_aviso_retiro_centavos: centavos })
    f.catalogo.push({ clave: 'efectivo_aviso_retiro_centavos', etapa: 'PC-4', editable: true, aplica: 'instante' })
    return render(FlagsCaja, { props: { flags: f, duenoVerificado: dueno } }).body
  }

  it('muestra el monto en pesos y qué cuenta', () => {
    const h = con(20_000_000)
    expect(h).toContain('Avisarme cuando en el cajón haya')
    expect(h.match(/<input[^>]*id="flag-aviso-retiro"[^>]*>/)![0]).toContain('value="200.000"')
    expect(h).toContain('0 = no avisar. Cuenta también el fondo fijo. Solo lo ves vos, cuando entraste con tu PIN.')
  })

  it('apagado muestra 0', () => {
    expect(con(0).match(/<input[^>]*id="flag-aviso-retiro"[^>]*>/)![0]).toContain('value="0"')
  })

  it('no está si el servidor no mandó la llave, ni mientras no esté el Dueño verificado', () => {
    expect(render(FlagsCaja, { props: { flags: flags(['busqueda']), duenoVerificado: true } }).body).not.toContain('flag-aviso-retiro')
    const h = con(20_000_000, false)
    expect(h).not.toContain('flag-aviso-retiro')
    expect(h).not.toContain('200.000')
  })
})
