// RF-38 CP-11 T-PC3-07: lógica pura de la Nota de Crédito en Alt+T (candidatos por medio, elección, bloqueos, textos, tramos).
// Reglas: docs/tareas/T-PC3-07/02-plan.md (Diseño → Reparto, Bloqueos, E4, V2, notas 1, 3 y 4). Importes en centavos.
//
// Contrato (lib/notaCredito.ts):
//   export interface CandidatoNC { comprobanteId: number; pagoId: number | null; montoCentavos: number; saldoCentavos: number }
//   export type ModoEleccion = 'ninguna' | 'automatica' | 'elegir'
//   export interface EleccionMedio { medio: string; modo: ModoEleccion; candidatos: CandidatoNC[];
//     puedeSinNotaCredito: boolean; maxSinNotaCreditoCentavos: number }
//   eleccionDelMedio(p: { medio: string; pagos: Array<{ id; medio; montoCentavos; estado }>;
//     comprobantes: ComprobanteVenta[]; disponibleCentavos: number }): EleccionMedio
//     - pagos aprobados del medio = estado 'APROBADO' y montoCentavos > 0 (los negativos son devoluciones).
//     - candidatos: digital (TRANSFERENCIA|QR|TARJETA) = tipo 11 con medio igual, estado FacturadaCAE|ConNCParcial, saldo > 0;
//       EFECTIVO|FIADO = la C (tipo 11, medio null, pagoId null, cbteAsociadoId null) con las mismas condiciones.
//     - modo: 0 candidatos -> 'ninguna' (aunque haya varios pagos, nota 1); digital con más de un pago aprobado -> 'elegir';
//       si no -> 'automatica'. EFECTIVO/FIADO nunca 'elegir' ni sin NC.
//     - puedeSinNotaCredito (V2): modo 'elegir' && pagos aprobados > candidatos && maxSinNotaCreditoCentavos > 0;
//       maxSinNotaCreditoCentavos = max(0, disponibleCentavos - Σ saldo de los candidatos) (0 si no aplica).
//   bloqueoDeVenta(comprobantes): { codigo: 'comprobante_pendiente' | 'comprobante_rechazado' | 'nc_pendiente'; mensaje } | null
//     precedencia: factura PendienteCAE, luego algo RechazadaARCA (factura o NC), luego NC PendienteCAE. Descartado no cuenta.
//   textoEstadoFactura(estado): 'Facturada' | 'En trámite' | 'Rechazada' | 'Con devolución parcial' | 'Anulada con NC' | 'Descartada'
//   resumenNotasCredito(notas: Array<{ montoCentavos }>): string | null   // "Se pidió la nota de crédito por $X" (suma); null si vacío
//   armarTramos(entradas: Array<{ medio; montoCentavos; comprobanteId?: number | null; sinNotaCredito?: boolean }>):
//     Array<{ medio; montoCentavos; comprobanteId?: number; sinNotaCredito?: true }>  (claves solo si aplican; los dos a la vez -> lanza Error)
import { describe, expect, it } from 'vitest'
import type { ComprobanteVenta, EstadoComprobante } from './comprobantesApi'
import {
  avisoFacturas,
  debeRecargarFacturas,
  resultadoCargaFacturas,
  armarTramos,
  bloqueoDeVenta,
  eleccionDelMedio,
  resumenNotasCredito,
  textoEstadoFactura,
} from './notaCredito'

