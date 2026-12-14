// T-PC4-01, tanda 3. 10.4, ADR 0025, ADR 0028, RN-21: sección «Balanza» de
// Configuración. Se prueba el HTML inicial (`render` de svelte/server); que
// guardar pida el PIN y aplique en caliente va en Playwright
// (e2e/productos-balanza.spec.ts) y en cmd/server/balanza_test.go.
//
// Contrato de Balanza.svelte:
//   props: { balanza: Seccion; flags: Seccion; guardar: GuardarSeccion }
//     balanza.valores = { archivo_plu: string; formato_plu: string }
//     flags.valores.balanza_ean = { prefijos: string[]; plu_digitos; valor: 'importe'|'peso'; valor_digitos; decimales }
//   <section aria-label="Balanza"> con <h2>Balanza</h2>; campo de texto con etiqueta
//   «Archivo de PLU de la balanza» (data-testid="balanza-archivo-plu", value = archivo_plu actual,
//   placeholder con la ruta por defecto); formato de PLU solo lectura (data-testid="balanza-formato-plu", texto «generico-1»);
//   etiquetas EAN solo lectura (data-testid="balanza-ean", texto con los prefijos y «importe» o «peso»;
//   no es un campo editable); botón «Guardar» (data-testid="balanza-guardar").
//   Guardar llama a guardar('balanza', { archivo_plu }) (el padre pide el PIN, como las otras secciones).
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import Balanza from './Balanza.svelte'
import type { Seccion } from '../../lib/configuracionApi'

const EAN = { prefijos: ['20'], plu_digitos: 5, valor: 'importe', valor_digitos: 5, decimales: 0 }
const seccion = (valores: Record<string, unknown>): Seccion => ({ huella: 'h1', pendienteReinicio: false, valores })

function html(archivo: string, ean: unknown = EAN): string {
  return render(Balanza, {
    props: {
      balanza: seccion({ archivo_plu: archivo, formato_plu: 'generico-1' }),
      flags: seccion({ balanza_ean: ean }),
      guardar: vi.fn(),
    },
  }).body
}

function texto(h: string, testid: string): string {
  const m = h.match(new RegExp(`data-testid="${testid}"[^>]*>([\\s\\S]*?)</(?:span|p|div|dd|code|li)>`))
  if (!m) throw new Error(`no hay un elemento con data-testid ${testid} en:\n${h}`)
  return m[1].replace(/<[^>]+>/g, '').replace(/\s+/g, ' ').trim()
}

describe('Balanza (Configuración, ADR 0025)', () => {
  it('es una sección «Balanza» con el campo «Archivo de PLU de la balanza»', () => {
    const h = html('/mnt/balanza/plu.csv')
    expect(h).toContain('aria-label="Balanza"')
    expect(h).toMatch(/Archivo de PLU de la balanza/)
    const campo = h.match(/<input[^>]*data-testid="balanza-archivo-plu"[^>]*>/)
    expect(campo, h).not.toBeNull()
    expect(campo![0]).toContain('value="/mnt/balanza/plu.csv"')
    expect(campo![0]).not.toMatch(/\s(disabled|readonly)(=|\s|>)/)
  })

  it('sin ruta cargada, el campo queda vacío (usa la carpeta por defecto)', () => {
    const campo = html('').match(/<input[^>]*data-testid="balanza-archivo-plu"[^>]*>/)
    expect(campo).not.toBeNull()
    expect(campo![0]).not.toMatch(/value="[^"]+"/)
  })

  it('muestra el formato de PLU y las etiquetas EAN solo como lectura', () => {
    const h = html('')
    expect(texto(h, 'balanza-formato-plu')).toContain('generico-1')
    const ean = texto(h, 'balanza-ean')
    expect(ean).toContain('20')
    expect(ean).toContain('importe')
    expect(h.match(/<input/g)).toHaveLength(1) // solo el archivo; balanza_ean no se edita
  })

  it('con etiquetas por peso lo dice', () => {
    expect(texto(html('', { ...EAN, valor: 'peso', decimales: 3 }), 'balanza-ean')).toContain('peso')
  })

  it('tiene un botón «Guardar · PIN» visible (T-DIS-06, boceto ConfigBalanza)', () => {
    expect(html('')).toMatch(/<button[^>]*data-testid="balanza-guardar"[^>]*>\s*Guardar · PIN\s*<\/button>/)
  })
})
