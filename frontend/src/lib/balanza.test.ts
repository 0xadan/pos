// T-PC4-01, tanda 3. 10.4, ADR 0028: textos del botón «Exportar a la balanza».
// Funciones puras, sin DOM.
//
// Contrato que asumen estas pruebas (frontend/src/lib/balanza.ts):
//
//   export interface ResultadoExportacionPLU { archivo: string; cantidad: number; sinPrecio: number; formato: string; cambiado: boolean }
//   export const TEXTO_BOTON_EXPORTAR_PLU = 'Exportar a la balanza'
//   export const MENSAJE_PLU_AL_DIA = 'El archivo ya estaba al día.'
//   export function mensajeExportacionPLU(r: ResultadoExportacionPLU): { principal: string; aviso: string | null }
//     // cambiado:true  → principal «Listo: se exportaron N pesables a <archivo>.» («se exportó 1 pesable» si N = 1)
//     // cambiado:false → principal «El archivo ya estaba al día.»
//     // sinPrecio > 0  → aviso «K pesables sin precio por kilo no se exportaron.» («1 pesable … no se exportó.»); si no, null
import { describe, expect, it } from 'vitest'
import { MENSAJE_PLU_AL_DIA, TEXTO_BOTON_EXPORTAR_PLU, mensajeExportacionPLU, type ResultadoExportacionPLU } from './balanza'

const BASE: ResultadoExportacionPLU = { archivo: '/mnt/balanza/plu.csv', cantidad: 4, sinPrecio: 0, formato: 'generico-1', cambiado: true }

describe('mensajeExportacionPLU (10.4)', () => {
  it('el botón se llama «Exportar a la balanza»', () => {
    expect(TEXTO_BOTON_EXPORTAR_PLU).toBe('Exportar a la balanza')
  })

  it('exportó: cuenta y ruta', () => {
    expect(mensajeExportacionPLU(BASE)).toEqual({
      principal: 'Listo: se exportaron 4 pesables a /mnt/balanza/plu.csv.',
      aviso: null,
    })
  })

  it('un solo pesable va en singular', () => {
    expect(mensajeExportacionPLU({ ...BASE, cantidad: 1 }).principal).toBe('Listo: se exportó 1 pesable a /mnt/balanza/plu.csv.')
  })

  it('sin cambios: «El archivo ya estaba al día.»', () => {
    expect(MENSAJE_PLU_AL_DIA).toBe('El archivo ya estaba al día.')
    expect(mensajeExportacionPLU({ ...BASE, cambiado: false })).toEqual({ principal: 'El archivo ya estaba al día.', aviso: null })
  })

  it('pesables sin precio por kilo: aviso aparte, en plural y singular', () => {
    expect(mensajeExportacionPLU({ ...BASE, sinPrecio: 3 }).aviso).toBe('3 pesables sin precio por kilo no se exportaron.')
    expect(mensajeExportacionPLU({ ...BASE, sinPrecio: 1 }).aviso).toBe('1 pesable sin precio por kilo no se exportó.')
  })

  it('el aviso de sin precio sale también cuando el archivo ya estaba al día', () => {
    const m = mensajeExportacionPLU({ ...BASE, cambiado: false, sinPrecio: 3 })
    expect(m.principal).toBe('El archivo ya estaba al día.')
    expect(m.aviso).toBe('3 pesables sin precio por kilo no se exportaron.')
  })

  it('con 0 pesables exportados no promete nada raro', () => {
    expect(mensajeExportacionPLU({ ...BASE, cantidad: 0 }).principal).toBe('Listo: se exportaron 0 pesables a /mnt/balanza/plu.csv.')
  })
})
