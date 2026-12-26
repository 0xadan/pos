// T-DIS-01 Tanda 4b: parte pura de los 3 $effect de dedupe de CajaPC.svelte (marcaCobro, cobroVisto,
// candidatasVistas) y reapertura parcial, extraída a frontend/src/lib/cobroCajaPuro.ts. Los $effect
// quedan en stores/cobroCaja.svelte.ts y solo llaman a estas funciones; los cubre e2e.
// F4 (1) F4 (2) F4 (3) F4 (4) F4 (5) RF-08 RF-06 RF-77 RN-03 CP-05 @PC-2 T-DIS-01.
//
// Contrato (lib/cobroCajaPuro.ts), derivado de CajaPC.svelte en 98dc453:
//   marcaCobro(c: CobroQR | null): string
//     '' sin cobro; si no `${ventaId}-${numero}-${estado}`.
//   crearDedupeMarca(): { cambio(c): boolean }
//     true solo si la marca difiere de la última vista (la guarda); el primer null no cambia ('' inicial).
//   accionCobro(c: CobroQR, cerradoPorCajero: string): AccionCobro
//     'reabrir-parcial'  Aprobado, parcial y restanteCentavos > 0 (reaperturaParcial.reabrir)
//     'recargar-ticket'  Aprobado parcial sin resto (venta no cerrada, no reabre)
//     'avisar-cobrada'   Aprobado no parcial (ventaCerrada)
//     'cancelado-aviso'  Cancelado y cerradoPorCajero !== `${ventaId}-${numero}`  (suena error + «No se cobró: …»)
//     'cancelado-mudo'   Cancelado cerrado por el propio cajero (recarga sin aviso)
//     'volver-error'     Vencido/Rechazado (botonesDe incluye 'volver'): suena error y recarga
//     'ninguna'          el resto (pendientes)
//   crearCandidatasVistas(): { alVer(c: CobroQR | null): boolean }
//     true = suena audio.ok(). Solo TRANSFERENCIA; primera vez que se ve un cobro (ventaId-numero) guarda
//     las candidatas y no suena (RF-77); después suena si hay claves `${ventaId}-${numero}-${k.id}` nuevas;
//     null o no TRANSFERENCIA reinicia lo visto.
//   reaperturaParcial (ya existe en lib/cobroQR.ts) se re-exporta sin cambios.
import { describe, expect, it } from 'vitest'
import type { CobroQR } from '../lib/cobroQR'
import {
  accionCobro,
  avisoCobroDigital,
  crearCandidatasVistas,
  crearDedupeMarca,
  marcaCobro,
  reaperturaParcial,
} from '../lib/cobroCajaPuro'

function cobro(p: Partial<CobroQR> = {}): CobroQR {
  return {
    ventaId: 7, numero: 1, estado: 'EsperandoPago', cuentaCobroId: 1, montoCentavos: 1_300_000,
    venceEn: '2026-12-12T15:00:00Z', sinConexion: false, mensaje: '', imprimir: false, revisarPago: false,
    limitado: false, reintentoEn: null, medio: 'QR', candidatas: [], ventanaHasta: null, cuotas: 1,
    recargoPb: 0, recargoCentavos: 0, requiereAccion: false, cancelacionPendiente: false, ...p,
  }
}

const cand = (id: number) => ({ id }) as unknown as CobroQR['candidatas'][number]

describe('marcaCobro y dedupe por marca (F4 1 y 2)', () => {
  it('sin cobro la marca es vacía y con cobro es ventaId-numero-estado', () => {
    expect(marcaCobro(null)).toBe('')
    expect(marcaCobro(cobro({ estado: 'Cancelado' }))).toBe('7-1-Cancelado')
  })

  it('un Cancelado repetido tres veces se atiende una sola vez', () => {
    const d = crearDedupeMarca()
    const c = cobro({ estado: 'Cancelado' })
    expect([d.cambio(c), d.cambio(c), d.cambio({ ...c })]).toEqual([true, false, false])
  })

  it('un Aprobado repetido se atiende una sola vez (una sola recarga)', () => {
    const d = crearDedupeMarca()
    const c = cobro({ estado: 'Aprobado' })
    expect([d.cambio(c), d.cambio(c)]).toEqual([true, false])
  })

  it('cambio de estado o de número de intento vuelve a atender', () => {
    const d = crearDedupeMarca()
    expect(d.cambio(cobro())).toBe(true)
    expect(d.cambio(cobro({ estado: 'Aprobado' }))).toBe(true)
    expect(d.cambio(cobro({ numero: 2, estado: 'Aprobado' }))).toBe(true)
    expect(d.cambio(null)).toBe(true)
    expect(d.cambio(null)).toBe(false)
  })

  it('arranca sin cobro: el primer null no es un cambio', () => {
    expect(crearDedupeMarca().cambio(null)).toBe(false)
  })
})

