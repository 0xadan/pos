// RF-06, RF-40, RF-47, RF-67, RF-71, CP-04, CP-29, CP-31, CP-34, CP-43,
// @PC-1 HU-04, HU-07, HU-18, RNF-09, RNF-12, Sec. 10.5: lógica pura de cobro
// en efectivo/fiado, billetes rápidos acumulables, vuelto, límite fiado e
// impresión contra el vector compartido testdata/dinero/cobro.json. Plan T-PC1-16.
//
// Contrato que asumen estas pruebas (frontend/src/lib/cobro.ts):
//
//   export type MedioPago = 'EFECTIVO' | 'FIADO'
//   export type AccionBillete =
//     | 'billete_1000'
//     | 'billete_2000'
//     | 'billete_10000'
//     | 'billete_20000'
//     | 'justo'
//     | 'retroceso'
//   export interface TramoCobroInput {
//     medio: MedioPago
//     montoCentavos: number
//     efectivoRecibidoCentavos?: number | null
//   }
//   export interface EstadoClienteFiado {
//     limiteCentavos: number
//     saldoCentavos: number
//   }
//   export type ResultadoValidacionCobro =
//     | {
//         valido: true
//         efectivoCentavos: number
//         efectivoRecibidoCentavos: number
//         vueltoCentavos: number
//         fiadoCentavos: number
//         superaLimiteFiado: boolean
//       }
//     | {
//         valido: false
//         errorCodigo: 'datos_invalidos' | 'cliente_requerido' | 'no_disponible'
//         errorMensaje: string
//         vueltoCentavos: number
//         superaLimiteFiado: boolean
//       }
//   export const DENOMINACIONES_BILLETES: Readonly<Record<'billete_1000' | 'billete_2000' | 'billete_10000' | 'billete_20000', number>>
//   export function aplicarBilleteRapido(recibidoActualCentavos: number, accion: AccionBillete, totalEfectivoCentavos: number): number
//   export function calcularVueltoEfectivo(totalEfectivoCentavos: number, efectivoRecibidoCentavos: number): { cubre: boolean; vueltoCentavos: number }
//   export function resolverImpresion(modo: ImpresionModo, porDefecto: ImpresionDefault, solicitado?: boolean | null): boolean
//   export function superaLimiteFiado(cliente: EstadoClienteFiado, montoFiadoCentavos: number): boolean
//   export function validarCobro(p: {
//     totalFinalCentavos: number
//     cliente: EstadoClienteFiado | null
//     fiadoEnabled: boolean
//     tramos: TramoCobroInput[]
//   }): ResultadoValidacionCobro
//   // T-PC1-23 (RF-06, RF-53, RF-77, RN-04, RNF-12):
//   export type MedioPago = 'EFECTIVO' | 'TRANSFERENCIA' | 'QR' | 'TARJETA' | 'FIADO'
//   export interface CuentaCobro {
//     id: number
//     cuit: string
//     tipo: string
//     nombre: string
//     activo: boolean
//     admiteTransferencia: boolean
//     admiteQr: boolean
//     admiteTarjeta: boolean
//   }
//   export interface TramoCobroInput {
//     medio: MedioPago
//     montoCentavos: number
//     efectivoRecibidoCentavos?: number | null
//     cuentaCobroId?: number | null
//     marcaTarjeta?: string | null
//     ultimos4?: string | null
//     cuotas?: number | null
//     recargoPb?: number | null
//     lote?: string | null
//     cupon?: string | null
//   }
//   export function cuentasParaMedio(cuentas: readonly CuentaCobro[], medio: MedioPago): CuentaCobro[]
//   // validarCobro admite cuentas?: readonly CuentaCobro[] y devuelve en valido: true:
//   // transferenciaCentavos, qrCentavos, tarjetaBaseCentavos, recargoTarjetaCentavos,
//   // tarjetaTotalCentavos, totalACobrarCentavos, incluyeEfectivo, incluyeFiado, incluyeDigital.
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import type { ImpresionDefault, ImpresionModo } from './clientesApi'
import {
  DENOMINACIONES_BILLETES,
  aplicarBilleteRapido,
  avisoRubro,
  cuentaPreseleccionada,
  preseleccionarCuenta,
  exigeReceptor,
  validarDocumento,
  calcularVueltoEfectivo,
  MAX_TRAMOS_COBRO,
  cuentasParaMedio,
  maxTramosEditables,
  resolverImpresion,
  restanteCobro,
  superaLimiteFiado,
  validarCobro,
  habilitarPointAMano,
  type AccionBillete,
  type CuentaCobro,
  type MedioPago,
  type PagoParcialCobro,
  cuitSugeridoPreseleccionable,
  textoSinCuenta,
  textoFiadoSinCliente,
} from './cobro'

interface VectorBilletes {
  nombre: string
  total_efectivo_centavos: number
  inicial_recibido_centavos: number
  acciones: string[]
  recibido_esperado_centavos: number
  vuelto_esperado_centavos: number
  cubre_total: boolean
}

interface VectorCobro {
  nombre: string
  total_final_centavos: number
  tiene_cliente: boolean
  saldo_cliente_centavos: number
  limite_cliente_centavos: number
  fiado_enabled: boolean
  tramos: Array<{
    medio: MedioPago
    monto_centavos: number
    efectivo_recibido_centavos?: number
  }>
  valido: boolean
  vuelto_esperado_centavos: number
  supera_limite_esperado: boolean
  error_esperado: string
}

interface VectorImpresion {
  nombre: string
  impresion_modo: ImpresionModo
  impresion_default: ImpresionDefault
  solicitado: boolean | null
  esperado_imprimir: boolean
}

interface VectoresCobroJSON {
  billetes_rapidos: VectorBilletes[]
  cobros: VectorCobro[]
  impresion: VectorImpresion[]
}

