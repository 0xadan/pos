// T-DIS-23 (RF-93, CP-77, CP-79, RN-21): rutas, cuerpos y mensajes del cliente de grupos de precio.
// Respuestas mapeadas a camelCase (contrato de lib/gruposPrecioApi.ts).
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { MENSAJE_GENERICO } from './api'
import { crearClienteGruposPrecio, esConfirmarGrupo, esPrecioDistinto, mensajeGrupo } from './gruposPrecioApi'

function json(estado: number, cuerpo: unknown): Response {
  return new Response(estado === 204 ? null : JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } })
}

function cliente(...respuestas: Response[]) {
  const f = vi.fn(async (_u: RequestInfo | URL, _i?: RequestInit) => {
    const r = respuestas.shift()
    if (!r) throw new Error('sin respuestas')
    return r
  })
  return { f, c: crearClienteGruposPrecio(crearApi({ fetch: f as unknown as typeof fetch })) }
}

const G = {
  id: 7,
  nombre: 'Coca-Cola 1,5 L',
  costo_centavos: 185_000,
  costo_real: true,
  margen_pb: 3500,
  precio_venta_centavos: 250_000,
  cantidad_productos: 3,
  created_at: '2026-12-19T10:00:00Z',
  updated_at: '2026-12-19T10:00:00Z',
}
const cuerpo = (f: ReturnType<typeof cliente>['f'], i = 0) => JSON.parse(String(f.mock.calls[i][1]?.body))

describe('gruposPrecioApi: rutas y cuerpos', () => {
  it('listar: GET /api/grupos-precio y con ?buscar= (RF-93)', async () => {
    const { f, c } = cliente(json(200, { grupos: [{ ...G, productos_muestra: ['Original', 'Zero', 'Light'] }] }), json(200, { grupos: [] }))
    const l = await c.listar()
    expect(l[0]).toMatchObject({ id: 7, nombre: 'Coca-Cola 1,5 L', precioVentaCentavos: 250_000, costoCentavos: 185_000, margenPb: 3500, cantidadProductos: 3, productosMuestra: ['Original', 'Zero', 'Light'] })
    await c.listar('coca')
    expect(f.mock.calls[0][0]).toBe('/api/grupos-precio')
    expect(f.mock.calls[1][0]).toBe('/api/grupos-precio?buscar=coca')
    expect(f.mock.calls[0][1]?.method).toBe('GET')
  })

  it('listar: grupo vacío trae precio, costo y margen nulos', async () => {
    const { c } = cliente(json(200, { grupos: [{ ...G, costo_centavos: null, precio_venta_centavos: null, margen_pb: null, cantidad_productos: 0, productos_muestra: [] }] }))
    expect((await c.listar())[0]).toMatchObject({ precioVentaCentavos: null, costoCentavos: null, margenPb: null, cantidadProductos: 0 })
  })

  it('ver: GET /api/grupos-precio/7 con los productos del grupo', async () => {
    const { f, c } = cliente(json(200, { ...G, productos: [{ id: 1, nombre: 'Coca-Cola Original 1,5 L', codigo_principal: '7790895000430', precio_venta_centavos: 250_000, costo_centavos: 185_000, stock_milesimas: 14_000 }] }))
    const g = await c.ver(7)
    expect(f.mock.calls[0][0]).toBe('/api/grupos-precio/7')
    expect(g.productos[0]).toMatchObject({ id: 1, codigoPrincipal: '7790895000430', precioVentaCentavos: 250_000, stockMilesimas: 14_000 })
  })

  it('crear (07b): POST con nombre y producto_id', async () => {
    const { f, c } = cliente(json(201, G))
    await c.crear('Coca-Cola 1,5 L sin azúcar', 12)
    expect(f.mock.calls[0][0]).toBe('/api/grupos-precio')
    expect(f.mock.calls[0][1]?.method).toBe('POST')
    expect(cuerpo(f)).toEqual({ nombre: 'Coca-Cola 1,5 L sin azúcar', producto_id: 12 })
  })

  it('crear (12): sin producto no manda producto_id', async () => {
    const { f, c } = cliente(json(201, G))
    await c.crear('Cerveza Quilmes lata 473 ml')
    expect(cuerpo(f)).toEqual({ nombre: 'Cerveza Quilmes lata 473 ml' })
  })

  it('modificar (CP-77): PUT con precio en centavos y confirmar_grupo', async () => {
    const { f, c } = cliente(json(200, G))
    await c.modificar(7, { nombre: 'Coca-Cola 1,5 L', precioVentaCentavos: 280_000, confirmarGrupo: true })
    expect(f.mock.calls[0][0]).toBe('/api/grupos-precio/7')
    expect(f.mock.calls[0][1]?.method).toBe('PUT')
    expect(cuerpo(f)).toMatchObject({ nombre: 'Coca-Cola 1,5 L', precio_venta_centavos: 280_000, confirmar_grupo: true })
  })

  it('modificar: solo renombrar manda confirmar_grupo falso', async () => {
    const { f, c } = cliente(json(200, G))
    await c.modificar(7, { nombre: 'Otro nombre', confirmarGrupo: false })
    expect(cuerpo(f)).toMatchObject({ nombre: 'Otro nombre', confirmar_grupo: false })
    expect(cuerpo(f)).not.toHaveProperty('precio_venta_centavos')
  })

  // RF-93 CP-77 P1: el costo del grupo viaja en centavos, solo o junto al precio; el 0 es un costo válido y no se omite.
  it('modificar (P1): costo solo manda costo_centavos y no precio', async () => {
    const { f, c } = cliente(json(200, G))
    await c.modificar(7, { nombre: 'Coca-Cola 1,5 L', costoCentavos: 190_000, confirmarGrupo: true })
    expect(cuerpo(f)).toEqual({ nombre: 'Coca-Cola 1,5 L', costo_centavos: 190_000, confirmar_grupo: true })
  })

  it('modificar (P1): costo y precio juntos', async () => {
    const { f, c } = cliente(json(200, G))
    await c.modificar(7, { nombre: 'Coca-Cola 1,5 L', precioVentaCentavos: 280_000, costoCentavos: 200_000, confirmarGrupo: true })
    expect(cuerpo(f)).toEqual({ nombre: 'Coca-Cola 1,5 L', precio_venta_centavos: 280_000, costo_centavos: 200_000, confirmar_grupo: true })
  })

  it('modificar (P1/P2): costo 0 se manda (no es «sin costo»)', async () => {
    const { f, c } = cliente(json(200, G))
    await c.modificar(7, { nombre: 'Coca-Cola 1,5 L', precioVentaCentavos: 150_000, costoCentavos: 0, confirmarGrupo: true })
    expect(cuerpo(f)).toHaveProperty('costo_centavos', 0)
  })

  it('modificar (P1): renombrar con el mismo precio y costo no confirma y manda los importes tal cual', async () => {
    const { f, c } = cliente(json(200, G))
    await c.modificar(7, { nombre: 'Coca 1,5 L', precioVentaCentavos: 250_000, costoCentavos: 185_000, confirmarGrupo: false })
    expect(cuerpo(f)).toEqual({ nombre: 'Coca 1,5 L', precio_venta_centavos: 250_000, costo_centavos: 185_000, confirmar_grupo: false })
  })

  it('borrar: DELETE /api/grupos-precio/7 (204)', async () => {
    const { f, c } = cliente(json(204, null))
    await c.borrar(7)
    expect(f.mock.calls[0][0]).toBe('/api/grupos-precio/7')
    expect(f.mock.calls[0][1]?.method).toBe('DELETE')
  })

  it('sumar (CP-79): POST /productos con confirmar_diferencia', async () => {
    const { f, c } = cliente(json(200, { grupo: G, producto: { id: 12 } }), json(200, { ...G, producto: { id: 12 } }))
    await c.sumar(7, 12, false)
    // El servidor manda los campos del grupo en la raíz y el producto en «producto».
    expect((await c.sumar(7, 12, true)).cantidadProductos).toBe(3)
    expect(f.mock.calls[0][0]).toBe('/api/grupos-precio/7/productos')
    expect(f.mock.calls[0][1]?.method).toBe('POST')
    expect(cuerpo(f, 0)).toEqual({ producto_id: 12, confirmar_diferencia: false })
    expect(cuerpo(f, 1)).toEqual({ producto_id: 12, confirmar_diferencia: true })
  })

  it('sacar: DELETE /api/grupos-precio/7/productos/12', async () => {
    const { f, c } = cliente(json(200, G))
    await c.sacar(7, 12)
    expect(f.mock.calls[0][0]).toBe('/api/grupos-precio/7/productos/12')
    expect(f.mock.calls[0][1]?.method).toBe('DELETE')
  })

  it('un id inválido no sale a la red', async () => {
    const { f, c } = cliente()
    await expect(c.ver(0)).rejects.toThrow()
    expect(f).not.toHaveBeenCalled()
  })
})

