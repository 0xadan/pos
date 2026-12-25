// RF-54, RN-16, CP-28 @PC-3 T-PC3-05 (ronda 1): contrato de «Cobrar igual» por cuenta/CUIT, códigos de error y aptitud.
import { describe, expect, it } from 'vitest'
import type { Api } from './api'
import { crearClienteAptitud } from './aptitudApi'
import { avisoRubroC, mensajeErrorFiscal } from './cobro'
import { crearClienteCobroQR } from './cobroQR'
import { crearClienteTicket } from './ticket'

function apiGrabadora(respuestas: Record<string, unknown> = {}) {
  const llamadas: Array<{ metodo: string; ruta: string; cuerpo: unknown }> = []
  const api: Api = {
    async pedir<T>(metodo: string, ruta: string, cuerpo?: unknown): Promise<T> {
      llamadas.push({ metodo, ruta, cuerpo })
      if (ruta in respuestas) {
        const r = respuestas[ruta]
        if (r instanceof Error) throw r
        return r as T
      }
      return {} as T
    },
  } as Api
  return { api, llamadas }
}

describe('mensajes de error fiscal', () => {
  it('cuenta y CUIT se distinguen', () => {
    expect(mensajeErrorFiscal('rubro_no_habilitado', 'x')).toMatch(/^Esa cuenta/)
    expect(mensajeErrorFiscal('rubro_no_habilitado_c', 'x')).toMatch(/CUIT/)
    expect(avisoRubroC('20111111112')).toMatch(/CUIT 20111111112/)
    expect(avisoRubroC('20111111112')).not.toMatch(/cuenta/)
  })
})

describe('cuerpo de POST /cobrar', () => {
  it('manda rubros_confirmados y rubros_confirmados_c, nunca confirmo_rubro', async () => {
    const { api, llamadas } = apiGrabadora({ '/api/caja/ticket/cobrar': { venta: null } })
    const cliente = crearClienteTicket(api)
    await cliente
      .cobrar?.({
        pagos: [{ medio: 'EFECTIVO', montoCentavos: 100, efectivoRecibidoCentavos: 100 }],
        rubrosConfirmados: [7],
        rubrosConfirmadosC: ['20111111112'],
      })
      .catch(() => undefined)
    const cuerpo = llamadas[0].cuerpo as Record<string, unknown>
    expect(cuerpo.rubros_confirmados).toEqual([7])
    expect(cuerpo.rubros_confirmados_c).toEqual(['20111111112'])
    expect('confirmo_rubro' in cuerpo).toBe(false)
  })
  it('sin confirmaciones no manda las claves', async () => {
    const { api, llamadas } = apiGrabadora({ '/api/caja/ticket/cobrar': { venta: null } })
    await crearClienteTicket(api)
      .cobrar?.({ pagos: [{ medio: 'EFECTIVO', montoCentavos: 100, efectivoRecibidoCentavos: 100 }] })
      .catch(() => undefined)
    const cuerpo = llamadas[0].cuerpo as Record<string, unknown>
    expect('rubros_confirmados' in cuerpo).toBe(false)
    expect('rubros_confirmados_c' in cuerpo).toBe(false)
  })
})

describe('cobro QR', () => {
  it('manda rubros_confirmados de la cuenta', async () => {
    const { api, llamadas } = apiGrabadora()
    await crearClienteCobroQR(api)
      .iniciar({ cuentaCobroId: 3, montoCentavos: 500, imprimir: null, rubrosConfirmados: [3] })
      .catch(() => undefined)
    const cuerpo = llamadas[0].cuerpo as Record<string, unknown>
    expect(cuerpo.rubros_confirmados).toEqual([3])
    expect('confirmo_rubro' in cuerpo).toBe(false)
  })
})

describe('aptitud', () => {
  const base = {
    tope_centavos: 1000,
    rubros_ticket: [1],
    cuentas: [{ id: 1, apta: true, faltantes: null }],
    condiciones: [],
    receptor_precargado: null,
    receptor_fijado: null,
  }
  it('pide aptitud y rubros en paralelo (ambas llamadas salen antes de resolver)', async () => {
    const orden: string[] = []
    const api = {
      pedir: async (_m: string, ruta: string) => {
        orden.push(`ini ${ruta}`)
        await Promise.resolve()
        orden.push(`fin ${ruta}`)
        return ruta === '/api/rubros' ? [{ id: 1, nombre: 'Almacén' }] : base
      },
    } as unknown as Api
    const a = await crearClienteAptitud(api).cargar()
    expect(orden.slice(0, 2).every((x) => x.startsWith('ini'))).toBe(true)
    expect(a.rubros).toEqual([{ id: 1, nombre: 'Almacén' }])
  })
  it('sin lista de rubros sigue con nombres vacíos', async () => {
    const { api } = apiGrabadora({ '/api/caja/ticket/aptitud-cobro': base, '/api/rubros': new Error('x') })
    expect((await crearClienteAptitud(api).cargar()).rubros).toEqual([])
  })
  it('trae las cuentas con el Point del ticket pasado a manual (I59)', async () => {
    const { api } = apiGrabadora({ '/api/caja/ticket/aptitud-cobro': { ...base, point_a_mano: [7] }, '/api/rubros': [] })
    expect((await crearClienteAptitud(api).cargar()).pointAMano).toEqual([7])
  })
  it('doc_tipo desconocido no se descarta en silencio: corta', async () => {
    const { api } = apiGrabadora({
      '/api/caja/ticket/aptitud-cobro': { ...base, receptor_fijado: { doc_tipo: 99, doc_nro: '1', condicion_iva: 5 } },
      '/api/rubros': [],
    })
    await expect(crearClienteAptitud(api).cargar()).rejects.toThrow(/doc_tipo/)
  })
})
