// T-PC6-15 tanda 2 (RF-21, RN-22, CP-29, CP-47): flujo del cobro de cuenta sin pagos dobles.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../lib/api'
import type { PedidoCobroCC, ResultadoCobroCC } from '../lib/clientesApi'
import { PREFIJO_PENDIENTE, leerPendiente, type AlmacenPendiente, type PedidoGuardado } from '../lib/cobroCuentaPendiente'
import { MENSAJE_NO_GUARDADO } from '../lib/cobroCuentaPendiente'
import { AVISO_CAJA_NO_ACTUALIZADA, crearFlujoCobroCC, lineaPinReintentoCC } from './flujoCobroCC.svelte'
import type { PreguntaRepetida } from './transferenciaRepetida.svelte'
import type { PedidoPin, ResultadoPin } from './ventanaPin.svelte'

class Almacen implements AlmacenPendiente {
  datos = new Map<string, string>()
  getItem(k: string) { return this.datos.get(k) ?? null }
  setItem(k: string, v: string) { this.datos.set(k, v) }
  removeItem(k: string) { this.datos.delete(k) }
  get length() { return this.datos.size }
  key(i: number) { return [...this.datos.keys()][i] ?? null }
}

const PEDIDO: PedidoGuardado = {
  montoCentavos: 1_250_000, efectivoRecibidoCentavos: null, nota: null, medio: 'EFECTIVO', cuentaCobroId: null,
  marcaTarjeta: null, cuotas: null, lote: null, cupon: null, receptor: null,
}
const DIGITAL: PedidoGuardado = { ...PEDIDO, medio: 'TRANSFERENCIA', cuentaCobroId: 3 }

function resultado(ya = false): ResultadoCobroCC {
  return {
    yaRegistrado: ya, saldoAnteriorCentavos: 1_250_000, saldoActualCentavos: 0, efectivoRecibidoCentavos: 0,
    cliente: { id: 7, nombre: 'María', saldoCentavos: 0 },
    pago: { montoCentavos: 1_250_000, vueltoCentavos: 0, medio: 'EFECTIVO' },
  } as unknown as ResultadoCobroCC
}
const err = (codigo: string, estado: number) => new ErrorApi(codigo, 'mensaje ' + codigo, estado)

interface Armado { almacen: Almacen; llamadas: PedidoCobroCC[]; ventanas: PedidoPin[]; preguntas: PreguntaRepetida[]; cobrados: ResultadoCobroCC[]; enRed: boolean[] }
function armar(respuestas: Array<ResultadoCobroCC | Error>, opc: { cajero?: boolean; alCobrar?: () => void; pedirPin?: boolean; almacen?: AlmacenPendiente; preguntar?: (p: PreguntaRepetida) => Promise<boolean> } = {}) {
  const almacen = (opc.almacen as Almacen | undefined) ?? new Almacen()
  const a: Armado = { almacen, llamadas: [], ventanas: [], preguntas: [], cobrados: [], enRed: [] }
  const cola = [...respuestas]
  const flujo = crearFlujoCobroCC({
    almacen,
    registrarPago: async (_id, p) => {
      a.llamadas.push(p)
      a.enRed.push(flujo.enviandoRed)
      // El pendiente ya está guardado cuando sale el pedido.
      expect(leerPendiente(7, almacen)?.clave ?? 'sin-pendiente').toBe(p.claveSolicitud)
      const r = cola.shift()
      if (r === undefined) throw new Error('sin respuesta armada')
      if (r instanceof Error) throw r
      return r
    },
    alCobrar: (res) => {
      a.cobrados.push(res)
      opc.alCobrar?.()
    },
    pedirPin: (p) => {
      a.ventanas.push(p)
      return opc.pedirPin ?? true
    },
    preguntar: (p) => {
      a.preguntas.push(p)
      return opc.preguntar?.(p) ?? Promise.resolve(false)
    },
    exigePin: (m) => opc.cajero === true && m !== 'EFECTIVO',
  })
  return { flujo, ...a }
}