function factura(id: number, medio: ComprobanteVenta['medio'], pagoId: number | null, monto: number, extra: Partial<ComprobanteVenta> = {}): ComprobanteVenta {
  return {
    id, tipoCbte: 11, puntoVenta: 2, numero: 100 + id, fechaCbte: '2026-12-05', montoCentavos: monto, estado: 'FacturadaCAE',
    cae: '70123456789012', caeVto: '2026-12-15', entrega: null, cuit: '20123456786', razonSocial: 'Pérez Juan Carlos', urlQr: null,
    medio, pagoId, cbteAsociadoId: null, asociado: null, ncConCaeCentavos: 0, saldoCentavos: monto, ...extra,
  }
}
function nc(id: number, asociadoId: number, monto: number, estado: EstadoComprobante = 'FacturadaCAE'): ComprobanteVenta {
  return {
    ...factura(id, null, null, monto, { estado, saldoCentavos: null }), tipoCbte: 13, cbteAsociadoId: asociadoId,
    asociado: { tipoCbte: 11, puntoVenta: 2, numero: 100 + asociadoId },
    ...(estado === 'PendienteCAE' ? { numero: null, cae: null, caeVto: null, fechaCbte: null } : {}),
  }
}
const pago = (id: number, medio: string, monto: number, estado = 'APROBADO') => ({ id, medio, montoCentavos: monto, estado })

const QR1 = factura(601, 'QR', 31, 500_000)
const QR2 = factura(602, 'QR', 32, 300_000)
const C = factura(603, null, null, 200_000)

