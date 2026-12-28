// T-DIS-01 Tanda 3 (F2/F5). RF-54 RN-09 RN-11 RN-16 CP-28 ADR-0041 @PC-3
// «Derivados fiscales del modal de cobro (receptor, rubros, tope, aviso pendiente) en 863826e».
// Caracteriza ModalCobro.svelte hoy; el componente los envuelve en `$derived`. Centavos int64.
//
// CONTRATO de `src/lib/fiscalCobro.ts` (funciones puras: entrada -> salida):
//
//   interface TramoDigital { id: number; cuentaId: number | null }
//   interface ErrorCobro { mensaje: string; selector: string | null }   // el mismo tipo que tramosCobro
//
//   cuitDeC(cuitElegido: string, facturables: {cuit}[]): string        // el elegido o el único apto; si no ''
//   avisosTope({ aptitud, digitales, facturar, cuitC, cuitsFacturables }): { cuit; nivel; texto }[]
//   avisoPendiente({ aptitud, digitales, cuentasConfirmadas, codigoErrorExterno, facturar, cuitC, cuitsCConfirmados }):
//       { tramoId: number | null; cuentaId: number | null; texto: string } | null
//   rubrosConfirmados(digitales, cuentasConfirmadas, aptitud): number[]
//   rubrosConfirmadosC(facturar, cuitC, cuitsCConfirmados): string[]
//   montoComprobante({ digitales: { medio; montoCentavos: number|null; recargoCentavos: number|null }[],
//                      facturar, efectivoCentavos: number|null, fiadoCentavos: number|null }): number
//   derivarReceptor({ aptitud, receptorForzado, receptorAbierto, hayComprobante, montoComprobanteCentavos,
//                     docTipo, docNro, condicionIva: string }):
//       { obligatorio, visible, bloquea: boolean; aEnviar: ReceptorCobro | undefined }
//   faltaAlgoFiscal(aviso: object | null, receptorBloquea: boolean): boolean
//   errorFiscalAlConfirmar({ avisoPendiente, receptorBloquea, docNro }): ErrorCobro | null   // el aviso antes que el receptor
//   errorCuitFactura(pedirCuitFactura: boolean, cuitFacturaElegido: string): ErrorCobro | null
import { describe, expect, it } from 'vitest'
import type { AptitudCobro } from './cobro'
import {
  avisoPendiente,
  avisosTope,
  cuitDeC,
  derivarReceptor,
  errorCuitFactura,
  errorFiscalAlConfirmar,
  faltaAlgoFiscal,
  montoComprobante,
  rubrosConfirmados,
  rubrosConfirmadosC,
} from './fiscalCobro'

const TOPE = 10_000_000 // $100.000 de ejemplo; RN-09: «igual o superior»
const CUIT_A = '20123456786'
const CUIT_B = '20333333334'
const DNI_OK = '12345678'

function aptitud(c: Partial<AptitudCobro> = {}): AptitudCobro {
  return {
    topeCentavos: TOPE,
    rubrosTicket: [2],
    cuentas: [
      { id: 1, apta: true, faltantes: [], cuit: CUIT_A },
      { id: 2, apta: false, faltantes: [2], cuit: CUIT_B },
    ],
    condiciones: [],
    receptorPrecargado: null,
    receptorFijado: null,
    rubros: [{ id: 2, nombre: 'Fiambrería' }],
    cuitSugerido: null,
    topesMonotributo: [],
    ...c,
  }
}

describe('cuitDeC (RN-16)', () => {
  it('el elegido manda; con uno solo apto es ese; con varios sin elegir, vacío', () => {
    expect(cuitDeC(CUIT_B, [{ cuit: CUIT_A }])).toBe(CUIT_B)
    expect(cuitDeC('', [{ cuit: CUIT_A }])).toBe(CUIT_A)
    expect(cuitDeC('', [{ cuit: CUIT_A }, { cuit: CUIT_B }])).toBe('')
    expect(cuitDeC('', [])).toBe('')
  })
})