describe('cobrar: clave y pendiente antes de enviar', () => {
  it('guarda el pendiente antes del POST, manda su clave y al 201 lo borra y pasa a hecho', async () => {
    const t = armar([resultado()])
    await t.flujo.cobrar(7, PEDIDO, 'María', 'Efectivo')
    expect(t.llamadas).toHaveLength(1)
    expect(t.flujo.estado).toBe('registrado')
    expect(leerPendiente(7, t.almacen)).toBeNull()
    expect(t.flujo.resultado?.yaRegistrado).toBe(false)
    expect(t.cobrados).toHaveLength(1)
  })

  it('un 200 pasa a «ya registrado»', async () => {
    const t = armar([resultado(true)])
    await t.flujo.cobrar(7, PEDIDO, 'María', 'Efectivo')
    expect(t.flujo.estado).toBe('yaRegistrado')
  })

  it('doble toque en «Cobrar»: un solo POST', async () => {
    const t = armar([resultado()])
    await Promise.all([t.flujo.cobrar(7, PEDIDO, 'María', 'Efectivo'), t.flujo.cobrar(7, PEDIDO, 'María', 'Efectivo')])
    expect(t.llamadas).toHaveLength(1)
  })

  it('el pendiente no lleva PIN', async () => {
    // El corte deja guardado lo que salió con el PIN puesto.
    const t = armar([err('pin_requerido', 409), err('sin_conexion', 0)], { cajero: false })
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    await t.ventanas[0].enviar('1234')
    const crudo = t.almacen.getItem(PREFIJO_PENDIENTE + '7') ?? ''
    expect(crudo).toContain(t.llamadas[1].claveSolicitud)
    expect(crudo).not.toContain('pin')
    // La clave es al azar y puede traer esos cuatro números.
    expect(crudo!.replaceAll(t.llamadas[1].claveSolicitud, '')).not.toContain('1234')
  })

  it('si no se puede guardar, no envía y avisa', async () => {
    const roto: AlmacenPendiente = { getItem: () => null, setItem: () => { throw new Error('lleno') }, removeItem: () => {} }
    const t = armar([resultado()], { almacen: roto })
    await t.flujo.cobrar(7, PEDIDO, 'María', 'Efectivo')
    expect(t.llamadas).toHaveLength(0)
    expect(t.flujo.estado).toBe('formulario')
    expect(t.flujo.mensaje).toBe(MENSAJE_NO_GUARDADO)
  })
})

