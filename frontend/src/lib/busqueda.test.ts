// RF-01 (búsqueda por nombre/código), RF-30 (consultor V sin sumar al
// ticket), RN-20 (origen teclado/lector), RF-34 (pack), RF-63 (pesable),
// RNF-03 (sin conexión, sin reintentos), RNF-09 (cliente reutilizable en la
// PWA), RNF-12 (enteros *_centavos): cliente HTTP de GET /api/caja/busqueda
// y GET /api/caja/consultor/{codigo}. Plan T-PC1-13 ("API", "Plan de
// pruebas"; huecos 8, 15 y 16). fetch falso, sin red ni DOM. T-PC1-13.
//
// Contrato que asumen estas pruebas (frontend/src/lib/busqueda.ts):
//
//   import type { TipoProductoPanel } from './panel'
//   export type TipoBusqueda = 'articulo' | 'nombre' | 'referencia'
//   export type OrigenConsulta = 'teclado' | 'lector'
//   export const MAX_TEXTO_BUSQUEDA = 100
//   export const TXT_CODIGO_NO_ENCONTRADO = 'No encontramos ese código.'
//   export interface FilaBusqueda {
//     productoId: number
//     nombre: string
//     marca: string | null
//     tipo: TipoProductoPanel
//     precioVentaCentavos: number | null
//     precioKgCentavos: number | null
//     codigoGenerico: string | null
//     plu: number | null
//     referencia: string | null
//     codigo: string | null
//     codigoExacto: boolean
//     unidadesPorPack: number
//     precioPackCentavos: number | null
//     rubroNombre: string
//     categoriaNombre: string
//   }
//   export interface ResultadoBusqueda { resultados: FilaBusqueda[]; hayMas: boolean }
//   export interface ProductoConsultado {
//     productoId: number
//     nombre: string
//     tipo: TipoProductoPanel
//     codigoGenerico: string | null
//     plu: number | null
//     precioVentaCentavos: number | null
//     precioKgCentavos: number | null
//     rubroId: number
//     rubroNombre: string
//     categoriaNombre: string
//     codigo: string
//     unidadesPorPack: number
//     precioPackCentavos: number | null
//   }
//   export interface ClienteBusqueda {
//     // GET /api/caja/busqueda?tipo=…&texto=… con el texto recortado y
//     // codificado. Texto vacío (tras recortar) o de más de 100 caracteres:
//     // ErrorApi('datos_invalidos', …, 0) sin llamar a fetch.
//     buscar(tipo: TipoBusqueda, texto: string): Promise<ResultadoBusqueda>
//     // GET /api/caja/consultor/{codigo}?origen=…; código recortado de 1 a 20
//     // dígitos; si no, ErrorApi('datos_invalidos', 'Ingresá un código válido.', 0)
//     // sin llamar a fetch.
//     consultarPrecio(codigo: string, origen: OrigenConsulta): Promise<ProductoConsultado>
//   }
//   export function crearClienteBusqueda(api: Api): ClienteBusqueda
//   // Mensaje para la ficha del consultor: codigo_inexistente → TXT_CODIGO_NO_ENCONTRADO;
//   // sin_conexion → MENSAJE_SIN_CONEXION; otro ErrorApi → su mensaje; otra cosa → MENSAJE_GENERICO.
//   export function mensajeConsultor(e: unknown): string
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION, crearApi } from './api'
import {
  altaDesdeTexto,
  MAX_TEXTO_BUSQUEDA,
  TXT_CODIGO_NO_ENCONTRADO,
  crearClienteBusqueda,
  mensajeConsultor,
  textoPack,
} from './busqueda'

function respuesta(estado: number, cuerpo: unknown): Response {
  return new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } })
}

function fetchFalso(...respuestas: Array<Response | Error>) {
  return vi.fn(async (_url: RequestInfo | URL, _init?: RequestInit) => {
    const r = respuestas.shift()
    if (r === undefined) throw new Error('fetch falso sin respuestas')
    if (r instanceof Error) throw r
    return r
  })
}

function cliente(f: ReturnType<typeof fetchFalso>) {
  return crearClienteBusqueda(crearApi({ fetch: f as unknown as typeof fetch }))
}

async function capturar(p: Promise<unknown>): Promise<ErrorApi> {
  try {
    await p
  } catch (e) {
    expect(e).toBeInstanceOf(ErrorApi)
    return e as ErrorApi
  }
  throw new Error('se esperaba un error')
}

