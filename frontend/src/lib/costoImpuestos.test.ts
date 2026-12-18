// RF-92 CP-75: costo con impuestos (precio del proveedor → costo final). El cálculo SIEMPRE lo hace la API
// (POST /api/catalogo/costo-con-impuestos); el frontend no suma ni redondea impuestos. Vitest con fetch falso,
// sin red ni DOM. Plan T-PC6-20, tanda 4a (diseño aprobado: botón «Sumar impuestos» + modal «Costo de …»).
//
// Contrato que asumen estas pruebas (frontend/src/lib/costoImpuestos.ts):
//
//   export interface PreferenciaImpuestos { costoSinImpuestos: boolean; ivaPb: number; otrosImpuestosPb: number }
//   export const OPCIONES_IVA: ReadonlyArray<{ pb: 0 | 1050 | 2100; etiqueta: string }>
//     // orden: 21 %, 10,5 %, Sin IVA; etiquetas «21 %», «10,5 %», «Sin IVA»
//   export type ModoCosto = 'FINAL' | 'SUMAR'      // «Ya es el precio final» / «Falta sumar impuestos»
//   export interface EstadoCosto { modo: ModoCosto; ivaPb: number; otros: string /* % tipeado, «3» o «10,5» */; neto: string /* precio del proveedor tipeado; '' al inicio */ }
//   export function estadoInicial(o: { preferencia: PreferenciaImpuestos | null; productoExistente: boolean }): EstadoCosto
//   export function cambiarModo(e: EstadoCosto, modo: ModoCosto): EstadoCosto    // conserva neto/iva/otros; nunca copia el costo final al neto
//   export interface LineaCosto { netoCentavos: number; ivaPb: number; otrosImpuestosPb: number }
//   export function lineaDesdeEstado(e: EstadoCosto): LineaCosto | null          // null si modo FINAL o neto/otros no se entienden
//   export interface ResultadoCosto { netoCentavos: number; ivaCentavos: number; otrosImpuestosCentavos: number; finalCentavos: number }
//   export interface ClienteCostoImpuestos { calcular(lineas: LineaCosto[]): Promise<ResultadoCosto[]> }
//     // POST /api/catalogo/costo-con-impuestos {lineas:[{neto_centavos, iva_pb, otros_impuestos_pb}]}; errores → ErrorApi
//   export function crearClienteCostoImpuestos(api: Api): ClienteCostoImpuestos
//   export type EstadoCalculo =
//     | { fase: 'inactivo' } | { fase: 'calculando' }
//     | { fase: 'listo'; resultado: ResultadoCosto } | { fase: 'error'; mensaje: string }
//   export interface Calculo { readonly estado: EstadoCalculo; pedir(linea: LineaCosto): Promise<void>; limpiar(): void }
//     // cada pedir() lleva un número; una respuesta de un número viejo se descarta
//   export function crearCalculo(cliente: ClienteCostoImpuestos): Calculo
//   export function puedeConfirmar(e: EstadoCosto, costoCampo: string, c: EstadoCalculo): boolean
//   export function costoFinalCentavos(e: EstadoCosto, costoCampo: string, c: EstadoCalculo): number | null
//     // FINAL → el costo del campo tal cual; SUMAR → finalCentavos del cálculo vigente (nunca el campo)
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import {
  OPCIONES_IVA,
  cambiarModo,
  costoFinalCentavos,
  crearCalculo,
  crearClienteCostoImpuestos,
  estadoInicial,
  lineaDesdeEstado,
  puedeConfirmar,
  type ClienteCostoImpuestos,
  type ResultadoCosto,
} from './costoImpuestos'

interface Llamada {
  ruta: string
  metodo: string | undefined
  cuerpo: unknown
}

function fetchFalso(...respuestas: Array<{ estado: number; cuerpo: unknown } | Error>) {
  const llamadas: Llamada[] = []
  const f = vi.fn(async (ruta: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
    llamadas.push({
      ruta: String(ruta),
      metodo: init?.method,
      cuerpo: typeof init?.body === 'string' ? JSON.parse(init.body) : undefined,
    })
    const r = respuestas.shift()
    if (r === undefined) throw new Error('fetch falso sin respuestas')
    if (r instanceof Error) throw r
    return new Response(JSON.stringify(r.cuerpo), { status: r.estado, headers: { 'Content-Type': 'application/json' } })
  })
  return { cliente: crearClienteCostoImpuestos(crearApi({ fetch: f as unknown as typeof fetch })), llamadas }
}

const FINAL_1488: ResultadoCosto = { netoCentavos: 120_000, ivaCentavos: 25_200, otrosImpuestosCentavos: 3_600, finalCentavos: 148_800 }
const FINAL_1362: ResultadoCosto = { netoCentavos: 120_000, ivaCentavos: 12_600, otrosImpuestosCentavos: 3_600, finalCentavos: 136_200 }