describe('montoComprobante (RN-09)', () => {
  const dig = (medio: 'TRANSFERENCIA' | 'QR' | 'TARJETA', montoCentavos: number | null, recargoCentavos: number | null = null) => ({ medio, montoCentavos, recargoCentavos })
  it('es el mayor comprobante, no la suma', () => {
    expect(montoComprobante({ digitales: [dig('QR', 600_000), dig('TRANSFERENCIA', 900_000)], facturar: false, efectivoCentavos: null, fiadoCentavos: null })).toBe(900_000)
  })
  it('la tarjeta suma su recargo; los demás medios no', () => {
    expect(montoComprobante({ digitales: [dig('TARJETA', 9_900_000, 100_000)], facturar: false, efectivoCentavos: null, fiadoCentavos: null })).toBe(10_000_000)
    expect(montoComprobante({ digitales: [dig('QR', 9_900_000, 100_000)], facturar: false, efectivoCentavos: null, fiadoCentavos: null })).toBe(9_900_000)
  })
  it('monto o recargo inválido cuenta 0 (el otro sumando sí cuenta)', () => {
    expect(montoComprobante({ digitales: [dig('TARJETA', null, 500)], facturar: false, efectivoCentavos: null, fiadoCentavos: null })).toBe(500)
    expect(montoComprobante({ digitales: [dig('TARJETA', 700, null)], facturar: false, efectivoCentavos: null, fiadoCentavos: null })).toBe(700)
  })
  it('con C (facturar) suma efectivo + fiado en un comprobante; sin C no cuentan', () => {
    const e = { digitales: [], efectivoCentavos: 6_000_000, fiadoCentavos: 4_000_000 }
    expect(montoComprobante({ ...e, facturar: true })).toBe(10_000_000)
    expect(montoComprobante({ ...e, facturar: false })).toBe(0)
  })
  it('la C compite con el mayor digital: gana el más grande', () => {
    expect(montoComprobante({ digitales: [dig('QR', 3_000_000)], facturar: true, efectivoCentavos: 1_000_000, fiadoCentavos: null })).toBe(3_000_000)
    expect(montoComprobante({ digitales: [dig('QR', 3_000_000)], facturar: true, efectivoCentavos: 2_000_000, fiadoCentavos: 2_000_000 })).toBe(4_000_000)
  })
})

