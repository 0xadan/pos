// T-AND1-02 tanda 5 (RF-21, RF-23, riesgo R3): el cobro de una deuda que espera (QR o transferencia).
import { describe, expect, it } from 'vitest'
import { ErrorApi } from '../../lib/api'
import { CLAVE_ESPERA_DEUDA, crearDeuda } from './deuda.svelte'

const corte = () => new ErrorApi('sin_conexion', 'Sin conexión con el local.', 0)
const noEsta = () => new ErrorApi('pago_no_encontrado', 'No encontramos ese pago.', 404)
const CUENTAS = [{ id: 2, nombre: 'MP', admite_transferencia: true, busca_transferencia: true }]
const espera = (estado = 'EsperandoPago', id = 9) => ({
  id,
  estado,
  cuenta_cobro_id: 2,
  monto_centavos: 500,
  desde: '2026-12-29T10:00:00Z',
  vence_en: '2026-12-29T10:05:00Z',
  buscando: true,
  candidatas: [],
})

function armar(responder: (ruta: string) => unknown) {
  const envios: { ruta: string; cuerpo?: Record<string, unknown> }[] = []
  const datos = new Map<string, string>()
  let n = 0
  const pedir = async <T>(metodo: string, ruta: string, cuerpo?: unknown): Promise<T> => {
    if (ruta === '/api/celular/cuentas-cobro') return CUENTAS as T
    envios.push({ ruta: `${metodo} ${ruta}`, cuerpo: cuerpo as Record<string, unknown> })
    const r = responder(`${metodo} ${ruta}`)
    if (r instanceof Error) throw r
    return r as T
  }
  const deuda = crearDeuda({
    api: { pedir },
    almacen: { getItem: (k) => datos.get(k) ?? null, setItem: (k, v) => void datos.set(k, v), removeItem: (k) => void datos.delete(k) },
    nuevaClave: () => `clave-${++n}`,
  })
  const cobrar = async () => {
    await deuda.entrar(3)
    deuda.salir()
    return deuda.cobrar({ clienteId: 3, montoCentavos: 500, medio: 'TRANSFERENCIA', cuentaId: 2 })
  }
  return { deuda, envios, datos, cobrar, posts: () => envios.filter((e) => e.ruta.startsWith('POST')) }
}

describe('cobro de deuda en espera', () => {
  it('guarda la clave antes de mandar; tras un corte, sin nada abierto, no reenvía y repite la misma clave', async () => {
    let guardado: string | undefined
    let caido = true
    const a = armar((ruta) => {
      if (ruta.startsWith('POST')) {
        guardado = a.datos.get(CLAVE_ESPERA_DEUDA)
        return caido ? corte() : { espera: espera() }
      }
      if (ruta.includes('pagos-cuenta')) return noEsta()
      return { espera: null }
    })
    await a.cobrar()
    expect(guardado).toContain('clave-1')
    expect(a.deuda.fase).toBe('no_quedo')
    expect(a.posts()).toHaveLength(1)
    caido = false
    a.deuda.seguir()
    await a.deuda.cobrar({ clienteId: 3, montoCentavos: 500, medio: 'TRANSFERENCIA', cuentaId: 2 })
    expect(a.deuda.fase).toBe('espera')
    expect(a.posts().map((e) => e.cuerpo!.clave_solicitud)).toEqual(['clave-1', 'clave-1'])
  })

  it('sin saber, no sale otro cobro', async () => {
    const a = armar(() => corte())
    await a.cobrar()
    expect(a.deuda.fase).toBe('corte')
    expect(await a.deuda.cobrar({ clienteId: 3, montoCentavos: 900, medio: 'EFECTIVO' })).toBeNull()
    expect(a.posts()).toHaveLength(1)
    a.deuda.reiniciar()
    expect(a.deuda.pendiente()).toBe(3)
  })

  it('el pago que ya entró se muestra con lo que dice el servidor', async () => {
    const a = armar((ruta) => {
      if (ruta.startsWith('POST')) return corte()
      if (ruta.includes('pagos-cuenta')) return { pago_id: 7, cliente_id: 3, monto_centavos: 500, queda_debiendo_centavos: 100 }
      return corte()
    })
    await a.cobrar()
    expect(a.deuda.fase).toBe('hecha')
    expect(a.deuda.hecha).toMatchObject({ pagoId: 7, quedaDebiendoCentavos: 100 })
    expect(a.deuda.pendiente()).toBeNull()
  })

  it('un cobro ajeno en espera muestra el mensaje y no queda nada para cancelar', async () => {
    const a = armar(() => new ErrorApi('cobro_en_curso', 'Ya hay un cobro esperando a este cliente.', 409))
    await a.cobrar()
    expect(a.deuda.fase).toBe('libre')
    expect(a.deuda.error).toBe('Ya hay un cobro esperando a este cliente.')
    expect(a.deuda.pendiente()).toBeNull()
  })

  it('no carga a mano mientras la espera siga abierta', async () => {
    const a = armar((ruta) => {
      if (ruta.includes('pagos-cuenta')) return noEsta()
      if (ruta.endsWith('/cancelar')) return corte()
      return { espera: espera() }
    })
    await a.cobrar()
    a.deuda.abrirAMano(2)
    expect(await a.deuda.cargarAMano()).toMatchObject({ ok: false, codigo: 'sigue_esperando' })
    expect(a.envios.some((e) => e.ruta === 'POST /api/clientes/3/pagos')).toBe(false)
  })
})

