// RN-21, CP-20, HU-03 (@PC-4), RF-32, T-PC4-02 tanda 2: la ventanita del PIN del Dueño con un Cajero operando.
// Con el Dueño verificado el PIN no se pide: la ventanita arranca en modo directo, manda `pin: ""` y solo se
// muestra si vuelve 409 `pin_requerido`. En las ventanas de la caja la acción va en UNA línea (dibujos
// PinDuenoCajero y PinDuenoCobroManual); las de gestión siguen con `para` y `que`.
//
// Contrato que asumen estas pruebas (frontend/src/lib/ventanaPin.ts; stores/ventanaPin.svelte.ts suma
// `linea?: string` a PedidoPin y VentanaPin.svelte la pinta sola en [data-testid="ventana-pin-linea"]):
//   export function pinDirecto(op: { rol: 'DUENO' | 'CAJERO' | null; duenoVerificado: boolean } | null): boolean
//   export function pinRequeridoDe(mensaje: string): { errorPin: string; requerido: true }
//   export function esPinRequerido(r: ResultadoPin): boolean         // r trae requerido: true
//   export type ArranquePin = 'terminado' | 'ventana'
//   export async function arrancarPin(
//     enviar: (pin: string) => Promise<ResultadoPin>, directo: boolean, alPinRequerido: () => Promise<void>,
//   ): Promise<ArranquePin>
//   export const LINEA_PIN: { ajuste; cajon; sena; envase }          // textos de una línea
//   export function lineaPinDevolucion(centavos: number): string
//   export function lineaPinCobroManual(centavos: number): string
import { describe, expect, it, vi } from 'vitest'
import {
  LINEA_PIN,
  arrancarPin,
  esPinRequerido,
  lineaPinCobroManual,
  pinDirecto,
  hastaDelBloqueo,
  hastaTrasErrorPin,
  pinRequeridoDe,
  sinPinPara,
} from './ventanaPin'

describe('pinDirecto (RN-21: el Dueño verificado no ve la ventana)', () => {
  it.each([
    [{ rol: 'DUENO', duenoVerificado: true }, true],
    [{ rol: 'DUENO', duenoVerificado: false }, false],
    [{ rol: 'CAJERO', duenoVerificado: false }, false],
    // Nunca se confía en un «verificado» de un Cajero.
    [{ rol: 'CAJERO', duenoVerificado: true }, false],
    [{ rol: null, duenoVerificado: true }, false],
    [null, false],
  ] as const)('%j → %s', (op, esperado) => {
    expect(pinDirecto(op)).toBe(esperado)
  })
})

describe('sinPinPara (ADR 0087: un Cajero con el permiso no ve la ventana)', () => {
  const NADA = { descuentos: false, abrirCajon: false, devoluciones: false, compras: false }
  const CAJERO = { rol: 'CAJERO', duenoVerificado: false } as const
  it('Cajero: solo con el permiso de esa acción', () => {
    expect(sinPinPara(CAJERO, { ...NADA, descuentos: true }, 'descuentos')).toBe(true)
    expect(sinPinPara(CAJERO, { ...NADA, descuentos: true }, 'abrirCajon')).toBe(false)
    expect(sinPinPara(CAJERO, { ...NADA, abrirCajon: true }, 'abrirCajon')).toBe(true)
    expect(sinPinPara(CAJERO, NADA, 'descuentos')).toBe(false)
  })
  it('sin saber los permisos se pide el PIN', () => {
    expect(sinPinPara(CAJERO, null, 'descuentos')).toBe(false)
    expect(sinPinPara(null, { ...NADA, descuentos: true }, 'descuentos')).toBe(false)
  })
  it('el Dueño depende solo de estar verificado', () => {
    expect(sinPinPara({ rol: 'DUENO', duenoVerificado: true }, null, 'descuentos')).toBe(true)
    expect(sinPinPara({ rol: 'DUENO', duenoVerificado: false }, { ...NADA, descuentos: true }, 'descuentos')).toBe(false)
  })
})

