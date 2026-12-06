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
