// T-DIS-05 tanda 6, parte mixto (relevamiento 16.1–16.4). RF-06 RN-04 RN-15 ADR 0028.
// Derivados puros del cobro mixto: el resumen «Ya pagado / Falta» de la columna izquierda y qué tramo se
// ve en el panel (un medio por vez). Todo en centavos enteros; tramosCobro no cambia.
import { describe, expect, it } from 'vitest'
import { etiquetaMedio, resumenMixto, tramoAlTocarMedio, tramoDeSelector, tramoVecino, totalCobro } from './resumenMixto'

const t = (id: number, medio: 'EFECTIVO' | 'TRANSFERENCIA' | 'QR' | 'TARJETA' | 'FIADO', montoCentavos: number | null = null) => ({ id, medio, montoCentavos })

describe('etiquetaMedio', () => {
  it('nombres del lienzo', () => {
    expect(['EFECTIVO', 'TRANSFERENCIA', 'QR', 'TARJETA', 'FIADO'].map((m) => etiquetaMedio(m as never))).toEqual([
      'Efectivo', 'Transferencia', 'QR', 'Tarjeta', 'Fiado',
    ])
  })
})

describe('resumenMixto: cuándo se muestra', () => {
  it('un solo medio y sin parciales: no hay resumen', () => {
    expect(resumenMixto({ parciales: [], tramos: [t(1, 'EFECTIVO')], visibleId: 1, aCobrarCentavos: 1_570_000 })).toBeNull()
  })
  it('parciales pasados a Manual no cuentan como pagados', () => {
    const p = [{ medio: 'QR' as const, cuentaCobroId: 1, montoCentavos: 500_000, pasadoManual: true }]
    expect(resumenMixto({ parciales: p, tramos: [t(1, 'QR')], visibleId: 1, aCobrarCentavos: 1_000_000 })).toBeNull()
  })
})

describe('resumenMixto: como el lienzo (QR cobrado, el resto en efectivo)', () => {
  it('«✓ QR $15.000» y «Falta $8.200»', () => {
    const r = resumenMixto({
      parciales: [{ medio: 'QR', cuentaCobroId: 3, montoCentavos: 1_500_000 }],
      tramos: [t(1, 'EFECTIVO')],
      visibleId: 1,
      aCobrarCentavos: 820_000,
    })!
    expect(r.pagados).toEqual([{ etiqueta: 'QR', montoCentavos: 1_500_000 }])
    expect(r.otros).toEqual([])
    expect(r.yaPagadoCentavos).toBe(1_500_000)
    expect(r.faltaCentavos).toBe(820_000)
  })
  it('dos parciales: una fila por pago, en orden', () => {
    const r = resumenMixto({
      parciales: [
        { medio: 'QR', cuentaCobroId: 3, montoCentavos: 600_000 },
        { medio: 'TARJETA', cuentaCobroId: 4, montoCentavos: 100_050 },
      ],
      tramos: [t(1, 'EFECTIVO')],
      visibleId: 1,
      aCobrarCentavos: 599_950,
    })!
    expect(r.pagados.map((f) => f.etiqueta)).toEqual(['QR', 'Tarjeta'])
    expect(r.yaPagadoCentavos).toBe(700_050)
  })
})

describe('resumenMixto: tramos a la vez (todavía sin cobrar)', () => {
  it('«Falta» es lo que cubre el medio que se ve: lo que cobra menos los otros tramos', () => {
    const r = resumenMixto({ parciales: [], tramos: [t(1, 'QR', 600_000), t(2, 'EFECTIVO', 700_000)], visibleId: 2, aCobrarCentavos: 1_300_000 })!
    expect(r.pagados).toEqual([])
    expect(r.otros).toEqual([{ tramoId: 1, etiqueta: 'QR', montoCentavos: 600_000 }])
    expect(r.faltaCentavos).toBe(700_000)
  })
  it('un tramo sin monto (o ilegible) no descuenta nada y se muestra sin monto', () => {
    const r = resumenMixto({ parciales: [], tramos: [t(1, 'EFECTIVO', null), t(2, 'TRANSFERENCIA', null)], visibleId: 2, aCobrarCentavos: 1_570_000 })!
    expect(r.otros).toEqual([{ tramoId: 1, etiqueta: 'Efectivo', montoCentavos: null }])
    expect(r.faltaCentavos).toBe(1_570_000)
  })
  it('si los otros pasan lo que se cobra, «Falta» queda en $0 (la validación avisa al confirmar)', () => {
    const r = resumenMixto({ parciales: [], tramos: [t(1, 'QR', 2_000_000), t(2, 'EFECTIVO', null)], visibleId: 2, aCobrarCentavos: 1_300_000 })!
    expect(r.faltaCentavos).toBe(0)
  })
  it('con parciales y tramos: las dos listas', () => {
    const r = resumenMixto({
      parciales: [{ medio: 'QR', cuentaCobroId: 3, montoCentavos: 600_000 }],
      tramos: [t(1, 'TARJETA', 300_000), t(2, 'EFECTIVO', 400_000), t(3, 'FIADO', null)],
      visibleId: 2,
      aCobrarCentavos: 700_000,
    })!
    expect(r.pagados).toHaveLength(1)
    expect(r.otros.map((f) => f.tramoId)).toEqual([1, 3])
    expect(r.faltaCentavos).toBe(400_000)
  })
})

