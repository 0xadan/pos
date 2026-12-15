// T-DIS-01 Tanda 3 (F2/F5). RF-06 RF-40 RF-53 RN-04 RN-15 CP-29 CP-31 CP-34 @PC-1 @PC-2 @PC-3
// «Los tramos del modal de cobro (puros, derivados de ModalCobro.svelte en 863826e)».
// Caracteriza el comportamiento ACTUAL; los mensajes y selectores son los de
// e2e/caracterizacion-cobro-errores.spec.ts. Todo en centavos int64, sin float.
//
// CONTRATO de `src/lib/tramosCobro.ts` (las puras no llaman a `falla`: devuelven el error):
//
//   export interface TramoEd { id; medio: MedioPago; monto; recibido: string; cuentaId: number|null;
//     marca; cuotas; recargoPct; lote; cupon; ultimos4: string; forzarManual; cuentaManual: boolean }
//   export interface ErrorCobro { mensaje: string; selector: string | null }   // null = `falla` sin selector
//   export type Resultado<T> = { ok: true } & T | { ok: false; error: ErrorCobro }
//
//   nuevoTramo(id: number, medio: MedioPago, cuentaId?: number | null): TramoEd   // el id lo da el componente (proximoId++)
//   cuentaInicial(medio, tramos: TramoEd[], cuentasDelMedio: CuentaCobro[], aptitud: AptitudCobro | null,
//                 qrIntegrado: boolean, pointIntegrado: boolean): number | null
//   montoDe(t, enMixto: boolean, aCobrarCentavos: number): number | null   // !enMixto => aCobrar; si no parsearCentavos(t.monto)
//   recibidoDe(t): number | null
//   mensajeRecibidoInvalido(texto: string): string
//   pbDe(t): number | null
//   recargoDe(t, montoCentavos: number | null): number | null               // montoCentavos = montoDe(t, ...)
//   vueltoTextoDe(t, montoCentavos: number | null): string
//   parsearCuotas(raw: string): number | null
//   armarTramo(t, montoCentavos: number | null): { ok: true; tramo: TramoCobroInput } | { ok: false; error: ErrorCobro }
//   validarIntegrado(t, tramos: TramoEd[], aCobrarCentavos: number):
//       { ok: true; montoCentavos; cuentaCobroId: number; cuotas: number | null; recargoPb: number | null }   // cuotas/recargoPb solo en TARJETA
//     | { ok: false; error: ErrorCobro }
//   aPedidoPago(t: TramoCobroInput): TramoCobroPedido
//   recargoTotal(tramos: TramoEd[], aCobrarCentavos: number): number | null   // suma de recargos de TARJETA; null si alguno inválido
//   mediosParaSumar(tramos, parciales: PagoParcialCobro[], cuentasPorMedio: { TRANSFERENCIA: number; QR: number; TARJETA: number }): MedioPago[]
//   etiquetaSumar(m), testidSumar(m), etiquetaPrincipal(medioIntegrado: MedioPago | null)
//   rotuloCuentaTarjeta(cuentas, f: { qrIntegrado; pointIntegrado; manualPoint: boolean }): 'Terminal' | 'Cuenta que cobra'
import { describe, expect, it } from 'vitest'
import type { AptitudCobro, CuentaCobro, MedioPago, TramoCobroInput } from './cobro'
import { formatearPantalla } from './dinero'
import {
  aPedidoPago,
  armarTramo,
  cuentaInicial,
  etiquetaPrincipal,
  etiquetaSumar,
  rotuloCuentaTarjeta,
  mediosParaSumar,
  mensajeRecibidoInvalido,
  montoDe,
  nuevoTramo,
  parsearCuotas,
  pbDe,
  recargoDe,
  recargoTotal,
  recibidoDe,
  testidSumar,
  validarIntegrado,
  vueltoTextoDe,
  type TramoEd,
} from './tramosCobro'

function tramo(id: number, medio: MedioPago, cambios: Partial<TramoEd> = {}): TramoEd {
  return { ...nuevoTramo(id, medio), ...cambios }
}
const base = (id: number) => `[data-tramo="${id}"] `

describe('nuevoTramo', () => {
  it('arranca vacío, con 1 cuota, recargo 0 y sin cuenta manual', () => {
    expect(nuevoTramo(7, 'TARJETA', 3)).toStrictEqual({
      id: 7, medio: 'TARJETA', monto: '', recibido: '', cuentaId: 3, marca: '', cuotas: '1',
      recargoPct: '0', lote: '', cupon: '', ultimos4: '', forzarManual: false, cuentaManual: false,
    })
  })
  it('la cuenta por defecto es null', () => {
    expect(nuevoTramo(1, 'EFECTIVO').cuentaId).toBeNull()
  })
})