const VECTORES = JSON.parse(
  readFileSync(new URL('../../../testdata/dinero/cobro.json', import.meta.url), 'utf8'),
) as VectoresCobroJSON

const ACCION_POR_TECLA: Readonly<Record<string, AccionBillete>> = {
  F5: 'billete_1000',
  F6: 'billete_2000',
  F7: 'billete_10000',
  F8: 'billete_20000',
  J: 'justo',
  Retroceso: 'retroceso',
}

// RF-67, CP-04, CP-31, HU-18, RNF-12: billetes rápidos acumulables, justo y Retroceso.
describe('cobro: billetes rápidos y vuelto (vectores compartidos)', () => {
  it('denominaciones exactas en centavos enteros', () => {
    expect(DENOMINACIONES_BILLETES).toEqual({
      billete_1000: 100_000,
      billete_2000: 200_000,
      billete_10000: 1_000_000,
      billete_20000: 2_000_000,
    })
  })

  for (const v of VECTORES.billetes_rapidos) {
    it(v.nombre, () => {
      let recibido = v.inicial_recibido_centavos
      for (const tecla of v.acciones) {
        const accion = ACCION_POR_TECLA[tecla]
        expect(accion, `tecla ${tecla}`).toBeDefined()
        recibido = aplicarBilleteRapido(recibido, accion, v.total_efectivo_centavos)
      }
      expect(recibido).toBe(v.recibido_esperado_centavos)
      expect(Number.isSafeInteger(recibido)).toBe(true)

      const res = calcularVueltoEfectivo(v.total_efectivo_centavos, recibido)
      expect(res.cubre).toBe(v.cubre_total)
      expect(res.vueltoCentavos).toBe(v.vuelto_esperado_centavos)
    })
  }
})

// RF-06, RF-40, RF-71, CP-04, CP-29, CP-31, CP-34, CP-43, HU-04, HU-07, RNF-12:
// validación de tramos, pagos mixtos, límite de fiado y cero redondeo.
describe('cobro: validarCobro y límite fiado (vectores compartidos)', () => {
  for (const v of VECTORES.cobros) {
    it(v.nombre, () => {
      const res = validarCobro({
        totalFinalCentavos: v.total_final_centavos,
        cliente: v.tiene_cliente
          ? { saldoCentavos: v.saldo_cliente_centavos, limiteCentavos: v.limite_cliente_centavos }
          : null,
        fiadoEnabled: v.fiado_enabled,
        tramos: v.tramos.map((t) => ({
          medio: t.medio,
          montoCentavos: t.monto_centavos,
          ...(t.efectivo_recibido_centavos !== undefined
            ? { efectivoRecibidoCentavos: t.efectivo_recibido_centavos }
            : {}),
        })),
      })

      expect(res.valido).toBe(v.valido)
      if (res.valido) {
        expect(res.vueltoCentavos).toBe(v.vuelto_esperado_centavos)
        expect(res.superaLimiteFiado).toBe(v.supera_limite_esperado)
        expect(Number.isSafeInteger(res.vueltoCentavos)).toBe(true)
      } else {
        expect(res.errorCodigo).toBe(v.error_esperado)
      }
    })
  }

  it('superaLimiteFiado: bordes exactos y rechazos no enteros en validarCobro', () => {
    expect(superaLimiteFiado({ saldoCentavos: 1_500_000, limiteCentavos: 2_000_000 }, 500_000)).toBe(false)
    expect(superaLimiteFiado({ saldoCentavos: 1_500_000, limiteCentavos: 2_000_000 }, 500_001)).toBe(true)
    expect(superaLimiteFiado({ saldoCentavos: 5_000_000, limiteCentavos: 0 }, 500_000)).toBe(false)

    const floatMonto = validarCobro({
      totalFinalCentavos: 100_000,
      cliente: null,
      fiadoEnabled: true,
      tramos: [{ medio: 'EFECTIVO', montoCentavos: 100_000.5, efectivoRecibidoCentavos: 100_000 }],
    })
    expect(floatMonto.valido).toBe(false)
    if (!floatMonto.valido) expect(floatMonto.errorCodigo).toBe('datos_invalidos')

    const negRecibido = calcularVueltoEfectivo(100_000, -100)
    expect(negRecibido).toEqual({ cubre: false, vueltoCentavos: 0 })
  })
})

// RF-47, CP-04, Sec. 10.5: resolución de impresión según modo y default.
describe('cobro: resolverImpresion (vectores compartidos RF-47)', () => {
  for (const v of VECTORES.impresion) {
    it(v.nombre, () => {
      expect(resolverImpresion(v.impresion_modo, v.impresion_default, v.solicitado)).toBe(v.esperado_imprimir)
    })
  }
})

