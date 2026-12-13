// T-DIS-01 Tanda 4c. Módulo nuevo `lib/operacionesCajaPuro.ts`: lo puro de stores/operacionesCaja de CajaPC.svelte
// (confirmarFondo, iniciarCancelacionTicket, abrirModalAjuste, alternarFacturaTicket, alDevolverSenaEnvase).
// Sin runas, DOM ni audio: el store aplica sonido, avisos y llamadas. RF-19 RF-10 RF-33 RN-21 CP-45.
//
// Contrato fijado:
//   export const TXT_ILEGIBLE = 'Ingresá un importe válido'
//   export function validarFondo(texto: string): { ok: true; centavos: number } | { ok: false; mensaje: string }
//     // parsearCentavos null -> TXT_ILEGIBLE. 0 es válido (fondo en cero)
//   export type ResolucionErrorFondo = { tipo: 'turno_abierto'; aviso: string } | { tipo: 'error'; mensaje: string }
//   export function resolverErrorFondo(e: unknown): ResolucionErrorFondo
//     // ErrorApi 'turno_abierto' -> { turno_abierto, aviso: e.message } (cierra el modal y avisa);
//     // otro ErrorApi: 'sin_conexion' -> MENSAJE_SIN_CONEXION, si no e.message; no ErrorApi -> MENSAJE_GENERICO
//   export type DecisionCancelar =
//     | { tipo: 'sin_ticket'; aviso: 'No hay un ticket en curso para cancelar.' }  // venta null (suena error)
//     | { tipo: 'cancelar_vacio' }      // sin ítems: cancela directo y avisa 'Ticket cancelado.'
//     | { tipo: 'pago_parcial' }        // algún pago parcial con pasadoManual !== true: el backend explica
//     | { tipo: 'confirmar' }           // abre el modal de motivo
//   export function decidirCancelacion(v: Pick<VentaTicket, 'items' | 'pagosParciales'> | null): DecisionCancelar
//     // orden: null > sin ítems (aunque tenga pagos) > pago parcial no pasado a mano > confirmar
//   export const AVISO_AJUSTE_SIN_PRODUCTO = 'Agregá al menos un producto antes de aplicar un ajuste.'
//   export function validarAjuste(v: Pick<VentaTicket, 'items'> | null): { ok: true } | { ok: false; aviso: string }
//     // ok si hay algún ítem con tipo !== 'AJUSTE'; venta null o solo ajustes -> aviso
//   export const AVISO_FACTURA_SIN_TICKET = 'Escaneá algo antes de marcar la factura.'
//   export function avisoFacturaSinTicket(v: unknown | null): string | null   // null si hay venta
//   export function avisoSenaEnvaseDevuelta(d: { tipo: string; montoCentavos: number }): string
//     // `${'Seña devuelta' si tipo === 'SENA', si no 'Envase devuelto'}: ${formatearPantalla(monto)}.`
import { describe, expect, it } from 'vitest'
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from './api'
import {
  AVISO_AJUSTE_SIN_PRODUCTO,
  AVISO_FACTURA_SIN_TICKET,
  TXT_ILEGIBLE,
  avisoFacturaSinTicket,
  avisoSenaEnvaseDevuelta,
  decidirCancelacion,
  resolverErrorFondo,
  validarAjuste,
  validarFondo,
} from './operacionesCajaPuro'

const item = (tipo: string) => ({ tipo }) as never
const parcial = (pasadoManual?: boolean) => ({ medio: 'TARJETA', cuentaCobroId: 1, montoCentavos: 500000, pasadoManual }) as never

