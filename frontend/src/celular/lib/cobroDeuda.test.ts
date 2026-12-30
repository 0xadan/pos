// T-AND1-02 tanda 5, RF-21 RF-23, riesgo R3: un corte al cobrar una deuda en efectivo no la cobra dos veces.
//
// Contrato (frontend/src/celular/lib/cobroDeuda.ts):
//   crearCobroDeuda(op: { api: Pick<ApiCelular,'pedir'>; almacen: Pick<Storage,'getItem'|'setItem'|'removeItem'>; nuevaClave: () => string }): {
//     cobrar(d: { clienteId: number; montoCentavos: number; efectivoRecibidoCentavos?: number }): Promise<ResultadoDeuda>
//     comprobar(): Promise<ResultadoDeuda>   // GET /api/celular/pagos-cuenta/{clave}; nunca un POST
//     pendiente(): { clienteId: number; montoCentavos: number } | null
//   }
//   ResultadoDeuda = { paso: 'hecho'; pagoId: number; quedaDebiendoCentavos: number }
//                  | { paso: 'cobrar_de_nuevo' } | { paso: 'no_se_sabe' } | { paso: 'rechazado'; mensaje: string }
// cobrar() tras un corte termina en la misma consulta. Con un 404 «pago_no_encontrado» el siguiente cobrar() manda el
// POST con la misma clave.
import { describe, expect, it } from 'vitest'
import { ErrorApi } from '../../lib/api'
import { crearCobroDeuda } from './cobroDeuda'

interface Envio {
  metodo: string
  ruta: string
  cuerpo: Record<string, unknown> | undefined
}

const HECHO = { pago: { id: 7 }, cliente: { saldo_centavos: 2_840_000 }, saldo_actual_centavos: 2_840_000 }
const ENCONTRADO = { pago_id: 7, cliente_id: 3, monto_centavos: 2_000_000, queda_debiendo_centavos: 2_840_000 }
const noEncontrado = () => new ErrorApi('pago_no_encontrado', 'No encontramos ese pago.', 404)
const corte = () => new ErrorApi('sin_conexion', 'Sin conexión con el local.', 0)
const DEUDA = { clienteId: 3, montoCentavos: 2_000_000, efectivoRecibidoCentavos: 2_000_000 }

function armar(respuestas: Array<unknown>) {
  const envios: Envio[] = []
  const datos = new Map<string, string>()
  let n = 0
  const op = {
    api: {
      pedir: async <T>(metodo: string, ruta: string, cuerpo?: unknown): Promise<T> => {
        envios.push({ metodo, ruta, cuerpo: cuerpo as Record<string, unknown> | undefined })
        const r = respuestas.shift()
        if (r instanceof Error) throw r
        return r as T
      },
    },
    almacen: {
      getItem: (k: string) => datos.get(k) ?? null,
      setItem: (k: string, v: string) => void datos.set(k, v),
      removeItem: (k: string) => void datos.delete(k),
    },
    nuevaClave: () => `clave-${++n}`,
  }
  return { envios, datos, nuevo: () => crearCobroDeuda(op) }
}