describe('la clave no cambia al cambiar de medio', () => {
  const repetida = () => new ErrorApi('clave_repetida', 'Ese cobro ya se registró con otros datos.', 409)
  const PAGO = { pago_id: 7, cliente_id: 3, monto_centavos: 500, queda_debiendo_centavos: 100 }
  const HECHO = { pago: { id: 7 }, saldo_actual_centavos: 100 }
  const efectivo = { clienteId: 3, montoCentavos: 500, medio: 'EFECTIVO' } as const
  const transferencia = { clienteId: 3, montoCentavos: 500, medio: 'TRANSFERENCIA', cuentaId: 2 } as const
  const claves = (a: ReturnType<typeof armar>) => a.posts().map((e) => e.cuerpo!.clave_solicitud)

  /** `post` contesta cada POST en orden; `estado` es lo que dicen las consultas. */
  function con(post: unknown[], estado: { pago?: unknown; espera?: unknown } = {}) {
    const a = armar((ruta) => {
      if (ruta.startsWith('POST')) return post.shift() ?? corte()
      if (ruta.includes('pagos-cuenta')) return estado.pago ?? noEsta()
      if (ruta.includes('cobro-integrado')) return { cobro: null }
      return { espera: estado.espera ?? null }
    })
    return { ...a, estado }
  }

  async function noQuedo(a: ReturnType<typeof armar>, medio: typeof efectivo | typeof transferencia) {
    await a.deuda.entrar(3)
    a.deuda.salir()
    await a.deuda.cobrar(medio)
    expect(a.deuda.fase).toBe('no_quedo')
    a.deuda.seguir()
  }

  it('de efectivo a transferencia', async () => {
    const a = con([corte(), { espera: espera() }])
    await noQuedo(a, efectivo)
    await a.deuda.cobrar(transferencia)
    expect(claves(a)).toEqual(['clave-1', 'clave-1'])
  })

  it('de transferencia a efectivo, aun con otro importe', async () => {
    const a = con([corte(), HECHO])
    await noQuedo(a, transferencia)
    await a.deuda.cobrar({ ...efectivo, montoCentavos: 400 })
    expect(claves(a)).toEqual(['clave-1', 'clave-1'])
    expect(a.deuda.fase).toBe('hecha')
  })

  it.each([
    ['efectivo', efectivo, transferencia],
    ['transferencia', efectivo, efectivo],
    ['efectivo tras una espera', transferencia, efectivo],
    ['otra espera', transferencia, transferencia],
  ] as const)('el anterior llegó tarde (%s): se mira antes, no se manda y no se da por hecho el nuevo', async (_, primero, segundo) => {
    const a = con([corte()])
    await noQuedo(a, primero)
    a.estado.pago = PAGO
    await a.deuda.cobrar(segundo)
    expect(a.deuda.fase).toBe('libre')
    expect(a.deuda.error).toBe('El cobro anterior ya había entrado.')
    expect(a.deuda.hecha).toBeNull()
    expect(a.posts()).toHaveLength(1)
  })

  it.each([efectivo, transferencia])('sin poder comprobar el anterior, no se manda ($medio)', async (segundo) => {
    const a = con([corte()])
    await noQuedo(a, efectivo)
    a.estado.pago = corte()
    await a.deuda.cobrar(segundo)
    expect(a.deuda.error).toBe('No se pudo comprobar el cobro anterior. Probá de nuevo.')
    expect(a.posts()).toHaveLength(1)
  })

  it.each([efectivo, transferencia])('«pago_sin_anotar» muestra el mensaje del servidor ($medio)', async (medio) => {
    const mensaje = 'Hay un pago de este cliente sin anotar. Miralo en la PC.'
    const a = con([new ErrorApi('pago_sin_anotar', mensaje, 409)])
    await a.deuda.entrar(3)
    a.deuda.salir()
    await a.deuda.cobrar(medio)
    expect(a.deuda.error).toBe(mensaje)
    expect(a.deuda.fase).toBe('libre')
    expect(a.deuda.pendiente()).toBeNull()
  })

  it.each([
    ['efectivo', transferencia, efectivo],
    ['transferencia', efectivo, transferencia],
  ] as const)('clave usada sin pago y sin nada abierto (%s): no manda otra sola; el siguiente es otro cobro', async (_, primero, segundo) => {
    const a = con([corte(), repetida(), corte()])
    await noQuedo(a, primero)
    await a.deuda.cobrar(segundo)
    expect(a.deuda.fase).toBe('libre')
    expect(a.deuda.error).toBe('Ese cobro no se hizo. Probá de nuevo.')
    expect(claves(a)).toEqual(['clave-1', 'clave-1'])
    await a.deuda.cobrar(segundo)
    expect(claves(a)).toEqual(['clave-1', 'clave-1', 'clave-2'])
  })

  it('clave usada por un cobro que sigue esperando: se conserva', async () => {
    const a = con([corte(), repetida(), repetida()])
    await noQuedo(a, transferencia)
    a.estado.espera = espera()
    await a.deuda.cobrar(efectivo)
    expect(a.deuda.fase).toBe('libre')
    expect(a.deuda.error).toBe('Ya hay un cobro de este cliente esperando.')
    await a.deuda.cobrar(efectivo)
    expect(claves(a)).toEqual(['clave-1', 'clave-1', 'clave-1'])
  })

  it('un rechazo del reintento no cambia la clave: el primero puede llegar', async () => {
    const turno = new ErrorApi('sin_turno', 'Abrí el turno.', 409)
    const a = con([corte(), turno, HECHO])
    await noQuedo(a, efectivo)
    await a.deuda.cobrar(transferencia)
    expect(a.deuda.error).toBe('Abrí el turno.')
    await a.deuda.cobrar(efectivo)
    expect(claves(a)).toEqual(['clave-1', 'clave-1', 'clave-1'])
  })

  it('cancelado el cobro, el siguiente lleva otra clave', async () => {
    const a = con([corte(), { espera: espera() }, {}, HECHO])
    await noQuedo(a, efectivo)
    await a.deuda.cobrar(transferencia)
    await a.deuda.cancelarCobro()
    expect(a.deuda.fase).toBe('libre')
    await a.deuda.cobrar(efectivo)
    expect(a.posts().at(-1)!.cuerpo!.clave_solicitud).toBe('clave-2')
  })
})