/** Ruta y parámetros de la llamada n del fetch falso. */
function llamada(f: ReturnType<typeof fetchFalso>, n = 0): { ruta: string; params: URLSearchParams; metodo?: string } {
  const u = new URL(String(f.mock.calls[n][0]), 'http://127.0.0.1')
  return { ruta: u.pathname, params: u.searchParams, metodo: f.mock.calls[n][1]?.method }
}

const BUSQUEDA_JSON = {
  resultados: [
    {
      producto_id: 12,
      nombre: 'Yerba Mate 1 kg',
      marca: 'Playadito',
      tipo: 'NORMAL',
      precio_venta_centavos: 450_000,
      precio_kg_centavos: null,
      codigo_generico: null,
      plu: null,
      referencia: '9101',
      codigo: '7793704000928',
      codigo_exacto: false,
      unidades_por_pack: 1,
      precio_pack_centavos: null,
      rubro_nombre: 'Almacén',
      categoria_nombre: 'General',
    },
    {
      producto_id: 11,
      nombre: 'Jamón cocido',
      marca: null,
      tipo: 'PESABLE',
      precio_venta_centavos: null,
      precio_kg_centavos: 1_200_000,
      codigo_generico: null,
      plu: 101,
      referencia: null,
      codigo: null,
      codigo_exacto: false,
      unidades_por_pack: 1,
      precio_pack_centavos: null,
      rubro_nombre: 'Fiambrería',
      categoria_nombre: 'Fiambrería',
    },
    {
      producto_id: 30,
      nombre: 'Cerveza lata 473',
      marca: null,
      tipo: 'NORMAL',
      precio_venta_centavos: 100_000,
      precio_kg_centavos: null,
      codigo_generico: null,
      plu: null,
      referencia: null,
      codigo: '7792799000028',
      codigo_exacto: true,
      unidades_por_pack: 6,
      precio_pack_centavos: 500_000,
      rubro_nombre: 'Almacén',
      categoria_nombre: 'General',
    },
  ],
  hay_mas: true,
}

// RF-01 RNF-12: GET /api/caja/busqueda.
describe('busqueda API: buscar', () => {
  it('mapea resultados y hay_mas a camelCase con enteros', async () => {
    const f = fetchFalso(respuesta(200, BUSQUEDA_JSON))
    const r = await cliente(f).buscar('nombre', 'yerba')
    const l = llamada(f)
    expect(l.ruta).toBe('/api/caja/busqueda')
    expect(l.metodo).toBe('GET')
    expect(l.params.get('tipo')).toBe('nombre')
    expect(l.params.get('texto')).toBe('yerba')
    expect(r).toEqual({
      resultados: [
        {
          productoId: 12,
          nombre: 'Yerba Mate 1 kg',
          marca: 'Playadito',
          tipo: 'NORMAL',
          precioVentaCentavos: 450_000,
          precioKgCentavos: null,
          codigoGenerico: null,
          plu: null,
          referencia: '9101',
          codigo: '7793704000928',
          codigoExacto: false,
          unidadesPorPack: 1,
          precioPackCentavos: null,
          rubroNombre: 'Almacén',
          categoriaNombre: 'General',
          controlaStockEfectivo: false,
          stockMilesimas: null,
        },
        {
          productoId: 11,
          nombre: 'Jamón cocido',
          marca: null,
          tipo: 'PESABLE',
          precioVentaCentavos: null,
          precioKgCentavos: 1_200_000,
          codigoGenerico: null,
          plu: 101,
          referencia: null,
          codigo: null,
          codigoExacto: false,
          unidadesPorPack: 1,
          precioPackCentavos: null,
          rubroNombre: 'Fiambrería',
          categoriaNombre: 'Fiambrería',
          controlaStockEfectivo: false,
          stockMilesimas: null,
        },
        {
          productoId: 30,
          nombre: 'Cerveza lata 473',
          marca: null,
          tipo: 'NORMAL',
          precioVentaCentavos: 100_000,
          precioKgCentavos: null,
          codigoGenerico: null,
          plu: null,
          referencia: null,
          codigo: '7792799000028',
          codigoExacto: true,
          unidadesPorPack: 6,
          precioPackCentavos: 500_000,
          rubroNombre: 'Almacén',
          categoriaNombre: 'General',
          controlaStockEfectivo: false,
          stockMilesimas: null,
        },
      ],
      hayMas: true,
    })
  })

  it('codifica el texto (acentos, espacios, & # ? =) y lo manda recortado', async () => {
    const f = fetchFalso(
      respuesta(200, { resultados: [], hay_mas: false }),
      respuesta(200, { resultados: [], hay_mas: false }),
      respuesta(200, { resultados: [], hay_mas: false }),
    )
    const c = cliente(f)
    expect(await c.buscar('articulo', '  jamón & queso #1 ?x=2  ')).toEqual({ resultados: [], hayMas: false })
    let l = llamada(f, 0)
    expect(l.ruta).toBe('/api/caja/busqueda')
    expect(l.params.get('tipo')).toBe('articulo')
    expect(l.params.get('texto')).toBe('jamón & queso #1 ?x=2')
    expect([...l.params.keys()].sort()).toEqual(['texto', 'tipo'])
    expect(String(f.mock.calls[0][0])).not.toContain('#')

    await c.buscar('referencia', '9101')
    l = llamada(f, 1)
    expect(l.params.get('tipo')).toBe('referencia')
    expect(l.params.get('texto')).toBe('9101')

    await c.buscar('nombre', 'ñ'.repeat(MAX_TEXTO_BUSQUEDA))
    expect(llamada(f, 2).params.get('texto')).toBe('ñ'.repeat(100))
  })

  it('texto vacío o de más de 100: datos_invalidos sin llamar al backend', async () => {
    expect(MAX_TEXTO_BUSQUEDA).toBe(100)
    const f = fetchFalso(respuesta(200, { resultados: [], hay_mas: false }))
    for (const malo of ['', '   ', 'a'.repeat(101)]) {
      const e = await capturar(cliente(f).buscar('nombre', malo))
      expect(e.codigo, JSON.stringify(malo)).toBe('datos_invalidos')
    }
    expect(f).not.toHaveBeenCalled()
  })

  it('pasa los errores del backend (409 sin_turno, 400) y no reintenta sin conexión', async () => {
    const fTurno = fetchFalso(respuesta(409, { error: { codigo: 'sin_turno', mensaje: 'Abrí la caja con F antes de vender.' } }))
    const eTurno = await capturar(cliente(fTurno).buscar('nombre', 'yerba'))
    expect(eTurno.codigo).toBe('sin_turno')
    expect(eTurno.estado).toBe(409)
    expect(eTurno.message).toBe('Abrí la caja con F antes de vender.')

    const fRed = fetchFalso(new TypeError('Failed to fetch'), respuesta(200, { resultados: [], hay_mas: false }))
    const eRed = await capturar(cliente(fRed).buscar('nombre', 'yerba'))
    expect(eRed.codigo).toBe('sin_conexion')
    expect(eRed.message).toBe(MENSAJE_SIN_CONEXION)
    expect(fRed).toHaveBeenCalledTimes(1)
  })
})