/** Cliente falso que deja resolver a mano cada pedido (para probar la carrera). */
function clienteDiferido() {
  const pendientes: Array<{ ok: (r: ResultadoCosto[]) => void; mal: (e: Error) => void }> = []
  const cliente: ClienteCostoImpuestos = {
    calcular: () => new Promise((ok, mal) => pendientes.push({ ok, mal })),
  }
  return { cliente, pendientes }
}

describe('opciones de IVA (RF-92)', () => {
  it('21 %, 10,5 % y Sin IVA: solo {2100, 1050, 0}', () => {
    expect(OPCIONES_IVA.map((o) => o.pb)).toEqual([2100, 1050, 0])
    expect(OPCIONES_IVA.map((o) => o.etiqueta)).toEqual(['21 %', '10,5 %', 'Sin IVA'])
  })
})

describe('estado inicial desde la preferencia del proveedor (huecos 1, 2, 11)', () => {
  it('sin proveedor → «Ya es el precio final», IVA 21 %, neto vacío', () => {
    const e = estadoInicial({ preferencia: null, productoExistente: false })
    expect(e).toMatchObject({ modo: 'FINAL', ivaPb: 2100, neto: '' })
  })

  it('CP-75: proveedor (true, 10,5 %, 3 %) en un producto nuevo → falta sumar 10,5 % y 3 %, neto vacío', () => {
    const e = estadoInicial({ preferencia: { costoSinImpuestos: true, ivaPb: 1050, otrosImpuestosPb: 300 }, productoExistente: false })
    expect(e).toEqual({ modo: 'SUMAR', ivaPb: 1050, otros: '3', neto: '' })
  })

  it('proveedor (false, …) → precio final aunque tenga IVA guardado', () => {
    const e = estadoInicial({ preferencia: { costoSinImpuestos: false, ivaPb: 2100, otrosImpuestosPb: 0 }, productoExistente: false })
    expect(e.modo).toBe('FINAL')
  })

  it('hueco 11: producto existente (costo ya final) arranca en precio final con neto vacío, aunque el proveedor sume', () => {
    const e = estadoInicial({ preferencia: { costoSinImpuestos: true, ivaPb: 2100, otrosImpuestosPb: 300 }, productoExistente: true })
    expect(e.modo).toBe('FINAL')
    expect(e.neto).toBe('')
  })

  it('otros impuestos en pb → texto de % («1050» no; 300 → «3», 1050 → «10,5», 0 → «0»)', () => {
    const de = (otrosImpuestosPb: number) =>
      estadoInicial({ preferencia: { costoSinImpuestos: true, ivaPb: 2100, otrosImpuestosPb }, productoExistente: false }).otros
    expect(de(300)).toBe('3')
    expect(de(1050)).toBe('10,5')
    expect(de(0)).toBe('0')
  })
})

describe('armado del pedido (sin aritmética de impuestos)', () => {
  it('CP-75: $1.200 + 21 % + 3 % → pb y centavos enteros', () => {
    const e = { modo: 'SUMAR', ivaPb: 2100, otros: '3', neto: '1.200' } as const
    expect(lineaDesdeEstado(e)).toEqual({ netoCentavos: 120_000, ivaPb: 2100, otrosImpuestosPb: 300 })
  })

  it('otros con coma decimal: «10,5» → 1050 pb; vacío cuenta como 0', () => {
    expect(lineaDesdeEstado({ modo: 'SUMAR', ivaPb: 0, otros: '10,5', neto: '1200,50' })).toEqual({ netoCentavos: 120_050, ivaPb: 0, otrosImpuestosPb: 1050 })
    expect(lineaDesdeEstado({ modo: 'SUMAR', ivaPb: 1050, otros: '', neto: '100' })).toEqual({ netoCentavos: 10_000, ivaPb: 1050, otrosImpuestosPb: 0 })
  })

  it('modo «precio final» no arma pedido', () => {
    expect(lineaDesdeEstado({ modo: 'FINAL', ivaPb: 2100, otros: '3', neto: '1200' })).toBeNull()
  })

  it('neto vacío o inválido, y otros que no se entiende → null (no se llama a la API)', () => {
    expect(lineaDesdeEstado({ modo: 'SUMAR', ivaPb: 2100, otros: '3', neto: '' })).toBeNull()
    expect(lineaDesdeEstado({ modo: 'SUMAR', ivaPb: 2100, otros: '3', neto: 'abc' })).toBeNull()
    expect(lineaDesdeEstado({ modo: 'SUMAR', ivaPb: 2100, otros: 'x', neto: '100' })).toBeNull()
  })

  it('nunca compone impuestos: alternar el modo dos veces conserva el neto y pide lo mismo', () => {
    const e0 = { modo: 'SUMAR', ivaPb: 2100, otros: '3', neto: '1200' } as const
    const e1 = cambiarModo(cambiarModo(e0, 'FINAL'), 'SUMAR')
    expect(e1).toEqual(e0)
    expect(lineaDesdeEstado(e1)).toEqual(lineaDesdeEstado(e0))
  })

  it('cambiar de FINAL a SUMAR no copia el costo cargado al neto (hueco 11)', () => {
    const e = cambiarModo(estadoInicial({ preferencia: null, productoExistente: true }), 'SUMAR')
    expect(e.neto).toBe('')
    expect(lineaDesdeEstado(e)).toBeNull()
  })
})

