// RF-54 RN-04 RN-16 (auditoría 2026-12-26, N-01): la frase de la factura no promete «Se factura sola» cuando al
// negocio de la cuenta elegida le falta el certificado o el punto de venta. Sin saberlo (no llegó la aptitud), sigue igual.
import { describe, expect, it } from 'vitest'
import { AVISO_COBRO_SIN_RESPUESTA } from '../../lib/cobro'
import { MENSAJE_SIN_CONEXION } from '../../lib/api'
import { etiquetaPrincipal, ofreceFacturaEnCobro, negocioListoParaFacturar, textoErrorCobro, textoFactura } from './vistaCobro'

const base = { estado: 'auto' as const, facturar: false, montoCentavos: 1_250_050, recargoCentavos: 0, razonSocial: undefined }

describe('textoFactura', () => {
  it('con un medio digital y el negocio listo, se factura sola y a nombre de quién', () => {
    expect(textoFactura({ ...base, medio: 'TRANSFERENCIA', razonSocial: 'Verdulería', negocioListo: true })).toEqual({
      titulo: 'Se factura sola:',
      texto: 'Factura C por $12.500,50, a nombre de Verdulería.',
      pendiente: false,
    })
  })

  it('sin saber si el negocio está listo, queda como estaba', () => {
    expect(textoFactura({ ...base, medio: 'QR' })).toEqual({ titulo: 'Se factura sola:', texto: 'Factura C por $12.500,50.', pendiente: false })
  })

  it('si al negocio le falta el certificado o el punto de venta, avisa que la factura queda pendiente', () => {
    for (const medio of ['TRANSFERENCIA', 'QR', 'TARJETA'] as const) {
      expect(textoFactura({ ...base, medio, negocioListo: false, esDueno: true })).toEqual({
        titulo: 'La factura queda pendiente:',
        texto: 'al negocio de esta cuenta le falta el certificado o el punto de venta de ARCA.',
        pendiente: true,
      })
    }
  })

  it('al Cajero le dice a quién avisar, sin certificados ni puntos de venta', () => {
    expect(textoFactura({ ...base, medio: 'QR', negocioListo: false }).texto).toBe('falta terminar la facturación de este negocio. Avisale al Dueño.')
  })

  it('en un cobro mixto también avisa', () => {
    expect(textoFactura({ ...base, medio: 'QR', estado: 'parte', negocioListo: false }).pendiente).toBe(true)
    expect(textoFactura({ ...base, medio: 'QR', estado: 'parte', negocioListo: true })).toEqual({
      titulo: 'Se factura la parte digital:',
      texto: 'Factura C por $12.500,50.',
      pendiente: false,
    })
  })

  it('efectivo y fiado no dependen del negocio de una cuenta', () => {
    expect(textoFactura({ ...base, medio: 'EFECTIVO', estado: 'no', negocioListo: false })).toEqual({ titulo: 'Sin factura.', texto: '', pendiente: false })
    expect(textoFactura({ ...base, medio: 'FIADO', estado: 'no' })).toEqual({ titulo: 'Sin factura.', texto: 'El fiado se factura al pagarlo con QR, tarjeta o transferencia. En efectivo, solo si lo piden.', pendiente: false })
    expect(textoFactura({ ...base, medio: 'EFECTIVO', estado: 'si', facturar: true })).toEqual({ titulo: '', texto: 'Factura C por $12.500,50.', pendiente: false })
  })
})

describe('negocioListoParaFacturar', () => {
  const listos = [{ cuit: '20111111112' }]
  it('sabe si el negocio de la cuenta está entre los que pueden facturar', () => {
    expect(negocioListoParaFacturar('20111111112', listos)).toBe(true)
    expect(negocioListoParaFacturar('20222222223', listos)).toBe(false)
    expect(negocioListoParaFacturar('20222222223', [])).toBe(false)
  })

  it('sin la lista o sin el CUIT de la cuenta no se sabe', () => {
    expect(negocioListoParaFacturar('20111111112', undefined)).toBeUndefined()
    expect(negocioListoParaFacturar(undefined, listos)).toBeUndefined()
    expect(negocioListoParaFacturar('', listos)).toBeUndefined()
  })
})

