// RF-27 T-DIS-04 (lienzo Ayuda): GET /api/caja/teclado trae "tema" y "corto" por
// atajo y "temas" (orden de las columnas). Son opcionales: un backend viejo
// sin ellos sigue andando y un valor raro se ignora.
import { describe, expect, it } from 'vitest'
import { validarConfigTeclado } from './teclado'

function respuesta(extra: Record<string, unknown> = {}, atajo: Record<string, unknown> = {}) {
  return {
    lector_umbral_ms: 50,
    atajos: [{ accion: 'cobrar', tecla: 'Espacio', modo: 'escaneo', descripcion: 'Cobrar', etapa: 'PC-1', ...atajo }],
    fijas: [],
    eliminadas: [],
    reservadas: [],
    bloqueadas: [],
    ...extra,
  }
}

describe('validarConfigTeclado: tema y corto de la ayuda (T-DIS-04)', () => {
  it('lee tema, corto y el orden de los temas', () => {
    const c = validarConfigTeclado(
      respuesta({ temas: ['venta', 'cobro_panel', 'turno_dinero', 'otros'] }, { tema: 'venta', corto: 'Cobrar' }),
    )
    expect(c.atajos[0]).toEqual({ accion: 'cobrar', tecla: 'Espacio', modo: 'escaneo', descripcion: 'Cobrar', etapa: 'PC-1', tema: 'venta', corto: 'Cobrar' })
    expect(c.temas).toEqual(['venta', 'cobro_panel', 'turno_dinero', 'otros'])
  })

  it('sin tema ni temas (backend viejo) sigue valiendo', () => {
    const c = validarConfigTeclado(respuesta())
    expect(c.atajos[0].tema).toBeUndefined()
    expect(c.atajos[0].corto).toBeUndefined()
    expect(c.temas).toBeUndefined()
  })

  it('un tema desconocido se ignora sin romper el mapa', () => {
    const c = validarConfigTeclado(respuesta({ temas: ['venta', 'raro'] }, { tema: 'raro', corto: '' }))
    expect(c.atajos[0].tema).toBeUndefined()
    expect(c.atajos[0].corto).toBeUndefined()
    expect(c.temas).toBeUndefined()
  })
})
