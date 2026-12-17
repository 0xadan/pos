// RF-75 (avisos de salud), RF-58 (resumen diario por WhatsApp), CP-09, CP-19; @PC-4 HU-19.
// Cliente HTTP de salud (T-PC4-04, tanda 2): GET /api/salud/avisos y GET /api/caja/cierres/{id}/resumen-diario.
// Contrato en docs/tareas/T-PC4-04/02-plan.md. Sin red ni DOM: crearApi con fetch falso.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, MENSAJE_GENERICO, crearApi } from './api'
import { crearClienteSalud } from './saludApi'

interface Llamada {
  ruta: string
  metodo: string | undefined
}

function fetchFalso(...respuestas: Array<{ estado: number; cuerpo?: unknown } | Error>) {
  const llamadas: Llamada[] = []
  const f = vi.fn(async (ruta: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
    llamadas.push({ ruta: String(ruta), metodo: init?.method })
    const r = respuestas.shift()
    if (r === undefined) throw new Error('fetch falso sin respuestas')
    if (r instanceof Error) throw r
    return new Response(JSON.stringify(r.cuerpo), { status: r.estado, headers: { 'Content-Type': 'application/json' } })
  })
  return { cliente: crearClienteSalud(crearApi({ fetch: f as unknown as typeof fetch })), llamadas }
}

async function capturar(p: Promise<unknown>): Promise<ErrorApi> {
  try {
    await p
  } catch (e) {
    if (e instanceof ErrorApi) return e
    throw e
  }
  throw new Error('se esperaba un ErrorApi')
}

const GRAVE = { codigo: 'BACKUP_NO_CREADO', nivel: 'grave', texto: 'El último backup no se pudo crear.', datos: { turno_id: 3, estado: 'FALLIDO' } }
const ADVERTENCIA = { codigo: 'DISCO_CASI_LLENO', nivel: 'advertencia', texto: 'Queda poco espacio en el disco (7,5 % libre).', datos: {} }

const RESUMEN = {
  turno_id: 12,
  cierre: '2026-12-14T00:05:00.000Z',
  ventas_por_medio: [{ medio: 'EFECTIVO', monto_centavos: 12_000_000 }],
  diferencia_centavos: -30_000,
  topes: [{ cuit: '27300000024', razon_social: 'García Marta', porcentaje_pb: 8050 }, { cuit: '20300000011', razon_social: 'López Juan', porcentaje_pb: null }],
  backup: { estado: 'PENDIENTE', texto: 'Subida a Drive pendiente' },
  texto: 'Resumen del cierre Z del 13/12/2026 21:05\nDiferencia de caja: Faltan $300',
  url_whatsapp: 'https://wa.me/?text=Resumen%20del%20cierre',
}

describe('saludApi.avisos (RF-75, CP-19)', () => {
  it('pide GET /api/salud/avisos y mapea los avisos en el orden de la API', async () => {
    const { cliente, llamadas } = fetchFalso({ estado: 200, cuerpo: { avisos: [GRAVE, ADVERTENCIA] } })
    const r = await cliente.avisos()
    expect(llamadas).toEqual([{ ruta: '/api/salud/avisos', metodo: 'GET' }])
    expect(r.map((a) => a.codigo)).toEqual(['BACKUP_NO_CREADO', 'DISCO_CASI_LLENO'])
    expect(r[0]).toEqual({ codigo: 'BACKUP_NO_CREADO', nivel: 'grave', texto: 'El último backup no se pudo crear.', datos: { turno_id: 3, estado: 'FALLIDO' } })
  })

  it('sin avisos devuelve []', async () => {
    const { cliente } = fetchFalso({ estado: 200, cuerpo: { avisos: [] } })
    expect(await cliente.avisos()).toEqual([])
  })

  it('descarta los avisos con un nivel desconocido o mal formados', async () => {
    const { cliente } = fetchFalso({
      estado: 200,
      cuerpo: { avisos: [{ ...GRAVE, nivel: 'critico' }, ADVERTENCIA, { codigo: 'X', nivel: 'grave' }, 'basura'] },
    })
    expect((await cliente.avisos()).map((a) => a.codigo)).toEqual(['DISCO_CASI_LLENO'])
  })

  it('una respuesta sin la lista es un error genérico', async () => {
    const { cliente } = fetchFalso({ estado: 200, cuerpo: { otra: 1 } })
    const e = await capturar(cliente.avisos())
    expect(e.codigo).toBe('error_interno')
    expect(e.message).toBe(MENSAJE_GENERICO)
  })

  it('el error del backend llega tal cual', async () => {
    const { cliente } = fetchFalso({ estado: 500, cuerpo: { error: { codigo: 'interno', mensaje: 'No se pudieron revisar los avisos. Probá de nuevo.' } } })
    const e = await capturar(cliente.avisos())
    expect(e.estado).toBe(500)
    expect(e.message).toBe('No se pudieron revisar los avisos. Probá de nuevo.')
  })
})

describe('saludApi.resumenDiario (RF-58, CP-09)', () => {
  it('pide GET /api/caja/cierres/{id}/resumen-diario y mapea a camelCase', async () => {
    const { cliente, llamadas } = fetchFalso({ estado: 200, cuerpo: RESUMEN })
    const r = await cliente.resumenDiario(12)
    expect(llamadas).toEqual([{ ruta: '/api/caja/cierres/12/resumen-diario', metodo: 'GET' }])
    expect(r.turnoId).toBe(12)
    expect(r.cierre).toBe('2026-12-14T00:05:00.000Z')
    expect(r.diferenciaCentavos).toBe(-30_000)
    expect(r.ventasPorMedio).toEqual([{ medio: 'EFECTIVO', montoCentavos: 12_000_000 }])
    expect(r.topes).toEqual([
      { cuit: '27300000024', razonSocial: 'García Marta', porcentajePb: 8050 },
      { cuit: '20300000011', razonSocial: 'López Juan', porcentajePb: null },
    ])
    expect(r.backup).toEqual({ estado: 'PENDIENTE', texto: 'Subida a Drive pendiente' })
    expect(r.texto).toBe(RESUMEN.texto)
    expect(r.urlWhatsapp).toBe(RESUMEN.url_whatsapp)
  })

  it('un id inválido no pide nada', async () => {
    const { cliente, llamadas } = fetchFalso()
    for (const id of [0, -1, 1.5, Number.NaN]) {
      const e = await capturar(cliente.resumenDiario(id))
      expect(e.estado).toBe(0)
      expect(e.message).toBe('Ese cierre no es válido.')
    }
    expect(llamadas).toEqual([])
  })

  it('404 no_existe y 400 id_invalido pasan el mensaje del backend', async () => {
    for (const [estado, codigo, mensaje] of [
      [404, 'no_existe', 'Ese cierre no existe.'],
      [400, 'id_invalido', 'Ese cierre no es válido.'],
    ] as const) {
      const { cliente } = fetchFalso({ estado, cuerpo: { error: { codigo, mensaje } } })
      const e = await capturar(cliente.resumenDiario(12))
      expect(e.estado).toBe(estado)
      expect(e.codigo).toBe(codigo)
      expect(e.message).toBe(mensaje)
    }
  })

  it('sin texto o con un importe que no es entero, error genérico', async () => {
    for (const cuerpo of [{ ...RESUMEN, texto: '' }, { ...RESUMEN, diferencia_centavos: 1.5 }, { ...RESUMEN, url_whatsapp: undefined }]) {
      const { cliente } = fetchFalso({ estado: 200, cuerpo })
      const e = await capturar(cliente.resumenDiario(12))
      expect(e.codigo).toBe('error_interno')
    }
  })
})
