// RF-38, RN-09, RN-16, ADR 0109 (auditoría I31) y ADR 0124 (propuesta 0125, CP-83): «Facturar de nuevo» muestra qué se
// factura y a nombre de quién, y deja corregirlo. Un pago digital anulado sale con el CUIT de su cuenta.
import { describe, expect, it } from 'vitest'
import type { Api } from './api'
import type { ComprobanteVenta } from './comprobantesApi'
import { armarDeNuevo, avisoNcPago, leerOpcionesDeNuevo, puedeRefacturar, rubrosAConfirmar, textoFacturaDeNuevo, textoReceptorDeNuevo, type OpcionesDeNuevo } from './facturaDeNuevo'

const O: OpcionesDeNuevo = {
  pagoId: null,
  medio: null,
  cuentaNombre: '',
  montoCentavos: 300_000,
  cuit: '20123456786',
  receptor: { docTipo: 96, docNroEnmascarado: '*****456', condicionIva: 5 },
  cuits: [
    { cuit: '20123456786', razonSocial: 'Pérez', rubrosFaltan: ['Verdulería'] },
    { cuit: '27123456780', razonSocial: 'Gómez', rubrosFaltan: ['Almacén'] },
  ],
}

const PAGO: OpcionesDeNuevo = { ...O, pagoId: 41, medio: 'TRANSFERENCIA', cuentaNombre: 'Banco B', montoCentavos: 1_300_000, cuits: [] }

