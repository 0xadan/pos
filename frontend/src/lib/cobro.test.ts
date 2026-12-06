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
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import type { ImpresionDefault, ImpresionModo } from './clientesApi'
import {
  DENOMINACIONES_BILLETES,
  aplicarBilleteRapido,
  calcularVueltoEfectivo,
  resolverImpresion,
  superaLimiteFiado,
  validarCobro,
  type AccionBillete,
  type MedioPago,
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