describe('montoDe / recibidoDe / pbDe', () => {
  it('un solo medio cobra todo lo que falta, sin mirar el campo', () => {
    expect(montoDe(tramo(1, 'EFECTIVO', { monto: '999' }), false, 150_000)).toBe(150_000)
  })
  it('en mixto parsea el campo en centavos; vacío o ilegible = null', () => {
    expect(montoDe(tramo(1, 'EFECTIVO', { monto: '500' }), true, 150_000)).toBe(50_000)
    expect(montoDe(tramo(1, 'EFECTIVO', { monto: '500,5' }), true, 150_000)).toBe(50_050)
    expect(montoDe(tramo(1, 'EFECTIVO', { monto: '' }), true, 150_000)).toBeNull()
    expect(montoDe(tramo(1, 'EFECTIVO', { monto: '1.000' }), true, 150_000)).toBeNull()
  })
  it('recibido: vacío (o espacios) = null; si no, centavos', () => {
    expect(recibidoDe(tramo(1, 'EFECTIVO', { recibido: '  ' }))).toBeNull()
    expect(recibidoDe(tramo(1, 'EFECTIVO', { recibido: '2000' }))).toBe(200_000)
    expect(recibidoDe(tramo(1, 'EFECTIVO', { recibido: 'abc' }))).toBeNull()
  })
  it('pbDe: vacío = 0; 10,5 % = 1050 pb; negativo o más de 2 decimales = null', () => {
    expect(pbDe(tramo(1, 'TARJETA', { recargoPct: '' }))).toBe(0)
    expect(pbDe(tramo(1, 'TARJETA', { recargoPct: ' 10,5 ' }))).toBe(1050)
    expect(pbDe(tramo(1, 'TARJETA', { recargoPct: '-1' }))).toBeNull()
    expect(pbDe(tramo(1, 'TARJETA', { recargoPct: '1,234' }))).toBeNull()
  })
})

describe('mensajeRecibidoInvalido', () => {
  it('distingue vacío de ilegible', () => {
    expect(mensajeRecibidoInvalido('')).toBe('Ingresá el efectivo recibido.')
    expect(mensajeRecibidoInvalido('   ')).toBe('Ingresá el efectivo recibido.')
    expect(mensajeRecibidoInvalido('13.000')).toBe('No entendí el importe. Escribilo sin puntos: 13000 o 13000,50.')
  })
})

describe('vueltoTextoDe (CP-31: vuelto = recibido − monto)', () => {
  it('recibido vacío o ilegible = guion largo', () => {
    expect(vueltoTextoDe(tramo(1, 'EFECTIVO', { recibido: '' }), 150_000)).toBe('—')
    expect(vueltoTextoDe(tramo(1, 'EFECTIVO', { recibido: 'x' }), 150_000)).toBe('—')
  })
  it('monto null o 0 = guion largo', () => {
    expect(vueltoTextoDe(tramo(1, 'EFECTIVO', { recibido: '2000' }), null)).toBe('—')
    expect(vueltoTextoDe(tramo(1, 'EFECTIVO', { recibido: '2000' }), 0)).toBe('—')
  })
  it('recibido menor al monto = «Falta efectivo» (incluido recibido 0)', () => {
    expect(vueltoTextoDe(tramo(1, 'EFECTIVO', { recibido: '1499,99' }), 150_000)).toBe('Falta efectivo')
    expect(vueltoTextoDe(tramo(1, 'EFECTIVO', { recibido: '0' }), 150_000)).toBe('Falta efectivo')
  })
  it('recibido justo = vuelto 0; con 2000 sobre 1500 = 500', () => {
    expect(vueltoTextoDe(tramo(1, 'EFECTIVO', { recibido: '1500' }), 150_000)).toBe(formatearPantalla(0))
    expect(vueltoTextoDe(tramo(1, 'EFECTIVO', { recibido: '2000' }), 150_000)).toBe(formatearPantalla(50_000))
    expect(vueltoTextoDe(tramo(1, 'EFECTIVO', { recibido: '1500,01' }), 150_000)).toBe(formatearPantalla(1))
  })
})

