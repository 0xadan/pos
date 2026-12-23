// T-DIS-22 (RF-12, propuesta 0062, ADR 0080): tarjeta «Códigos de barras» de «Precios y stock»: una casilla por fuente
// del alta por código, con el mismo «Guardar · PIN» de la sección, y la atribución detrás del «?» (no como frase fija).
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

describe('Configuración: fuentes de códigos de barras (RF-12)', () => {
  it('un interruptor para las fuentes, con su valor, en la fila «Buscar nombre y foto»', () => {
    const h = html(flags(true))
    expect(h).toMatch(/data-testid="flag-fuentes_codigos"/)
    expect(h).toContain('Buscar nombre y foto cuando escaneás algo nuevo')
    expect(h.match(/data-testid="flag-fuentes_codigos"[\s\S]*$/)![0]).toMatch(/type="checkbox"[^>]*checked/)
    const apagadas = html(flags(true, { openfoodfacts: false, preciosclaros: false }))
    expect(apagadas.match(/data-testid="flag-fuentes_codigos"[\s\S]*$/)![0]).not.toMatch(/type="checkbox"[^>]*checked/)
  })

  it('un solo «Guardar · PIN» en la sección', () => {
    expect(html(flags(true)).match(/aria-label="Guardar · PIN"/g)).toHaveLength(1)
  })

  it('la atribución va detrás del «?»: hay botón de ayuda y la frase no está fija en la pantalla', () => {
    const h = html(flags(true))
    expect(h).toMatch(/data-testid="ayuda-fuentes-codigos"/)
    expect(h).not.toContain('ODbL')
    expect(ATRIBUCION_FUENTES_CODIGOS).toBe('Datos y fotos de productos: Open Food Facts (ODbL, CC BY-SA) y Precios Claros.')
  })

  it('sin la llave (backend viejo) o con un valor raro, las dos cuentan como prendidas', () => {
    expect(fuentesCodigosDe(undefined)).toEqual({ openfoodfacts: true, preciosclaros: true })
    expect(fuentesCodigosDe('x')).toEqual({ openfoodfacts: true, preciosclaros: true })
    expect(fuentesCodigosDe({ openfoodfacts: false })).toEqual({ openfoodfacts: false, preciosclaros: true })
  })

  it('si no es editable no hay casillas (y ya no hay bloque «Solo lectura»)', () => {
    const f = flags(false)
    expect(html(f)).not.toMatch(/data-testid="flag-fuentes_codigos"/)
    expect(html(f)).not.toContain('Solo lectura')
  })
})