describe('candidatos y elección por medio (RF-38, CP-11, E4)', () => {
  it('un pago QR con su factura: automática contra esa factura', () => {
    const e = eleccionDelMedio({ medio: 'QR', pagos: [pago(31, 'QR', 500_000)], comprobantes: [QR1, C], disponibleCentavos: 500_000 })
    expect(e.modo).toBe('automatica')
    expect(e.candidatos).toEqual([{ comprobanteId: 601, pagoId: 31, montoCentavos: 500_000, saldoCentavos: 500_000 }])
    expect(e.puedeSinNotaCredito).toBe(false)
  })

  it('dos pagos QR con dos facturas: hay que elegir, y no hay tarjeta "Sin nota de crédito"', () => {
    const e = eleccionDelMedio({ medio: 'QR', pagos: [pago(31, 'QR', 500_000), pago(32, 'QR', 300_000)], comprobantes: [QR1, QR2, C], disponibleCentavos: 800_000 })
    expect(e.modo).toBe('elegir')
    expect(e.candidatos.map((c) => c.comprobanteId)).toEqual([601, 602])
    expect(e.puedeSinNotaCredito).toBe(false)
    expect(e.maxSinNotaCreditoCentavos).toBe(0)
  })

  it('no mezcla medios: las facturas de QR no son candidatas de TARJETA', () => {
    const e = eleccionDelMedio({ medio: 'TARJETA', pagos: [pago(41, 'TARJETA', 100_000)], comprobantes: [QR1, C], disponibleCentavos: 100_000 })
    expect(e.modo).toBe('ninguna')
    expect(e.candidatos).toEqual([])
  })

  it('dos pagos QR y ninguna factura: sin NC, sin elección ni error (nota 1)', () => {
    const e = eleccionDelMedio({ medio: 'QR', pagos: [pago(31, 'QR', 500_000), pago(32, 'QR', 300_000)], comprobantes: [C], disponibleCentavos: 800_000 })
    expect(e.modo).toBe('ninguna')
    expect(e.puedeSinNotaCredito).toBe(false)
  })

  it('un pago digital sin factura: ninguna', () => {
    const e = eleccionDelMedio({ medio: 'TRANSFERENCIA', pagos: [pago(51, 'TRANSFERENCIA', 90_000)], comprobantes: [], disponibleCentavos: 90_000 })
    expect(e.modo).toBe('ninguna')
  })

  it('dos QR con una sola factura: elegir, y "Sin nota de crédito" hasta lo no facturado ($3.000)', () => {
    const e = eleccionDelMedio({ medio: 'QR', pagos: [pago(31, 'QR', 500_000), pago(32, 'QR', 300_000)], comprobantes: [QR1, C], disponibleCentavos: 800_000 })
    expect(e.modo).toBe('elegir')
    expect(e.candidatos.map((c) => c.comprobanteId)).toEqual([601])
    expect(e.puedeSinNotaCredito).toBe(true)
    expect(e.maxSinNotaCreditoCentavos).toBe(300_000)
  })

  it('el tope sin NC descuenta el saldo de la factura, no su monto (ya devuelto $1.000.50 de ella)', () => {
    const parcial = factura(601, 'QR', 31, 500_000, { estado: 'ConNCParcial', ncConCaeCentavos: 100_050, saldoCentavos: 399_950 })
    // quedan $7.999,50 disponibles de QR: $3.999,50 de la factura y $4.000 del pago sin factura
    const e = eleccionDelMedio({ medio: 'QR', pagos: [pago(31, 'QR', 500_000), pago(32, 'QR', 400_000)], comprobantes: [parcial], disponibleCentavos: 799_950 })
    expect(e.candidatos[0].saldoCentavos).toBe(399_950)
    expect(e.maxSinNotaCreditoCentavos).toBe(400_000)
  })

  it('si el medio no tiene nada sin factura (tope 0) la tarjeta no se muestra (V2)', () => {
    const e = eleccionDelMedio({ medio: 'QR', pagos: [pago(31, 'QR', 500_000), pago(32, 'QR', 300_000)], comprobantes: [QR1], disponibleCentavos: 500_000 })
    expect(e.modo).toBe('elegir')
    expect(e.maxSinNotaCreditoCentavos).toBe(0)
    expect(e.puedeSinNotaCredito).toBe(false)
  })

  it('un pago devuelto (monto negativo) o no aprobado no cuenta como pago del medio', () => {
    const e = eleccionDelMedio({
      medio: 'QR',
      pagos: [pago(31, 'QR', 500_000), pago(33, 'QR', -100_000), pago(34, 'QR', 70_000, 'RECHAZADO')],
      comprobantes: [QR1], disponibleCentavos: 400_000,
    })
    expect(e.modo).toBe('automatica')
    expect(e.puedeSinNotaCredito).toBe(false)
  })

  it('no son candidatas: facturas pendientes, rechazadas, anuladas o sin saldo, ni las NC', () => {
    const lista = [
      factura(701, 'QR', 31, 100_000, { estado: 'PendienteCAE' }),
      factura(702, 'QR', 32, 100_000, { estado: 'RechazadaARCA' }),
      factura(703, 'QR', 33, 100_000, { estado: 'AnuladaConNC', ncConCaeCentavos: 100_000, saldoCentavos: 0 }),
      factura(704, 'QR', 34, 100_000, { estado: 'ConNCParcial', ncConCaeCentavos: 100_000, saldoCentavos: 0 }),
      nc(705, 703, 100_000),
    ]
    const e = eleccionDelMedio({ medio: 'QR', pagos: [pago(31, 'QR', 1)], comprobantes: lista, disponibleCentavos: 100_000 })
    expect(e.candidatos).toEqual([])
    expect(e.modo).toBe('ninguna')
  })

  it('ConNCParcial con saldo sigue siendo candidata', () => {
    const f = factura(601, 'QR', 31, 500_000, { estado: 'ConNCParcial', ncConCaeCentavos: 200_000, saldoCentavos: 300_000 })
    const e = eleccionDelMedio({ medio: 'QR', pagos: [pago(31, 'QR', 500_000)], comprobantes: [f, nc(610, 601, 200_000)], disponibleCentavos: 300_000 })
    expect(e.modo).toBe('automatica')
    expect(e.candidatos).toEqual([{ comprobanteId: 601, pagoId: 31, montoCentavos: 500_000, saldoCentavos: 300_000 }])
  })

  it('efectivo y fiado: automáticos contra la C, nunca "elegir" ni "Sin nota de crédito"', () => {
    for (const medio of ['EFECTIVO', 'FIADO']) {
      const e = eleccionDelMedio({
        medio, pagos: [pago(1, 'EFECTIVO', 150_000), pago(2, 'FIADO', 50_000)], comprobantes: [QR1, QR2, C], disponibleCentavos: 150_000,
      })
      expect(e.modo).toBe('automatica')
      expect(e.candidatos).toEqual([{ comprobanteId: 603, pagoId: null, montoCentavos: 200_000, saldoCentavos: 200_000 }])
      expect(e.puedeSinNotaCredito).toBe(false)
      expect(e.maxSinNotaCreditoCentavos).toBe(0)
    }
  })

  it('efectivo sin C: ninguna', () => {
    const e = eleccionDelMedio({ medio: 'EFECTIVO', pagos: [pago(1, 'EFECTIVO', 150_000)], comprobantes: [QR1], disponibleCentavos: 150_000 })
    expect(e.modo).toBe('ninguna')
  })
})