describe('incierto y reintento', () => {
  it('un corte deja el pendiente y «No sabemos»; Reintentar reenvía con la MISMA clave', async () => {
    const t = armar([err('sin_conexion', 0), resultado()])
    await t.flujo.cobrar(7, PEDIDO, 'María', 'Efectivo')
    expect(t.flujo.estado).toBe('incierto')
    expect(leerPendiente(7, t.almacen)).not.toBeNull()
    await t.flujo.reintentar()
    expect(t.llamadas).toHaveLength(2)
    expect(t.llamadas[1].claveSolicitud).toBe(t.llamadas[0].claveSolicitud)
    expect(t.llamadas[1]).toEqual(t.llamadas[0])
    expect(t.flujo.estado).toBe('registrado')
    expect(leerPendiente(7, t.almacen)).toBeNull()
  })

  it.each([['no_autenticado', 401], ['sin_permiso', 403], ['ruta_inexistente', 404], ['error_interno', 500], ['otro', 400]])(
    'un %s (%i) en el reintento NO borra el pendiente ni vuelve al formulario',
    async (codigo, estado) => {
      const t = armar([err('sin_conexion', 0), err(codigo, estado)])
      await t.flujo.cobrar(7, PEDIDO, 'María', 'Efectivo')
      await t.flujo.reintentar()
      expect(t.flujo.estado).toBe('incierto')
      expect(leerPendiente(7, t.almacen)).not.toBeNull()
    },
  )

  it('un 4xx de negocio en el reintento prueba que no se cobró: borra y vuelve al formulario', async () => {
    const t = armar([err('sin_conexion', 0), err('sin_deuda', 409)])
    await t.flujo.cobrar(7, PEDIDO, 'María', 'Efectivo')
    await t.flujo.reintentar()
    expect(t.flujo.estado).toBe('formulario')
    expect(leerPendiente(7, t.almacen)).toBeNull()
  })

  it('409 clave_repetida: «otros datos», sin reintentar; el pendiente se borra solo con «Ver cuenta»', async () => {
    const t = armar([err('sin_conexion', 0), err('clave_repetida', 409)])
    await t.flujo.cobrar(7, PEDIDO, 'María', 'Efectivo')
    await t.flujo.reintentar()
    expect(t.flujo.estado).toBe('otrosDatos')
    expect(leerPendiente(7, t.almacen)).not.toBeNull()
    await t.flujo.reintentar()
    expect(t.llamadas).toHaveLength(2)
    expect(t.flujo.verCuenta()).toBe(7)
    expect(leerPendiente(7, t.almacen)).toBeNull()
  })

  it('Reintentar con Cajero y medio digital pide el PIN con la línea del reintento; nunca se guarda', async () => {
    const t = armar([err('sin_conexion', 0), resultado()], { cajero: true })
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    expect(t.flujo.reintentaConPin).toBe(true)
    await t.flujo.reintentar()
    expect(t.llamadas).toHaveLength(1) // todavía no salió: espera el PIN
    expect(t.ventanas[0].linea).toBe(lineaPinReintentoCC(1_250_000))
    const r = await t.ventanas[0].enviar('4321')
    expect(r).toEqual({ listo: true })
    expect(t.llamadas[1].pin).toBe('4321')
    expect(t.llamadas[1].claveSolicitud).toBe(t.llamadas[0].claveSolicitud)
    expect(t.flujo.estado).toBe('registrado')
  })

  it('PIN malo en un reintento: la ventanita queda con el error y el cobro sigue «incierto», nunca el formulario', async () => {
    const t = armar([err('sin_conexion', 0), err('pin_incorrecto', 401)], { cajero: true })
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    await t.flujo.reintentar()
    const r = (await t.ventanas[0].enviar('0000')) as Exclude<ResultadoPin, { listo: true }>
    expect(r.errorPin).toBeTruthy()
    expect(t.flujo.estado).toBe('incierto')
    expect(leerPendiente(7, t.almacen)).not.toBeNull()
    t.ventanas[0].alCancelar?.()
    expect(t.flujo.estado).toBe('incierto')
  })

  it('un corte dentro del envío con PIN cierra la ventanita y queda «incierto» con el pendiente', async () => {
    const t = armar([err('sin_conexion', 0), err('sin_conexion', 0)], { cajero: true })
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    await t.flujo.reintentar()
    expect(await t.ventanas[0].enviar('1111')).toEqual({ listo: true })
    expect(t.flujo.estado).toBe('incierto')
    expect(leerPendiente(7, t.almacen)).not.toBeNull()
  })
})