describe('recargoDe (RN-04: pb, mitad lejos de cero)', () => {
  const t = (pct: string) => tramo(1, 'TARJETA', { recargoPct: pct })
  it('10,5 % de $1.000 = $105', () => {
    expect(recargoDe(t('10,5'), 100_000)).toBe(10_500)
  })
  it('recargo vacío o 0 % = 0', () => {
    expect(recargoDe(t(''), 100_000)).toBe(0)
    expect(recargoDe(t('0'), 100_000)).toBe(0)
  })
  it('X,5 sube: 5 % de 1010 = 50,5 -> 51; de 1050 = 52,5 -> 53; 0,5 % de 100 = 0,5 -> 1', () => {
    expect(recargoDe(t('5'), 1010)).toBe(51) // banker's daría 50
    expect(recargoDe(t('5'), 1050)).toBe(53)
    expect(recargoDe(t('0,5'), 100)).toBe(1)
  })
  it('menos de medio centavo baja: 0,5 % de 99 = 0,495 -> 0', () => {
    expect(recargoDe(t('0,5'), 99)).toBe(0)
  })
  // Los −X,5 no se alcanzan: base <= 0 devuelve null y el % negativo no se acepta (el redondeo de negativos vive en shared/dinero).
  it('base null, 0 o negativa = null', () => {
    expect(recargoDe(t('5'), null)).toBeNull()
    expect(recargoDe(t('5'), 0)).toBeNull()
    expect(recargoDe(t('5'), -1050)).toBeNull()
  })
  it('porcentaje inválido (negativo, 3 decimales) = null', () => {
    expect(recargoDe(t('-5'), 100_000)).toBeNull()
    expect(recargoDe(t('1,234'), 100_000)).toBeNull()
  })
  it('tope: 9999 % sobre $5.000.000 pasa el máximo de importe y da null (no tira)', () => {
    expect(recargoDe(t('9999'), 500_000_000)).toBeNull()
  })
})

describe('recargoTotal / tope', () => {
  it('suma solo los tramos de tarjeta; sin tarjeta = 0', () => {
    expect(recargoTotal([tramo(1, 'EFECTIVO')], 150_000)).toBe(0)
    expect(recargoTotal([tramo(1, 'TARJETA', { recargoPct: '10' })], 100_000)).toBe(10_000)
  })
  it('dos tarjetas: cada una sobre su monto', () => {
    const ts = [
      tramo(1, 'TARJETA', { monto: '600', recargoPct: '5' }), // 60000 -> 3000
      tramo(2, 'TARJETA', { monto: '400', recargoPct: '10,5' }), // 40000 -> 4200
    ]
    expect(recargoTotal(ts, 100_000)).toBe(7_200)
  })
  it('un tramo de tarjeta inválido hace null el total aunque otro sea válido', () => {
    const ts = [tramo(1, 'TARJETA', { monto: '600', recargoPct: '5' }), tramo(2, 'TARJETA', { monto: '400', recargoPct: '-1' })]
    expect(recargoTotal(ts, 100_000)).toBeNull()
  })
  it('tarjeta con monto vacío en mixto = null', () => {
    const ts = [tramo(1, 'TARJETA', { monto: '', recargoPct: '5' }), tramo(2, 'EFECTIVO', { monto: '400' })]
    expect(recargoTotal(ts, 100_000)).toBeNull()
  })
  it('el recargo que pasa el tope da null', () => {
    expect(recargoTotal([tramo(1, 'TARJETA', { recargoPct: '9999' })], 500_000_000)).toBeNull()
  })
})

describe('parsearCuotas', () => {
  it.each([
    ['1', 1], [' 12 ', 12], ['999', 999], ['01', 1],
    ['', null], ['0', null], ['1000', null], ['1,5', null], ['-1', null], ['2 3', null], ['abc', null],
    ['99999999999999999999', null],
  ])('%j -> %j', (raw, esperado) => {
    expect(parsearCuotas(raw)).toBe(esperado)
  })
})

