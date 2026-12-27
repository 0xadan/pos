// T-PC4-01 / T-CERO-09. 10.4, ADR 0025, RN-21: el panel «Balanza» vive en «Local y equipos». Se prueba el HTML inicial
// (`render` de svelte/server); que guardar pida el PIN y aplique en caliente va en Playwright
// (e2e/productos-balanza.spec.ts) y en cmd/server/balanza_test.go.
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import LocalYEquipos from './LocalYEquipos.svelte'
import type { Configuracion, Seccion } from '../../lib/configuracionApi'

const EAN = { prefijos: ['20'], plu_digitos: 5, valor: 'importe', valor_digitos: 5, decimales: 0 }
const seccion = (valores: Record<string, unknown>): Seccion => ({ huella: 'h1', pendienteReinicio: false, valores })

function html(archivo: string, ean: unknown = EAN): string {
  const config = {
    comercio: seccion({}),
    impresora: seccion({}),
    flags: { ...seccion({ balanza_ean: ean }), catalogo: [] },
    balanza: seccion({ archivo_plu: archivo, formato_plu: 'generico-1' }),
  } as unknown as Configuracion
  return render(LocalYEquipos, { props: { config, guardarVarias: vi.fn(), pedirPin: vi.fn() } }).body
}

const campoArchivo = (h: string) => h.match(/<input[^>]*data-testid="balanza-carpeta"[^>]*>/)

describe('Local y equipos: balanza (ADR 0025)', () => {
  it('la carpeta de la balanza se edita y muestra la del archivo guardado', () => {
    const h = html('/mnt/balanza/plu.csv')
    expect(h).toContain('Carpeta de la balanza')
    const campo = campoArchivo(h)
    expect(campo, h).not.toBeNull()
    expect(campo![0]).toContain('value="/mnt/balanza"')
    expect(campo![0]).not.toMatch(/\s(disabled|readonly)(=|\s|>)/)
  })

  it('sin ruta cargada, el campo queda vacío (usa la carpeta por defecto)', () => {
    const campo = campoArchivo(html(''))
    expect(campo).not.toBeNull()
    expect(campo![0]).not.toMatch(/value="[^"]+"/)
    // Propuesta 0161, punto 30: tampoco se muestra la ruta de fábrica.
    expect(campo![0]).not.toContain('/var/lib/pos') // guardarrailes:permitir solo comprueba que el texto no se muestra
  })

  it('las etiquetas EAN son solo lectura y dicen qué llevan', () => {
    const lista = (h: string) => h.match(/<select[^>]*data-testid="balanza-ean"[\s\S]*?<\/select>/)![0]
    const h = html('')
    expect(h).toContain('Genérico 1')
    expect(lista(h)).toContain(' disabled=""')
    expect(lista(h)).toContain('Empiezan con 20 · llevan el importe')
    expect(lista(html('', { ...EAN, valor: 'peso', decimales: 3 }))).toContain('llevan el peso')
  })

  it('tiene un solo botón «Guardar · PIN»', () => {
    expect(html('').match(/aria-label="Guardar · PIN"/g)).toHaveLength(1)
  })
})