describe('primer envío con PIN del Dueño (Cajero, medio manual)', () => {
  it('pin_requerido abre la ventanita; con el PIN se cobra', async () => {
    const t = armar([err('pin_requerido', 409), resultado()])
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    expect(t.flujo.estado).toBe('cobrando')
    expect(t.ventanas).toHaveLength(1)
    expect(await t.ventanas[0].enviar('1234')).toEqual({ listo: true })
    expect(t.llamadas[1].pin).toBe('1234')
    expect(t.flujo.estado).toBe('registrado')
  })

  it('mientras la ventanita del PIN espera, no hay llamada en curso (la caja le da el Enter al PIN)', async () => {
    const t = armar([err('pin_requerido', 409), err('pin_incorrecto', 403), resultado()])
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    expect(t.flujo.cobrando).toBe(true)
    expect(t.flujo.enviandoRed).toBe(false)
    await t.ventanas[0].enviar('0000')
    expect(t.flujo.enviandoRed).toBe(false) // volvió a la ventanita con el error
    await t.ventanas[0].enviar('1234')
    expect(t.flujo.estado).toBe('registrado')
    expect(t.flujo.enviandoRed).toBe(false)
  })

  it('un envío normal sí cuenta como llamada en curso', async () => {
    const t = armar([resultado()])
    const p = t.flujo.cobrar(7, PEDIDO, 'María', 'Efectivo')
    expect(t.flujo.enviandoRed).toBe(true)
    await p
  })

  it('si el cajero cancela la ventanita, se borra el pendiente y vuelve al formulario', async () => {
    const t = armar([err('pin_requerido', 409)])
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    t.ventanas[0].alCancelar?.()
    expect(t.flujo.estado).toBe('formulario')
    expect(leerPendiente(7, t.almacen)).toBeNull()
  })

  it('si ya hay otra ventanita abierta, no queda cobrando: formulario con el mensaje', async () => {
    const t = armar([err('pin_requerido', 409)], { pedirPin: false })
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    expect(t.flujo.estado).toBe('formulario')
    expect(t.flujo.mensaje).toBeTruthy()
    expect(leerPendiente(7, t.almacen)).toBeNull()
  })

  // SIM-20261228 G1 (RN-21, RF-77): sin el PIN no se cobró nada; si se corta ahí, nadie lo manda después.
  it('mientras espera el PIN no queda nada guardado: al recargar no se registra solo', async () => {
    const t = armar([err('pin_requerido', 409)])
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    expect(leerPendiente(7, t.almacen)).toBeNull()
    const recargada = armar([resultado()], { almacen: t.almacen })
    expect(recargada.flujo.primerClienteConPendiente()).toBeNull()
    expect(await recargada.flujo.revisar(7)).toBe(false)
    expect(recargada.llamadas).toHaveLength(0)
  })

  it('con un PIN malo tampoco queda guardado; el PIN bueno sale con la misma clave', async () => {
    const t = armar([err('pin_requerido', 409), err('pin_incorrecto', 403), resultado()])
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    await t.ventanas[0].enviar('0000')
    expect(leerPendiente(7, t.almacen)).toBeNull()
    await t.ventanas[0].enviar('1234')
    expect(new Set(t.llamadas.map((l) => l.claveSolicitud)).size).toBe(1)
    expect(t.flujo.estado).toBe('registrado')
  })

  it('un corte con el PIN puesto se recupera al recargar con la misma clave', async () => {
    const t = armar([err('pin_requerido', 409), err('sin_conexion', 0)])
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    await t.ventanas[0].enviar('1234')
    const recargada = armar([resultado(true)], { almacen: t.almacen })
    expect(await recargada.flujo.revisar(7)).toBe(true)
    expect(recargada.llamadas[0].claveSolicitud).toBe(t.llamadas[1].claveSolicitud)
    expect(recargada.flujo.estado).toBe('yaRegistrado')
  })

  it('si con el PIN puesto no se puede guardar, no se manda y lo dice en la ventanita', async () => {
    const t = armar([err('pin_requerido', 409)])
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    t.almacen.setItem = () => { throw new Error('lleno') }
    expect(await t.ventanas[0].enviar('1234')).toEqual({ errorPin: MENSAJE_NO_GUARDADO })
    expect(t.llamadas).toHaveLength(1)
  })

  it('un corte con el PIN puesto deja «incierto» con el pendiente', async () => {
    const t = armar([err('pin_requerido', 409), err('sin_conexion', 0)])
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    await t.ventanas[0].enviar('1234')
    expect(t.flujo.estado).toBe('incierto')
    expect(leerPendiente(7, t.almacen)).not.toBeNull()
  })

  it('un Reintentar sin PIN que el backend frena con pin_requerido abre la ventanita', async () => {
    const t = armar([err('sin_conexion', 0), err('pin_requerido', 409)])
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    await t.flujo.reintentar()
    expect(t.flujo.estado).toBe('incierto')
    expect(t.ventanas).toHaveLength(1)
  })
})