// RF-06, RF-40, RF-53, RF-77, RN-04, RNF-12, CP-39, CP-43, HU-16 @PC-1:
// validación de cobros 1–5 y mixtos, filtro de cuentas por medio admitido,
// campos obligatorios de tarjeta, recargo por cuotas (vectores compartidos) y
// cero redondeo sobre cobros. Plan T-PC1-23.
describe('recargoCuotasYValidacionManual: medios 1–5, cuentas y tarjeta manual', () => {
  const CUENTAS: CuentaCobro[] = [
    {
      id: 1,
      cuit: '20123456786',
      tipo: 'MANUAL',
      nombre: 'Cuenta B MP',
      activo: true,
      admiteTransferencia: true,
      admiteQr: true,
      admiteTarjeta: false,
    },
    {
      id: 2,
      cuit: '20123456786',
      tipo: 'MANUAL',
      nombre: 'Posnet Caja',
      activo: true,
      admiteTransferencia: false,
      admiteQr: false,
      admiteTarjeta: true,
    },
    {
      id: 3,
      cuit: '20123456786',
      tipo: 'MANUAL',
      nombre: 'Cuenta Baja',
      activo: false,
      admiteTransferencia: true,
      admiteQr: true,
      admiteTarjeta: true,
    },
    {
      id: 4,
      cuit: '20123456786',
      tipo: 'MERCADO_PAGO',
      nombre: 'MP Integrada',
      activo: true,
      admiteTransferencia: true,
      admiteQr: true,
      admiteTarjeta: false,
    },
    {
      id: 5,
      cuit: '20123456786',
      tipo: 'MP',
      nombre: 'MP Conectada',
      activo: true,
      admiteTransferencia: true,
      admiteQr: true,
      admiteTarjeta: false,
    },
    {
      id: 6,
      cuit: '20123456786',
      tipo: 'MP',
      nombre: 'MP Dada de baja',
      activo: false,
      admiteTransferencia: true,
      admiteQr: true,
      admiteTarjeta: false,
    },
  ]

  const VECTORES_RECARGO = JSON.parse(
    readFileSync(new URL('../../../testdata/dinero/recargo_cuotas.json', import.meta.url), 'utf8'),
  ) as {
    recargo_cuotas: Array<{
      nombre: string
      base_centavos: number
      cuotas: number
      recargo_pb: number
      recargo_esperado_centavos: number
      total_tarjeta_esperado_centavos: number
    }>
  }

  // RF-77, CP-39: las cuentas conectadas (MP) se siguen cobrando a mano.
  it('cuentasParaMedio filtra solo cuentas activas MANUAL o MP que admitan el medio', () => {
    expect(cuentasParaMedio(CUENTAS, 'TRANSFERENCIA').map((c) => c.id)).toEqual([1, 5])
    expect(cuentasParaMedio(CUENTAS, 'QR').map((c) => c.id)).toEqual([1, 5])
    expect(cuentasParaMedio(CUENTAS, 'TARJETA').map((c) => c.id)).toEqual([2])
    expect(cuentasParaMedio(CUENTAS, 'EFECTIVO')).toEqual([])
    expect(cuentasParaMedio(CUENTAS, 'FIADO')).toEqual([])
  })

  it('RF-77 CP-39: validarCobro acepta transferencia y QR con cuenta MP', () => {
    for (const medio of ['TRANSFERENCIA', 'QR'] as const) {
      const res = validarCobro({
        totalFinalCentavos: 1_300_000,
        cliente: null,
        fiadoEnabled: false,
        cuentas: CUENTAS,
        tramos: [{ medio, montoCentavos: 1_300_000, cuentaCobroId: 5 }],
      })
      expect(res).toMatchObject({ valido: true, incluyeEfectivo: false, incluyeDigital: true })
    }
  })

  it('HU-16: transferencia simple ($13.000) y pago mixto efectivo ($7.000) + QR ($13.000) sin redondear', () => {
    const resTransf = validarCobro({
      totalFinalCentavos: 1_300_000,
      cliente: null,
      fiadoEnabled: true,
      cuentas: CUENTAS,
      tramos: [{ medio: 'TRANSFERENCIA', montoCentavos: 1_300_000, cuentaCobroId: 1 }],
    })
    expect(resTransf).toMatchObject({
      valido: true,
      transferenciaCentavos: 1_300_000,
      totalACobrarCentavos: 1_300_000,
      incluyeEfectivo: false,
      incluyeDigital: true,
    })

    const resMixto = validarCobro({
      totalFinalCentavos: 2_000_000,
      cliente: null,
      fiadoEnabled: true,
      cuentas: CUENTAS,
      tramos: [
        { medio: 'EFECTIVO', montoCentavos: 700_000, efectivoRecibidoCentavos: 1_000_000 },
        { medio: 'QR', montoCentavos: 1_300_000, cuentaCobroId: 1 },
      ],
    })
    expect(resMixto).toMatchObject({
      valido: true,
      efectivoCentavos: 700_000,
      efectivoRecibidoCentavos: 1_000_000,
      vueltoCentavos: 300_000,
      qrCentavos: 1_300_000,
      totalACobrarCentavos: 2_000_000,
      incluyeEfectivo: true,
      incluyeDigital: true,
    })

    // Sin redondeo en centavos impares (CP-43 / RF-40).
    const resExacto = validarCobro({
      totalFinalCentavos: 100_000,
      cliente: null,
      fiadoEnabled: false,
      cuentas: CUENTAS,
      tramos: [
        { medio: 'EFECTIVO', montoCentavos: 33_333, efectivoRecibidoCentavos: 33_333 },
        { medio: 'QR', montoCentavos: 66_667, cuentaCobroId: 1 },
      ],
    })
    expect(resExacto).toMatchObject({
      valido: true,
      efectivoCentavos: 33_333,
      qrCentavos: 66_667,
      totalACobrarCentavos: 100_000,
    })
  })

  it('tarjeta manual valida los 16 vectores de recargo_cuotas.json y mixto con efectivo + fiado (1–5)', () => {
    for (const v of VECTORES_RECARGO.recargo_cuotas) {
      const res = validarCobro({
        totalFinalCentavos: v.base_centavos,
        cliente: null,
        fiadoEnabled: false,
        cuentas: CUENTAS,
        tramos: [
          {
            medio: 'TARJETA',
            montoCentavos: v.base_centavos,
            cuentaCobroId: 2,
            marcaTarjeta: 'Visa',
            cuotas: v.cuotas,
            recargoPb: v.recargo_pb,
            lote: '001',
            cupon: '101',
          },
        ],
      })
      expect(res, v.nombre).toMatchObject({
        valido: true,
        tarjetaBaseCentavos: v.base_centavos,
        recargoTarjetaCentavos: v.recargo_esperado_centavos,
        tarjetaTotalCentavos: v.total_tarjeta_esperado_centavos,
        totalACobrarCentavos: v.total_tarjeta_esperado_centavos,
      })
    }

    // Mixto 1 + 4 + 5 con ultimos4 opcional informado.
    const mixtoCompleto = validarCobro({
      totalFinalCentavos: 2_000_000,
      cliente: { saldoCentavos: 0, limiteCentavos: 1_000_000 },
      fiadoEnabled: true,
      cuentas: CUENTAS,
      tramos: [
        { medio: 'EFECTIVO', montoCentavos: 500_000, efectivoRecibidoCentavos: 500_000 },
        {
          medio: 'TARJETA',
          montoCentavos: 1_000_000,
          cuentaCobroId: 2,
          marcaTarjeta: 'Mastercard',
          ultimos4: '4321',
          cuotas: 3,
          recargoPb: 1000,
          lote: '002',
          cupon: '202',
        },
        { medio: 'FIADO', montoCentavos: 500_000 },
      ],
    })
    expect(mixtoCompleto).toMatchObject({
      valido: true,
      efectivoCentavos: 500_000,
      tarjetaBaseCentavos: 1_000_000,
      recargoTarjetaCentavos: 100_000,
      tarjetaTotalCentavos: 1_100_000,
      fiadoCentavos: 500_000,
      totalACobrarCentavos: 2_100_000,
      incluyeEfectivo: true,
      incluyeDigital: true,
      incluyeFiado: true,
    })
  })

  it('dos tramos de tarjeta manual en cuentas distintas suman el recargo de cada tramo (T-PC2-07)', () => {
    const t = (cuentaCobroId: number, recargoPb: number, cupon: string) => ({
      medio: 'TARJETA' as const,
      montoCentavos: 500_000,
      cuentaCobroId,
      marcaTarjeta: 'Visa',
      cuotas: 3,
      recargoPb,
      lote: '001',
      cupon,
    })
    const r = validarCobro({
      totalFinalCentavos: 1_000_000,
      cliente: null,
      fiadoEnabled: false,
      cuentas: [...CUENTAS, { ...CUENTAS[1]!, id: 7, nombre: 'Posnet 2' }],
      tramos: [t(2, 300, '0001'), t(7, 500, '0002')],
    })
    expect(r).toMatchObject({
      valido: true,
      tarjetaBaseCentavos: 1_000_000,
      recargoTarjetaCentavos: 40_000,
      tarjetaTotalCentavos: 1_040_000,
      totalACobrarCentavos: 1_040_000,
    })
  })

  it('rechaza cuentas inválidas/incompatibles y campos obligatorios/inválidos de tarjeta', () => {
    const baseTarjeta = {
      medio: 'TARJETA' as const,
      montoCentavos: 500_000,
      cuentaCobroId: 2,
      marcaTarjeta: 'Visa',
      cuotas: 1,
      recargoPb: 0,
      lote: '001',
      cupon: '0001',
    }

    const rechazos: Array<[string, Parameters<typeof validarCobro>[0]]> = [
      [
        'transferencia sin cuenta',
        { totalFinalCentavos: 500_000, cliente: null, fiadoEnabled: false, cuentas: CUENTAS, tramos: [{ medio: 'TRANSFERENCIA', montoCentavos: 500_000 }] },
      ],
      [
        'cuenta dada de baja',
        { totalFinalCentavos: 500_000, cliente: null, fiadoEnabled: false, cuentas: CUENTAS, tramos: [{ medio: 'QR', montoCentavos: 500_000, cuentaCobroId: 3 }] },
      ],
      [
        'cuenta de tipo que no es MANUAL ni MP',
        { totalFinalCentavos: 500_000, cliente: null, fiadoEnabled: false, cuentas: CUENTAS, tramos: [{ medio: 'QR', montoCentavos: 500_000, cuentaCobroId: 4 }] },
      ],
      [
        'cuenta incompatible con QR (solo tarjeta)',
        { totalFinalCentavos: 500_000, cliente: null, fiadoEnabled: false, cuentas: CUENTAS, tramos: [{ medio: 'QR', montoCentavos: 500_000, cuentaCobroId: 2 }] },
      ],
      [
        'cuenta incompatible con Tarjeta (solo transferencia/QR)',
        { totalFinalCentavos: 500_000, cliente: null, fiadoEnabled: false, cuentas: CUENTAS, tramos: [{ ...baseTarjeta, cuentaCobroId: 1 }] },
      ],
      [
        'tarjeta sin marca',
        { totalFinalCentavos: 500_000, cliente: null, fiadoEnabled: false, cuentas: CUENTAS, tramos: [{ ...baseTarjeta, marcaTarjeta: '   ' }] },
      ],
      [
        'tarjeta con cuotas < 1',
        { totalFinalCentavos: 500_000, cliente: null, fiadoEnabled: false, cuentas: CUENTAS, tramos: [{ ...baseTarjeta, cuotas: 0 }] },
      ],
      [
        'tarjeta sin lote',
        { totalFinalCentavos: 500_000, cliente: null, fiadoEnabled: false, cuentas: CUENTAS, tramos: [{ ...baseTarjeta, lote: '' }] },
      ],
      [
        'tarjeta sin cupón',
        { totalFinalCentavos: 500_000, cliente: null, fiadoEnabled: false, cuentas: CUENTAS, tramos: [{ ...baseTarjeta, cupon: null }] },
      ],
      [
        'tarjeta ultimos4 inválido',
        { totalFinalCentavos: 500_000, cliente: null, fiadoEnabled: false, cuentas: CUENTAS, tramos: [{ ...baseTarjeta, ultimos4: '12a4' }] },
      ],
      [
        'tarjeta recargo negativo',
        { totalFinalCentavos: 500_000, cliente: null, fiadoEnabled: false, cuentas: CUENTAS, tramos: [{ ...baseTarjeta, recargoPb: -100 }] },
      ],
      [
        'QR con recargo_pb distinto de 0',
        { totalFinalCentavos: 500_000, cliente: null, fiadoEnabled: false, cuentas: CUENTAS, tramos: [{ medio: 'QR', montoCentavos: 500_000, cuentaCobroId: 1, recargoPb: 100 }] },
      ],
      [
        'suma base != totalFinalCentavos aunque base+recargo iguale total',
        { totalFinalCentavos: 1_100_000, cliente: null, fiadoEnabled: false, cuentas: CUENTAS, tramos: [{ ...baseTarjeta, montoCentavos: 1_000_000, cuotas: 3, recargoPb: 1000 }] },
      ],
    ]

    for (const [nombre, entrada] of rechazos) {
      const r = validarCobro(entrada)
      expect(r.valido, nombre).toBe(false)
      if (!r.valido) expect(r.errorCodigo, nombre).toBe('datos_invalidos')
    }
  })
})