// RF-06 RN-15 (auditoría 2026-12-26, U-114 y U-025): el botón principal no nombra un medio digital distinto del que se
// está cargando, y sin cliente no repite lo que ya pregunta el panel del fiado.
describe('etiquetaPrincipal', () => {
  const base = { noSuma: false, soloFiado: false, visible: 'EFECTIVO' as const, visibleEsElPedido: false, pedido: null, hayAnotados: false }

  it('mirando la tarjeta con un QR anotado, dice «Cobrar» a secas (U-114)', () => {
    expect(etiquetaPrincipal({ ...base, visible: 'TARJETA', pedido: { medio: 'QR', centavos: 200_000 }, hayAnotados: true })).toBe('Cobrar')
    expect(etiquetaPrincipal({ ...base, visible: 'TRANSFERENCIA', pedido: { medio: 'TARJETA', centavos: 200_000 }, hayAnotados: true })).toBe('Cobrar')
  })

  it('lo que se ve es lo que se pide: nombra el medio y, con otros pagos, el importe en centavos exactos', () => {
    const pedido = { medio: 'QR' as const, centavos: 700_050 }
    expect(etiquetaPrincipal({ ...base, visible: 'QR', visibleEsElPedido: true, pedido })).toBe('Cobrar con QR')
    expect(etiquetaPrincipal({ ...base, visible: 'QR', visibleEsElPedido: true, pedido, hayAnotados: true })).toBe('Cobrar $7.000,50 con QR')
    expect(etiquetaPrincipal({ ...base, visible: 'EFECTIVO', pedido, hayAnotados: true })).toBe('Cobrar $7.000,50 con QR')
    expect(etiquetaPrincipal({ ...base, visible: 'TARJETA', visibleEsElPedido: true, pedido: { medio: 'TARJETA', centavos: 200_000 } })).toBe('Cobrar con el Point')
    expect(etiquetaPrincipal({ ...base, visible: 'TRANSFERENCIA', visibleEsElPedido: true, pedido: { medio: 'TRANSFERENCIA', centavos: 200_000 } })).toBe('Esperar transferencia')
  })

  it('fiado solo dice «Anotar en su cuenta», también sin cliente (U-025)', () => {
    expect(etiquetaPrincipal({ ...base, visible: 'FIADO', soloFiado: true })).toBe('Anotar en su cuenta')
  })

  it('si no suma dice «Cobrar»: cuánto falta se ve una sola vez, en el recuadro', () => {
    expect(etiquetaPrincipal({ ...base, noSuma: true })).toBe('Cobrar')
    expect(etiquetaPrincipal({ ...base, noSuma: true, visible: null, pedido: { medio: 'QR', centavos: 200_000 }, hayAnotados: true })).toBe('Cobrar')
    expect(etiquetaPrincipal(base)).toBe('Cobrar')
  })
})

// RNF-03 (auditoría 2026-12-26, U-005): el aviso de que no hay conexión dice qué hacer.
describe('textoErrorCobro', () => {
  it('sin conexión agrega qué hacer; otro mensaje queda igual', () => {
    expect(textoErrorCobro(MENSAJE_SIN_CONEXION, false)).toBe('Sin conexión con el sistema. Esperá a que vuelva antes de cobrar.')
    expect(textoErrorCobro(MENSAJE_SIN_CONEXION, true)).toBe(AVISO_COBRO_SIN_RESPUESTA)
    expect(textoErrorCobro('Algo falló. Probá de nuevo.', true)).toBe('Algo falló. Probá de nuevo.')
  })
})

// RN-04 (propuestas 0156 y 0161-11): el fiado pide la factura como el efectivo y, marcada, dice solo «Factura C por $X.».
describe('pedir la factura desde el cobro', () => {
  it('se ofrece en efectivo y en fiado, no en los medios digitales', () => {
    expect(ofreceFacturaEnCobro('EFECTIVO')).toBe(true)
    expect(ofreceFacturaEnCobro('FIADO')).toBe(true)
    for (const m of ['TRANSFERENCIA', 'QR', 'TARJETA'] as const) expect(ofreceFacturaEnCobro(m)).toBe(false)
    expect(ofreceFacturaEnCobro(null)).toBe(false)
  })

  it('marcada, solo la factura con su importe exacto', () => {
    expect(textoFactura({ ...base, medio: 'FIADO', estado: 'si', facturar: true, montoCentavos: 2_743_250 })).toEqual({ titulo: '', texto: 'Factura C por $27.432,50.', pendiente: false })
    expect(textoFactura({ ...base, medio: 'EFECTIVO', estado: 'si', facturar: true, montoCentavos: 670_000 })).toEqual({ titulo: '', texto: 'Factura C por $6.700.', pendiente: false })
  })
})

// RN-04, revisor de dinero (Tanda 8.6): efectivo y fiado salen en una sola Factura C.
describe('montoFacturaPedida', () => {
  it('efectivo $6.000 + fiado $4.000: la factura es por $10.000', async () => {
    const { montoFacturaPedida } = await import('./vistaCobro')
    expect(
      montoFacturaPedida([
        { medio: 'EFECTIVO', montoCentavos: 600_000 },
        { medio: 'FIADO', montoCentavos: 400_000 },
      ]),
    ).toBe(1_000_000)
  })
  it('lo digital no entra: tarjeta $7.000 + fiado $3.000 da $3.000', async () => {
    const { montoFacturaPedida } = await import('./vistaCobro')
    expect(
      montoFacturaPedida([
        { medio: 'TARJETA', montoCentavos: 700_000 },
        { medio: 'FIADO', montoCentavos: 300_000 },
      ]),
    ).toBe(300_000)
  })
  it('sin importe en una parte, no se dice el monto', async () => {
    const { montoFacturaPedida } = await import('./vistaCobro')
    expect(montoFacturaPedida([{ medio: 'EFECTIVO', montoCentavos: null }])).toBeNull()
  })
})