describe('bloqueos deducidos de los estados (RF-38, nota 4)', () => {
  const M_PEND = 'Esta venta tiene una factura esperando el CAE de ARCA. Probá de nuevo cuando esté autorizada.'
  const M_RECH = 'Esta venta tiene un comprobante rechazado por ARCA. Hay que resolverlo antes de devolver.'
  const M_NC = 'La nota de crédito anterior de esta venta todavía espera el CAE. Probá de nuevo en un rato.'

  it('sin comprobantes o todos con CAE: no bloquea', () => {
    expect(bloqueoDeVenta([])).toBeNull()
    expect(bloqueoDeVenta([QR1, C, factura(9, 'QR', 9, 1, { estado: 'ConNCParcial' }), nc(10, 601, 100_000)])).toBeNull()
  })

  it('una factura PendienteCAE bloquea con comprobante_pendiente', () => {
    expect(bloqueoDeVenta([QR1, factura(604, 'QR', 35, 50_000, { estado: 'PendienteCAE', numero: null })]))
      .toEqual({ codigo: 'comprobante_pendiente', mensaje: M_PEND })
  })

  it('una factura RechazadaARCA bloquea con comprobante_rechazado', () => {
    expect(bloqueoDeVenta([QR1, factura(604, 'QR', 35, 50_000, { estado: 'RechazadaARCA' })]))
      .toEqual({ codigo: 'comprobante_rechazado', mensaje: M_RECH })
  })

  it('una NC RechazadaARCA bloquea con comprobante_rechazado', () => {
    expect(bloqueoDeVenta([QR1, nc(610, 601, 100_000, 'RechazadaARCA')])).toEqual({ codigo: 'comprobante_rechazado', mensaje: M_RECH })
  })

  it('una NC PendienteCAE bloquea con nc_pendiente (no con comprobante_pendiente)', () => {
    expect(bloqueoDeVenta([QR1, nc(610, 601, 100_000, 'PendienteCAE')])).toEqual({ codigo: 'nc_pendiente', mensaje: M_NC })
  })

  it('un comprobante Descartado no bloquea', () => {
    expect(bloqueoDeVenta([QR1, factura(605, 'QR', 36, 1, { estado: 'Descartado' })])).toBeNull()
  })

  it('precedencia: factura pendiente, después rechazado, después NC pendiente', () => {
    const pend = factura(604, 'QR', 35, 1, { estado: 'PendienteCAE' })
    const rech = nc(611, 601, 1, 'RechazadaARCA')
    const ncp = nc(612, 601, 1, 'PendienteCAE')
    expect(bloqueoDeVenta([ncp, rech, pend])?.codigo).toBe('comprobante_pendiente')
    expect(bloqueoDeVenta([ncp, rech])?.codigo).toBe('comprobante_rechazado')
  })
})

describe('textos (RF-38, CP-11)', () => {
  it('estado de la factura en palabras del cajero', () => {
    expect(textoEstadoFactura('ConNCParcial')).toBe('Con devolución parcial')
    expect(textoEstadoFactura('AnuladaConNC')).toBe('Anulada con NC')
    expect(textoEstadoFactura('FacturadaCAE')).toBe('Facturada')
    expect(textoEstadoFactura('PendienteCAE')).toBe('En trámite')
    expect(textoEstadoFactura('RechazadaARCA')).toBe('Rechazada')
  })

  it('resumen de la nota de crédito pedida, con el formato de dinero de la caja', () => {
    expect(resumenNotasCredito([{ montoCentavos: 300_000 }])).toBe('Se pidió la nota de crédito por $3.000')
    expect(resumenNotasCredito([{ montoCentavos: 120_050 }])).toBe('Se pidió la nota de crédito por $1.200,50')
  })

  it('con varias NC suma los montos', () => {
    expect(resumenNotasCredito([{ montoCentavos: 500_000 }, { montoCentavos: 300_000 }, { montoCentavos: 200_000 }]))
      .toBe('Se pidió la nota de crédito por $10.000')
  })

  it('sin NC no hay resumen', () => {
    expect(resumenNotasCredito([])).toBeNull()
  })
})

