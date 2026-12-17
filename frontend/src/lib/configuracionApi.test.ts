// T-PC1-24, RN-21, RNF-04, RNF-10, RF-27, RF-59, CP-46: cliente HTTP de la
// pantalla de Configuración. Contrato HTTP: configuracion/http_test.go y
// catalogo/adaptadores/http/genericos_test.go.
//
// Contrato (lib/configuracionApi.ts):
//
//   export type NombreSeccion = 'flags' | 'comercio' | 'impresora' | 'atajos'
//   export interface Seccion { huella: string; pendienteReinicio: boolean; valores: Record<string, unknown> }
//   export interface FlagCatalogo { clave: string; etapa: string; editable: boolean; aplica: string }
//   export interface Configuracion { flags: Seccion & { catalogo: FlagCatalogo[] }; comercio: Seccion; impresora: Seccion; atajos: Seccion }
//   export interface Resultado { huella: string; sinCambios: boolean; pendienteReinicio: boolean }
//   export interface Generico { id: number; codigo: string; nombre: string; categoriaId: number; margenEstimadoPb: number }
//   export function crearClienteConfiguracion(api: Api): {
//     obtener(): Promise<Configuracion>
//     guardar(s: NombreSeccion, d: { huella: string; valores: Record<string, unknown>; pin?: string }): Promise<Resultado>
//     restaurarAtajos(d: { huella: string; pin: string }): Promise<Resultado>
//     cambiarPin(actual: string, nuevo: string): Promise<void>
//     genericos(): Promise<Generico[]>
//     crearGenerico(d: Omit<Generico, 'id'>, pin: string): Promise<Generico>
//     modificarGenerico(codigo: string, d: Omit<Generico, 'id' | 'codigo'>, pin: string): Promise<Generico>
//     bajaGenerico(codigo: string, pin: string): Promise<void>
//   }
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteConfiguracion } from './configuracionApi'

function respuesta(estado: number, cuerpo: unknown): Response {
  if (estado === 204) return new Response(null, { status: 204 })
  return new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } })
}

function armar(...respuestas: Response[]) {
  const f = vi.fn(async (_url: RequestInfo | URL, _init?: RequestInit) => {
    const r = respuestas.shift()
    if (r === undefined) throw new Error('fetch falso sin respuestas')
    return r
  })
  const c = crearClienteConfiguracion(crearApi({ fetch: f as unknown as typeof fetch }))
  const llamada = (i: number) => {
    const [url, init] = f.mock.calls[i]
    return { url: String(url), metodo: init?.method, cuerpo: init?.body === undefined ? undefined : JSON.parse(String(init.body)) }
  }
  return { c, f, llamada }
}

const seccion = (valores: Record<string, unknown>) => ({ huella: 'h1', pendiente_reinicio: false, valores })
const CONFIG_JSON = {
  flags: {
    ...seccion({ impresion_modo: 'preguntar' }),
    catalogo: [{ clave: 'impresion_modo', etapa: 'PC-1', editable: true, aplica: 'instante' }],
  },
  comercio: seccion({ nombre_fantasia: 'El Molino' }),
  impresora: seccion({ columnas: 48 }),
  atajos: { ...seccion({ version: 1, teclas: { retiro: 'R' } }), pendiente_reinicio: true },
}
const RESULTADO_JSON = { huella: 'h2', sin_cambios: false, pendiente_reinicio: true }
const RESULTADO = { huella: 'h2', sinCambios: false, pendienteReinicio: true }
const GENERICO_JSON = { id: 2, codigo: '02', nombre: 'Panadería', categoria_id: 3, margen_estimado_pb: 3500 }
const GENERICO = { id: 2, codigo: '02', nombre: 'Panadería', categoriaId: 3, margenEstimadoPb: 3500 }