describe('derivarReceptor: DNI desde el tope, «igual o superior» (RN-09)', () => {
  const entrada = (montoComprobanteCentavos: number, extra: Record<string, unknown> = {}) => ({
    aptitud: aptitud(), receptorForzado: false, receptorAbierto: false, hayComprobante: true,
    montoComprobanteCentavos, docTipo: 96 as const, docNro: '', condicionIva: '5', ...extra,
  })
  it.each([
    [TOPE - 1, false],
    [TOPE, true],
    [TOPE + 1, true],
    [0, false],
  ])('monto %i exige DNI = %s', (monto, exige) => {
    const r = derivarReceptor(entrada(monto))
    expect(r.obligatorio).toBe(exige)
    expect(r.visible).toBe(exige)
    expect(r.bloquea).toBe(exige) // sin documento cargado
  })
  it('tope 0 = nunca exige', () => {
    expect(derivarReceptor(entrada(99_999_999, { aptitud: aptitud({ topeCentavos: 0 }) })).obligatorio).toBe(false)
  })
  it('exigido y con DNI válido: no bloquea y se manda (condición IVA como número)', () => {
    const r = derivarReceptor(entrada(TOPE, { docNro: DNI_OK }))
    expect(r.bloquea).toBe(false)
    expect(r.aEnviar).toStrictEqual({ docTipo: 96, docNro: DNI_OK, condicionIva: 5 })
  })
  it('DNI con puntos se normaliza al enviarlo', () => {
    expect(derivarReceptor(entrada(TOPE, { docNro: '12.345.678', condicionIva: '6' })).aEnviar).toStrictEqual({ docTipo: 96, docNro: DNI_OK, condicionIva: 6 })
  })
  it('exigido y documento inválido: bloquea y no se manda', () => {
    const r = derivarReceptor(entrada(TOPE, { docNro: '123' }))
    expect(r.bloquea).toBe(true)
    expect(r.aEnviar).toBeUndefined()
  })
  it('debajo del tope, abierto a mano y vacío: visible pero no bloquea; con algo mal escrito sí bloquea', () => {
    const vacio = derivarReceptor(entrada(TOPE - 1, { receptorAbierto: true }))
    expect(vacio).toMatchObject({ obligatorio: false, visible: true, bloquea: false })
    expect(derivarReceptor(entrada(TOPE - 1, { receptorAbierto: true, docNro: '12' })).bloquea).toBe(true)
  })
  it('debajo del tope, abierto y con DNI válido: se manda igual', () => {
    expect(derivarReceptor(entrada(TOPE - 1, { receptorAbierto: true, docNro: DNI_OK })).aEnviar).toBeDefined()
  })
  it('sin comprobante (solo efectivo sin C) no se muestra aunque se supere el tope', () => {
    const r = derivarReceptor(entrada(TOPE + 1, { hayComprobante: false }))
    expect(r.obligatorio).toBe(true)
    expect(r.visible).toBe(false)
    expect(r.bloquea).toBe(false)
  })
  it('receptor ya fijado en la venta: no se pide', () => {
    const fijado = aptitud({ receptorFijado: { docTipo: 96, docNro: DNI_OK, condicionIva: 5 } })
    const r = derivarReceptor(entrada(TOPE, { aptitud: fijado }))
    expect(r.visible).toBe(false)
    expect(r.aEnviar).toBeUndefined()
  })
  it('sin aptitud (offline) no exige ni muestra; con receptorForzado (falta_receptor del backend) sí, aunque el monto sea chico', () => {
    const sin = derivarReceptor(entrada(TOPE, { aptitud: null }))
    expect(sin).toMatchObject({ obligatorio: false, visible: false, bloquea: false })
    const forzado = derivarReceptor(entrada(1, { aptitud: null, receptorForzado: true }))
    expect(forzado).toMatchObject({ obligatorio: true, visible: true, bloquea: true })
  })
  it('receptorForzado se muestra aunque haya receptor fijado y sin comprobante', () => {
    const fijado = aptitud({ receptorFijado: { docTipo: 96, docNro: DNI_OK, condicionIva: 5 } })
    expect(derivarReceptor(entrada(1, { aptitud: fijado, hayComprobante: false, receptorForzado: true })).visible).toBe(true)
  })
  it('CUIT (80) válido y CUIL (86) con dígito verificador malo', () => {
    expect(derivarReceptor(entrada(TOPE, { docTipo: 80, docNro: CUIT_A })).aEnviar).toStrictEqual({ docTipo: 80, docNro: CUIT_A, condicionIva: 5 })
    expect(derivarReceptor(entrada(TOPE, { docTipo: 86, docNro: '20123456780' })).bloquea).toBe(true)
  })
})