// T-PC2-07 Tanda 1. RF-06, RF-08, RF-53, RN-04 @PC-2: pagos mixtos con varios
// tramos digitales por (medio, cuenta), máximo 5 y restante tras los pagos parciales.
//
// Contrato nuevo (frontend/src/lib/cobro.ts):
//   export const MAX_TRAMOS_COBRO = 5
//   export interface PagoParcialCobro {
//     medio: MedioPago; cuentaCobroId: number | null; montoCentavos: number
//     pasadoManual?: boolean // Timeout pasado a mano: no cubre nada ni cuenta para el máximo
//   }
//   export function restanteCobro(totalFinalCentavos: number, parciales: readonly PagoParcialCobro[]): number
//   export function maxTramosEditables(parciales: readonly PagoParcialCobro[]): number // 5 - parciales no pasadoManual
//   validarCobro acepta además `pagosParciales?: PagoParcialCobro[]`: los tramos suman
//   restanteCobro(total, parciales), repetir (medio, cuenta) con un parcial no pasadoManual
//   se rechaza y tramos + parciales no pasadoManual <= 5. EFECTIVO y FIADO no se repiten nunca.
//   Espejo de ValidarCobroConCuentas / ValidarCobroRestante de pos/dominio/cobro.go.
describe('cobro mixto digital: (medio, cuenta), máximo 5 y restante (T-PC2-07)', () => {
  const cuenta = (id: number): CuentaCobro => ({
    id,
    cuit: '20123456786',
    tipo: 'MP',
    nombre: `Cuenta ${id}`,
    activo: true,
    admiteTransferencia: true,
    admiteQr: true,
    admiteTarjeta: false,
  })
  const CUENTAS = [cuenta(1), cuenta(5)]
  const ef = (m: number) => ({ medio: 'EFECTIVO' as const, montoCentavos: m, efectivoRecibidoCentavos: m })
  const dig = (medio: 'QR' | 'TRANSFERENCIA', cuentaCobroId: number, m: number) => ({
    medio,
    montoCentavos: m,
    cuentaCobroId,
  })
  const cliente = { limiteCentavos: 0, saldoCentavos: 0 }
  const fiado = (m: number) => ({ medio: 'FIADO' as const, montoCentavos: m })
  const cobrar = (total: number, tramos: Parameters<typeof validarCobro>[0]['tramos'], pagosParciales?: PagoParcialCobro[]) =>
    validarCobro({ totalFinalCentavos: total, cliente, fiadoEnabled: true, cuentas: CUENTAS, tramos, pagosParciales })

  it('máximo de tramos es 5', () => {
    expect(MAX_TRAMOS_COBRO).toBe(5)
  })

  it.each([
    ['QR cuenta 1 + QR cuenta 5', [dig('QR', 1, 100_000), dig('QR', 5, 100_000)], true],
    ['Transf cuenta 1 + QR cuenta 1', [dig('TRANSFERENCIA', 1, 100_000), dig('QR', 1, 100_000)], true],
    ['QR cuenta 1 dos veces', [dig('QR', 1, 100_000), dig('QR', 1, 100_000)], false],
    ['Transf cuenta 5 dos veces', [dig('TRANSFERENCIA', 5, 100_000), dig('TRANSFERENCIA', 5, 100_000)], false],
    ['Efectivo repetido', [ef(100_000), ef(100_000)], false],
    ['Fiado repetido', [fiado(100_000), fiado(100_000)], false],
    [
      '5 tramos (Ef, Fiado, Transf 1, Transf 5, QR 1)',
      [ef(100_000), fiado(100_000), dig('TRANSFERENCIA', 1, 100_000), dig('TRANSFERENCIA', 5, 100_000), dig('QR', 1, 100_000)],
      true,
    ],
    [
      '6 tramos distintos',
      [ef(100_000), fiado(100_000), dig('TRANSFERENCIA', 1, 100_000), dig('TRANSFERENCIA', 5, 100_000), dig('QR', 1, 100_000), dig('QR', 5, 100_000)],
      false,
    ],
  ])('sin parciales: %s', (_n, tramos, ok) => {
    const r = cobrar(100_000 * tramos.length, tramos)
    expect(r.valido).toBe(ok)
    if (!r.valido) expect(r.errorCodigo).toBe('datos_invalidos')
  })

  it('restanteCobro: total menos parciales, sin contar los pasados a mano', () => {
    const qr1: PagoParcialCobro = { medio: 'QR', cuentaCobroId: 1, montoCentavos: 400_000 }
    expect(restanteCobro(1_000_000, [])).toBe(1_000_000)
    expect(restanteCobro(1_000_000, [qr1])).toBe(600_000)
    expect(restanteCobro(1_040_000, [{ medio: 'TARJETA', cuentaCobroId: 2, montoCentavos: 440_000 }])).toBe(600_000)
    expect(restanteCobro(1_000_000, [qr1, { medio: 'QR', cuentaCobroId: 5, montoCentavos: 300_000, pasadoManual: true }])).toBe(600_000)
  })

  it('maxTramosEditables: 5 menos los parciales aprobados', () => {
    const p = (c: number): PagoParcialCobro => ({ medio: 'QR', cuentaCobroId: c, montoCentavos: 100_000 })
    expect(maxTramosEditables([])).toBe(5)
    expect(maxTramosEditables([p(1)])).toBe(4)
    expect(maxTramosEditables([p(1), p(5), { ...p(1), medio: 'TRANSFERENCIA' }, { ...p(5), medio: 'TRANSFERENCIA' }])).toBe(1)
    expect(maxTramosEditables([{ ...p(1), pasadoManual: true }])).toBe(5)
  })

  it('con parcial QR $4.000: Efectivo $6.000 cierra; repetir (QR, 1) o no sumar el restante, no', () => {
    const parcial: PagoParcialCobro[] = [{ medio: 'QR', cuentaCobroId: 1, montoCentavos: 400_000 }]
    expect(cobrar(1_000_000, [ef(600_000)], parcial).valido).toBe(true)
    expect(cobrar(1_000_000, [dig('QR', 5, 600_000)], parcial).valido).toBe(true)
    expect(cobrar(1_000_000, [dig('QR', 1, 600_000)], parcial).valido).toBe(false)
    expect(cobrar(1_000_000, [ef(1_000_000)], parcial).valido).toBe(false)
    expect(cobrar(1_000_000, [ef(500_000)], parcial).valido).toBe(false)
  })

  it('con 4 parciales solo entra 1 tramo más', () => {
    const parciales: PagoParcialCobro[] = [
      { medio: 'QR', cuentaCobroId: 1, montoCentavos: 100_000 },
      { medio: 'QR', cuentaCobroId: 5, montoCentavos: 100_000 },
      { medio: 'TRANSFERENCIA', cuentaCobroId: 1, montoCentavos: 100_000 },
      { medio: 'TRANSFERENCIA', cuentaCobroId: 5, montoCentavos: 100_000 },
    ]
    expect(cobrar(500_000, [ef(100_000)], parciales).valido).toBe(true)
    expect(cobrar(500_000, [ef(50_000), fiado(50_000)], parciales).valido).toBe(false)
  })

  it('recargo de tarjeta manual en el 1.er tramo de un mixto con QR (RF-53, RN-04)', () => {
    const r = validarCobro({
      totalFinalCentavos: 1_000_000,
      cliente: null,
      fiadoEnabled: true,
      cuentas: [{ ...cuenta(2), admiteQr: true, admiteTransferencia: false, admiteTarjeta: true }, cuenta(1)],
      tramos: [
        { medio: 'TARJETA', montoCentavos: 500_000, cuentaCobroId: 2, marcaTarjeta: 'Visa', cuotas: 3, lote: '001', cupon: '0042', recargoPb: 1000 },
        dig('QR', 1, 500_000),
      ],
    })
    expect(r.valido).toBe(true)
    if (r.valido) {
      expect(r.recargoTarjetaCentavos).toBe(50_000)
      expect(r.totalACobrarCentavos).toBe(1_050_000)
    }
  })

  it('Nota 1: un parcial pasadoManual no cubre ni bloquea el mismo (QR, cuenta)', () => {
    const parcial: PagoParcialCobro[] = [{ medio: 'QR', cuentaCobroId: 1, montoCentavos: 300_000, pasadoManual: true }]
    expect(cobrar(1_000_000, [dig('QR', 1, 300_000), ef(700_000)], parcial).valido).toBe(true)
  })
})