describe('armarTramo: errores, mensaje y selector, en el orden del código', () => {
  const E = (mensaje: string, selector: string | null = null) => ({ ok: false, error: { mensaje, selector } })

  it('EFECTIVO: monto null o 0 = «monto en efectivo válido» sin selector', () => {
    expect(armarTramo(tramo(1, 'EFECTIVO'), null)).toStrictEqual(E('Ingresá un monto en efectivo válido.'))
    expect(armarTramo(tramo(1, 'EFECTIVO'), 0)).toStrictEqual(E('Ingresá un monto en efectivo válido.'))
  })
  it('EFECTIVO: el monto se avisa antes que el recibido', () => {
    expect(armarTramo(tramo(1, 'EFECTIVO', { recibido: '' }), null)).toStrictEqual(E('Ingresá un monto en efectivo válido.'))
  })
  it('EFECTIVO: recibido vacío, enfoca Recibido', () => {
    expect(armarTramo(tramo(1, 'EFECTIVO'), 150_000)).toStrictEqual(
      E('Ingresá el efectivo recibido.', `${base(1)}[data-campo="recibido"]`),
    )
  })
  it('EFECTIVO: recibido ilegible, mensaje de formato y mismo selector', () => {
    expect(armarTramo(tramo(2, 'EFECTIVO', { recibido: '13.000' }), 150_000)).toStrictEqual(
      E('No entendí el importe. Escribilo sin puntos: 13000 o 13000,50.', `${base(2)}[data-campo="recibido"]`),
    )
  })
  it('EFECTIVO: recibido que no cubre (1000 sobre 1500)', () => {
    expect(armarTramo(tramo(1, 'EFECTIVO', { recibido: '1000' }), 150_000)).toStrictEqual(
      E('El efectivo recibido tiene que cubrir el monto en efectivo.', `${base(1)}[data-campo="recibido"]`),
    )
  })
  it('EFECTIVO: justo y con vuelto salen armados (el vuelto lo calcula otro)', () => {
    expect(armarTramo(tramo(1, 'EFECTIVO', { recibido: '1500' }), 150_000)).toStrictEqual({
      ok: true, tramo: { medio: 'EFECTIVO', montoCentavos: 150_000, efectivoRecibidoCentavos: 150_000 },
    })
    expect(armarTramo(tramo(1, 'EFECTIVO', { recibido: '2000' }), 150_000)).toStrictEqual({
      ok: true, tramo: { medio: 'EFECTIVO', montoCentavos: 150_000, efectivoRecibidoCentavos: 200_000 },
    })
  })
  it('FIADO: monto null/0 = «monto fiado válido»; ok devuelve solo medio y monto', () => {
    expect(armarTramo(tramo(1, 'FIADO'), null)).toStrictEqual(E('Ingresá un monto fiado válido.'))
    expect(armarTramo(tramo(1, 'FIADO'), 0)).toStrictEqual(E('Ingresá un monto fiado válido.'))
    expect(armarTramo(tramo(1, 'FIADO'), 150_000)).toStrictEqual({ ok: true, tramo: { medio: 'FIADO', montoCentavos: 150_000 } })
  })
  it.each([
    ['TRANSFERENCIA', 'transferencia'],
    ['QR', 'QR'],
  ] as const)('%s: monto antes que cuenta; cuenta enfoca Cuenta', (medio, nombre) => {
    expect(armarTramo(tramo(1, medio), null)).toStrictEqual(E(`Ingresá un monto de ${nombre} válido.`))
    expect(armarTramo(tramo(1, medio), 0)).toStrictEqual(E(`Ingresá un monto de ${nombre} válido.`))
    expect(armarTramo(tramo(3, medio), 150_000)).toStrictEqual(
      E(`Elegí una cuenta de cobro para ${nombre}.`, `${base(3)}[data-campo="cuenta"]`),
    )
    expect(armarTramo(tramo(3, medio, { cuentaId: 9 }), 150_000)).toStrictEqual({
      ok: true, tramo: { medio, montoCentavos: 150_000, cuentaCobroId: 9 },
    })
  })
  it('TARJETA: monto, cuenta, cuotas, recargo, en ese orden', () => {
    expect(armarTramo(tramo(1, 'TARJETA', { cuotas: '', recargoPct: '-1' }), null)).toStrictEqual(E('Ingresá un monto de tarjeta válido.'))
    expect(armarTramo(tramo(4, 'TARJETA', { cuotas: '', recargoPct: '-1' }), 150_000)).toStrictEqual(
      E('Elegí una cuenta de cobro para tarjeta.', `${base(4)}[data-campo="cuenta"]`),
    )
    expect(armarTramo(tramo(1, 'TARJETA', { cuentaId: 2, cuotas: '', recargoPct: '-1' }), 150_000)).toStrictEqual(
      E('Indicá la cantidad de cuotas (1 o más).'),
    )
    expect(armarTramo(tramo(1, 'TARJETA', { cuentaId: 2, recargoPct: '-1' }), 150_000)).toStrictEqual(
      E('Ingresá un porcentaje de recargo válido (0 o más).'),
    )
  })
  it('TARJETA ok: últimos 4 vacío = null; con espacios se recorta; marca, lote y cupón tal cual', () => {
    const t = tramo(1, 'TARJETA', { cuentaId: 2, marca: 'Visa', cuotas: ' 3 ', recargoPct: '10,5', lote: '12', cupon: '345' })
    expect(armarTramo(t, 100_000)).toStrictEqual({
      ok: true,
      tramo: { medio: 'TARJETA', montoCentavos: 100_000, cuentaCobroId: 2, marcaTarjeta: 'Visa', cuotas: 3, recargoPb: 1050, lote: '12', cupon: '345', ultimos4: null },
    })
    const r = armarTramo({ ...t, ultimos4: ' 1234 ' }, 100_000)
    expect(r.ok && r.tramo.ultimos4).toBe('1234')
  })
})