describe('cliente de POST /api/catalogo/costo-con-impuestos', () => {
  it('CP-75: manda los pb enteros y mapea la respuesta a camelCase, en orden', async () => {
    const { cliente, llamadas } = fetchFalso({
      estado: 200,
      cuerpo: {
        lineas: [
          { neto_centavos: 120_000, iva_centavos: 25_200, otros_impuestos_centavos: 3_600, final_centavos: 148_800 },
          { neto_centavos: 120_000, iva_centavos: 12_600, otros_impuestos_centavos: 3_600, final_centavos: 136_200 },
        ],
      },
    })
    const r = await cliente.calcular([
      { netoCentavos: 120_000, ivaPb: 2100, otrosImpuestosPb: 300 },
      { netoCentavos: 120_000, ivaPb: 1050, otrosImpuestosPb: 300 },
    ])
    expect(llamadas).toEqual([
      {
        ruta: '/api/catalogo/costo-con-impuestos',
        metodo: 'POST',
        cuerpo: {
          lineas: [
            { neto_centavos: 120_000, iva_pb: 2100, otros_impuestos_pb: 300 },
            { neto_centavos: 120_000, iva_pb: 1050, otros_impuestos_pb: 300 },
          ],
        },
      },
    ])
    expect(r).toEqual([FINAL_1488, FINAL_1362])
  })

  it('400 con mensaje → ErrorApi con el mensaje de la API, tal cual', async () => {
    const { cliente } = fetchFalso({ estado: 400, cuerpo: { error: { codigo: 'datos_invalidos', mensaje: 'Línea 1: los otros impuestos van de 0 a 100 %.' } } })
    const e = await cliente.calcular([{ netoCentavos: 100, ivaPb: 2100, otrosImpuestosPb: 20_000 }]).catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect((e as ErrorApi).codigo).toBe('datos_invalidos')
    expect((e as ErrorApi).message).toBe('Línea 1: los otros impuestos van de 0 a 100 %.')
  })

  it('sin conexión → ErrorApi sin_conexion', async () => {
    const { cliente } = fetchFalso(new TypeError('fallo de red'))
    const e = await cliente.calcular([{ netoCentavos: 100, ivaPb: 0, otrosImpuestosPb: 0 }]).catch((x: unknown) => x)
    expect((e as ErrorApi).codigo).toBe('sin_conexion')
  })

  it('respuesta mal formada o con otra cantidad de líneas → error genérico', async () => {
    for (const cuerpo of [{ lineas: 'x' }, { lineas: [] }, { lineas: [{ neto_centavos: 1 }] }, { lineas: [{ neto_centavos: 1, iva_centavos: 0, otros_impuestos_centavos: 0, final_centavos: '1' }] }]) {
      const { cliente } = fetchFalso({ estado: 200, cuerpo })
      const e = await cliente.calcular([{ netoCentavos: 1, ivaPb: 0, otrosImpuestosPb: 0 }]).catch((x: unknown) => x)
      expect((e as ErrorApi).codigo, JSON.stringify(cuerpo)).toBe('error_interno')
    }
  })
})