describe('facturar de nuevo', () => {
  it('lee las opciones de la venta', async () => {
    const api = {
      pedir: async (metodo: string, ruta: string) => {
        expect([metodo, ruta]).toEqual(['GET', '/api/ventas/8/factura-de-nuevo'])
        const comun = { cuit: '20123456786', receptor: { doc_tipo: 96, doc_nro_enmascarado: '*****456', condicion_iva: 5 } }
        const c = { ...comun, monto_centavos: 300_000, cuits: O.cuits.map((c) => ({ cuit: c.cuit, razon_social: c.razonSocial, rubros_faltan: c.rubrosFaltan })) }
        return {
          ...c,
          facturas: [
            { ...c, pago_id: null, medio: '', cuenta_nombre: '' },
            { ...comun, monto_centavos: 1_300_000, cuits: [], pago_id: 41, medio: 'TRANSFERENCIA', cuenta_nombre: 'Banco B' },
          ],
        }
      },
    } as Api
    expect(await leerOpcionesDeNuevo(api, 8)).toEqual([O, PAGO])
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

// HU-08, CP-83: lo que se ve y lo que se manda al rehacer la de un pago digital.
describe('facturar de nuevo un pago digital', () => {
  it('dice qué se factura', () => {
    expect(textoFacturaDeNuevo(PAGO)).toBe('Transferencia · Banco B · $13.000')
    expect(textoFacturaDeNuevo({ ...PAGO, medio: 'QR', cuentaNombre: '' })).toBe('QR · $13.000')
    expect(textoFacturaDeNuevo(O)).toBe('Efectivo o fiado · $3.000')
  })

  it('manda el pago y nunca un CUIT: es el de la cuenta que cobró', () => {
    expect(armarDeNuevo(PAGO, { cliente: null, cuit: '', rubroConfirmado: false })).toEqual({ valido: true, cuerpo: { pago_id: 41 } })
    expect(armarDeNuevo(PAGO, { cliente: { docTipo: 80, docNro: '30-71234567-1', condicionIva: 1 }, cuit: '', rubroConfirmado: false })).toEqual({
      valido: true,
      cuerpo: { pago_id: 41, receptor: { doc_tipo: 80, doc_nro: '30712345671', condicion_iva: 1 } },
    })
  })

  it('se puede pasar a Consumidor final', () => {
    expect(armarDeNuevo(PAGO, { cliente: 'CONSUMIDOR_FINAL', cuit: '', rubroConfirmado: false })).toEqual({
      valido: true,
      cuerpo: { pago_id: 41, receptor: { doc_tipo: 99, doc_nro: '0', condicion_iva: 5 } },
    })
  })
})

describe('cuándo se ofrece «Facturar de nuevo»', () => {
  const VENTA = { estado: 'Confirmada', conDevoluciones: false }
  const cbte = (id: number, p: Partial<ComprobanteVenta>): ComprobanteVenta => ({
    id, tipoCbte: 11, puntoVenta: 3, numero: id, fechaCbte: '2026-12-20', montoCentavos: 1_300_000, estado: 'FacturadaCAE', cae: '1', caeVto: null, entrega: null,
    cuit: '20123456786', razonSocial: 'Pérez', urlQr: null, medio: 'TRANSFERENCIA', pagoId: 41, cbteAsociadoId: null, asociado: null, ncConCaeCentavos: 0, saldoCentavos: 1_300_000, ...p,
  })
  const nota = (id: number, factura: number, p: Partial<ComprobanteVenta> = {}): ComprobanteVenta =>
    cbte(id, { tipoCbte: 13, medio: null, pagoId: null, cbteAsociadoId: factura, saldoCentavos: null, ...p })
  const ANULADA = cbte(1, { estado: 'AnuladaConNC', ncConCaeCentavos: 1_300_000, saldoCentavos: 0 })

  it('un pago con su factura anulada entera', () => {
    expect(puedeRefacturar(VENTA, [cbte(1, {})])).toBe(false)
    expect(puedeRefacturar(VENTA, [ANULADA, nota(2, 1)])).toBe(true)
  })

  it('ya rehecha, no; anulada otra vez o descartada la nueva, sí', () => {
    expect(puedeRefacturar(VENTA, [ANULADA, nota(2, 1), cbte(3, { estado: 'PendienteCAE' })])).toBe(false)
    expect(puedeRefacturar(VENTA, [ANULADA, nota(2, 1), cbte(3, { estado: 'AnuladaConNC' }), nota(4, 3)])).toBe(true)
    expect(puedeRefacturar(VENTA, [ANULADA, nota(2, 1), cbte(3, { estado: 'Descartado' })])).toBe(true)
  })

  // F-041: la factura del cobro recibido unido a la venta trae el pago; la nueva, del mismo pago, la cubre.
  it('la del cobro recibido unido a la venta: anulada sí, ya rehecha no', () => {
    const delCobro = { ...ANULADA, delCobroRecibido: true }
    expect(puedeRefacturar({ ...VENTA, refacturableCentavos: 1_300_000 }, [delCobro, nota(2, 1)])).toBe(true)
    expect(puedeRefacturar({ ...VENTA, refacturableCentavos: 0 }, [delCobro, nota(2, 1), cbte(3, {})])).toBe(false)
  })

  it('con la nota por el total en trámite o rechazada se ofrece, y la ventana explica qué falta', () => {
    expect(puedeRefacturar(VENTA, [cbte(1, {}), nota(2, 1, { estado: 'PendienteCAE' })])).toBe(true)
    expect(puedeRefacturar(VENTA, [cbte(1, {}), nota(2, 1, { estado: 'RechazadaARCA' })])).toBe(true)
  })

  it('anulada en parte, no', () => {
    expect(puedeRefacturar(VENTA, [cbte(1, { estado: 'ConNCParcial' }), nota(2, 1, { montoCentavos: 500_000 })])).toBe(false)
  })

  it('pago mixto: alcanza con que falte uno', () => {
    expect(puedeRefacturar(VENTA, [ANULADA, nota(2, 1), cbte(3, { pagoId: 42, medio: 'TARJETA' })])).toBe(true)
  })

  it('con devoluciones o sin confirmar, nunca', () => {
    expect(puedeRefacturar({ ...VENTA, conDevoluciones: true }, [ANULADA, nota(2, 1)])).toBe(false)
    expect(puedeRefacturar({ ...VENTA, estado: 'Anulada' }, [ANULADA, nota(2, 1)])).toBe(false)
  })

  it('la «C» sigue igual (ADR 0109)', () => {
    const c = (id: number, p: Partial<ComprobanteVenta>) => cbte(id, { medio: null, pagoId: null, ...p })
    expect(puedeRefacturar(VENTA, [c(1, {})])).toBe(false)
    expect(puedeRefacturar(VENTA, [c(1, { estado: 'ConNCParcial', ncConCaeCentavos: 500_000 }), nota(2, 1)])).toBe(true)
    expect(puedeRefacturar(VENTA, [c(1, { estado: 'AnuladaConNC', ncConCaeCentavos: 1_300_000 }), nota(2, 1), c(3, { estado: 'PendienteCAE' })])).toBe(false)
  })
})

// I32: qué se avisa al anular la factura de un pago digital.
describe('avisoNcPago', () => {
  const ENTERA = { entera: true, conDevoluciones: false, deCuenta: false }
  const NO = 'Lo que anules no se va a poder volver a facturar desde el sistema.'
  it('anulada entera se puede rehacer desde la venta', () => {
    expect(avisoNcPago('QR', ENTERA)).toEqual({
      tipo: 'info',
      titulo: 'Es la factura de un pago con QR.',
      texto: 'Cuando ARCA la autorice, vas a poder hacer la factura de nuevo desde esta venta.',
    })
  })
  it('una parte, un cobro de cuenta o una venta con devoluciones, no', () => {
    expect(avisoNcPago('QR', { ...ENTERA, entera: false })).toMatchObject({ tipo: 'atencion', texto: NO })
    expect(avisoNcPago('QR', { ...ENTERA, deCuenta: true })?.texto).toBe(NO)
    expect(avisoNcPago('QR', { ...ENTERA, conDevoluciones: true })?.texto).toBe(NO)
  })
  it('la «C» no avisa', () => expect(avisoNcPago(null, ENTERA)).toBeNull())
})
