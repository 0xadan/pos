// T-PC6-15 tanda 1 (RF-21, RN-22, CP-29, CP-47): pendiente del cobro de cuenta y clasificación de errores.
import { describe, expect, it } from 'vitest'
import { ErrorApi } from './api'
import {
  borrarPendiente,
  claveNueva,
  clasificarError,
  clientesConPendiente,
  ErrorNoGuardado,
  guardarPendiente,
  leerPendiente,
  MENSAJE_NO_GUARDADO,
  pedidoDelPendiente,
  transicion,
  type AlmacenPendiente,
  type EstadoCobroCC,
  type EventoCobroCC,
  type PendienteCobroCC,
} from './cobroCuentaPendiente'

class Almacen implements AlmacenPendiente {
  datos = new Map<string, string>()
  getItem(k: string) { return this.datos.get(k) ?? null }
  setItem(k: string, v: string) { this.datos.set(k, v) }
  removeItem(k: string) { this.datos.delete(k) }
  get length() { return this.datos.size }
  key(i: number) { return [...this.datos.keys()][i] ?? null }
}

const pend = (extra: Partial<PendienteCobroCC> = {}): PendienteCobroCC => ({
  clave: 'abc-123', nombre: 'Marta', nombreMedio: 'Efectivo', creadoEn: '2026-12-18T12:00:00.000Z',
  pedido: { montoCentavos: 500_000, efectivoRecibidoCentavos: null, nota: null, medio: 'EFECTIVO', cuentaCobroId: null, marcaTarjeta: null, cuotas: null, lote: null, cupon: null, receptor: null },
  ...extra,
})
const err = (codigo: string, estado: number) => new ErrorApi(codigo, 'x', estado)

describe('claveNueva', () => {
  it('da claves distintas y válidas para el backend', () => {
    const a = claveNueva(), b = claveNueva()
    expect(a).not.toBe(b)
    expect(a).toMatch(/^[\x21-\x7e]{1,100}$/)
  })
})

describe('pendiente en el almacenamiento', () => {
  it('guarda, lee y borra por cliente, bajo la clave pos.cobro_cc_pendiente.<id>', () => {
    const a = new Almacen()
    guardarPendiente(7, pend(), a)
    expect(a.datos.has('pos.cobro_cc_pendiente.7')).toBe(true)
    expect(leerPendiente(7, a)).toEqual(pend())
    expect(leerPendiente(8, a)).toBeNull()
    borrarPendiente(7, a)
    expect(leerPendiente(7, a)).toBeNull()
  })
  it('sobrescribe con el pedido de cada envío', () => {
    const a = new Almacen()
    guardarPendiente(7, pend(), a)
    guardarPendiente(7, pend({ pedido: { ...pend().pedido, montoCentavos: 100 } }), a)
    expect(leerPendiente(7, a)?.pedido.montoCentavos).toBe(100)
  })
  it('nunca guarda un PIN, ni en el tipo ni en el JSON', () => {
    const a = new Almacen()
    const colado = { ...pend(), pin: '1234', pedido: { ...pend().pedido, pin: '1234' } } as unknown as PendienteCobroCC
    guardarPendiente(7, colado, a)
    expect(a.datos.get('pos.cobro_cc_pendiente.7')).not.toMatch(/pin|1234/)
    expect(JSON.stringify(pedidoDelPendiente(pend()))).not.toContain('pin')
    expect(pedidoDelPendiente(pend(), '4321').pin).toBe('4321')
  })
  it('un valor ilegible o inválido se ignora y se borra', () => {
    for (const malo of ['{no json', 'null', '[]', JSON.stringify({ clave: 'a b', pedido: {} }), JSON.stringify({ ...pend(), pin: '1' }), JSON.stringify({ ...pend(), creadoEn: 'ayer' })]) {
      const a = new Almacen()
      a.datos.set('pos.cobro_cc_pendiente.7', malo)
      expect(leerPendiente(7, a)).toBeNull()
      expect(a.datos.size).toBe(0)
    }
  })
  it('si setItem tira, error propio con el aviso (no se envía)', () => {
    const a = new Almacen()
    a.setItem = () => { throw new Error('cuota') }
    expect(() => guardarPendiente(7, pend(), a)).toThrow(ErrorNoGuardado)
    expect(() => guardarPendiente(7, pend(), null)).toThrow(MENSAJE_NO_GUARDADO)
    expect(clasificarError(new ErrorNoGuardado(), true)).toBe('no_guardado')
  })
  it('lista los clientes con pendiente legible', () => {
    const a = new Almacen()
    guardarPendiente(7, pend(), a)
    guardarPendiente(9, pend(), a)
    a.datos.set('otra.cosa', 'x')
    a.datos.set('pos.cobro_cc_pendiente.11', 'roto')
    expect(clientesConPendiente(a).sort()).toEqual([7, 9])
  })
  it('el pedido de tarjeta y receptor vuelve completo con la misma clave', () => {
    const p = pend({ pedido: { ...pend().pedido, medio: 'TARJETA', cuentaCobroId: 3, marcaTarjeta: 'Visa', cuotas: 3, lote: '1', cupon: '2', receptor: { docTipo: 96, docNro: '30123456', condicionIva: 5 } } })
    const a = new Almacen()
    guardarPendiente(7, p, a)
    const r = pedidoDelPendiente(leerPendiente(7, a)!)
    expect(r).toMatchObject({ claveSolicitud: 'abc-123', medio: 'TARJETA', cuentaCobroId: 3, marcaTarjeta: 'Visa', cuotas: 3, lote: '1', cupon: '2', receptor: { docNro: '30123456' } })
  })
})