// revisor-pruebas T5: con una candidata a la vista, «cargar a mano» contaría dos veces el mismo pago.
describe('cargar a mano con una transferencia a la vista', () => {
  it('no cancela la espera ni anota nada', async () => {
    const conCandidata = { ...espera(), candidatas: [{ id: 5, monto_centavos: 500, creado: '2026-12-29T10:01:00Z' }] }
    const a = armar((ruta) => {
      if (ruta.includes('pagos-cuenta')) return noEsta()
      return { espera: conCandidata }
    })
    await a.cobrar()
    expect(a.deuda.cobro?.candidatas).toHaveLength(1)
    a.deuda.abrirAMano(2)
    expect(await a.deuda.cargarAMano('1234')).toBeNull()
    expect(a.deuda.manual).toBeNull()
    expect(a.posts()).toHaveLength(1)
  })
})

describe('«Cargar a mano» al salir de la cuenta', () => {
  it('se cierra y no vuelve en otra', async () => {
    const a = armar(() => new ErrorApi('sin_conexion', 'x', 0))
    await a.deuda.entrar(3)
    a.deuda.abrirAMano(2)
    expect(a.deuda.manual).not.toBeNull()
    a.deuda.salir()
    expect(a.deuda.manual).toBeNull()
    await a.deuda.entrar(4)
    a.deuda.salir()
    expect(a.deuda.manual).toBeNull()
  })
})