describe('arrancarPin (modo directo)', () => {
  it('sin Dueño verificado muestra la ventana y no manda nada', async () => {
    const enviar = vi.fn(async () => ({ listo: true as const }))
    const alReq = vi.fn(async () => undefined)
    expect(await arrancarPin(enviar, false, alReq)).toBe('ventana')
    expect(enviar).not.toHaveBeenCalled()
    expect(alReq).not.toHaveBeenCalled()
  })
  it('verificado: manda pin vacío y, si salió bien, termina sin mostrar nada', async () => {
    const enviar = vi.fn(async () => ({ listo: true as const }))
    const alReq = vi.fn(async () => undefined)
    expect(await arrancarPin(enviar, true, alReq)).toBe('terminado')
    expect(enviar).toHaveBeenCalledExactlyOnceWith('')
    expect(alReq).not.toHaveBeenCalled()
  })
  it('verificado pero vuelve pin_requerido: refresca el operador una vez y muestra la ventana', async () => {
    const enviar = vi.fn(async () => pinRequeridoDe('Ingresá el PIN del Dueño.'))
    const alReq = vi.fn(async () => undefined)
    expect(await arrancarPin(enviar, true, alReq)).toBe('ventana')
    expect(enviar).toHaveBeenCalledTimes(1)
    expect(alReq).toHaveBeenCalledTimes(1)
  })
  // Revisión F4 ronda 1: cualquier error de PIN con "" refresca el operador; si no es pin_requerido, la ventana
  // abre mostrando ese mensaje (no vacía).
  it('verificado y otro error de PIN (bloqueado): refresca el operador y abre la ventana con ese mensaje', async () => {
    const enviar = vi.fn(async () => ({ errorPin: 'Demasiados intentos.', bloqueado: true as const }))
    const alReq = vi.fn(async () => undefined)
    const alError = vi.fn()
    expect(await arrancarPin(enviar, true, alReq, alError)).toBe('ventana')
    expect(alReq).toHaveBeenCalledTimes(1)
    expect(alError).toHaveBeenCalledWith({ mensaje: 'Demasiados intentos.', bloqueado: true, hasta: null })
  })
  it('pin_requerido refresca pero no trae mensaje (la ventana abre normal)', async () => {
    const alError = vi.fn()
    await arrancarPin(async () => pinRequeridoDe('Ingresá el PIN del Dueño.'), true, async () => undefined, alError)
    expect(alError).not.toHaveBeenCalled()
  })
})

describe('pinRequeridoDe y esPinRequerido', () => {
  it('marca el resultado con requerido y conserva el mensaje del backend', () => {
    const r = pinRequeridoDe('Ingresá el PIN del Dueño para confirmar el cobro a mano.')
    expect(r).toEqual({ errorPin: 'Ingresá el PIN del Dueño para confirmar el cobro a mano.', requerido: true })
    expect(esPinRequerido(r)).toBe(true)
  })
  it('un PIN incorrecto o un listo no son pin_requerido', () => {
    expect(esPinRequerido({ errorPin: 'PIN incorrecto.' })).toBe(false)
    expect(esPinRequerido({ listo: true })).toBe(false)
  })
})

describe('línea única de la caja (dibujos PinDuenoCajero y PinDuenoCobroManual)', () => {
  it('textos fijos', () => {
    expect(LINEA_PIN).toEqual({
      ajuste: 'Descuento al ticket',
      cajon: 'Abrir el cajón',
      sena: 'Devolver la seña',
      envase: 'Devolver el envase',
      transferenciaDeOtro: 'La transferencia puede ser de otro pago',
    })
  })
  it('cobro a mano con el importe del dibujo ($1.250,50) y sin decimales cuando son pesos justos', () => {
    expect(lineaPinCobroManual(125_050)).toBe('Cobro a mano de $1.250,50')
    expect(lineaPinCobroManual(4_500_00)).toBe('Cobro a mano de $4.500')
  })
})

describe('hastaDelBloqueo (429 con o sin Retry-After)', () => {
  const AHORA = Date.UTC(2026, 11, 17, 15, 0, 0)
  it('con Retry-After: ahora + segundos', () => {
    expect(hastaDelBloqueo(300, null, AHORA)).toEqual(new Date(AHORA + 300_000))
  })
  it('sin Retry-After: el respaldo guardado si todavía no pasó', () => {
    const futuro = new Date(AHORA + 60_000)
    expect(hastaDelBloqueo(undefined, futuro, AHORA)).toBe(futuro)
  })
  it('sin Retry-After y respaldo vencido o ausente: null', () => {
    expect(hastaDelBloqueo(undefined, new Date(AHORA - 1), AHORA)).toBeNull()
    expect(hastaDelBloqueo(undefined, null, AHORA)).toBeNull()
  })
})

describe('hastaTrasErrorPin (429 del PIN del Dueño que llega por el pedido del modal, T-PC4-02)', () => {
  const AHORA_ = Date.UTC(2026, 11, 17, 15, 0, 0)
  it('sin `hasta` usa el respaldo guardado por la API (ahora + Retry-After)', () => {
    const respaldo = new Date(AHORA_ + 300_000)
    expect(hastaTrasErrorPin(true, null, respaldo, AHORA_)).toBe(respaldo)
  })
  it('con `hasta` lo respeta; sin bloqueo o sin respaldo vigente, null', () => {
    const d = new Date(AHORA_ + 1000)
    expect(hastaTrasErrorPin(true, d, null, AHORA_)).toBe(d)
    expect(hastaTrasErrorPin(false, null, d, AHORA_)).toBeNull()
    expect(hastaTrasErrorPin(true, null, new Date(AHORA_ - 1), AHORA_)).toBeNull()
  })
})