describe('validarIntegrado (Mercado Pago / Point)', () => {
  const E = (mensaje: string, selector: string | null = null) => ({ ok: false, error: { mensaje, selector } })

  it('un solo tramo QR: pide el restante entero con su cuenta', () => {
    const t = tramo(1, 'QR', { cuentaId: 5 })
    expect(validarIntegrado(t, [t], 150_000)).toStrictEqual({ ok: true, montoCentavos: 150_000, cuentaCobroId: 5, cuotas: null, recargoPb: null })
  })
  it('un solo tramo sin cuenta: «en cada pago» y enfoca la cuenta de ESE tramo', () => {
    const t = tramo(1, 'QR')
    expect(validarIntegrado(t, [t], 150_000)).toStrictEqual(E('Elegí una cuenta de cobro en cada pago.', '[data-tramo="1"] [data-campo="cuenta"]'))
  })
  it('monto vacío en otro medio: enfoca el monto del tramo INTEGRADO (no el del tramo con el error)', () => {
    const point = tramo(1, 'TARJETA', { cuentaId: 5, monto: '' })
    const ef = tramo(2, 'EFECTIVO', { monto: '' })
    expect(validarIntegrado(point, [point, ef], 150_000)).toStrictEqual(E('Ingresá un monto válido en cada pago.', `${base(1)}[data-campo="monto"]`))
    // Con el integrado en segundo lugar, el selector sigue siendo el suyo.
    expect(validarIntegrado(point, [ef, point], 150_000)).toStrictEqual(E('Ingresá un monto válido en cada pago.', `${base(1)}[data-campo="monto"]`))
  })
  it('se valida tramo por tramo: monto y cuenta del primero antes que el monto del segundo', () => {
    const a = tramo(1, 'TARJETA', { monto: '500', cuentaId: null })
    const b = tramo(2, 'TRANSFERENCIA', { monto: '', cuentaId: 8 })
    expect(validarIntegrado(a, [a, b], 150_000)).toStrictEqual(E('Elegí una cuenta de cobro en cada pago.', '[data-tramo="1"] [data-campo="cuenta"]'))
  })
  it('cuenta faltante en la transferencia sumada (CP: 500 + 1000)', () => {
    const point = tramo(1, 'TARJETA', { monto: '500', cuentaId: 5 })
    const tr = tramo(2, 'TRANSFERENCIA', { monto: '1000' })
    expect(validarIntegrado(point, [point, tr], 150_000)).toStrictEqual(E('Elegí una cuenta de cobro en cada pago.', '[data-tramo="2"] [data-campo="cuenta"]'))
  })
  it('efectivo y fiado no necesitan cuenta', () => {
    const point = tramo(1, 'TARJETA', { monto: '500', cuentaId: 5 })
    const ef = tramo(2, 'EFECTIVO', { monto: '1000' })
    const r = validarIntegrado(point, [point, ef], 150_000)
    expect(r).toMatchObject({ ok: true, montoCentavos: 50_000, cuentaCobroId: 5 })
  })
  it('los montos tienen que sumar el restante (sin selector)', () => {
    const point = tramo(1, 'TARJETA', { monto: '500', cuentaId: 5 })
    const ef = tramo(2, 'EFECTIVO', { monto: '900' })
    expect(validarIntegrado(point, [point, ef], 150_000)).toStrictEqual(E(`Los pagos tienen que sumar ${formatearPantalla(150_000)}.`))
  })
  // Mutaciones sobrevivientes (T-DIS-01): `suma !== a` -> `<` y `m <= 0` -> `< 0`.
  it('multi-pago con suma MENOR al total: no arma el pedido y dice cuánto tiene que sumar', () => {
    const point = tramo(1, 'TARJETA', { monto: '500', cuentaId: 5 })
    const ef = tramo(2, 'EFECTIVO', { monto: '999,99' })
    expect(validarIntegrado(point, [point, ef], 150_000)).toStrictEqual(E(`Los pagos tienen que sumar ${formatearPantalla(150_000)}.`))
  })
  it('multi-pago con suma MAYOR al total: no arma el pedido y dice cuánto tiene que sumar', () => {
    const point = tramo(1, 'TARJETA', { monto: '500', cuentaId: 5 })
    const ef = tramo(2, 'EFECTIVO', { monto: '1000,01' })
    expect(validarIntegrado(point, [point, ef], 150_000)).toStrictEqual(E(`Los pagos tienen que sumar ${formatearPantalla(150_000)}.`))
  })
  it('multi-pago con un tramo en monto 0 (aunque el resto cubra el total): monto inválido', () => {
    const point = tramo(1, 'TARJETA', { monto: '1500', cuentaId: 5 })
    const ef = tramo(2, 'EFECTIVO', { monto: '0' })
    expect(validarIntegrado(point, [point, ef], 150_000)).toStrictEqual(E('Ingresá un monto válido en cada pago.', `${base(1)}[data-campo="monto"]`))
  })
  it('multi-pago con un tramo vacío (aunque el resto cubra el total): monto inválido', () => {
    const point = tramo(1, 'TARJETA', { monto: '1500', cuentaId: 5 })
    const ef = tramo(2, 'EFECTIVO', { monto: '' })
    expect(validarIntegrado(point, [point, ef], 150_000)).toStrictEqual(E('Ingresá un monto válido en cada pago.', `${base(1)}[data-campo="monto"]`))
  })
  it('Point: cuotas vacías enfoca Cuotas (a diferencia de armarTramo)', () => {
    const t = tramo(1, 'TARJETA', { cuentaId: 5, cuotas: '' })
    expect(validarIntegrado(t, [t], 150_000)).toStrictEqual(E('Indicá la cantidad de cuotas (1 o más).', `${base(1)}[data-campo="cuotas"]`))
  })
  it('Point: recargo negativo, sin selector', () => {
    const t = tramo(1, 'TARJETA', { cuentaId: 5, recargoPct: '-1' })
    expect(validarIntegrado(t, [t], 150_000)).toStrictEqual(E('Ingresá un porcentaje de recargo válido (0 o más).'))
  })
  it('Point: el recargo que pasa el tope, sin selector', () => {
    const t = tramo(1, 'TARJETA', { cuentaId: 5, recargoPct: '9999' })
    expect(validarIntegrado(t, [t], 500_000_000)).toStrictEqual(E('El total con recargo de tarjeta supera el tope permitido.'))
  })
  it('Point ok: cuotas y recargo en pb', () => {
    const t = tramo(1, 'TARJETA', { cuentaId: 5, cuotas: '3', recargoPct: '10,5' })
    expect(validarIntegrado(t, [t], 100_000)).toStrictEqual({ ok: true, montoCentavos: 100_000, cuentaCobroId: 5, cuotas: 3, recargoPb: 1050 })
  })
  it('QR no mira cuotas ni recargo aunque estén mal', () => {
    const t = tramo(1, 'QR', { cuentaId: 5, cuotas: '', recargoPct: '-1' })
    expect(validarIntegrado(t, [t], 150_000)).toMatchObject({ ok: true, cuotas: null, recargoPb: null })
  })
})