// T-PC3-04 (RF-77): aviso al anotar un cobro de cuenta corriente con medio digital.
describe('avisoCobroCCAnotado', () => {
  it('avisa con medio digital y calla con efectivo', async () => {
    const { avisoCobroCCAnotado } = await import('./cobro')
    expect(avisoCobroCCAnotado('TRANSFERENCIA')).toBe('Cobro anotado.')
    expect(avisoCobroCCAnotado('QR')).toBe('Cobro anotado.')
    expect(avisoCobroCCAnotado('EFECTIVO')).toBeNull()
  })
})

// RF-54 RN-16 CP-28 @PC-3 HU-08 (T-PC3-05): rubro habilitado por cuenta. Las ofrecidas ya vienen filtradas por medio.
describe('cuentaPreseleccionada / avisoRubro (RF-54, RN-16, CP-28)', () => {
  const apt = [
    { id: 1, apta: false, faltantes: [7] },
    { id: 2, apta: true, faltantes: [] },
    { id: 3, apta: true, faltantes: [] },
  ]
  it('elige la primera apta en el orden ofrecido', () => {
    expect(cuentaPreseleccionada([{ id: 1 }, { id: 2 }, { id: 3 }], apt)).toBe(2)
    expect(cuentaPreseleccionada([{ id: 3 }, { id: 2 }], apt)).toBe(3)
  })
  it('CP-28: si la única ofrecida no es apta, no preselecciona ninguna', () => {
    expect(cuentaPreseleccionada([{ id: 1 }], apt)).toBeNull()
  })
  it('ofrecida sin dato de aptitud no cuenta como apta; lista vacía da null', () => {
    expect(cuentaPreseleccionada([{ id: 9 }], apt)).toBeNull()
    expect(cuentaPreseleccionada([], apt)).toBeNull()
  })
  it('avisoRubro nombra los rubros que faltan; sin faltantes no hay aviso', () => {
    const rubros = [{ id: 7, nombre: 'Fiambrería' }, { id: 8, nombre: 'Verdulería' }]
    expect(avisoRubro([7], rubros)).toContain('Fiambrería')
    const dos = avisoRubro([7, 8], rubros) ?? ''
    expect(dos).toContain('Fiambrería')
    expect(dos).toContain('Verdulería')
    expect(avisoRubro([], rubros)).toBeNull()
  })
})