// RN-03, RN-23, T-NUE-155: la misma pregunta que al cobrar una venta.
describe('¿es la misma transferencia?', () => {
  const repetida = (clave: string) =>
    new ErrorApi('transferencia_repetida', 'x', 409, { parecidas: [{ clave, numero_ticket: 6, creado: '2026-12-30T09:59:00.000Z', a_mano: true }] })
  const HECHO = { pago: { id: 31, monto_centavos: 500 }, cliente: { id: 3, saldo_centavos: 100 }, movimiento: { id: 1 }, saldo_actual_centavos: 100 }
  const preguntando = (d: ReturnType<typeof crearDeuda>) => expect.poll(() => d.repetida?.parecidas.map((p) => p.clave)).toBeDefined()
  const conCandidata = { ...espera(), candidatas: [{ id: 77, monto_centavos: 500, creado: '2026-12-30T10:00:00Z', e2e_fin: 'A' }] }

  /** Con la transferencia 77 a la vista. */
  async function aConfirmar(respuestas: unknown[]) {
    const a = armar((ruta) => {
      if (ruta.endsWith('/confirmar')) return respuestas.shift()
      if (ruta.includes('pagos-cuenta')) return noEsta()
      return { espera: conCandidata }
    })
    await a.cobrar()
    expect(a.deuda.fase).toBe('espera')
    return { ...a, confirmados: () => a.envios.filter((e) => e.ruta.endsWith('/confirmar')).map((e) => e.cuerpo) }
  }

  async function aMano(respuestas: unknown[]) {
    const a = armar((ruta) => {
      if (ruta === 'POST /api/clientes/3/pagos') return respuestas.shift()
      if (ruta.includes('pagos-cuenta')) return noEsta()
      if (ruta.endsWith('/cancelar')) return { espera: espera('Cancelado') }
      return { espera: a.posts().some((e) => e.ruta.endsWith('/cancelar')) ? espera('Cancelado') : espera() }
    })
    await a.cobrar()
    a.deuda.abrirAMano(2)
    return { ...a, pagos: () => a.posts().filter((e) => e.ruta.endsWith('/pagos')).map((e) => e.cuerpo!) }
  }

  it('a mano, «Es otra»: repite el pedido con el PIN y lo que se vio', async () => {
    const a = await aMano([repetida('pago-1'), HECHO])
    const r = a.deuda.cargarAMano('9876')
    await preguntando(a.deuda)
    expect(a.deuda.repetida).toMatchObject({ totalCentavos: 500, parecidas: [{ clave: 'pago-1', numeroTicket: 6 }] })
    a.deuda.responderRepetida(true)
    expect(await r).toEqual({ ok: true })
    expect(a.deuda.fase).toBe('hecha')
    expect(a.pagos()).toHaveLength(2)
    expect(a.pagos()[1]).toMatchObject({ monto_centavos: 500, medio: 'TRANSFERENCIA', pin: '9876', transferencias_vistas: ['pago-1'] })
    expect([...a.datos.values()].join()).not.toContain('9876')
  })

  it('a mano, «Es la misma»: no cobra y vuelve a «Cobrar»', async () => {
    const a = await aMano([repetida('pago-1')])
    const r = a.deuda.cargarAMano('9876')
    await preguntando(a.deuda)
    a.deuda.responderRepetida(false)
    expect(await r).toBeNull()
    expect(a.pagos()).toHaveLength(1)
    expect(a.deuda).toMatchObject({ fase: 'libre', manual: null, repetida: null, error: null, ocupado: false })
    expect(a.deuda.pendiente()).toBeNull()
  })

  it('en la espera: «Es la misma» la deja y «Es otra» confirma', async () => {
    const a = await aConfirmar([repetida('pago-1'), repetida('pago-1'), HECHO])
    let r = a.deuda.confirmar()
    await preguntando(a.deuda)
    a.deuda.responderRepetida(false)
    await r
    expect(a.deuda).toMatchObject({ fase: 'espera', error: null })
    r = a.deuda.confirmar()
    await preguntando(a.deuda)
    a.deuda.responderRepetida(true)
    await r
    expect(a.deuda.fase).toBe('hecha')
    expect(a.confirmados()).toEqual([{ pago_mp_id: 77 }, { pago_mp_id: 77 }, { pago_mp_id: 77, transferencias_vistas: ['pago-1'] }])
  })

  it('si puede ser de otro pago, pide el PIN del Dueño y confirma la misma', async () => {
    const a = await aConfirmar([repetida('pago-1'), new ErrorApi('pin_requerido', 'Falta', 409), new ErrorApi('pin_formato', 'PIN malo', 400), HECHO])
    const r = a.deuda.confirmar()
    await preguntando(a.deuda)
    a.deuda.responderRepetida(true)
    expect(await r).toMatchObject({ codigo: 'pin_requerido' })
    expect(a.deuda.confirmaConPin).toEqual({ pago: 77, vistas: ['pago-1'] })
    expect(await a.deuda.confirmar('0000')).toMatchObject({ ok: false, mensaje: 'PIN malo' })
    expect(await a.deuda.confirmar('9876')).toBeNull()
    expect(a.deuda).toMatchObject({ fase: 'hecha', confirmaConPin: null })
    expect(a.confirmados().at(-1)).toEqual({ pago_mp_id: 77, transferencias_vistas: ['pago-1'], pin: '9876' })
  })

  it('cambiar de persona contesta que es la misma', async () => {
    const a = await aConfirmar([repetida('pago-1')])
    const r = a.deuda.confirmar()
    await preguntando(a.deuda)
    a.deuda.reiniciar()
    await r
    expect(a.deuda.repetida).toBeNull()
    expect(a.confirmados()).toHaveLength(1)
  })

  it('al cambiar de persona, la respuesta no pinta la espera de la anterior', async () => {
    const a = await aConfirmar([repetida('pago-1')])
    await a.deuda.entrar(3)
    const r = a.deuda.confirmar()
    await preguntando(a.deuda)
    a.deuda.reiniciar()
    await r
    expect(a.deuda).toMatchObject({ fase: 'libre', cobro: null, ocupado: false })
  })

  it('salir con la pregunta abierta contesta que es la misma', async () => {
    const a = await aConfirmar([repetida('pago-1')])
    const r = a.deuda.confirmar()
    await preguntando(a.deuda)
    a.deuda.salir()
    await r
    expect(a.deuda).toMatchObject({ repetida: null, ocupado: false })
    expect(a.confirmados()).toHaveLength(1)
  })

  it('la hoja del PIN se cierra si después falla por otra cosa, o al cancelarla', async () => {
    const pide = () => new ErrorApi('pin_requerido', 'Falta', 409)
    const a = await aConfirmar([pide(), new ErrorApi('transferencia_usada', 'Esa transferencia ya se usó.', 409), pide()])
    await a.deuda.confirmar()
    expect(a.deuda.confirmaConPin).toEqual({ pago: 77, vistas: [] })
    expect(await a.deuda.confirmar('9876')).toBeNull()
    expect(a.deuda).toMatchObject({ confirmaConPin: null, error: 'Esa transferencia ya se usó.' })
    await a.deuda.confirmar()
    expect(a.deuda.confirmaConPin).not.toBeNull()
    a.deuda.cerrarPinConfirmar()
    expect(a.deuda.confirmaConPin).toBeNull()
    expect(a.confirmados()).toHaveLength(3)
  })
})