describe('aPedidoPago', () => {
  it('EFECTIVO: monto y recibido', () => {
    expect(aPedidoPago({ medio: 'EFECTIVO', montoCentavos: 150_000, efectivoRecibidoCentavos: 200_000, cuentaCobroId: 3 })).toStrictEqual({
      medio: 'EFECTIVO', montoCentavos: 150_000, efectivoRecibidoCentavos: 200_000,
    })
  })
  it('FIADO: solo medio y monto', () => {
    expect(aPedidoPago({ medio: 'FIADO', montoCentavos: 150_000, efectivoRecibidoCentavos: 1 })).toStrictEqual({ medio: 'FIADO', montoCentavos: 150_000 })
  })
  it.each(['TRANSFERENCIA', 'QR'] as const)('%s: monto y cuenta, sin campos de tarjeta', (medio) => {
    expect(aPedidoPago({ medio, montoCentavos: 150_000, cuentaCobroId: 4, marcaTarjeta: 'Visa', cuotas: 3 })).toStrictEqual({
      medio, montoCentavos: 150_000, cuentaCobroId: 4,
    })
  })
  it('TARJETA completa', () => {
    const t: TramoCobroInput = { medio: 'TARJETA', montoCentavos: 100_000, cuentaCobroId: 2, marcaTarjeta: 'Visa', ultimos4: '1234', cuotas: 3, recargoPb: 1050, lote: '12', cupon: '345' }
    expect(aPedidoPago(t)).toStrictEqual(t)
  })
  it('TARJETA: últimos 4 faltante = null y recargo faltante = 0', () => {
    expect(aPedidoPago({ medio: 'TARJETA', montoCentavos: 100_000, cuentaCobroId: 2, marcaTarjeta: 'Visa', cuotas: 1, lote: '', cupon: '' })).toEqual({
      medio: 'TARJETA', montoCentavos: 100_000, cuentaCobroId: 2, marcaTarjeta: 'Visa', ultimos4: null, cuotas: 1, recargoPb: 0, lote: '', cupon: '',
    })
  })
})