// RN-09 CP-08: «igual o superior» al tope, en centavos.
describe('exigeReceptor (RN-09, CP-08)', () => {
  const TOPE = 1_000_000_000
  it.each([
    [1_000_000_000, TOPE, true],
    [1_000_000_001, TOPE, true],
    [999_999_999, TOPE, false],
    [0, TOPE, false],
    [5_000_000_000, 0, false],
    [1_000_000_000, 0, false],
  ])('monto %i con tope %i -> %s', (monto, tope, esperado) => {
    expect(exigeReceptor(monto, tope)).toBe(esperado)
  })
})

// RN-09 CP-08 (corrección H3 de PC-3): el mismo vector que lee fiscal/dominio.ExigeIdentificacion en Go.
describe('exigeReceptor contra testdata/fiscal/rn09_tope.json (RN-09, CP-08)', () => {
  const vector = JSON.parse(
    readFileSync(new URL('../../../testdata/fiscal/rn09_tope.json', import.meta.url), 'utf8'),
  ) as { casos: { nombre: string; monto: number; tope: number; exige: boolean }[] }
  it('tiene los bordes de CP-08 y del tope 0', () => {
    expect(vector.casos.length).toBeGreaterThanOrEqual(9)
  })
  it.each(vector.casos.map((c) => [c.nombre, c] as const))('%s', (_n, c) => {
    expect(exigeReceptor(c.monto, c.tope)).toBe(c.exige)
  })
})