const CONSULTOR_PACK_JSON = {
  producto: {
    producto_id: 30,
    nombre: 'Cerveza lata 473',
    tipo: 'NORMAL',
    codigo_generico: null,
    plu: null,
    precio_venta_centavos: 100_000,
    precio_kg_centavos: null,
    rubro_id: 1,
    rubro_nombre: 'Almacén',
    categoria_nombre: 'General',
    codigo: '7792799000028',
    unidades_por_pack: 6,
    precio_pack_centavos: 500_000,
  },
}

// RF-30 RN-20 RF-34 RF-63: GET /api/caja/consultor/{codigo}?origen=….
describe('busqueda API: consultarPrecio', () => {
  it('mapea el producto (pack) y manda el origen', async () => {
    const f = fetchFalso(respuesta(200, CONSULTOR_PACK_JSON))
    const p = await cliente(f).consultarPrecio(' 7792799000028 ', 'lector')
    const l = llamada(f)
    expect(l.ruta).toBe('/api/caja/consultor/7792799000028')
    expect(l.params.get('origen')).toBe('lector')
    expect(l.metodo).toBe('GET')
    expect(p).toEqual({
      productoId: 30,
      nombre: 'Cerveza lata 473',
      tipo: 'NORMAL',
      codigoGenerico: null,
      plu: null,
      precioVentaCentavos: 100_000,
      precioKgCentavos: null,
      rubroId: 1,
      rubroNombre: 'Almacén',
      categoriaNombre: 'General',
      codigo: '7792799000028',
      unidadesPorPack: 6,
      precioPackCentavos: 500_000,
    })
  })

  it('PLU por teclado: pesable con $/kg', async () => {
    const f = fetchFalso(
      respuesta(200, {
        producto: {
          producto_id: 11,
          nombre: 'Jamón cocido',
          tipo: 'PESABLE',
          codigo_generico: null,
          plu: 101,
          precio_venta_centavos: null,
          precio_kg_centavos: 1_200_000,
          rubro_id: 2,
          rubro_nombre: 'Fiambrería',
          categoria_nombre: 'Fiambrería',
          codigo: '101',
          unidades_por_pack: 1,
          precio_pack_centavos: null,
        },
      }),
    )
    const p = await cliente(f).consultarPrecio('101', 'teclado')
    expect(llamada(f).ruta).toBe('/api/caja/consultor/101')
    expect(llamada(f).params.get('origen')).toBe('teclado')
    expect(p.tipo).toBe('PESABLE')
    expect(p.precioKgCentavos).toBe(1_200_000)
    expect(p.rubroNombre).toBe('Fiambrería')
  })

  it('código no numérico, vacío o de más de 20 dígitos: datos_invalidos sin llamar', async () => {
    const f = fetchFalso(respuesta(200, CONSULTOR_PACK_JSON))
    for (const malo of ['', '   ', 'abc', '779A', '02/extra', '1'.repeat(21), '7790895000997?origen=teclado']) {
      const e = await capturar(cliente(f).consultarPrecio(malo, 'teclado'))
      expect(e.codigo, JSON.stringify(malo)).toBe('datos_invalidos')
      expect(e.message).toBe('Ingresá un código válido.')
    }
    expect(f).not.toHaveBeenCalled()
  })

  it('pasa 404 y no reintenta sin conexión', async () => {
    const casos: Array<[number, string, string]> = [
      [404, 'codigo_inexistente', 'Ese código no existe.'],
      [404, 'generico_no_cargado', 'No hay un genérico cargado con el código 07.'],
      [404, 'plu_no_cargado', 'No hay un pesable cargado con el PLU 199.'],
    ]
    for (const [estado, codigo, mensaje] of casos) {
      const f = fetchFalso(respuesta(estado, { error: { codigo, mensaje } }))
      const e = await capturar(cliente(f).consultarPrecio('7799999000071', 'teclado'))
      expect(e.codigo).toBe(codigo)
      expect(e.estado).toBe(estado)
      expect(e.message).toBe(mensaje)
    }
    const fRed = fetchFalso(new TypeError('Failed to fetch'), respuesta(200, CONSULTOR_PACK_JSON))
    const eRed = await capturar(cliente(fRed).consultarPrecio('7790895000997', 'lector'))
    expect(eRed.codigo).toBe('sin_conexion')
    expect(fRed).toHaveBeenCalledTimes(1)
  })
})