describe('gruposPrecioApi: errores del contrato', () => {
  const err = (codigo: string, mensaje: string, estado = 409) => new ErrorApi(codigo, mensaje, estado)

  it('RF-93: muestra el mensaje del servidor tal cual para los 409 del contrato', () => {
    for (const [codigo, mensaje] of [
      ['grupo_repetido', 'Ya hay un grupo con ese nombre.'],
      ['grupo_vacio', 'El grupo no tiene productos: toma el precio del primero que sumes.'],
      ['grupo_con_productos', 'Sacá los productos antes de borrar el grupo.'],
      ['precio_distinto', 'Este producto tiene otro precio o costo que el grupo: confirmá para que tome el del grupo.'],
      ['solo_normales', 'Los pesables y los de precio libre no van en grupos.'],
      ['ya_en_grupo', 'Este producto ya está en el grupo «X». Sacalo primero.'],
      ['no_esta_en_grupo', 'Ese producto no está en este grupo.'],
    ] as const) {
      expect(mensajeGrupo(err(codigo, mensaje))).toBe(mensaje)
    }
  })

  it('RN-21: 403 sin_permiso: «El precio del grupo lo cambia solo el Dueño.»', () => {
    expect(mensajeGrupo(err('sin_permiso', 'El precio del grupo lo cambia solo el Dueño.', 403))).toBe('El precio del grupo lo cambia solo el Dueño.')
  })

  it('un error que no es de la API da el mensaje genérico', () => {
    expect(mensajeGrupo(new Error('boom'))).toBe(MENSAJE_GENERICO)
  })

  it('CP-79 y CP-77: se reconocen precio_distinto y confirmar_grupo', () => {
    expect(esPrecioDistinto(err('precio_distinto', 'x'))).toBe(true)
    expect(esPrecioDistinto(err('confirmar_grupo', 'x'))).toBe(false)
    expect(esConfirmarGrupo(err('confirmar_grupo', 'Este precio es del grupo «X»: confirmá el cambio de los 3 productos.'))).toBe(true)
    expect(esConfirmarGrupo(new Error('x'))).toBe(false)
  })

  it('el cliente deja pasar el ErrorApi con su código (precio_distinto)', async () => {
    const { c } = cliente(json(409, { error: { codigo: 'precio_distinto', mensaje: 'Este producto tiene otro precio o costo que el grupo: confirmá para que tome el del grupo.' } }))
    await expect(c.sumar(7, 12, false)).rejects.toMatchObject({ codigo: 'precio_distinto', estado: 409 })
  })
})