// RN-11, RN-09: documento del receptor (mismas reglas que el backend).
describe('validarDocumento (RN-11)', () => {
  it('DNI de 7 y 8 dígitos válido; con puntos se normaliza', () => {
    expect(validarDocumento(96, '12345678')).toEqual({ valido: true, docTipo: 96, docNro: '12345678' })
    expect(validarDocumento(96, '1234567')).toEqual({ valido: true, docTipo: 96, docNro: '1234567' })
    expect(validarDocumento(96, '12.345.678')).toEqual({ valido: true, docTipo: 96, docNro: '12345678' })
  })
  it.each(['123456', '123456789', '1234567a', '', '   '])('DNI inválido %j', (nro) => {
    const r = validarDocumento(96, nro)
    expect(r.valido).toBe(false)
    if (!r.valido) expect(r.mensaje).not.toBe('')
  })
  it('CUIT y CUIL con dígito verificador correcto; guiones se normalizan', () => {
    expect(validarDocumento(80, '20123456786')).toEqual({ valido: true, docTipo: 80, docNro: '20123456786' })
    expect(validarDocumento(86, '20-30000001-1')).toEqual({ valido: true, docTipo: 86, docNro: '20300000011' })
    expect(validarDocumento(80, '27300000024').valido).toBe(true)
  })
  it('CUIT con dígito verificador malo o largo incorrecto se rechaza', () => {
    expect(validarDocumento(80, '20123456785').valido).toBe(false)
    expect(validarDocumento(80, '2012345678').valido).toBe(false)
    expect(validarDocumento(86, '201234567860').valido).toBe(false)
  })
})

// T-PC3-09 CP-09 CP-28 RF-11 RN-16 @PC-3 HU-08: preselección por CUIT sugerido (nunca cambia de CUIT solo).
//
// Export esperado de lib/cobro.ts:
//   preseleccionarCuenta(
//     ofrecidas: ReadonlyArray<{ id: number; integrada: boolean }>,   // ya filtradas por medio y libres, en el orden actual
//     aptitud: ReadonlyArray<AptitudCuenta & { cuit: string }>,       // AptitudCuenta suma `cuit`
//     cuitSugerido: string | null,
//     elegida: number | null,                                         // lo elegido a mano por el cajero
//   ): number | null
describe('preseleccionarCuenta (CP-09, CP-28, RN-16)', () => {
  const A = '20300000011'
  const B = '27300000024'
  const apt = [
    { id: 1, apta: true, faltantes: [], cuit: A },
    { id: 2, apta: true, faltantes: [], cuit: B },
    { id: 3, apta: true, faltantes: [], cuit: B },
    { id: 4, apta: false, faltantes: [7], cuit: B },
  ]
  it('CP-09: apta del sugerido con la integrada primero', () => {
    const of = [{ id: 1, integrada: true }, { id: 2, integrada: false }, { id: 3, integrada: true }]
    expect(preseleccionarCuenta(of, apt, B, null)).toBe(3)
  })
  it('CP-09: sin integrada entre las del sugerido, la primera del sugerido (aunque otro CUIT tenga integrada)', () => {
    const of = [{ id: 1, integrada: true }, { id: 2, integrada: false }]
    expect(preseleccionarCuenta(of, apt, B, null)).toBe(2)
  })
  it('CP-09: si el sugerido no tiene cuenta ofrecida, cae al resto de las aptas con la integrada primero', () => {
    const of = [{ id: 2, integrada: false }, { id: 1, integrada: true }]
    expect(preseleccionarCuenta(of, apt, '23000000000', null)).toBe(1)
  })
  it('no pisa lo elegido por el cajero', () => {
    const of = [{ id: 1, integrada: true }, { id: 2, integrada: false }]
    expect(preseleccionarCuenta(of, apt, B, 1)).toBe(1)
  })
  it('CP-28: nunca preselecciona una no apta, ni siquiera del sugerido', () => {
    expect(preseleccionarCuenta([{ id: 4, integrada: true }], apt, B, null)).toBeNull()
    expect(preseleccionarCuenta([{ id: 4, integrada: true }, { id: 1, integrada: false }], apt, B, null)).toBe(1)
  })
  it('sin sugerido: orden actual (integrada apta primero, si no la primera apta)', () => {
    expect(preseleccionarCuenta([{ id: 1, integrada: false }, { id: 3, integrada: true }], apt, null, null)).toBe(3)
    expect(preseleccionarCuenta([{ id: 4, integrada: false }, { id: 2, integrada: false }], apt, null, null)).toBe(2)
    expect(preseleccionarCuenta([], apt, null, null)).toBeNull()
  })
})

