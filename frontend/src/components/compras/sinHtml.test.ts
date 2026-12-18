// RN-24, CP-54: lo que devuelve el LLM (descripciones, textos leídos) es texto. En components/compras/ no puede
// haber `{@html`: leería esos datos como HTML. Plan T-PC5-09, reglas de todas las tandas.
import { readdirSync, readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'

describe('components/compras sin {@html} (RN-24)', () => {
  const carpeta = new URL('./', import.meta.url)
  const archivos = readdirSync(carpeta).filter((f) => f.endsWith('.svelte'))

  it('hay componentes que revisar', () => {
    expect(archivos.length).toBeGreaterThan(0)
  })

  // Listas de corredores (T-PC6-01): descripciones y proveedores que vienen de un archivo del Dueño o de la IA. Cada tanda suma sus componentes.
  it.each(['ListasCorredores.svelte', 'SubirLista.svelte', 'RevisionLista.svelte', 'ModalEditarLineaLista.svelte', 'ModalGuardarLista.svelte', 'ModalListaRepetida.svelte'])('%s existe y se revisa', (f) => {
    expect(archivos).toContain(f)
  })

  it.each(archivos)('%s no usa {@html', (f) => {
    expect(readFileSync(new URL(f, carpeta), 'utf8')).not.toContain('{@html')
  })
})