describe('rechazo en el primer envío', () => {
  it('borra el pendiente, vuelve al formulario con el mensaje y reusa la clave en el próximo cobro', async () => {
    const t = armar([err('falta_receptor', 409), resultado()])
    await t.flujo.cobrar(7, PEDIDO, 'María', 'Efectivo')
    expect(t.flujo.estado).toBe('formulario')
    expect(t.flujo.mensaje).toBe('mensaje falta_receptor')
    expect(leerPendiente(7, t.almacen)).toBeNull()
    await t.flujo.cobrar(7, PEDIDO, 'María', 'Efectivo')
    expect(t.llamadas[1].claveSolicitud).toBe(t.llamadas[0].claveSolicitud)
  })
})

describe('revisar un cobro anterior', () => {
  async function conPendienteDe(respuestas: Array<ResultadoCobroCC | Error>) {
    const primero = armar([err('sin_conexion', 0)])
    await primero.flujo.cobrar(7, PEDIDO, 'María', 'Efectivo')
    const otro = armar(respuestas, { almacen: primero.almacen })
    return { clave: primero.llamadas[0].claveSolicitud, ...otro }
  }

  it('reenvía solo lo guardado, con su clave, y un 200 lo da por hecho', async () => {
    const t = await conPendienteDe([resultado(true)])
    expect(t.flujo.hayPendiente(7)).toBe(true)
    expect(t.flujo.primerClienteConPendiente()).toBe(7)
    expect(await t.flujo.revisar(7)).toBe(true)
    expect(t.llamadas[0].claveSolicitud).toBe(t.clave)
    expect(t.flujo.estado).toBe('yaRegistrado')
    expect(leerPendiente(7, t.almacen)).toBeNull()
  })

  it('si vuelve a fallar, queda «incierto» con el pendiente', async () => {
    const t = await conPendienteDe([err('sin_conexion', 0)])
    await t.flujo.revisar(7)
    expect(t.flujo.estado).toBe('incierto')
    expect(leerPendiente(7, t.almacen)).not.toBeNull()
  })

  it('un 401 al revisar no borra nada', async () => {
    const t = await conPendienteDe([err('no_autenticado', 401)])
    await t.flujo.revisar(7)
    expect(t.flujo.estado).toBe('incierto')
    expect(leerPendiente(7, t.almacen)).not.toBeNull()
  })

  it.each([
    ['un 429', err('demasiados_intentos', 429)],
    ['pin_requerido', err('pin_requerido', 403)],
    ['pin_incorrecto', err('pin_incorrecto', 403)],
  ])('%s al revisar no borra el pendiente y queda «incierto»', async (_n, e) => {
    const t = await conPendienteDe([e])
    await t.flujo.revisar(7)
    expect(t.flujo.estado).toBe('incierto')
    expect(leerPendiente(7, t.almacen)).not.toBeNull()
  })

  it('«Cobrar» con un pendiente de otra clave lo revisa y no lo pisa ni manda otro cobro', async () => {
    const t = await conPendienteDe([resultado(true)])
    await t.flujo.cobrar(7, { ...PEDIDO, montoCentavos: 5_000 }, 'María', 'Efectivo')
    expect(t.llamadas).toHaveLength(1)
    expect(t.llamadas[0].claveSolicitud).toBe(t.clave)
    expect(t.llamadas[0].montoCentavos).toBe(PEDIDO.montoCentavos)
  })

  it('sin pendiente no hace nada; el de otros clientes no molesta a este', async () => {
    const t = await conPendienteDe([])
    expect(t.flujo.hayPendiente(8)).toBe(false)
    expect(await t.flujo.revisar(8)).toBe(false)
    expect(t.flujo.estado).toBe('formulario')
  })
})