describe('cálculo con descarte de respuestas viejas (número de pedido)', () => {
  const L1 = { netoCentavos: 120_000, ivaPb: 2100, otrosImpuestosPb: 300 }
  const L2 = { netoCentavos: 120_000, ivaPb: 1050, otrosImpuestosPb: 300 }

  it('inactivo → calculando → listo', async () => {
    const { cliente, pendientes } = clienteDiferido()
    const c = crearCalculo(cliente)
    expect(c.estado).toEqual({ fase: 'inactivo' })
    const p = c.pedir(L1)
    expect(c.estado).toEqual({ fase: 'calculando' })
    pendientes[0].ok([FINAL_1488])
    await p
    expect(c.estado).toEqual({ fase: 'listo', resultado: FINAL_1488 })
  })

  it('la respuesta del pedido 1 llega DESPUÉS de la del 2: se descarta', async () => {
    const { cliente, pendientes } = clienteDiferido()
    const c = crearCalculo(cliente)
    const p1 = c.pedir(L1)
    const p2 = c.pedir(L2)
    pendientes[1].ok([FINAL_1362])
    await p2
    pendientes[0].ok([FINAL_1488])
    await p1
    expect(c.estado).toEqual({ fase: 'listo', resultado: FINAL_1362 })
  })

  it('la respuesta del pedido 1 llega ANTES: mientras el 2 sigue pendiente, no se muestra', async () => {
    const { cliente, pendientes } = clienteDiferido()
    const c = crearCalculo(cliente)
    const p1 = c.pedir(L1)
    const p2 = c.pedir(L2)
    pendientes[0].ok([FINAL_1488])
    await p1
    expect(c.estado).toEqual({ fase: 'calculando' })
    pendientes[1].ok([FINAL_1362])
    await p2
    expect(c.estado).toEqual({ fase: 'listo', resultado: FINAL_1362 })
  })

  it('un error viejo no pisa un resultado nuevo, y un resultado viejo no tapa un error nuevo', async () => {
    const { cliente, pendientes } = clienteDiferido()
    const c = crearCalculo(cliente)
    const p1 = c.pedir(L1)
    const p2 = c.pedir(L2)
    pendientes[1].ok([FINAL_1362])
    await p2
    pendientes[0].mal(new ErrorApi('datos_invalidos', 'Línea 1: viejo.', 400))
    await p1
    expect(c.estado).toEqual({ fase: 'listo', resultado: FINAL_1362 })

    const p3 = c.pedir(L1)
    const p4 = c.pedir({ ...L1, otrosImpuestosPb: 20_000 })
    pendientes[3].mal(new ErrorApi('datos_invalidos', 'Línea 1: los otros impuestos van de 0 a 100 %.', 400))
    await p4
    pendientes[2].ok([FINAL_1488])
    await p3
    expect(c.estado).toEqual({ fase: 'error', mensaje: 'Línea 1: los otros impuestos van de 0 a 100 %.' })
  })

  it('limpiar() vuelve a inactivo y descarta lo que estaba en vuelo', async () => {
    const { cliente, pendientes } = clienteDiferido()
    const c = crearCalculo(cliente)
    const p = c.pedir(L1)
    c.limpiar()
    pendientes[0].ok([FINAL_1488])
    await p
    expect(c.estado).toEqual({ fase: 'inactivo' })
  })

  it('error sin ErrorApi (falla inesperada) → mensaje genérico, nunca se cuelga en «calculando»', async () => {
    const { cliente, pendientes } = clienteDiferido()
    const c = crearCalculo(cliente)
    const p = c.pedir(L1)
    pendientes[0].mal(new Error('boom'))
    await p
    expect(c.estado.fase).toBe('error')
  })
})

describe('confirmar solo con cálculo vigente y sin error (nunca se cae al campo)', () => {
  const sumar = { modo: 'SUMAR', ivaPb: 2100, otros: '3', neto: '1200' } as const
  const final = { modo: 'FINAL', ivaPb: 2100, otros: '3', neto: '' } as const

  it('SUMAR + listo → confirma con el costo final de la API ($1.488), no con el campo', () => {
    const c = { fase: 'listo', resultado: FINAL_1488 } as const
    expect(puedeConfirmar(sumar, '1200', c)).toBe(true)
    expect(costoFinalCentavos(sumar, '1200', c)).toBe(148_800)
  })

  it('SUMAR + calculando / error / inactivo → no se puede confirmar y no hay costo', () => {
    for (const c of [{ fase: 'calculando' }, { fase: 'error', mensaje: 'x' }, { fase: 'inactivo' }] as const) {
      expect(puedeConfirmar(sumar, '1200', c), c.fase).toBe(false)
      expect(costoFinalCentavos(sumar, '1200', c), c.fase).toBeNull()
    }
  })

  it('FINAL → el costo del campo tal cual ($1.200), sin llamar a nada; vacío o inválido no confirma', () => {
    expect(puedeConfirmar(final, '1200', { fase: 'inactivo' })).toBe(true)
    expect(costoFinalCentavos(final, '1.200', { fase: 'inactivo' })).toBe(120_000)
    expect(puedeConfirmar(final, '', { fase: 'inactivo' })).toBe(false)
    expect(puedeConfirmar(final, 'abc', { fase: 'inactivo' })).toBe(false)
  })

  it('FINAL ignora un cálculo viejo con error o en curso', () => {
    expect(puedeConfirmar(final, '1200', { fase: 'error', mensaje: 'x' })).toBe(true)
    expect(costoFinalCentavos(final, '1200', { fase: 'listo', resultado: FINAL_1488 })).toBe(120_000)
  })
})