describe('cobro de una deuda desde el celular', () => {
  it('pide un solo pago en efectivo y sin imprimir', async () => {
    const a = armar([HECHO])
    const c = a.nuevo()
    expect(await c.cobrar(DEUDA)).toEqual({ paso: 'hecho', pagoId: 7, quedaDebiendoCentavos: 2_840_000 })
    expect(a.envios).toHaveLength(1)
    expect(a.envios[0]!.ruta).toBe('/api/clientes/3/pagos')
    expect(a.envios[0]!.cuerpo).toMatchObject({ monto_centavos: 2_000_000, efectivo_recibido_centavos: 2_000_000, clave_solicitud: 'clave-1' })
    expect(a.envios[0]!.cuerpo!.imprimir ?? false).toBe(false)
    expect(c.pendiente()).toBeNull()
  })

  it('tras un corte consulta por la clave, sin volver a mandar el cobro', async () => {
    const a = armar([corte(), ENCONTRADO])
    const c = a.nuevo()
    expect(await c.cobrar(DEUDA)).toEqual({ paso: 'hecho', pagoId: 7, quedaDebiendoCentavos: 2_840_000 })
    expect(a.envios.map((e) => `${e.metodo} ${e.ruta}`)).toEqual(['POST /api/clientes/3/pagos', 'GET /api/celular/pagos-cuenta/clave-1'])
    expect(c.pendiente()).toBeNull()
  })

  it('sin señal o con un error dudoso no se sabe, también al reabrir la app; nunca reenvía', async () => {
    const dudosos = [corte(), new ErrorApi('error_interno', 'Algo falló.', 500), new ErrorApi('error_interno', 'No existe.', 404)]
    const a = armar([corte(), ...dudosos, ENCONTRADO])
    expect(await a.nuevo().cobrar(DEUDA)).toEqual({ paso: 'no_se_sabe' })
    const despues = a.nuevo()
    expect(despues.pendiente()).toMatchObject({ clienteId: 3, montoCentavos: 2_000_000 })
    expect(await despues.comprobar()).toEqual({ paso: 'no_se_sabe' })
    // «Cobrar» otra vez, hasta con otro importe, solo consulta.
    expect(await despues.cobrar({ ...DEUDA, montoCentavos: 500_000 })).toEqual({ paso: 'no_se_sabe' })
    expect(await despues.comprobar()).toMatchObject({ paso: 'hecho', pagoId: 7 })
    expect(a.envios.filter((e) => e.metodo === 'POST')).toHaveLength(1)
    expect(a.envios.slice(1).every((e) => e.metodo === 'GET' && e.ruta.endsWith('/clave-1'))).toBe(true)
    expect(despues.pendiente()).toBeNull()
  })

  it('si no quedó, deja cobrar de nuevo con la misma clave, también al reabrir la app', async () => {
    const a = armar([corte(), noEncontrado(), noEncontrado(), noEncontrado(), HECHO])
    const c = a.nuevo()
    expect(await c.cobrar(DEUDA)).toEqual({ paso: 'cobrar_de_nuevo' })
    const despues = a.nuevo()
    expect(await despues.comprobar()).toEqual({ paso: 'cobrar_de_nuevo' })
    expect(await despues.cobrar(DEUDA)).toMatchObject({ paso: 'hecho', pagoId: 7 })
    const posts = a.envios.filter((e) => e.metodo === 'POST')
    expect(posts.map((e) => e.cuerpo!.clave_solicitud)).toEqual(['clave-1', 'clave-1'])
    expect(despues.pendiente()).toBeNull()
  })

  it('el primero llegó tarde y el nuevo importe choca con su clave: se consulta, no se da por rechazado', async () => {
    const repetida = new ErrorApi('clave_repetida', 'Ese cobro ya se registró con otros datos.', 409)
    const a = armar([corte(), noEncontrado(), noEncontrado(), repetida, ENCONTRADO])
    const c = a.nuevo()
    await c.cobrar(DEUDA)
    expect(await c.cobrar({ ...DEUDA, montoCentavos: 500_000, efectivoRecibidoCentavos: 500_000 })).toEqual({ paso: 'anterior' })
    expect(a.envios.at(-1)).toMatchObject({ metodo: 'GET', ruta: '/api/celular/pagos-cuenta/clave-1' })
  })

  it('con una clave previa consulta antes de mandar; si el pago ya estaba, no da por hecho el nuevo', async () => {
    const a = armar([corte(), noEncontrado(), ENCONTRADO])
    const c = a.nuevo()
    await c.cobrar(DEUDA)
    expect(await c.cobrar(DEUDA)).toEqual({ paso: 'anterior' })
    expect(a.envios.map((e) => e.metodo)).toEqual(['POST', 'GET', 'GET'])
    expect(c.guardada(3)).toBeNull()
  })

  it('si no se puede saber, no se manda y la clave queda', async () => {
    const a = armar([corte(), noEncontrado(), corte()])
    const c = a.nuevo()
    await c.cobrar(DEUDA)
    expect(await c.cobrar(DEUDA)).toEqual({ paso: 'rechazado', mensaje: 'No se pudo comprobar el cobro anterior. Probá de nuevo.' })
    expect(a.envios.filter((e) => e.metodo === 'POST')).toHaveLength(1)
    expect(c.guardada(3)).toMatchObject({ clave: 'clave-1' })
  })

  it('cortado el reintento, un pago de otro importe es el anterior', async () => {
    const a = armar([corte(), noEncontrado(), noEncontrado(), corte(), ENCONTRADO])
    const c = a.nuevo()
    await c.cobrar(DEUDA)
    expect(await c.cobrar({ ...DEUDA, montoCentavos: 500_000 })).toEqual({ paso: 'anterior' })
  })

  it('un rechazo cierra la solicitud: el siguiente es otro cobro', async () => {
    const a = armar([new ErrorApi('sin_turno', 'Abrí el turno.', 409), HECHO])
    const c = a.nuevo()
    expect(await c.cobrar(DEUDA)).toEqual({ paso: 'rechazado', mensaje: 'Abrí el turno.' })
    expect(c.pendiente()).toBeNull()
    await c.cobrar(DEUDA)
    expect(a.envios.map((e) => e.cuerpo!.clave_solicitud)).toEqual(['clave-1', 'clave-2'])
  })
})
