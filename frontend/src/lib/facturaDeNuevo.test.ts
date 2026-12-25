// RF-38, RN-09, RN-16, ADR 0109 (auditoría I31): «Facturar de nuevo» muestra a nombre de quién sale y deja corregirlo.
import { describe, expect, it } from 'vitest'
import type { Api } from './api'
import { armarDeNuevo, leerOpcionesDeNuevo, rubrosAConfirmar, textoReceptorDeNuevo, type OpcionesDeNuevo } from './facturaDeNuevo'

const O: OpcionesDeNuevo = {
  montoCentavos: 300_000,
  cuit: '20123456786',
  receptor: { docTipo: 96, docNroEnmascarado: '*****456', condicionIva: 5 },
  cuits: [
    { cuit: '20123456786', razonSocial: 'Pérez', rubrosFaltan: ['Verdulería'] },
    { cuit: '27123456780', razonSocial: 'Gómez', rubrosFaltan: ['Almacén'] },
  ],
}

describe('facturar de nuevo', () => {
  it('lee las opciones de la venta', async () => {
    const api = {
      pedir: async (metodo: string, ruta: string) => {
        expect([metodo, ruta]).toEqual(['GET', '/api/ventas/8/factura-de-nuevo'])
        return {
          monto_centavos: 300_000,
          cuit: '20123456786',
          receptor: { doc_tipo: 96, doc_nro_enmascarado: '*****456', condicion_iva: 5 },
          cuits: O.cuits.map((c) => ({ cuit: c.cuit, razon_social: c.razonSocial, rubros_faltan: c.rubrosFaltan })),
        }
      },
    } as Api
    expect(await leerOpcionesDeNuevo(api, 8)).toEqual(O)
  })

  it('dice a nombre de quién sale', () => {
    expect(textoReceptorDeNuevo(O.receptor)).toBe('DNI *****456 · Consumidor final')
    expect(textoReceptorDeNuevo({ docTipo: 99, docNroEnmascarado: '0', condicionIva: 5 })).toBe('Consumidor final, sin documento')
  })

  it('sin corregir nada no manda receptor ni pide confirmar el rubro', () => {
    expect(armarDeNuevo(O, { cliente: null, cuit: O.cuit, rubroConfirmado: false })).toEqual({ valido: true, cuerpo: { cuit: O.cuit } })
  })

  it('manda el cliente corregido y frena un documento mal escrito', () => {
    const cliente = { docTipo: 96 as const, docNro: '27.999.888', condicionIva: 5 }
    expect(armarDeNuevo(O, { cliente, cuit: O.cuit, rubroConfirmado: false })).toEqual({
      valido: true,
      cuerpo: { cuit: O.cuit, receptor: { doc_tipo: 96, doc_nro: '27999888', condicion_iva: 5 } },
    })
    expect(armarDeNuevo(O, { cliente: { ...cliente, docNro: '12' }, cuit: O.cuit, rubroConfirmado: false })).toMatchObject({ valido: false, campo: 'documento' })
  })

  it('otro CUIT que no factura un rubro se confirma', () => {
    const otro = O.cuits[1].cuit
    expect(rubrosAConfirmar(O, otro)).toEqual(['Almacén'])
    expect(armarDeNuevo(O, { cliente: null, cuit: otro, rubroConfirmado: false })).toMatchObject({ valido: false, campo: 'cuit' })
    expect(armarDeNuevo(O, { cliente: null, cuit: otro, rubroConfirmado: true })).toEqual({ valido: true, cuerpo: { cuit: otro, rubro_confirmado: true } })
    expect(armarDeNuevo(O, { cliente: null, cuit: '', rubroConfirmado: false })).toMatchObject({ valido: false, campo: 'cuit' })
  })
})