describe('accionCobro', () => {
  it('Cancelado por el sistema avisa; cerrado por el cajero no avisa', () => {
    expect(accionCobro(cobro({ estado: 'Cancelado' }), '')).toBe('cancelado-aviso')
    expect(accionCobro(cobro({ estado: 'Cancelado' }), '7-1')).toBe('cancelado-mudo')
    expect(accionCobro(cobro({ estado: 'Cancelado' }), '7-0')).toBe('cancelado-aviso')
  })

  it('Aprobado no parcial avisa la venta cobrada', () => {
    expect(accionCobro(cobro({ estado: 'Aprobado' }), '')).toBe('avisar-cobrada')
  })

  it('Vencido y Rechazado suenan error y recargan; pendientes no hacen nada', () => {
    expect(accionCobro(cobro({ estado: 'Vencido' }), '')).toBe('volver-error')
    expect(accionCobro(cobro({ estado: 'Rechazado' }), '')).toBe('volver-error')
    for (const e of ['Creado', 'EsperandoPago', 'Timeout']) expect(accionCobro(cobro({ estado: e }), '')).toBe('ninguna')
  })
})

// RF-55 (AUD-I29): el aviso lleva si se imprime de verdad, para no prometer un papel que no sale.
describe('avisoCobroDigital', () => {
  const v = { numeroTicket: 12, totalCentavos: 2_000_000, conParciales: false }

  it('pasa si el cobro imprime o no', () => {
    expect(avisoCobroDigital(cobro({ estado: 'Aprobado', imprimir: false }), v, 'MP').imprimir).toBe(false)
    expect(avisoCobroDigital(cobro({ estado: 'Aprobado', imprimir: true }), v, 'MP').imprimir).toBe(true)
  })

  it('un solo medio: el monto del cobro y el detalle digital', () => {
    expect(avisoCobroDigital(cobro({ medio: 'POINT' }), v, 'MP')).toMatchObject({
      numeroTicket: 12, totalCentavos: 1_300_000, tuvoEfectivo: false,
      digital: { ventaId: 7, medio: 'TARJETA', cuenta: 'MP', automatico: true },
    })
  })

  it('mixto: el total de la venta más el recargo, sin detalle digital', () => {
    const a = avisoCobroDigital(cobro({ recargoCentavos: 500 }), { ...v, conParciales: true }, 'MP')
    expect(a.totalCentavos).toBe(2_000_500)
    expect(a.digital).toBeUndefined()
  })
})

describe('reapertura parcial (F4 5, RF-06)', () => {
  it('Aprobado parcial con resto reabre por el restante', () => {
    const c = cobro({ estado: 'Aprobado', parcial: true, restanteCentavos: 600_000 })
    expect(reaperturaParcial(c)).toEqual({ reabrir: true, restanteCentavos: 600_000 })
    expect(accionCobro(c, '')).toBe('reabrir-parcial')
  })

  it('Aprobado parcial sin resto no reabre y recarga el ticket', () => {
    for (const restanteCentavos of [0, undefined]) {
      const c = cobro({ estado: 'Aprobado', parcial: true, restanteCentavos })
      expect(reaperturaParcial(c)).toEqual({ reabrir: false, restanteCentavos: 0 })
      expect(accionCobro(c, '')).toBe('recargar-ticket')
    }
  })

  it('con resto pero sin Aprobado no reabre', () => {
    expect(reaperturaParcial(cobro({ parcial: true, restanteCentavos: 100 })).reabrir).toBe(false)
  })
})

describe('candidatas de transferencia (F4 3 y 4, RF-08, RF-77)', () => {
  const t = (candidatas: number[], p: Partial<CobroQR> = {}) =>
    cobro({ medio: 'TRANSFERENCIA', candidatas: candidatas.map(cand), ...p })

  it('la primera vez que se ve el cobro las ya guardadas no suenan', () => {
    const v = crearCandidatasVistas()
    expect(v.alVer(t([11, 12]))).toBe(false)
  })

  it('candidata nueva suena una vez; mismo conjunto no; una tercera suena otra vez', () => {
    const v = crearCandidatasVistas()
    expect(v.alVer(t([]))).toBe(false)
    expect(v.alVer(t([11]))).toBe(true)
    expect(v.alVer(t([11]))).toBe(false)
    expect(v.alVer(t([11, 12]))).toBe(true)
  })

  it('un intento nuevo (otro número) se trata como primera vista', () => {
    const v = crearCandidatasVistas()
    v.alVer(t([11]))
    expect(v.alVer(t([11], { numero: 2 }))).toBe(false)
    expect(v.alVer(t([11, 12], { numero: 2 }))).toBe(true)
  })

  it('sin cobro o con otro medio reinicia: al volver, las guardadas no suenan', () => {
    const v = crearCandidatasVistas()
    v.alVer(t([11]))
    expect(v.alVer(null)).toBe(false)
    expect(v.alVer(t([11]))).toBe(false)
    expect(v.alVer(cobro({ medio: 'QR' }))).toBe(false)
    expect(v.alVer(t([11, 12]))).toBe(false)
  })
})