describe('operacionesCajaPuro (T-DIS-01 4c)', () => {
  // CP-45 "apertura de turno con fondo"
  it('validarFondo en centavos', () => {
    expect(validarFondo('10000')).toEqual({ ok: true, centavos: 1000000 })
    expect(validarFondo('1500,5')).toEqual({ ok: true, centavos: 150050 })
    expect(validarFondo('0')).toEqual({ ok: true, centavos: 0 })
    for (const t of ['', 'abc', '-1', '1,234']) expect(validarFondo(t)).toEqual({ ok: false, mensaje: TXT_ILEGIBLE })
    expect(TXT_ILEGIBLE).toBe('Ingresá un importe válido')
  })

  it('resolverErrorFondo', () => {
    expect(resolverErrorFondo(new ErrorApi('turno_abierto', 'Ya hay un turno abierto.', 409))).toEqual({
      tipo: 'turno_abierto',
      aviso: 'Ya hay un turno abierto.',
    })
    expect(resolverErrorFondo(new ErrorApi('sin_conexion', 'x', 0))).toEqual({ tipo: 'error', mensaje: MENSAJE_SIN_CONEXION })
    expect(resolverErrorFondo(new ErrorApi('otro', 'No se pudo', 500))).toEqual({ tipo: 'error', mensaje: 'No se pudo' })
    expect(resolverErrorFondo(new TypeError('x'))).toEqual({ tipo: 'error', mensaje: MENSAJE_GENERICO })
  })

  // RF-02 "cancelar ticket"
  it('decidirCancelacion: orden de chequeos', () => {
    expect(decidirCancelacion(null)).toEqual({ tipo: 'sin_ticket', aviso: 'No hay un ticket en curso para cancelar.' })
    expect(decidirCancelacion({ items: [] })).toEqual({ tipo: 'cancelar_vacio' })
    expect(decidirCancelacion({ items: [], pagosParciales: [parcial()] })).toEqual({ tipo: 'cancelar_vacio' })
    expect(decidirCancelacion({ items: [item('NORMAL')] })).toEqual({ tipo: 'confirmar' })
    expect(decidirCancelacion({ items: [item('NORMAL')], pagosParciales: [] })).toEqual({ tipo: 'confirmar' })
    expect(decidirCancelacion({ items: [item('NORMAL')], pagosParciales: [parcial()] })).toEqual({ tipo: 'pago_parcial' })
    expect(decidirCancelacion({ items: [item('NORMAL')], pagosParciales: [parcial(false)] })).toEqual({ tipo: 'pago_parcial' })
    // un Timeout pasado a mano no cuenta como cobrado
    expect(decidirCancelacion({ items: [item('NORMAL')], pagosParciales: [parcial(true)] })).toEqual({ tipo: 'confirmar' })
    expect(decidirCancelacion({ items: [item('NORMAL')], pagosParciales: [parcial(true), parcial()] })).toEqual({ tipo: 'pago_parcial' })
  })

  // RF-33 "ajuste necesita un producto"
  it('validarAjuste', () => {
    const aviso = 'Agregá al menos un producto antes de aplicar un ajuste.'
    expect(AVISO_AJUSTE_SIN_PRODUCTO).toBe(aviso)
    expect(validarAjuste(null)).toEqual({ ok: false, aviso })
    expect(validarAjuste({ items: [] })).toEqual({ ok: false, aviso })
    expect(validarAjuste({ items: [item('AJUSTE')] })).toEqual({ ok: false, aviso })
    expect(validarAjuste({ items: [item('AJUSTE'), item('NORMAL')] })).toEqual({ ok: true })
    expect(validarAjuste({ items: [item('PESABLE')] })).toEqual({ ok: true })
  })

  // RF-10 "tecla C sin ticket"
  it('avisoFacturaSinTicket', () => {
    expect(AVISO_FACTURA_SIN_TICKET).toBe('Escaneá algo antes de marcar la factura.')
    expect(avisoFacturaSinTicket(null)).toBe('Escaneá algo antes de marcar la factura.')
    expect(avisoFacturaSinTicket({ id: 1 })).toBeNull()
  })

  // RF-19 "devolución de seña o envase"
  it('avisoSenaEnvaseDevuelta: importe en pesos y centavos', () => {
    expect(avisoSenaEnvaseDevuelta({ tipo: 'SENA', montoCentavos: 150000 })).toBe('Seña devuelta: $1.500.')
    expect(avisoSenaEnvaseDevuelta({ tipo: 'ENVASE', montoCentavos: 25050 })).toBe('Envase devuelto: $250,50.')
    expect(avisoSenaEnvaseDevuelta({ tipo: 'ENVASE', montoCentavos: 0 })).toBe('Envase devuelto: $0.')
  })
})