describe('armado de tramos (RF-38, E4, V2)', () => {
  it('sin elección: el tramo queda como estaba', () => {
    expect(armarTramos([{ medio: 'EFECTIVO', montoCentavos: 50_000 }])).toEqual([{ medio: 'EFECTIVO', montoCentavos: 50_000 }])
  })

  it('con factura elegida lleva comprobanteId y no sinNotaCredito', () => {
    const [t] = armarTramos([{ medio: 'QR', montoCentavos: 300_000, comprobanteId: 602 }])
    expect(t).toEqual({ medio: 'QR', montoCentavos: 300_000, comprobanteId: 602 })
    expect('sinNotaCredito' in t).toBe(false)
  })

  it('con "Sin nota de crédito" lleva sinNotaCredito y no comprobanteId', () => {
    const [t] = armarTramos([{ medio: 'QR', montoCentavos: 120_050, sinNotaCredito: true }])
    expect(t).toEqual({ medio: 'QR', montoCentavos: 120_050, sinNotaCredito: true })
    expect('comprobanteId' in t).toBe(false)
  })

  it('comprobanteId null o sinNotaCredito false se ignoran', () => {
    expect(armarTramos([{ medio: 'QR', montoCentavos: 100, comprobanteId: null, sinNotaCredito: false }])).toEqual([{ medio: 'QR', montoCentavos: 100 }])
  })

  it('los dos a la vez nunca salen: lanza', () => {
    expect(() => armarTramos([{ medio: 'QR', montoCentavos: 100, comprobanteId: 601, sinNotaCredito: true }])).toThrow()
  })

  it('conserva el orden de los tramos', () => {
    const t = armarTramos([
      { medio: 'QR', montoCentavos: 300_000, comprobanteId: 602 },
      { medio: 'EFECTIVO', montoCentavos: 50_000 },
      { medio: 'TARJETA', montoCentavos: 10_000, sinNotaCredito: true },
    ])
    expect(t.map((x) => x.medio)).toEqual(['QR', 'EFECTIVO', 'TARJETA'])
  })
})

describe('facturas: aviso, recarga y conservación (C2, C3)', () => {
  it('debeRecargarFacturas solo con código de elección y sin tarjetas', () => {
    expect(debeRecargarFacturas('elegir_comprobante', 0)).toBe(true)
    expect(debeRecargarFacturas('nota_credito_obligatoria', 0)).toBe(true)
    expect(debeRecargarFacturas('corresponde_nota_credito', 0)).toBe(true)
    expect(debeRecargarFacturas('comprobante_no_corresponde', 0)).toBe(true)
    expect(debeRecargarFacturas('elegir_comprobante', 2)).toBe(false)
    expect(debeRecargarFacturas('otro', 0)).toBe(false)
    expect(debeRecargarFacturas(undefined, 0)).toBe(false)
  })
  it('avisoFacturas', () => {
    expect(avisoFacturas('cargando')).toBe('Cargando facturas…')
    expect(avisoFacturas('error')).toBe('No se pudieron cargar las facturas de esta venta.')
    expect(avisoFacturas('listo')).toBeNull()
  })
  it('resultadoCargaFacturas: la silenciosa fallida conserva la lista', () => {
    const a = [{ id: 1 }] as unknown as ComprobanteVenta[]
    const n = [{ id: 2 }] as unknown as ComprobanteVenta[]
    expect(resultadoCargaFacturas(a, n, true)).toEqual({ comprobantes: n, error: false })
    expect(resultadoCargaFacturas(a, null, true)).toEqual({ comprobantes: a, error: false })
    expect(resultadoCargaFacturas(a, null, false)).toEqual({ comprobantes: [], error: true })
  })
})
