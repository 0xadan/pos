// Proveedores para el pago a proveedor Y (@PC-1 HU-20: alta rápida de
// «Distribuidora Sur» y pago de $40.000; RF-50; RNF-09: cliente reutilizable
// en la PWA). Usa la API de catálogo existente (T-PC1-05 b): GET
// /api/proveedores (sin bajas) y POST /api/proveedores, que exige el cuerpo
// completo con nulls (aviso de la tanda 2 en
// docs/tareas/T-PC1-18/03-implementacion.md). Un nombre repetido devuelve
// el mensaje del backend. Vitest con fetch falso, sin red ni DOM. Plan
// T-PC1-18, tanda 3.
//
// Contrato que asumen estas pruebas (frontend/src/lib/proveedores.ts):
//
//   export interface Proveedor { id: number; nombre: string; activo: boolean }
//   export interface ClienteProveedores {
//     listarActivos(): Promise<Proveedor[]>   // GET /api/proveedores; descarta los que vengan con activo:false; orden del backend
//     crear(nombre: string): Promise<Proveedor>
//       // POST /api/proveedores {nombre (recortado), cuit:null, telefono:null,
//       // contacto:null, dias_visita:null, notas:null} → 201 proveedor.
//       // Errores del backend como ErrorApi (409 nombre_repetido «Ya hay otro con ese nombre.»).
//   }
//   export function crearClienteProveedores(api: Api): ClienteProveedores
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, MENSAJE_GENERICO, crearApi } from './api'
import { crearClienteProveedores } from './proveedores'

function proveedorJSON(id: number, nombre: string, activo = true) {
  return {
    id,
    nombre,
    cuit: null,
    telefono: null,
    contacto: null,
    dias_visita: null,
    notas: null,
    activo,
    created_at: '2026-12-05T12:00:00.000Z',
    updated_at: '2026-12-05T12:00:00.000Z',
    deleted_at: activo ? null : '2026-12-05T13:00:00.000Z',
  }
}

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
  return { cliente: crearClienteProveedores(crearApi({ fetch: f as unknown as typeof fetch })), llamadas }
}

async function capturar(p: Promise<unknown>): Promise<ErrorApi> {
  try {
    await p
  } catch (e) {
    expect(e).toBeInstanceOf(ErrorApi)
    return e as ErrorApi
  }
  throw new Error('se esperaba un ErrorApi')
}

describe('proveedores: listarActivos (HU-20)', () => {
  it('GET /api/proveedores sin bajas → {id, nombre, activo}, en el orden del backend', async () => {
    const { cliente, llamadas } = fetchFalso({
      estado: 200,
      cuerpo: [proveedorJSON(3, 'Distribuidora Sur'), proveedorJSON(1, 'Lácteos Ñandú')],
    })
    const l = await cliente.listarActivos()
    expect(llamadas).toEqual([{ ruta: '/api/proveedores', metodo: 'GET', cuerpo: undefined }])
    expect(l).toEqual([
      { id: 3, nombre: 'Distribuidora Sur', activo: true },
      { id: 1, nombre: 'Lácteos Ñandú', activo: true },
    ])
  })

  it('si llegara uno de baja, no se ofrece (el backend lo rechazaría con «Elegí un proveedor activo.»)', async () => {
    const { cliente } = fetchFalso({ estado: 200, cuerpo: [proveedorJSON(3, 'Distribuidora Sur'), proveedorJSON(4, 'Viejo SA', false)] })
    expect((await cliente.listarActivos()).map((p) => p.id)).toEqual([3])
  })

  it('lista vacía → []', async () => {
    const { cliente } = fetchFalso({ estado: 200, cuerpo: [] })
    await expect(cliente.listarActivos()).resolves.toEqual([])
  })

  it('respuesta que no es lista o con datos inválidos → error genérico', async () => {
    for (const cuerpo of [{ proveedores: [] }, [{ id: '3', nombre: 'X', activo: true }], [{ id: 3, nombre: '', activo: true }]]) {
      const { cliente } = fetchFalso({ estado: 200, cuerpo })
      const e = await capturar(cliente.listarActivos())
      expect(e.codigo, JSON.stringify(cuerpo)).toBe('error_interno')
      expect(e.message).toBe(MENSAJE_GENERICO)
    }
  })
})