describe('mediosParaSumar y etiquetas', () => {
  const todas = { TRANSFERENCIA: 1, QR: 1, TARJETA: 1 }
  it('con Efectivo en el ticket no se ofrece otro efectivo; el resto sí, en el orden del código', () => {
    expect(mediosParaSumar([tramo(1, 'EFECTIVO')], [], todas)).toEqual(['TRANSFERENCIA', 'QR', 'TARJETA', 'FIADO'])
  })
  it('los digitales se repiten (otra cuenta); fiado y efectivo, una sola vez', () => {
    expect(mediosParaSumar([tramo(1, 'FIADO'), tramo(2, 'QR')], [], todas)).toEqual(['EFECTIVO', 'TRANSFERENCIA', 'QR', 'TARJETA'])
  })
  it('un medio digital sin cuentas habilitadas no se ofrece', () => {
    expect(mediosParaSumar([tramo(1, 'EFECTIVO')], [], { TRANSFERENCIA: 0, QR: 2, TARJETA: 0 })).toEqual(['QR', 'FIADO'])
  })
  it('máximo 5 tramos contando los parciales aprobados (los pasados a manual no cuentan)', () => {
    const cuatro = [1, 2, 3, 4].map((i) => tramo(i, 'QR'))
    expect(mediosParaSumar(cuatro, [], todas)).toEqual(['EFECTIVO', 'TRANSFERENCIA', 'QR', 'TARJETA', 'FIADO'])
    expect(mediosParaSumar(cuatro, [{ medio: 'QR', cuentaCobroId: 1, montoCentavos: 1 }], todas)).toEqual([])
    expect(mediosParaSumar(cuatro, [{ medio: 'QR', cuentaCobroId: 1, montoCentavos: 1, pasadoManual: true }], todas)).toHaveLength(5)
  })
  it('etiquetas y testid de sumar', () => {
    expect(etiquetaSumar('EFECTIVO')).toBe('Combinar con Efectivo')
    expect(etiquetaSumar('FIADO')).toBe('Combinar con Fiado')
    expect(etiquetaSumar('TRANSFERENCIA')).toBe('+ Transferencia')
    expect(etiquetaSumar('QR')).toBe('+ QR')
    expect(etiquetaSumar('TARJETA')).toBe('+ Tarjeta')
    expect(testidSumar('EFECTIVO')).toBe('sumar-medio-efectivo')
    expect(testidSumar('TRANSFERENCIA')).toBe('sumar-medio-transferencia')
    expect(testidSumar('QR')).toBe('sumar-medio-qr')
    expect(testidSumar('TARJETA')).toBe('sumar-medio-tarjeta')
    expect(testidSumar('FIADO')).toBe('sumar-medio-fiado')
  })
  it('etiqueta del botón principal', () => {
    expect(etiquetaPrincipal('QR')).toBe('Cobrar con QR')
    expect(etiquetaPrincipal('TRANSFERENCIA')).toBe('Esperar transferencia')
    expect(etiquetaPrincipal('TARJETA')).toBe('Cobrar con Point')
    expect(etiquetaPrincipal(null)).toBe('Confirmar')
    expect(etiquetaPrincipal('EFECTIVO')).toBe('Confirmar')
  })
})