describe('clasificarError', () => {
  it('incierto: sin conexión, timeout, 5xx, respuesta cortada, 2xx ilegible, no ErrorApi', () => {
    for (const primero of [true, false]) {
      for (const e of [err('sin_conexion', 0), err('error_interno', 500), err('error_interno', 503), err('error_interno', 201), err('error_interno', 200), new DOMException('t', 'TimeoutError'), new TypeError('x')]) {
        expect(clasificarError(e, primero)).toBe('incierto')
      }
    }
  })
  it('clave_repetida se reconoce por código y 409; otro 409 no lo es', () => {
    expect(clasificarError(err('clave_repetida', 409), false)).toBe('clave_repetida')
    expect(clasificarError(err('sin_turno', 409), true)).toBe('rechazo')
    expect(clasificarError(err('clave_repetida', 400), true)).toBe('incierto')
  })
  it('pin_requerido (409), pin_* y 429 son pin y nunca clave_repetida ni rechazo', () => {
    for (const e of [err('pin_requerido', 409), err('pin_incorrecto', 403), err('pin_bloqueado', 429), err('pin_formato', 400), err('otro', 429)]) {
      expect(clasificarError(e, true)).toBe('pin')
      expect(clasificarError(e, false)).toBe('pin')
    }
  })
  it('rechazo: 4xx de negocio de la lista blanca', () => {
    for (const c of ['datos_invalidos', 'falta_receptor', 'sin_deuda', 'abono_supera_deuda', 'cupon_repetido', 'monto_invalido']) {
      expect(clasificarError(err(c, 400), true)).toBe('rechazo')
      expect(clasificarError(err(c, 409), false)).toBe('rechazo')
    }
  })
  it('401, 403, 404 sin código de negocio, 400 desconocido, 405 siguen inciertos', () => {
    for (const e of [err('sin_sesion', 401), err('sin_permiso', 403), err('desconocido', 404), err('desconocido', 400), err('datos_invalidos', 401), err('datos_invalidos', 403)]) {
      expect(clasificarError(e, true)).toBe('incierto')
      expect(clasificarError(e, false)).toBe('incierto')
    }
  })
  it('una validación local (datos_invalidos, status 0) no es incierta en el primer envío', () => {
    expect(clasificarError(err('datos_invalidos', 0), true)).toBe('rechazo')
  })
  // F-051: al reintentar, la validación local corre antes de enviar y no prueba que el primer envío no haya cobrado.
  it('la misma validación local al reintentar sigue incierta: no vuelve al formulario ni habilita otro cobro', () => {
    const clase = clasificarError(err('datos_invalidos', 0), false)
    expect(clase).toBe('incierto')
    expect(transicion('revisando', 'incierto')).toBe('incierto')
  })
})

describe('transiciones de la pantalla', () => {
  const t = transicion
  it('camino feliz y segundo toque', () => {
    expect(t('formulario', 'cobrar')).toBe('cobrando')
    expect(t('cobrando', 'cobrar')).toBeNull()
    expect(t('cobrando', 'creado')).toBe('registrado')
    expect(t('cobrando', 'yaEstaba')).toBe('yaRegistrado')
  })
  it('incierto → reintentar → revisando; reabrir con pendiente va a revisando', () => {
    expect(t('cobrando', 'incierto')).toBe('incierto')
    expect(t('incierto', 'reintentar')).toBe('revisando')
    expect(t('formulario', 'abrirConPendiente')).toBe('revisando')
    expect(t('revisando', 'incierto')).toBe('incierto')
  })
  it('desde incierto/revisando nunca se vuelve al formulario por error de PIN o no guardado', () => {
    expect(t('revisando', 'pinCancelado')).toBe('incierto')
    expect(t('revisando', 'noGuardado')).toBe('incierto')
    expect(t('incierto', 'rechazo')).toBeNull()
    expect(t('cobrando', 'pinCancelado')).toBe('formulario')
    expect(t('cobrando', 'noGuardado')).toBe('formulario')
  })
  it('rechazo vuelve al formulario; clave repetida va a otrosDatos sin reintentar', () => {
    expect(t('cobrando', 'rechazo')).toBe('formulario')
    expect(t('revisando', 'rechazo')).toBe('formulario')
    expect(t('cobrando', 'repetida')).toBe('otrosDatos')
    expect(t('revisando', 'repetida')).toBe('otrosDatos')
    expect(t('otrosDatos', 'reintentar')).toBeNull()
  })
  it('los estados finales no cambian con ningún evento', () => {
    const eventos: EventoCobroCC[] = ['cobrar', 'abrirConPendiente', 'reintentar', 'creado', 'yaEstaba', 'repetida', 'incierto', 'rechazo', 'noGuardado', 'pinCancelado']
    for (const e of ['registrado', 'yaRegistrado', 'otrosDatos'] as EstadoCobroCC[]) for (const ev of eventos) expect(t(e, ev)).toBeNull()
  })
})