describe('proveedores: crear (alta rápida en Y, HU-20)', () => {
  it('@PC-1 HU-20: «Distribuidora Sur» → POST con el cuerpo completo y nulls; 201 → proveedor', async () => {
    const { cliente, llamadas } = fetchFalso({ estado: 201, cuerpo: proveedorJSON(9, 'Distribuidora Sur') })
    const p = await cliente.crear('  Distribuidora Sur ')
    expect(llamadas).toEqual([
      {
        ruta: '/api/proveedores',
        metodo: 'POST',
        cuerpo: { nombre: 'Distribuidora Sur', cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null },
      },
    ])
    expect(p).toEqual({ id: 9, nombre: 'Distribuidora Sur', activo: true })
  })

  it('nombre repetido → ErrorApi con el mensaje del backend', async () => {
    const { cliente } = fetchFalso({ estado: 409, cuerpo: { error: { codigo: 'nombre_repetido', mensaje: 'Ya hay otro con ese nombre.' } } })
    const e = await capturar(cliente.crear('Distribuidora Sur'))
    expect(e.estado).toBe(409)
    expect(e.codigo).toBe('nombre_repetido')
    expect(e.message).toBe('Ya hay otro con ese nombre.')
  })

  it('nombre vacío → 400 del backend con su mensaje (la pantalla lo muestra tal cual)', async () => {
    const { cliente } = fetchFalso({ estado: 400, cuerpo: { error: { codigo: 'datos_invalidos', mensaje: 'Falta el nombre.' } } })
    const e = await capturar(cliente.crear('   '))
    expect(e.codigo).toBe('datos_invalidos')
    expect(e.message).toBe('Falta el nombre.')
  })

  it('sin conexión → ErrorApi sin_conexion', async () => {
    const { cliente } = fetchFalso(new TypeError('fallo de red'))
    const e = await capturar(cliente.crear('Distribuidora Sur'))
    expect(e.codigo).toBe('sin_conexion')
  })
})