describe('cuentaInicial', () => {
  const mp = (id: number, extra: Partial<CuentaCobro> = {}) =>
    ({ id, tipo: 'MP', tieneToken: true, admiteQr: true, mpExternalPosId: 'caja', admiteTarjeta: true, terminalId: 'T1', ...extra }) as unknown as CuentaCobro
  const manual = (id: number) => ({ id, tipo: 'MANUAL' }) as unknown as CuentaCobro
  const apt = (cuentas: AptitudCobro['cuentas'], cuitSugerido: string | null = null): AptitudCobro => ({
    topeCentavos: 0, rubrosTicket: [], cuentas, condiciones: [], receptorPrecargado: null, receptorFijado: null, rubros: [], cuitSugerido, topesMonotributo: [],
  })

  it('sin aptitud: la única cuenta libre', () => {
    expect(cuentaInicial('TRANSFERENCIA', [], [manual(4)], null, false, false)).toBe(4)
  })
  it('sin aptitud y varias libres: Transferencia queda sin elegir', () => {
    expect(cuentaInicial('TRANSFERENCIA', [], [manual(4), manual(5)], null, true, true)).toBeNull()
  })
  it('sin aptitud y varias libres: QR y Tarjeta eligen la integrada', () => {
    expect(cuentaInicial('QR', [], [manual(4), mp(5)], null, true, false)).toBe(5)
    expect(cuentaInicial('TARJETA', [], [manual(4), mp(5)], null, true, true)).toBe(5)
  })
  it('sin el flag de integración no hay integrada: queda sin elegir', () => {
    expect(cuentaInicial('QR', [], [manual(4), mp(5)], null, false, false)).toBeNull()
    expect(cuentaInicial('TARJETA', [], [manual(4), mp(5)], null, true, false)).toBeNull()
  })
  it('una cuenta ya usada por un tramo del mismo medio no se ofrece; la de otro medio no la saca', () => {
    const usado = [tramo(1, 'QR', { cuentaId: 4 })]
    expect(cuentaInicial('QR', usado, [manual(4), manual(5)], null, false, false)).toBe(5)
    const otro = [tramo(1, 'TARJETA', { cuentaId: 4 })]
    expect(cuentaInicial('QR', otro, [manual(4)], null, false, false)).toBe(4)
  })
  it('sin cuentas = null', () => {
    expect(cuentaInicial('QR', [], [], null, true, true)).toBeNull()
  })
  it('con aptitud: solo una cuenta apta (CP-28); nunca una no apta aunque sea la única', () => {
    const ap = apt([{ id: 4, apta: false, faltantes: [1] }, { id: 5, apta: true, faltantes: [] }])
    expect(cuentaInicial('TRANSFERENCIA', [], [manual(4), manual(5)], ap, false, false)).toBe(5)
    expect(cuentaInicial('TRANSFERENCIA', [], [manual(4)], ap, false, false)).toBeNull()
  })
  it('con aptitud: el CUIT sugerido primero; la integrada primero entre las aptas', () => {
    const ap = apt([{ id: 4, apta: true, faltantes: [], cuit: 'A' }, { id: 5, apta: true, faltantes: [], cuit: 'B' }], 'B')
    expect(cuentaInicial('TRANSFERENCIA', [], [manual(4), manual(5)], ap, false, false)).toBe(5)
    const ap2 = apt([{ id: 4, apta: true, faltantes: [] }, { id: 5, apta: true, faltantes: [] }])
    expect(cuentaInicial('QR', [], [manual(4), mp(5)], ap2, true, false)).toBe(5)
    expect(cuentaInicial('TRANSFERENCIA', [], [manual(4), manual(5)], ap2, false, false)).toBe(4)
  })
})

// T-DIS-05, relevamiento completo: «Terminal» solo si alguna cuenta de la lista cobra con Point;
// con cuentas Manual (o Point apagado) el rótulo es «Cuenta que cobra». RF-53, RF-77.
describe('rotuloCuentaTarjeta', () => {
  const point = { id: 1, tipo: 'MP', tieneToken: true, admiteTarjeta: true, terminalId: 'TERM-1' } as unknown as CuentaCobro
  const manual = { id: 2, tipo: 'MANUAL' } as unknown as CuentaCobro
  const prendido = { qrIntegrado: true, pointIntegrado: true, manualPoint: false }
  it('con una cuenta Point: «Terminal», aunque haya otra Manual', () => {
    expect(rotuloCuentaTarjeta([point, manual], prendido)).toBe('Terminal')
  })
  it('solo cuentas Manual: «Cuenta que cobra»', () => {
    expect(rotuloCuentaTarjeta([manual], prendido)).toBe('Cuenta que cobra')
  })
  it('Point apagado o pasado a Manual: «Cuenta que cobra»', () => {
    expect(rotuloCuentaTarjeta([point], { ...prendido, pointIntegrado: false })).toBe('Cuenta que cobra')
    expect(rotuloCuentaTarjeta([point], { ...prendido, qrIntegrado: false })).toBe('Cuenta que cobra')
    expect(rotuloCuentaTarjeta([point], { ...prendido, manualPoint: true })).toBe('Cuenta que cobra')
  })
})