describe('configuracionApi: secciones (RNF-10, RN-21)', () => {
  it('obtener: GET /api/configuracion y mapeo, sin tocar las claves de valores', async () => {
    const { c, llamada } = armar(respuesta(200, CONFIG_JSON))
    const r = await c.obtener()
    expect(llamada(0)).toEqual({ url: '/api/configuracion', metodo: 'GET', cuerpo: undefined })
    expect(r.flags).toEqual({
      huella: 'h1',
      pendienteReinicio: false,
      valores: { impresion_modo: 'preguntar' },
      catalogo: CONFIG_JSON.flags.catalogo,
    })
    expect(r.comercio.valores).toEqual({ nombre_fantasia: 'El Molino' })
    expect(r.atajos.pendienteReinicio).toBe(true)
  })

  it('respuesta sin una sección → ErrorApi', async () => {
    const { c } = armar(respuesta(200, { flags: CONFIG_JSON.flags }))
    await expect(c.obtener()).rejects.toBeInstanceOf(ErrorApi)
  })

  it('guardar: PUT con huella, valores y PIN', async () => {
    const { c, llamada } = armar(respuesta(200, RESULTADO_JSON))
    const r = await c.guardar('flags', { huella: 'h1', valores: { impresion_modo: 'siempre' }, pin: '7391' })
    expect(llamada(0)).toEqual({
      url: '/api/configuracion/flags',
      metodo: 'PUT',
      cuerpo: { huella: 'h1', valores: { impresion_modo: 'siempre' }, pin: '7391' },
    })
    expect(r).toEqual(RESULTADO)
  })

  it('guardar sin PIN no manda la clave pin', async () => {
    const { c, llamada } = armar(respuesta(200, { ...RESULTADO_JSON, sin_cambios: true }))
    const r = await c.guardar('comercio', { huella: 'h1', valores: {} })
    expect(llamada(0).cuerpo).toEqual({ huella: 'h1', valores: {} })
    expect(r.sinCambios).toBe(true)
  })

  it('PIN incorrecto: llega el código y no se reintenta', async () => {
    const { c, f } = armar(respuesta(403, { error: { codigo: 'pin_incorrecto', mensaje: 'PIN incorrecto.' } }))
    const e = await c.guardar('flags', { huella: 'h1', valores: {}, pin: '0000' }).catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect((e as ErrorApi).codigo).toBe('pin_incorrecto')
    expect(f).toHaveBeenCalledTimes(1)
  })

  it('restaurar atajos (CP-46)', async () => {
    const { c, llamada } = armar(respuesta(200, RESULTADO_JSON))
    expect(await c.restaurarAtajos({ huella: 'h1', pin: '7391' })).toEqual(RESULTADO)
    expect(llamada(0)).toEqual({
      url: '/api/configuracion/atajos/restaurar',
      metodo: 'POST',
      cuerpo: { huella: 'h1', pin: '7391' },
    })
  })

  it('cambiar PIN del Dueño: 204', async () => {
    const { c, llamada } = armar(respuesta(204, null))
    await c.cambiarPin('7391', '482615')
    expect(llamada(0)).toEqual({
      url: '/api/configuracion/pin-dueno',
      metodo: 'POST',
      cuerpo: { pin_actual: '7391', pin_nuevo: '482615' },
    })
  })
})

