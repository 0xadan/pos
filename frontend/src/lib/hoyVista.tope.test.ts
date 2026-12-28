// RF-11, RF-75, RN-02 (D10): los avisos de «Hoy» de lo que falta cargar para el tope.
import { describe, expect, it } from 'vitest'
import { accionDeAviso, cuitSinAfuera, partirAvisoHoy } from './hoyVista'
import type { Aviso } from './saludApi'

const aviso = (codigo: string, datos: Record<string, unknown> = { cuit: '20123456786' }): Aviso => ({ codigo, nivel: 'advertencia', texto: 'Falta algo.', datos })

describe('avisos de lo que falta para el tope', () => {
  it.each(['TOPE_SIN_CARGAR', 'FACTURADO_AFUERA_SIN_CARGAR'])('%s: para tener en cuenta, con botón a Facturación', (codigo) => {
    expect(partirAvisoHoy(aviso(codigo)).grupo).toBe('tener-en-cuenta')
    expect(accionDeAviso(codigo)).toEqual({ rotulo: 'Ir a Facturación', href: '#/configuracion/facturacion' })
  })
  it('solo lo facturado afuera se puede apagar, y con su CUIT', () => {
    expect(cuitSinAfuera(aviso('FACTURADO_AFUERA_SIN_CARGAR'))).toBe('20123456786')
    expect(cuitSinAfuera(aviso('FACTURADO_AFUERA_SIN_CARGAR', {}))).toBeNull()
    expect(cuitSinAfuera(aviso('TOPE_SIN_CARGAR'))).toBeNull()
  })
})
