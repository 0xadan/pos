// T-DIS-22 (RF-12, propuesta 0062, ADR 0080): tarjeta «Códigos de barras» de «Precios y stock»: una casilla por fuente
// del alta por código, con el «Guardar» único de la sección (propuesta 0149), y la atribución como ayuda al pasar el mouse.
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import PreciosStock from './PreciosStock.svelte'
import { ATRIBUCION_FUENTES_CODIGOS, fuentesCodigosDe } from './flagsComun'
import type { Configuracion, FlagCatalogo } from '../../lib/configuracionApi'

function flags(editable: boolean, fuentes: unknown = { openfoodfacts: true, preciosclaros: false }): Configuracion['flags'] {
  const valores = { redondeo_precio_multiplo_centavos: 5000, precio_desactualizado_dias: 30, stock_control_global: false, fuentes_codigos: fuentes }
  const catalogo: FlagCatalogo[] = Object.keys(valores).map((clave) => ({
    clave,
    etapa: 'PC-1',
    editable: clave === 'fuentes_codigos' ? editable : true,
    aplica: 'instante',
  }))
  return { huella: 'h1', pendienteReinicio: false, valores, catalogo }
}
const html = (f: Configuracion['flags']) => render(PreciosStock, { props: { flags: f, guardar: vi.fn() } }).body

const prendida = (h: string, fuente: string) => h.match(new RegExp(`data-testid="fuente-${fuente}"[\\s\\S]*?aria-checked="(true|false)"`))?.[1]

describe('Configuración: fuentes de códigos de barras (RF-12)', () => {
  it('una llave por fuente, con su valor', () => {
    const h = html(flags(true))
    expect(h).toMatch(/data-testid="flag-fuentes_codigos"/)
    expect(h).toContain('Dónde se buscan los códigos nuevos')
    expect(prendida(h, 'openfoodfacts')).toBe('true')
    expect(prendida(h, 'preciosclaros')).toBe('false')
  })

  it('un solo «Guardar · PIN» en la sección, gris hasta que se cambia algo', () => {
    const botones = html(flags(true)).match(/<button[^>]*aria-label="Guardar · PIN"[^>]*>/g)!
    expect(botones).toHaveLength(1)
    expect(botones[0]).toContain(' disabled=""')
  })

  it('la atribución queda como ayuda del texto, no como frase fija', () => {
    const h = html(flags(true))
    // ADR 0135: las fotos también salen de Carrefour y Jumbo.
    expect(ATRIBUCION_FUENTES_CODIGOS).toBe('Datos y fotos de productos: Open Food Facts (ODbL, CC BY-SA), Precios Claros, Carrefour y Jumbo.')
    expect(h).toContain(`title="${ATRIBUCION_FUENTES_CODIGOS}"`)
    expect(h).not.toContain(`>${ATRIBUCION_FUENTES_CODIGOS}<`)
  })

  it('sin la llave (backend viejo) o con un valor raro, todas cuentan como prendidas (ADR 0135: también los supermercados)', () => {
    expect(fuentesCodigosDe(undefined)).toEqual({ openfoodfacts: true, preciosclaros: true, supermercados: true })
    expect(fuentesCodigosDe('x')).toEqual({ openfoodfacts: true, preciosclaros: true, supermercados: true })
    expect(fuentesCodigosDe({ openfoodfacts: false })).toEqual({ openfoodfacts: false, preciosclaros: true, supermercados: true })
    expect(fuentesCodigosDe({ supermercados: false })).toEqual({ openfoodfacts: true, preciosclaros: true, supermercados: false })
  })

  it('si no es editable no hay casillas (y ya no hay bloque «Solo lectura»)', () => {
    const f = flags(false)
    expect(html(f)).not.toMatch(/data-testid="flag-fuentes_codigos"/)
    expect(html(f)).not.toContain('Solo lectura')
  })
})