describe('configuracionApi: genéricos (RF-59, RN-20)', () => {
  const datos = { nombre: 'Panadería', categoriaId: 3, margenEstimadoPb: 3500 }
  const datosJSON = { nombre: 'Panadería', categoria_id: 3, margen_estimado_pb: 3500, pin: '7391' }

  it('listar, alta, cambio y baja', async () => {
    const { c, llamada } = armar(
      respuesta(200, [GENERICO_JSON]),
      respuesta(201, GENERICO_JSON),
      respuesta(200, GENERICO_JSON),
      respuesta(204, null),
    )
    expect(await c.genericos()).toEqual([GENERICO])
    expect(await c.crearGenerico({ codigo: '07', ...datos }, '7391')).toEqual(GENERICO)
    expect(await c.modificarGenerico('02', datos, '7391')).toEqual(GENERICO)
    await c.bajaGenerico('02', '7391')
    expect(llamada(0)).toEqual({ url: '/api/configuracion/genericos', metodo: 'GET', cuerpo: undefined })
    expect(llamada(1)).toEqual({ url: '/api/configuracion/genericos', metodo: 'POST', cuerpo: { codigo: '07', ...datosJSON } })
    expect(llamada(2)).toEqual({ url: '/api/configuracion/genericos/02', metodo: 'PUT', cuerpo: datosJSON })
    expect(llamada(3)).toEqual({ url: '/api/configuracion/genericos/02/baja', metodo: 'POST', cuerpo: { pin: '7391' } })
  })

  // T-PC4-02: con un Cajero el backend saca margen_estimado_pb (ClavesCosto): se tolera y queda en 0.
  it('sin margen_estimado_pb (Cajero) → 0, sin error', async () => {
    const { margen_estimado_pb: _, ...sinMargen } = GENERICO_JSON
    const { c } = armar(respuesta(200, [sinMargen]))
    expect(await c.genericos()).toEqual([{ ...GENERICO, margenEstimadoPb: 0 }])
  })

  it('margen no entero → ErrorApi (puntos básicos)', async () => {
    const { c } = armar(respuesta(200, [{ ...GENERICO_JSON, margen_estimado_pb: 35.5 }]))
    await expect(c.genericos()).rejects.toBeInstanceOf(ErrorApi)
  })
})

// T-PC4-01, tanda 3 (ADR 0025, RN-21): sección «balanza» de Configuración.
// Contrato nuevo: NombreSeccion incluye 'balanza'; Configuracion.balanza?: Seccion
// (opcional como cobros_recibidos); guardar('balanza', …) = PUT /api/configuracion/balanza con el PIN.
describe('configuracionApi: sección balanza (ADR 0025)', () => {
  const BALANZA_JSON = seccion({ archivo_plu: '', formato_plu: 'generico-1' })

  it('obtener mapea balanza sin tocar las claves y la deja opcional', async () => {
    const { c } = armar(respuesta(200, { ...CONFIG_JSON, balanza: BALANZA_JSON }), respuesta(200, CONFIG_JSON))
    const con = await c.obtener()
    expect(con.balanza).toEqual({ huella: 'h1', pendienteReinicio: false, valores: { archivo_plu: '', formato_plu: 'generico-1' } })
    expect((await c.obtener()).balanza).toBeUndefined()
  })

  it('guardar balanza: PUT con huella, valores y PIN', async () => {
    const { c, llamada } = armar(respuesta(200, { huella: 'h2', sin_cambios: false, pendiente_reinicio: false }))
    const valores = { archivo_plu: '/mnt/balanza/plu.csv', formato_plu: 'generico-1' }
    expect(await c.guardar('balanza', { huella: 'h1', valores, pin: '7391' })).toEqual({
      huella: 'h2',
      sinCambios: false,
      pendienteReinicio: false,
    })
    expect(llamada(0)).toEqual({
      url: '/api/configuracion/balanza',
      metodo: 'PUT',
      cuerpo: { huella: 'h1', valores, pin: '7391' },
    })
  })

  it('ruta relativa (400 datos_invalidos) llega como ErrorApi, una sola llamada', async () => {
    const { c, llamada } = armar(respuesta(400, { error: { codigo: 'datos_invalidos', mensaje: 'La ruta del archivo tiene que ser absoluta.' } }))
    const e = await c
      .guardar('balanza', { huella: 'h1', valores: { archivo_plu: 'x/plu.csv', formato_plu: 'generico-1' }, pin: '7391' })
      .catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect((e as ErrorApi).codigo).toBe('datos_invalidos')
    expect(llamada(0).metodo).toBe('PUT')
  })
})
