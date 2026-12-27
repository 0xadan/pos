// U-047: «Códigos que cambiaron» mostraba el código de barras del archivo, y lo que cambió es el código interno
// (la lámina F-Importar-resumen muestra en «En el archivo» el código interno: «A12 → Código nuevo: 20417»).
import { render } from 'svelte/server'
import { createRawSnippet } from 'svelte'
import { describe, expect, it, vi } from 'vitest'
import Importador from './Importador.svelte'
import { memoria } from './memoria'
import { readFileSync } from 'node:fs'

vi.hoisted(() => {
  Object.assign(globalThis, { location: { hash: '#/productos/balanza' } })
})

const vacio = createRawSnippet(() => ({ render: () => '<span></span>' }))

describe('resumen de la importación', () => {
  it('en «En el archivo» va el código interno, no el de barras', () => {
    memoria.resumen = {
      saltear: true,
      resultado: {
        totales: { leidos: 1, nuevos: 1, existentes: 0, descartados: 0, con_error: 0 },
        detalle: [
          { fila: 2, estado: 'nuevo', renumerado: true, advertencia: false, referencia_original: 'A12', barra_original: '7790895000997', barra_final: '7790895000997', nombre: 'BOLSA DE HIELO', categoria: '', marca: '', precio_centavos: 100000, mensaje: 'Código nuevo: 20417' },
        ],
      } as never,
    }
    const h = render(Importador, { props: { encabezado: vacio, lado: vacio } }).body
    const tabla = h.slice(h.indexOf('aria-label="Códigos que cambiaron"'))
    expect(tabla).toContain('>A12<')
    expect(tabla).toContain('Código nuevo: 20417')
    expect(tabla).not.toContain('7790895000997')
  })

  // U-016: «Con problemas: no entraron · 0» no lleva el triángulo; con alguno, sí.
  it('el triángulo de «Con problemas» sale solo si hay alguno', () => {
    const con = (n: number): string => {
      memoria.resumen = { saltear: true, resultado: { totales: { leidos: 1, nuevos: 1, existentes: 0, descartados: 0, con_error: n }, detalle: [] } as never }
      const h = render(Importador, { props: { encabezado: vacio, lado: vacio } }).body
      const desde = h.indexOf('Con problemas: no entraron')
      return h.slice(desde, desde + 700)
    }
    expect(con(2)).toContain('data-testid="importar-con-problemas-icono"')
    expect(con(0)).not.toContain('data-testid="importar-con-problemas-icono"')
  })
})

// 0160 punto 11 (U-033) y 0161 punto 21 (U-139). Los pasos 2 y 3 no se alcanzan sin DOM: se mira el fuente; el cuerpo del
// pedido con la llave prendida y apagada va en e2e/productos-importar.spec.ts.
describe('importador: la IA se pregunta una sola vez', () => {
  const fuente = readFileSync(new URL('./Importador.svelte', import.meta.url), 'utf8')
  it('queda solo la llave del paso 2, con la aclaración de Gemini', () => {
    expect(fuente).not.toContain('data-testid="importar-ia"')
    expect(fuente).not.toContain('Sugerir la categoría con IA')
    expect(fuente).toContain('testid="importar-llave-ia"')
    expect(fuente).toContain('Manda solo los nombres a Gemini.')
  })
  it('«Importar N productos» es el botón principal', () => {
    expect(fuente).toMatch(/<Boton variante="principal"[^>]*data-testid="importar-confirmar"/)
  })
  it('las opciones que viajan al backend no dependen de la llave', () => {
    const opciones = fuente.match(/function opciones\(\)[\s\S]*?\n {2}}/)![0]
    expect(opciones).not.toContain('conIA')
    expect(opciones).toContain('actualizar_existentes: !saltear, sumar_iva_al_costo: sumarIva, incluir_inactivos: incluirInactivos')
  })
})