// RF-30 (hueco 15): textos de la ficha del consultor.
describe('busqueda: mensajeConsultor', () => {
  it('inexistente dice «No encontramos ese código.» (sin ofrecer alta)', () => {
    expect(TXT_CODIGO_NO_ENCONTRADO).toBe('No encontramos ese código.')
    expect(mensajeConsultor(new ErrorApi('codigo_inexistente', 'Ese código no existe.', 404))).toBe('No encontramos ese código.')
  })
  it('sin conexión, otros errores del backend y errores desconocidos', () => {
    expect(mensajeConsultor(new ErrorApi('sin_conexion', 'x', 0))).toBe(MENSAJE_SIN_CONEXION)
    expect(mensajeConsultor(new ErrorApi('plu_no_cargado', 'No hay un pesable cargado con el PLU 199.', 404))).toBe(
      'No hay un pesable cargado con el PLU 199.',
    )
    expect(mensajeConsultor(new ErrorApi('datos_invalidos', 'Ingresá un código válido.', 0))).toBe('Ingresá un código válido.')
    expect(mensajeConsultor(new Error('boom'))).toBe(MENSAJE_GENERICO)
    expect(mensajeConsultor('raro')).toBe(MENSAJE_GENERICO)
  })
})

// RF-34 (revisión F4): el texto del pack coincide con lo que cobra el ticket;
// sin precio propio, N × unitario.
describe('busqueda: textoPack', () => {
  const base = { tipo: 'NORMAL' as const, unidadesPorPack: 6, precioVentaCentavos: 100_000, precioPackCentavos: null }
  it('pack con precio propio', () => {
    expect(textoPack({ ...base, precioPackCentavos: 500_000 })).toBe('Pack x 6: $5.000')
  })
  it('pack sin precio propio: N × unitario', () => {
    expect(textoPack(base)).toBe('Pack x 6: $6.000')
    expect(textoPack({ ...base, unidadesPorPack: 12, precioVentaCentavos: 12_345 })).toBe('Pack x 12: $1.481,40')
  })
  it('no es pack: unidad, pesable, precio libre o sin precio', () => {
    expect(textoPack({ ...base, unidadesPorPack: 1 })).toBeNull()
    expect(textoPack({ ...base, tipo: 'PESABLE' })).toBeNull()
    expect(textoPack({ ...base, tipo: 'PRECIO_LIBRE' })).toBeNull()
    expect(textoPack({ ...base, precioVentaCentavos: null })).toBeNull()
  })
})