describe('tramoAlTocarMedio: un medio por vez en el panel', () => {
  const tramos = [t(1, 'QR'), t(2, 'EFECTIVO'), t(3, 'QR')]
  it('tocar un medio con tramo muestra ese tramo', () => {
    expect(tramoAlTocarMedio(tramos, 1, 'EFECTIVO')).toBe(2)
  })
  it('tocar otra vez el medio que se ve pasa al siguiente tramo del mismo medio (dos QR)', () => {
    expect(tramoAlTocarMedio(tramos, 1, 'QR')).toBe(3)
    expect(tramoAlTocarMedio(tramos, 3, 'QR')).toBe(1)
  })
  it('desde otro medio va al primer tramo de ese medio', () => {
    expect(tramoAlTocarMedio(tramos, 2, 'QR')).toBe(1)
  })
  it('un medio sin tramo: null (la lista está bloqueada)', () => {
    expect(tramoAlTocarMedio(tramos, 1, 'FIADO')).toBeNull()
  })
})

describe('tramoVecino: ↑/↓ en mixto recorren los tramos sin dar la vuelta', () => {
  const tramos = [t(1, 'QR'), t(2, 'EFECTIVO'), t(3, 'FIADO')]
  it('siguiente y anterior', () => {
    expect(tramoVecino(tramos, 2, 1)).toBe(3)
    expect(tramoVecino(tramos, 2, -1)).toBe(1)
  })
  it('en los bordes no se mueve', () => {
    expect(tramoVecino(tramos, 3, 1)).toBeNull()
    expect(tramoVecino(tramos, 1, -1)).toBeNull()
  })
  it('id que no está: null', () => {
    expect(tramoVecino(tramos, 9, 1)).toBeNull()
  })
})

describe('tramoDeSelector: el error que apunta a un tramo lo trae al panel', () => {
  it('lee el id del selector de tramosCobro', () => {
    expect(tramoDeSelector('[data-tramo="7"] [data-campo="monto"]')).toBe(7)
  })
  it('sin tramo en el selector: null', () => {
    expect(tramoDeSelector('[data-testid="selector-cuit-factura"]')).toBeNull()
    expect(tramoDeSelector(null)).toBeNull()
  })
})

// RF-06: tarjeta del total de la franja verde (lienzo «Todas las pantallas y flujos», CobroTotal).
describe('totalCobro', () => {
  const tramo = (id: number, medio: 'EFECTIVO' | 'TRANSFERENCIA' | 'QR' | 'FIADO', monto: number | null, integrado = false) => ({ id, medio, montoCentavos: monto, integrado })

  it('un solo medio que cubre todo: sin partes ni estado', () => {
    expect(totalCobro({ parciales: [], tramos: [tramo(1, 'EFECTIVO', 2_005_000)], visibleId: 1, aCobrarCentavos: 2_005_000, recibidoEfectivoCentavos: 2_005_000 })).toEqual({ partes: [], estado: null })
  })

  it('efectivo que no alcanza: la parte recibida y «Falta» exacto', () => {
    expect(totalCobro({ parciales: [], tramos: [tramo(1, 'EFECTIVO', 2_005_000)], visibleId: 1, aCobrarCentavos: 2_005_000, recibidoEfectivoCentavos: 2_000_000 })).toEqual({
      partes: [{ etiqueta: 'Efectivo', montoCentavos: 2_000_000, estado: 'ahora' }],
      estado: { tipo: 'falta', montoCentavos: 5_000 },
    })
  })

  it('mixto con transferencia de Mercado Pago sin ver: «…» y «Esperando» por su monto', () => {
    const r = totalCobro({ parciales: [], tramos: [tramo(1, 'EFECTIVO', 1_000_000), tramo(2, 'TRANSFERENCIA', 1_005_000, true)], visibleId: 1, aCobrarCentavos: 2_005_000, recibidoEfectivoCentavos: null })
    expect(r.partes.map((p) => p.estado)).toEqual(['ahora', 'espera'])
    expect(r.estado).toEqual({ tipo: 'espera', montoCentavos: 1_005_000 })
  })

  it('pago aprobado con ✓ y lo que falta después de los tramos', () => {
    const r = totalCobro({
      parciales: [{ medio: 'QR', montoCentavos: 1_500_000, cuentaCobroId: 1 }],
      tramos: [tramo(1, 'EFECTIVO', 300_000), tramo(2, 'FIADO', 100_000)],
      visibleId: 2,
      aCobrarCentavos: 505_000,
      recibidoEfectivoCentavos: null,
    })
    expect(r.partes).toEqual([
      { etiqueta: 'QR', montoCentavos: 1_500_000, estado: 'ok' },
      { etiqueta: 'Efectivo', montoCentavos: 300_000, estado: 'ok' },
      { etiqueta: 'Fiado', montoCentavos: 100_000, estado: 'ahora' },
    ])
    expect(r.estado).toEqual({ tipo: 'falta', montoCentavos: 105_000 })
  })

  it('mixto que cubre todo sin Mercado Pago: «Completo»', () => {
    const r = totalCobro({ parciales: [], tramos: [tramo(1, 'EFECTIVO', 400_000), tramo(2, 'FIADO', 100_000)], visibleId: 1, aCobrarCentavos: 500_000, recibidoEfectivoCentavos: null })
    expect(r.estado).toEqual({ tipo: 'completo', montoCentavos: 0 })
  })
})