describe('el cobro está hecho antes de avisar a la caja', () => {
  it('un error de alCobrar no cambia el resultado: queda hecho, con aviso, sin pendiente', async () => {
    const t = armar([resultado()], { alCobrar: () => { throw new Error('refresco roto') } })
    await t.flujo.cobrar(7, PEDIDO, 'María', 'Efectivo')
    expect(t.flujo.estado).toBe('registrado')
    expect(t.flujo.avisoCaja).toBe(AVISO_CAJA_NO_ACTUALIZADA)
    expect(leerPendiente(7, t.almacen)).toBeNull()
  })

  it('al llamar a la caja el pendiente ya no está y el estado ya es «hecho»', async () => {
    let visto: { estado: string; pendiente: boolean } | null = null
    const almacen = new Almacen()
    const f = crearFlujoCobroCC({
      almacen,
      registrarPago: async () => resultado(),
      alCobrar: () => { visto = { estado: f.estado, pendiente: leerPendiente(7, almacen) !== null } },
      pedirPin: vi.fn(() => true),
      preguntar: async () => false, exigePin: () => false,
    })
    await f.cobrar(7, PEDIDO, 'María', 'Efectivo')
    expect(visto).toEqual({ estado: 'registrado', pendiente: false })
  })
})

// T-DIS-12 (propuesta 0058): la ficha del cliente cobra con el mismo flujo que Alt+W y todos los medios.
describe('RF-21, ADR 0062: cobro desde la ficha con un medio digital (clave_solicitud y un solo cobro)', () => {
  it('doble toque en «Cobrar» con Transferencia: un solo POST, con clave y sin PIN en el pendiente', async () => {
    const t = armar([resultado()])
    await Promise.all([t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia'), t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')])
    expect(t.llamadas).toHaveLength(1)
    expect(t.llamadas[0].claveSolicitud).toMatch(/\S/)
    expect(t.llamadas[0].cuentaCobroId).toBe(3)
    expect(t.cobrados).toHaveLength(1)
  })

  it('Cajero: el PIN no cambia la clave (el segundo POST lleva la misma) y se cobra una sola vez', async () => {
    const t = armar([err('pin_requerido', 409), resultado()], { cajero: true })
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    await t.ventanas[0].enviar('1234')
    expect(t.llamadas).toHaveLength(2)
    expect(t.llamadas[1].claveSolicitud).toBe(t.llamadas[0].claveSolicitud)
    expect(t.cobrados).toHaveLength(1)
    expect(leerPendiente(7, t.almacen)).toBeNull()
  })

  it('corte con QR a mano: Reintentar manda el mismo pedido y la misma clave; nunca un cobro nuevo', async () => {
    const QR: PedidoGuardado = { ...PEDIDO, medio: 'QR', cuentaCobroId: 3 }
    const t = armar([err('sin_conexion', 0), resultado(true)])
    await t.flujo.cobrar(7, QR, 'María', 'QR · Caja')
    await t.flujo.reintentar()
    expect(t.llamadas).toHaveLength(2)
    expect(t.llamadas[1]).toEqual(t.llamadas[0])
    expect(t.flujo.estado).toBe('yaRegistrado')
  })
})