// RF-30 T-DIS-04 (carril D, lienzo Precio): el consultor busca también por nombre con GET /api/caja/consultor?q=
// (anda sin turno, misma forma que la búsqueda).
describe('busqueda API: consultarNombre', () => {
  it('GET /api/caja/consultor?q= con el texto recortado y mapea como la búsqueda', async () => {
    const f = fetchFalso(respuesta(200, BUSQUEDA_JSON))
    const r = await cliente(f).consultarNombre('  yerba ')
    const l = llamada(f)
    expect(l.ruta).toBe('/api/caja/consultor')
    expect(l.metodo).toBe('GET')
    expect(l.params.get('q')).toBe('yerba')
    expect(r.resultados[0]).toMatchObject({ productoId: 12, nombre: 'Yerba Mate 1 kg', precioVentaCentavos: 450_000 })
  })
  it('texto vacío no consulta', async () => {
    const f = fetchFalso()
    const e = await capturar(cliente(f).consultarNombre('   '))
    expect(e.codigo).toBe('datos_invalidos')
    expect(f).not.toHaveBeenCalled()
  })
})

// RF-19, RN-05, RN-15 (T-PC6-04): el stock de Alt+S viene en la fila solo con control efectivo.
describe('busqueda: stock del resultado (RF-19, RN-05)', () => {
  const FILA = {
    producto_id: 1, nombre: 'Yerba', marca: null, tipo: 'NORMAL', precio_venta_centavos: 100000, precio_kg_centavos: null,
    codigo_generico: null, plu: null, referencia: null, codigo: '7790', codigo_exacto: true, unidades_por_pack: 1,
    precio_pack_centavos: null, rubro_nombre: 'Almacén', categoria_nombre: 'Yerbas',
  }
  const buscar = async (fila: Record<string, unknown>) => {
    const f = fetchFalso(respuesta(200, { resultados: [{ ...FILA, ...fila }], hay_mas: false }))
    return (await cliente(f).buscar('nombre', 'yerba')).resultados[0]
  }

  it('con control efectivo trae el saldo, negativo incluido', async () => {
    expect(await buscar({ controla_stock_efectivo: true, stock_milesimas: 12_000 })).toMatchObject({ controlaStockEfectivo: true, stockMilesimas: 12_000 })
    expect(await buscar({ controla_stock_efectivo: true, stock_milesimas: -2_500 })).toMatchObject({ controlaStockEfectivo: true, stockMilesimas: -2_500 })
  })

  it('sin control o sin los campos: no hay stock', async () => {
    expect(await buscar({ controla_stock_efectivo: false, stock_milesimas: null })).toMatchObject({ controlaStockEfectivo: false, stockMilesimas: null })
    expect(await buscar({})).toMatchObject({ controlaStockEfectivo: false, stockMilesimas: null })
  })

  it('dato hostil: saldo no entero o control sin saldo = sin stock (no inventa)', async () => {
    expect(await buscar({ controla_stock_efectivo: true, stock_milesimas: 1.5 })).toMatchObject({ controlaStockEfectivo: false, stockMilesimas: null })
    expect(await buscar({ controla_stock_efectivo: true, stock_milesimas: '3' })).toMatchObject({ controlaStockEfectivo: false, stockMilesimas: null })
    expect(await buscar({ controla_stock_efectivo: 'true', stock_milesimas: 3000 })).toMatchObject({ controlaStockEfectivo: false, stockMilesimas: null })
  })

  it('el consultor por nombre usa la misma forma', async () => {
    const f = fetchFalso(respuesta(200, { resultados: [{ ...FILA, controla_stock_efectivo: true, stock_milesimas: 0 }], hay_mas: false }))
    expect((await cliente(f).consultarNombre('yerba')).resultados[0]).toMatchObject({ controlaStockEfectivo: true, stockMilesimas: 0 })
  })
})

// U-084: lo tipeado en la búsqueda va al Código del alta si son solo números (4 o más); si no, al Nombre.
describe('altaDesdeTexto', () => {
  it.each([
    ['7790895000997', { codigo: '7790895000997', nombre: '' }],
    [' 1234 ', { codigo: '1234', nombre: '' }],
    ['7', { codigo: '', nombre: '7' }],
    ['123', { codigo: '', nombre: '123' }],
    ['coca 2', { codigo: '', nombre: 'coca 2' }],
    ['779 0895', { codigo: '', nombre: '779 0895' }],
    ['', { codigo: '', nombre: '' }],
  ])('%j', (texto, esperado) => {
    expect(altaDesdeTexto(texto)).toEqual(esperado)
  })
})
