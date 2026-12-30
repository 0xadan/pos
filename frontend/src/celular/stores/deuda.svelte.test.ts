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