describe('avisoPendiente (RF-54, CP-28)', () => {
  const base = { aptitud: aptitud(), digitales: [{ id: 10, cuentaId: 2 }], cuentasConfirmadas: [] as number[], codigoErrorExterno: null as string | null, facturar: false, cuitC: '', cuitsCConfirmados: [] as string[] }

  it('cuenta no apta sin confirmar: aviso con los rubros que faltan, atado al tramo', () => {
    expect(avisoPendiente(base)).toStrictEqual({ tramoId: 10, cuentaId: 2, texto: 'Este CUIT no puede facturar Fiambrería.' })
  })
  it('cuenta apta, o confirmada con «Cobrar igual»: sin aviso', () => {
    expect(avisoPendiente({ ...base, digitales: [{ id: 10, cuentaId: 1 }] })).toBeNull()
    expect(avisoPendiente({ ...base, cuentasConfirmadas: [2] })).toBeNull()
  })
  it('sin cuenta elegida, cuenta desconocida o sin aptitud: sin aviso', () => {
    expect(avisoPendiente({ ...base, digitales: [{ id: 10, cuentaId: null }] })).toBeNull()
    expect(avisoPendiente({ ...base, digitales: [{ id: 10, cuentaId: 99 }] })).toBeNull()
    expect(avisoPendiente({ ...base, aptitud: null })).toBeNull()
  })
  it('no apta sin faltantes que nombrar: sin aviso', () => {
    expect(avisoPendiente({ ...base, aptitud: aptitud({ cuentas: [{ id: 2, apta: false, faltantes: [] }] }) })).toBeNull()
  })
  it('rubro desconocido se nombra «rubro N»', () => {
    expect(avisoPendiente({ ...base, aptitud: aptitud({ cuentas: [{ id: 2, apta: false, faltantes: [7] }] }) })?.texto).toBe('Este CUIT no puede facturar rubro 7.')
  })
  it('con dos tramos, el primero sin confirmar', () => {
    const ap = aptitud({ cuentas: [{ id: 2, apta: false, faltantes: [2] }, { id: 3, apta: false, faltantes: [2] }] })
    const dig = [{ id: 10, cuentaId: 2 }, { id: 11, cuentaId: 3 }]
    expect(avisoPendiente({ ...base, aptitud: ap, digitales: dig })?.tramoId).toBe(10)
    expect(avisoPendiente({ ...base, aptitud: ap, digitales: dig, cuentasConfirmadas: [2] })?.tramoId).toBe(11)
  })
  it('la C: el backend dijo rubro_no_habilitado_c, factura y hay CUIT sin confirmar', () => {
    const c = { ...base, digitales: [], codigoErrorExterno: 'rubro_no_habilitado_c', facturar: true, cuitC: CUIT_A }
    expect(avisoPendiente(c)).toStrictEqual({
      tramoId: null, cuentaId: null,
      texto: `El CUIT ${CUIT_A} no puede facturar algún rubro del ticket. Elegí otro CUIT o tocá «Cobrar igual».`,
    })
    expect(avisoPendiente({ ...c, cuitsCConfirmados: [CUIT_A] })).toBeNull()
    expect(avisoPendiente({ ...c, facturar: false })).toBeNull()
    expect(avisoPendiente({ ...c, cuitC: '' })).toBeNull()
    expect(avisoPendiente({ ...c, codigoErrorExterno: 'falta_receptor' })).toBeNull()
  })
  it('la C funciona sin aptitud (offline)', () => {
    expect(avisoPendiente({ ...base, aptitud: null, digitales: [], codigoErrorExterno: 'rubro_no_habilitado_c', facturar: true, cuitC: CUIT_A })?.tramoId).toBeNull()
  })
  it('el aviso de un tramo digital va antes que el de la C', () => {
    expect(avisoPendiente({ ...base, codigoErrorExterno: 'rubro_no_habilitado_c', facturar: true, cuitC: CUIT_A })?.tramoId).toBe(10)
  })
})

describe('rubrosConfirmados / rubrosConfirmadosC', () => {
  it('solo las cuentas confirmadas que NO eran aptas, sin repetir', () => {
    const dig = [{ id: 10, cuentaId: 2 }, { id: 11, cuentaId: 2 }, { id: 12, cuentaId: 1 }, { id: 13, cuentaId: null }]
    expect(rubrosConfirmados(dig, [1, 2], aptitud())).toStrictEqual([2])
    expect(rubrosConfirmados(dig, [], aptitud())).toStrictEqual([])
    expect(rubrosConfirmados(dig, [2], null)).toStrictEqual([])
  })
  it('la C: solo con facturar y CUIT confirmado', () => {
    expect(rubrosConfirmadosC(true, CUIT_A, [CUIT_A])).toStrictEqual([CUIT_A])
    expect(rubrosConfirmadosC(false, CUIT_A, [CUIT_A])).toStrictEqual([])
    expect(rubrosConfirmadosC(true, '', [''])).toStrictEqual([])
    expect(rubrosConfirmadosC(true, CUIT_A, [CUIT_B])).toStrictEqual([])
  })
})