// RN-03, RN-12, T-NUE-155: hay otro cobro por transferencia igual; el servidor no cobró y pregunta.
describe('¿es la misma transferencia?', () => {
  const repetida = (...claves: string[]) =>
    new ErrorApi('transferencia_repetida', 'Ya hay un cobro por transferencia igual.', 409, {
      parecidas: claves.map((clave) => ({ clave, numero_ticket: 6, creado: '2026-12-30T09:59:00.000Z', a_mano: true })),
    })

  it('«Es otra»: repite el pedido con su clave y lo que se vio; mientras pregunta no queda nada guardado', async () => {
    let guardado: unknown = 'sin mirar'
    let enRed = true
    const t = armar([repetida('pago-1'), resultado()], {
      preguntar: async () => {
        guardado = leerPendiente(7, t.almacen)
        enRed = t.flujo.enviandoRed
        return true
      },
    })
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    expect(t.preguntas).toMatchObject([{ montoCentavos: 1_250_000, parecidas: [{ clave: 'pago-1', numeroTicket: 6, aMano: true }] }])
    expect(guardado).toBeNull()
    expect(enRed).toBe(false)
    expect(t.llamadas).toEqual([t.llamadas[0], { ...t.llamadas[0], transferenciasVistas: ['pago-1'] }])
    expect(t.flujo.estado).toBe('registrado')
  })

  it('«Es la misma»: no cobra, no deja nada guardado y vuelve al formulario sin error', async () => {
    const t = armar([repetida('pago-1'), resultado()])
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    expect(t.llamadas).toHaveLength(1)
    expect(t.flujo).toMatchObject({ estado: 'formulario', pendiente: null, mensaje: null })
    expect(leerPendiente(7, t.almacen)).toBeNull()
    // Lo visto no pasa al cobro siguiente.
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    expect(t.llamadas[1].transferenciasVistas).toBeUndefined()
  })

  it('si aparece otro, pregunta de nuevo y manda los dos', async () => {
    const t = armar([repetida('pago-1'), repetida('pago-2', 'pago-1'), resultado()], { preguntar: async () => true })
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    expect(t.preguntas).toHaveLength(2)
    expect(t.llamadas[2].transferenciasVistas).toEqual(['pago-2', 'pago-1'])
  })

  it('con un Cajero: primero la pregunta, después el PIN, y el PIN va con lo que se vio', async () => {
    const t = armar([repetida('pago-1'), err('pin_requerido', 409), resultado()], { cajero: true, preguntar: async () => true })
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    expect(t.ventanas).toHaveLength(1)
    expect(await t.ventanas[0].enviar('1234')).toEqual({ listo: true })
    expect(t.llamadas[2]).toMatchObject({ transferenciasVistas: ['pago-1'], pin: '1234', claveSolicitud: t.llamadas[0].claveSolicitud })
    expect(t.flujo.estado).toBe('registrado')
  })

  it('si aparece mientras se escribe el PIN: la ventanita se cierra y se pregunta', async () => {
    const t = armar([err('pin_requerido', 409), repetida('pago-1')], { cajero: true })
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    expect(await t.ventanas[0].enviar('1234')).toEqual({ listo: true })
    await vi.waitFor(() => expect(t.flujo.estado).toBe('formulario'))
    expect(t.preguntas).toHaveLength(1)
    expect(leerPendiente(7, t.almacen)).toBeNull()
  })

  it('tras un corte, el reintento también pregunta; un corte después de «es otra» conserva lo visto', async () => {
    const t = armar([err('sin_conexion', 0), repetida('pago-1'), err('sin_conexion', 0), resultado()], { preguntar: async () => true })
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    await t.flujo.reintentar()
    expect(t.flujo.estado).toBe('incierto')
    expect(leerPendiente(7, t.almacen)).not.toBeNull()
    expect(t.almacen.getItem(PREFIJO_PENDIENTE + '7')).not.toContain('pago-1')
    await t.flujo.reintentar()
    expect(t.llamadas[3]).toEqual({ ...t.llamadas[0], transferenciasVistas: ['pago-1'] })
    expect(t.flujo.estado).toBe('registrado')
  })

  it('tras un corte, «es la misma» suelta la clave: el próximo es otro cobro', async () => {
    const t = armar([err('sin_conexion', 0), repetida('pago-1'), resultado()])
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    await t.flujo.reintentar()
    expect(t.flujo.estado).toBe('formulario')
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    expect(t.llamadas[1].claveSolicitud).toBe(t.llamadas[0].claveSolicitud)
    expect(t.llamadas[2].claveSolicitud).not.toBe(t.llamadas[0].claveSolicitud)
  })

  it('la ventanita del PIN no espera la respuesta, y el reenvío vuelve a contar como llamada en curso', async () => {
    let contestar!: (otra: boolean) => void
    const t = armar([err('pin_requerido', 409), repetida('pago-1'), resultado()], {
      cajero: true, preguntar: () => new Promise((r) => (contestar = r)),
    })
    await t.flujo.cobrar(7, DIGITAL, 'María', 'Transferencia')
    expect(await t.ventanas[0].enviar('1234')).toEqual({ listo: true })
    expect(t.preguntas).toHaveLength(1)
    expect(t.flujo.enviandoRed).toBe(false)
    contestar(true)
    await vi.waitFor(() => expect(t.llamadas).toHaveLength(3))
    await vi.waitFor(() => expect(t.flujo.estado).toBe('registrado'))
    expect(t.enRed).toEqual([true, true, true])
  })
})