describe('cuitSugeridoPreseleccionable (T-PC3-09, RN-16, CP-28)', () => {
  const fact = [{ cuit: 'A' }, { cuit: 'B' }]
  it('sugerido con cuenta apta: se preselecciona', () => {
    expect(cuitSugeridoPreseleccionable('A', [{ id: 1, apta: true, faltantes: [], cuit: 'A' }], fact)).toBe('A')
  })
  it('sugerido sin rubros del ticket (cuentas no aptas): no se preselecciona', () => {
    expect(cuitSugeridoPreseleccionable('A', [{ id: 1, apta: false, faltantes: [3], cuit: 'A' }], fact)).toBeNull()
  })
  it('sin información de cuentas del CUIT o no facturable: no se preselecciona', () => {
    expect(cuitSugeridoPreseleccionable('A', [], fact)).toBeNull()
    expect(cuitSugeridoPreseleccionable('Z', [{ id: 1, apta: true, faltantes: [], cuit: 'Z' }], fact)).toBeNull()
    expect(cuitSugeridoPreseleccionable(null, [], fact)).toBeNull()
  })
})

// T-DIS-11 (propuesta 0059): el aviso de un medio sin cuenta dice qué falta y dónde se agrega.
describe('avisos del selector de medios (propuesta 0059)', () => {
  it('sin cuenta: nombra el medio y Configuración › Cuentas de cobro', () => {
    expect(textoSinCuenta('TRANSFERENCIA')).toBe('No hay una cuenta de Transferencia cargada. Se agrega en Configuración › Cuentas de cobro.')
    expect(textoSinCuenta('QR')).toBe('No hay una cuenta de QR cargada. Se agrega en Configuración › Cuentas de cobro.')
    expect(textoSinCuenta('TARJETA')).toBe('No hay una cuenta de Tarjeta cargada. Se agrega en Configuración › Cuentas de cobro.')
  })
  it('fiado sin cliente: usa la tecla del mapa', () => {
    expect(textoFiadoSinCliente()).toBe('Elegí un cliente para fiar (W).')
    expect(textoFiadoSinCliente('Alt+K')).toBe('Elegí un cliente para fiar (Alt+K).')
  })
})

// RF-53, ADR 0132 (auditoría 2026-12-26, N-04): la pantalla exige lote y cupón solo con la llave prendida. Sin dato de
// la llave vale apagada, como en el backend; antes valía prendida y, si no cargaban las llaves, pedía los dos.
describe('validarCobro: lote y cupón de la tarjeta a mano según la llave (N-04)', () => {
  const cuentas: CuentaCobro[] = [{
    id: 2, cuit: '20123456786', tipo: 'MANUAL', nombre: 'Posnet', activo: true, admiteTransferencia: false, admiteQr: false, admiteTarjeta: true,
  }]
  const cobrar = (extra: { controlarLotes?: boolean; lote?: string; cupon?: string }) => {
    const { controlarLotes, ...tarjeta } = extra
    return validarCobro({
      totalFinalCentavos: 1000, cliente: null, fiadoEnabled: true, cuentas,
      ...(controlarLotes === undefined ? {} : { controlarLotes }),
      tramos: [{ medio: 'TARJETA', montoCentavos: 1000, cuentaCobroId: 2, marcaTarjeta: 'Visa', cuotas: 1, recargoPb: 0, ...tarjeta }],
    })
  }

  it('sin dato de la llave o apagada, no pide lote ni cupón', () => {
    expect(cobrar({})).toMatchObject({ valido: true })
    expect(cobrar({ controlarLotes: false })).toMatchObject({ valido: true })
  })
  it('prendida, pide los dos', () => {
    expect(cobrar({ controlarLotes: true })).toMatchObject({ valido: false, errorMensaje: 'Ingresá el número de lote.' })
    expect(cobrar({ controlarLotes: true, lote: '1' })).toMatchObject({ valido: false, errorMensaje: 'Ingresá el número de cupón.' })
    expect(cobrar({ controlarLotes: true, lote: '1', cupon: '2' })).toMatchObject({ valido: true })
  })
  it('apagada, si se carga uno se pide el otro: van los dos o ninguno', () => {
    expect(cobrar({ lote: '1' })).toMatchObject({ valido: false, errorMensaje: 'Ingresá el número de cupón.' })
    expect(cobrar({ cupon: '2' })).toMatchObject({ valido: false, errorMensaje: 'Ingresá el número de lote.' })
  })
})

// RF-77 RN-14 (T-NUE-108, I59): el Point de este ticket pasado a manual se termina a mano con su cuenta, aunque sea «solo Point».
describe('habilitarPointAMano', () => {
  const soloPoint = (id: number): CuentaCobro => ({
    id, cuit: '20123456786', tipo: 'MP', nombre: `Point ${id}`, activo: true, admiteTransferencia: false, admiteQr: false,
    admiteTarjeta: true, admiteTarjetaManual: false, admitePoint: true,
  })
  const cobrar = (cuentas: CuentaCobro[], cuentaCobroId: number) =>
    validarCobro({
      totalFinalCentavos: 1000, cliente: null, fiadoEnabled: true, cuentas,
      tramos: [{ medio: 'TARJETA', montoCentavos: 1000, cuentaCobroId, marcaTarjeta: 'Visa', cuotas: 1, recargoPb: 0, lote: '1', cupon: '2', ultimos4: '1234' }],
    })

  it('deja cobrar a mano solo con la cuenta pasada a manual', () => {
    const cuentas = [soloPoint(1), soloPoint(2)]
    expect(cobrar(cuentas, 1)).toMatchObject({ valido: false, errorMensaje: 'Esa cuenta no cobra tarjeta a mano.' })
    const con = habilitarPointAMano(cuentas, [1])
    expect(cobrar(con, 1)).toMatchObject({ valido: true })
    expect(cobrar(con, 2)).toMatchObject({ valido: false, errorMensaje: 'Esa cuenta no cobra tarjeta a mano.' })
    expect(cuentas[0].admiteTarjetaManual).toBe(false)
  })
})