describe('avisosTope (T-PC3-09)', () => {
  const ap = aptitud({
    topesMonotributo: [
      { cuit: CUIT_A, nivel: 'amarilla', porcentajePB: 8000 },
      { cuit: CUIT_B, nivel: 'normal', porcentajePB: 1000 },
    ],
  })
  const base = { aptitud: ap, digitales: [{ id: 1, cuentaId: 1 }], facturar: false, cuitC: '', cuitsFacturables: [{ cuit: CUIT_A, razonSocial: 'Almacén Don José' }] }
  it('sin aptitud, vacío', () => {
    expect(avisosTope({ ...base, aptitud: null })).toStrictEqual([])
  })
  it('CUIT de la cuenta del tramo con nivel amarillo: aviso con la razón social', () => {
    const r = avisosTope(base)
    expect(r).toHaveLength(1)
    expect(r[0]).toMatchObject({ cuit: CUIT_A, nivel: 'amarilla' })
    expect(r[0].texto).toContain('Almacén Don José')
  })
  it('nivel normal no avisa', () => {
    expect(avisosTope({ ...base, digitales: [{ id: 1, cuentaId: 2 }] })).toStrictEqual([])
  })
  it('el CUIT de la C se suma una sola vez', () => {
    expect(avisosTope({ ...base, facturar: true, cuitC: CUIT_A })).toHaveLength(1)
    expect(avisosTope({ ...base, digitales: [], facturar: true, cuitC: CUIT_A })).toHaveLength(1)
    expect(avisosTope({ ...base, digitales: [], facturar: false, cuitC: CUIT_A })).toHaveLength(0)
  })
  it('sin razón social conocida habla del CUIT', () => {
    expect(avisosTope({ ...base, cuitsFacturables: [] })[0].texto).toContain(`CUIT ${CUIT_A}`)
  })
})

describe('errores al confirmar (mensaje y selector)', () => {
  const aviso = { tramoId: 10, cuentaId: 2, texto: 'x' }
  it('aviso pendiente primero, aunque el receptor también bloquee', () => {
    expect(errorFiscalAlConfirmar({ avisoPendiente: aviso, receptorBloquea: true, docNro: '' })).toStrictEqual({
      mensaje: 'Elegí otra cuenta o tocá «Cobrar igual».', selector: '[data-testid="aviso-rubro"] button',
    })
  })
  it('receptor sin documento: «Pedí DNI, CUIT o CUIL del cliente.»', () => {
    expect(errorFiscalAlConfirmar({ avisoPendiente: null, receptorBloquea: true, docNro: '  ' })).toStrictEqual({
      mensaje: 'Pedí DNI, CUIT o CUIL del cliente.', selector: '[data-testid="bloque-receptor"] input',
    })
  })
  it('receptor con documento mal: «Revisá el documento del cliente.»', () => {
    expect(errorFiscalAlConfirmar({ avisoPendiente: null, receptorBloquea: true, docNro: '123' })).toStrictEqual({
      mensaje: 'Revisá el documento del cliente.', selector: '[data-testid="bloque-receptor"] input',
    })
  })
  it('nada pendiente: null', () => {
    expect(errorFiscalAlConfirmar({ avisoPendiente: null, receptorBloquea: false, docNro: '' })).toBeNull()
  })
  it('CUIT de la C sin elegir', () => {
    expect(errorCuitFactura(true, '')).toStrictEqual({ mensaje: 'Elegí el negocio que hace la factura.', selector: '[data-testid="selector-cuit-factura"]' })
    expect(errorCuitFactura(true, CUIT_A)).toBeNull()
    expect(errorCuitFactura(false, '')).toBeNull()
  })
  it('faltaAlgoFiscal: aviso o receptor', () => {
    expect(faltaAlgoFiscal(null, false)).toBe(false)
    expect(faltaAlgoFiscal(aviso, false)).toBe(true)
    expect(faltaAlgoFiscal(null, true)).toBe(true)
  })
})
