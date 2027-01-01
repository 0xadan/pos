// T-NUE-160, F4 ronda 1: arreglos de pantalla del descuento por monto (RF-38, RN-18, CP-136).
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import ConvieneMonto from '../components/ofertas/ConvieneMonto.svelte'
import { ErrorApi } from './api'
import { usaPreviaDevolucion, vistaDevolucionMonto } from './devolucionMonto'
import { EJEMPLO_WIRE } from './fixtures/ofertaMonto'
import { renglonMonto } from './lineaTicket'
import { mapearEjemplo } from './ofertasApi'
import type { DescuentoMonto, ItemTicket } from './ticket'

const ajuste = (id: number, cantidadMilesimas: number): ItemTicket =>
  ({ id, tipo: 'AJUSTE', ofertaTipo: 'MONTO', cantidadMilesimas }) as ItemTicket

const DESCUENTO = { ofertaId: 30, descuentoPb: 500, montoMinimoCentavos: 3_000_000, baseCentavos: 3_000_000, importeCentavos: -150_000 } as DescuentoMonto

describe('CP-136: los ajustes anulados no cuentan', () => {
  it('el renglón único toma el id del ajuste vivo', () => {
    expect(renglonMonto([ajuste(4, 0), ajuste(5, 1000)], DESCUENTO).id).toBe(5)
  })

  it('una venta que perdió el monto antes de cobrar no pide previa', () => {
    expect(usaPreviaDevolucion([ajuste(4, 0)])).toBe(false)
    expect(usaPreviaDevolucion([ajuste(4, 0), ajuste(5, 1000)])).toBe(true)
  })
})

describe('RN-18: el error de la previa', () => {
  it.each(['nc_pendiente', 'facturacion_en_curso'])('%s: el mensaje del servidor, sin «Probar de nuevo»', (codigo) => {
    const error = new ErrorApi(codigo, 'Mensaje del servidor.', 409)
    expect(vistaDevolucionMonto({ fase: 'error', error }, 3_000_000)).toMatchObject({ aviso: 'Mensaje del servidor.', reintentar: false, habilitado: false })
  })

  it.each([new ErrorApi('sin_conexion', 'x', 0), new Error('sin red')])('sin respuesta: el genérico con «Probar de nuevo»', (error) => {
    expect(vistaDevolucionMonto({ fase: 'error', error }, 3_000_000)).toMatchObject({ aviso: 'No se pudo calcular cuánto devolver.', reintentar: true })
  })
})

describe('el descuento de cada renglón del ejemplo llega positivo', () => {
  it('la fixture sigue el contrato del servidor y la tabla lo muestra restando', () => {
    expect(EJEMPLO_WIRE.lineas.map((l) => l.descuento_centavos)).toEqual([0, 23_250, 22_350, 0])
    const { body } = render(ConvieneMonto, {
      props: { participantes: { comision: { pb: 0, medio: null, cuotasPb: 0 } } as never, ejemplo: mapearEjemplo(EJEMPLO_WIRE), descuentoPb: 500, montoCentavos: 3_000_000, motivo: null },
    })
    expect(body).toMatch(/[−-]\$232,50/)
  })
})