// RF-92 CP-75 (T-PC6-20, tanda 4a): preferencia de impuestos del proveedor.
//
// Contrato nuevo (frontend/src/lib/proveedores.ts):
//   FichaProveedor suma costoSinImpuestos: boolean, ivaPb: number, otrosImpuestosPb: number   // del GET (costo_sin_impuestos, iva_pb, otros_impuestos_pb)
//   DatosProveedor suma `impuestos?: { costoSinImpuestos; ivaPb; otrosImpuestosPb }` (opcional: sin él, guardar() manda el cuerpo de hoy y el PUT conserva)
//   ClienteProveedoresABM.guardarImpuestos(id: number, pref: { costoSinImpuestos; ivaPb; otrosImpuestosPb }): Promise<FichaProveedor>
//     // PUT /api/proveedores/{id}/impuestos {costo_sin_impuestos, iva_pb, otros_impuestos_pb} → 200 proveedor completo
describe('proveedores: preferencia de impuestos (RF-92)', () => {
  const conImpuestos = (id: number, costoSinImpuestos: boolean, ivaPb: number, otros: number) => ({
    ...proveedorJSON(id, 'Distribuidora Sur'),
    costo_sin_impuestos: costoSinImpuestos,
    iva_pb: ivaPb,
    otros_impuestos_pb: otros,
  })

  it('listarFichas mapea los tres campos nuevos', async () => {
    const { cliente } = fetchFalso({ estado: 200, cuerpo: [conImpuestos(3, true, 1050, 300), conImpuestos(4, false, 2100, 0)] })
    const l = await cliente.listarFichas(false)
    expect(l[0]).toMatchObject({ id: 3, costoSinImpuestos: true, ivaPb: 1050, otrosImpuestosPb: 300 })
    expect(l[1]).toMatchObject({ id: 4, costoSinImpuestos: false, ivaPb: 2100, otrosImpuestosPb: 0 })
  })

  it('campos nuevos con tipo inválido → error genérico', async () => {
    for (const mal of [{ costo_sin_impuestos: 'si' }, { iva_pb: '2100' }, { otros_impuestos_pb: 1.5 }]) {
      const { cliente } = fetchFalso({ estado: 200, cuerpo: [{ ...conImpuestos(3, true, 1050, 300), ...mal }] })
      const e = await cliente.listarFichas(false).catch((x: unknown) => x)
      expect((e as ErrorApi).codigo, JSON.stringify(mal)).toBe('error_interno')
    }
  })

  it('listarActivos y crear siguen devolviendo {id, nombre, activo} aunque el GET traiga los campos nuevos (pago Y)', async () => {
    const a = fetchFalso({ estado: 200, cuerpo: [conImpuestos(3, true, 1050, 300)] })
    expect(await a.cliente.listarActivos()).toEqual([{ id: 3, nombre: 'Distribuidora Sur', activo: true }])
    const b = fetchFalso({ estado: 201, cuerpo: conImpuestos(9, false, 2100, 0) })
    expect(await b.cliente.crear('Distribuidora Sur')).toEqual({ id: 9, nombre: 'Distribuidora Sur', activo: true })
    expect(b.llamadas[0].cuerpo).toEqual({ nombre: 'Distribuidora Sur', cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null })
  })

  it('guardar sin impuestos manda el cuerpo de hoy (el PUT conserva lo guardado)', async () => {
    const { cliente, llamadas } = fetchFalso({ estado: 200, cuerpo: conImpuestos(3, true, 1050, 300) })
    await cliente.guardar(3, { nombre: 'Distribuidora Sur', cuit: null, telefono: null, contacto: null, diasVisita: null, notas: null })
    expect(llamadas[0].cuerpo).toEqual({ nombre: 'Distribuidora Sur', cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null })
  })

  it('guardar con impuestos manda los tres juntos', async () => {
    const { cliente, llamadas } = fetchFalso({ estado: 201, cuerpo: conImpuestos(9, true, 2100, 300) })
    await cliente.guardar(null, {
      nombre: 'Distribuidora Sur',
      cuit: null,
      telefono: null,
      contacto: null,
      diasVisita: null,
      notas: null,
      impuestos: { costoSinImpuestos: true, ivaPb: 2100, otrosImpuestosPb: 300 },
    })
    expect(llamadas[0]).toMatchObject({
      ruta: '/api/proveedores',
      metodo: 'POST',
      cuerpo: { nombre: 'Distribuidora Sur', costo_sin_impuestos: true, iva_pb: 2100, otros_impuestos_pb: 300 },
    })
  })

  it('guardarImpuestos: PUT /api/proveedores/{id}/impuestos con los tres campos → proveedor completo', async () => {
    const { cliente, llamadas } = fetchFalso({ estado: 200, cuerpo: conImpuestos(3, true, 1050, 300) })
    const p = await cliente.guardarImpuestos(3, { costoSinImpuestos: true, ivaPb: 1050, otrosImpuestosPb: 300 })
    expect(llamadas).toEqual([
      { ruta: '/api/proveedores/3/impuestos', metodo: 'PUT', cuerpo: { costo_sin_impuestos: true, iva_pb: 1050, otros_impuestos_pb: 300 } },
    ])
    expect(p).toMatchObject({ id: 3, nombre: 'Distribuidora Sur', costoSinImpuestos: true, ivaPb: 1050, otrosImpuestosPb: 300 })
  })

  it('guardarImpuestos: 400 y 404 llegan como ErrorApi con el mensaje de la API; sin conexión también', async () => {
    const a = fetchFalso({ estado: 400, cuerpo: { error: { codigo: 'datos_invalidos', mensaje: 'Los otros impuestos van de 0 a 100 %.' } } })
    const e1 = await a.cliente.guardarImpuestos(3, { costoSinImpuestos: true, ivaPb: 2100, otrosImpuestosPb: 20_000 }).catch((x: unknown) => x)
    expect(e1).toBeInstanceOf(ErrorApi)
    expect((e1 as ErrorApi).message).toBe('Los otros impuestos van de 0 a 100 %.')
    const b = fetchFalso({ estado: 404, cuerpo: { error: { codigo: 'no_existe', mensaje: 'Eso no existe.' } } })
    const e2 = await b.cliente.guardarImpuestos(99, { costoSinImpuestos: false, ivaPb: 2100, otrosImpuestosPb: 0 }).catch((x: unknown) => x)
    expect((e2 as ErrorApi).estado).toBe(404)
    const c = fetchFalso(new TypeError('fallo de red'))
    const e3 = await c.cliente.guardarImpuestos(3, { costoSinImpuestos: false, ivaPb: 2100, otrosImpuestosPb: 0 }).catch((x: unknown) => x)
    expect((e3 as ErrorApi).codigo).toBe('sin_conexion')
  })
})
