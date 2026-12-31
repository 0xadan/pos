// T-AND1-02 tanda 2. RF-15 RF-23 HU-09 (riesgos R5 y R6, ajuste 11): precio, alta y etiquetas desde el celular.
//
// Contrato (frontend/src/celular/lib/productosCelular.ts):
//   crearProductosCelular(api: Pick<ApiCelular, 'pedir'>, nuevaClave: () => string): {
//     encolarEtiqueta(productoId): Promise<{ id: number; yaEstaba: boolean }>
//     deshacerEtiqueta(et: { id: number; yaEstaba: boolean }): Promise<void>
//     cambiarPrecio({ productoId, precioCentavos, precioVistoCentavos, confirmarGrupo? })
//       : Promise<{ precioAntesCentavos: number; productosCambiados: number; etiquetaId: number | null }>
//     crearProducto({ codigo?, nombre, precioCentavos, categoriaId, marca? }): Promise<{ etiquetaId: number | null }>
//     imprimirEtiquetas(ids): Promise<{ impresas: number[]; fallidaId: number | null; mensaje: string }>
//   }
// Los errores son el ErrorApi de la API, sin envolver.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { crearApiCelular } from './apiCelular'
import { crearProductosCelular } from './productosCelular'

type Respuesta = Response | 'sin_red' | 'colgado'
const json = (estado: number, cuerpo: unknown) => new Response(JSON.stringify(cuerpo), { status: estado })

const CLASICA = { id: 1, nombre: 'Clásica', clasica: true, para_pesables: true, predeterminado: true, marcas: [] }
/** Lo que contesta la lista de modelos (no se anota en `pedidos`); el armado por defecto es la clásica. */
let listaDeModelos: object[] = [CLASICA]

function armar(...respuestas: Respuesta[]) {
  const pedidos: Array<{ metodo: string; url: string; cuerpo: Record<string, unknown> | undefined }> = []
  const api = crearApiCelular({
    alNoVinculado: () => {},
    fetch: (async (url: RequestInfo | URL, init?: RequestInit) => {
      if (String(url) === '/api/etiquetas/modelos') return json(200, { modelos: listaDeModelos })
      pedidos.push({ metodo: init?.method ?? 'GET', url: String(url), cuerpo: init?.body === undefined ? undefined : JSON.parse(String(init.body)) })
      const r = respuestas.shift()
      if (r === undefined) throw new Error('pedido de más: ' + String(url))
      if (r === 'sin_red') throw new TypeError('sin red')
      if (r === 'colgado') {
        return new Promise<Response>((_, no) => init?.signal?.addEventListener('abort', () => no(new DOMException('corte', 'AbortError'))))
      }
      return r
    }) as typeof fetch,
  })
  let n = 0
  const dibujar = async (_svg: string, _alto: number, d: { etiqueta_id?: number }) => {
    if (fallaDibujo) throw new Error('sin canvas')
    return new Uint8Array([d.etiqueta_id!])
  }
  return { p: crearProductosCelular(api, () => `clave-${++n}`, dibujar), pedidos }
}

const precio = { productoId: 7, precioCentavos: 290_000, precioVistoCentavos: 250_000 }
const hecho = () => json(200, { producto: { id: 7 }, precio_antes_centavos: 250_000, productos_cambiados: 1, etiqueta_id: 31 })

let fallaDibujo = false
afterEach(() => {
  listaDeModelos = [CLASICA]
  fallaDibujo = false
})

describe('«Deshacer» de una etiqueta (R5)', () => {
  it('descarta solo la que se agregó recién', async () => {
    const { p, pedidos } = armar(json(201, { id: 31, ya_estaba: false }), new Response(null, { status: 204 }))
    const et = await p.encolarEtiqueta(7)
    expect(et).toMatchObject({ id: 31, yaEstaba: false })
    await p.deshacerEtiqueta(et)
    expect(pedidos.map((x) => [x.metodo, x.url])).toEqual([
      ['POST', '/api/etiquetas'],
      ['POST', '/api/etiquetas/31/descartar'],
    ])
    expect(pedidos[0].cuerpo).toEqual({ producto_id: 7 })
  })

  it('la que ya estaba en la cola no se toca', async () => {
    const { p, pedidos } = armar(json(201, { id: 31, ya_estaba: true }))
    await p.deshacerEtiqueta(await p.encolarEtiqueta(7))
    expect(pedidos).toHaveLength(1)
  })
})

describe('cambiar precio', () => {
  beforeEach(() => void vi.useFakeTimers())
  afterEach(() => void vi.useRealTimers())

  it('manda el precio visto y la clave, en centavos', async () => {
    const { p, pedidos } = armar(hecho())
    expect(await p.cambiarPrecio(precio)).toMatchObject({ precioAntesCentavos: 250_000, productosCambiados: 1, etiquetaId: 31 })
    expect(pedidos[0]).toEqual({
      metodo: 'POST',
      url: '/api/celular/productos/7/precio',
      cuerpo: { precio_centavos: 290_000, precio_visto_centavos: 250_000, clave_solicitud: 'clave-1' },
    })
  })

  it('sin señal no queda en cola ni se reintenta solo; al reintentar a mano va la misma clave', async () => {
    const { p, pedidos } = armar('sin_red', hecho(), hecho())
    await expect(p.cambiarPrecio(precio)).rejects.toMatchObject({ codigo: 'sin_conexion' })
    await vi.advanceTimersByTimeAsync(10 * 60_000)
    expect(pedidos).toHaveLength(1)
    await p.cambiarPrecio(precio)
    await p.cambiarPrecio(precio) // ya se supo que entró: es un cambio nuevo
    expect(pedidos.map((x) => x.cuerpo?.clave_solicitud)).toEqual(['clave-1', 'clave-1', 'clave-2'])
  })

  it('«precio_cambio» llega con el precio y la persona, para preguntar', async () => {
    const { p } = armar(json(409, { error: { codigo: 'precio_cambio', mensaje: 'x', precio_actual_centavos: 270_000, usuario: 'Marta' } }))
    await expect(p.cambiarPrecio(precio)).rejects.toMatchObject({
      codigo: 'precio_cambio',
      detalle: { precio_actual_centavos: 270_000, usuario: 'Marta' },
    })
  })

  it('confirmar el grupo se manda solo cuando se confirma', async () => {
    const { p, pedidos } = armar(hecho())
    await p.cambiarPrecio({ ...precio, confirmarGrupo: true })
    expect(pedidos[0].cuerpo).toMatchObject({ confirmar_grupo: true })
  })
})

describe('alta (R6)', () => {
  it('RF-36: el vencimiento va solo si se cargó, y cambiarlo es otro pedido', async () => {
    const { p, pedidos } = armar('sin_red', json(201, { producto: { id: 9 }, etiqueta_id: 40 }), json(201, { producto: { id: 10 }, etiqueta_id: 41 }))
    const datos = { nombre: 'Leche', precioCentavos: 235_000, categoriaId: 2 }
    await expect(p.crearProducto({ ...datos, venceEl: '2027-01-20' })).rejects.toMatchObject({ codigo: 'sin_conexion' })
    await p.crearProducto({ ...datos, venceEl: '2027-01-21' })
    await p.crearProducto({ ...datos, venceEl: undefined })
    expect(pedidos.map((x) => x.cuerpo?.vence_el)).toEqual(['2027-01-20', '2027-01-21', undefined])
    expect(pedidos[2].cuerpo).not.toHaveProperty('vence_el')
    expect(new Set(pedidos.map((x) => x.cuerpo?.clave_solicitud)).size).toBe(3)
  })
  it('el reintento tras un corte va con la misma clave', async () => {
    const { p, pedidos } = armar('sin_red', json(200, { producto: { id: 9 }, etiqueta_id: 40 }))
    const datos = { nombre: 'Pan casero', precioCentavos: 235_000, categoriaId: 2 }
    await expect(p.crearProducto(datos)).rejects.toMatchObject({ codigo: 'sin_conexion' })
    expect(await p.crearProducto(datos)).toMatchObject({ etiquetaId: 40 })
    expect(pedidos[0].cuerpo).toEqual({ nombre: 'Pan casero', precio_centavos: 235_000, categoria_id: 2, clave_solicitud: 'clave-1' })
    expect(pedidos[1]).toEqual(pedidos[0])
  })
})

describe('imprimir (ajuste 11)', () => {
  beforeEach(() => void vi.useFakeTimers())
  afterEach(() => void vi.useRealTimers())
  const sale = (...impresas: number[]) => json(200, { impresas, fallida_id: null, mensaje: '' })

  async function cortado(...despues: Respuesta[]) {
    const a = armar('colgado', ...despues)
    let fallo: string | null = null
    void a.p.imprimirEtiquetas([31, 32]).catch((e: { codigo: string }) => (fallo = e.codigo))
    await vi.advanceTimersByTimeAsync(14_999) // 7 etiquetas tardan más que los 8 s de siempre
    expect(fallo).toBeNull()
    await vi.advanceTimersByTimeAsync(1)
    expect(fallo).toBe('sin_conexion')
    return a
  }

  it('tras un corte mira la cola y manda solo las que siguen pendientes', async () => {
    const { p, pedidos } = await cortado(json(200, [{ id: 32 }, { id: 99 }]), sale(32))
    await p.imprimirEtiquetas([31, 32])
    expect(pedidos.slice(1).map((x) => [x.metodo, x.url, x.cuerpo])).toEqual([
      ['GET', '/api/etiquetas', undefined],
      ['POST', '/api/etiquetas/imprimir', { ids: [32] }],
    ])
  })

  it('si salieron todas, no vuelve a imprimir', async () => {
    const { p, pedidos } = await cortado(json(200, []))
    expect(await p.imprimirEtiquetas([31, 32])).toMatchObject({ fallidaId: null })
    expect(pedidos).toHaveLength(2)
  })

  it('sin corte no consulta la cola y devuelve cuál falló', async () => {
    const { p, pedidos } = armar(json(200, { impresas: [31], fallida_id: 32, mensaje: 'No se pudo imprimir.' }))
    expect(await p.imprimirEtiquetas([31, 32])).toEqual({ impresas: [31], fallidaId: 32, mensaje: 'No se pudo imprimir.' })
    expect(pedidos).toHaveLength(1)
  })
})

describe('precio de un grupo y precio sugerido', () => {
  it('las etiquetas para imprimir son todas las del grupo', async () => {
    const { p } = armar(json(200, { precio_antes_centavos: 250_000, productos_cambiados: 3, etiqueta_id: 31, etiqueta_ids: [31, 32, 33] }))
    expect((await p.cambiarPrecio(precio)).etiquetaIds).toEqual([31, 32, 33])
  })

  it('el sugerido lo calcula el servidor', async () => {
    const { p, pedidos } = armar(json(200, { precio_centavos: 500_000, margen_pb: 3000, multiplo_centavos: 5000 }))
    expect(await p.precioSugerido(362_000, 2)).toBe(500_000)
    expect(pedidos[0]).toEqual({ metodo: 'POST', url: '/api/catalogo/precio-sugerido', cuerpo: { costo_centavos: 362_000, categoria_id: 2 } })
  })

  it('sin costo cargado no se pide; si falla, no hay sugerido', async () => {
    const { p, pedidos } = armar('sin_red')
    expect(await p.precioSugerido(null, 2)).toBeNull()
    expect(pedidos).toHaveLength(0)
    expect(await p.precioSugerido(362_000, 2)).toBeNull()
  })
})

describe('imprimir con el modelo predeterminado, como la PC (RF-15)', () => {
  const ALMACEN = { id: 4, nombre: 'Góndola', clasica: false, para_pesables: false, predeterminado: true, marcas: ['nombre', 'precio'], alto_px: 200 }
  const dato = (id: number, pesable = false) => ({ etiqueta_id: id, producto_id: id + 100, pesable, textos: { nombre: 'x' }, precio_centavos: 1000, version: `v${id}` })
  const datos = (...d: object[]) => json(200, { etiquetas: d })
  const dibujo = () => json(200, { ...ALMACEN, svg: '<svg/>' })
  const salio = (...impresas: number[]) => json(200, { impresas, fallida_id: null, mensaje: '' })
  const rutas = (pedidos: Array<{ metodo: string; url: string }>) => pedidos.map((x) => `${x.metodo} ${x.url}`)

  beforeEach(() => void (listaDeModelos = [{ ...CLASICA, predeterminado: false }, ALMACEN]))

  it('manda la imagen armada; el pesable que no sirve sale con la clásica y se avisa', async () => {
    const { p, pedidos } = armar(datos(dato(31), dato(32, true)), dibujo(), salio(31), salio(32))
    const r = await p.imprimirEtiquetas([31, 32])
    expect(r).toEqual({ impresas: [31, 32], fallidaId: null, mensaje: '', aviso: 'El modelo «Góndola» no sirve para lo que va por kilo: salió con la clásica.' })
    expect(rutas(pedidos)).toEqual([
      'GET /api/etiquetas/datos?ids=31,32',
      'GET /api/etiquetas/modelos/4',
      'POST /api/etiquetas/imprimir-modelo',
      'POST /api/etiquetas/imprimir',
    ])
    expect(pedidos[2].cuerpo).toEqual({ modelo_id: 4, etiquetas: [{ id: 31, version: 'v31', png: btoa(String.fromCharCode(31)) }] })
    expect(pedidos[3].cuerpo).toEqual({ ids: [32] })
  })

  it('si el modelo no se puede armar, salen con la clásica y se avisa', async () => {
    fallaDibujo = true
    const { p, pedidos } = armar(datos(dato(31)), dibujo(), salio(31))
    expect((await p.imprimirEtiquetas([31])).aviso).toBe('El modelo «Góndola» no se pudo armar: salió con la clásica.')
    expect(pedidos.at(-1)).toMatchObject({ url: '/api/etiquetas/imprimir', cuerpo: { ids: [31] } })
  })

  it('si la impresora falla con el modelo, no sigue con la clásica', async () => {
    const { p, pedidos } = armar(datos(dato(31), dato(32, true)), dibujo(), json(200, { impresas: [], fallida_id: 31, mensaje: 'Sin papel.' }))
    expect(await p.imprimirEtiquetas([31, 32])).toMatchObject({ impresas: [], fallidaId: 31, mensaje: 'Sin papel.' })
    expect(pedidos).toHaveLength(3)
  })

  it('tras un corte mira la cola antes de volver a mandar', async () => {
    const { p, pedidos } = armar(datos(dato(31), dato(32)), dibujo(), 'sin_red', json(200, [{ id: 32 }]), datos(dato(32)), dibujo(), salio(32))
    await expect(p.imprimirEtiquetas([31, 32])).rejects.toMatchObject({ codigo: 'sin_conexion' })
    expect((await p.imprimirEtiquetas([31, 32])).impresas).toEqual([31, 32])
    expect(rutas(pedidos).slice(3, 5)).toEqual(['GET /api/etiquetas', 'GET /api/etiquetas/datos?ids=32'])
  })
})

describe('subir por porcentaje (RF-40)', () => {
  it('el precio lo calcula el servidor, desde el que se está viendo', async () => {
    const { p, pedidos } = armar(json(200, { precio_centavos: 510_000 }))
    expect(await p.precioSubido(7, 500, 485_000)).toBe(510_000)
    expect(pedidos[0]).toEqual({ metodo: 'POST', url: '/api/celular/productos/7/precio-subido', cuerpo: { porcentaje_pb: 500, precio_desde_centavos: 485_000 } })
  })

  it('sin respuesta, o con una rara, no hay precio', async () => {
    const { p } = armar('sin_red', json(200, {}))
    await expect(p.precioSubido(7, 500, 485_000)).rejects.toMatchObject({ codigo: 'sin_conexion' })
    await expect(p.precioSubido(7, 500, 485_000)).rejects.toMatchObject({ codigo: 'respuesta_invalida' })
  })
})

describe('alta con costo (T-AND1-04)', () => {
  it('manda el costo y el IVA, devuelve el producto y repite la clave si no hubo respuesta', async () => {
    const { p, pedidos } = armar('sin_red', json(201, { producto: { id: 44 }, etiqueta_id: 9 }))
    const alta = { nombre: 'Galletitas', precioCentavos: 235_000, categoriaId: 2, costoCentavos: 150_000, costoIvaPb: 2100 }
    await expect(p.crearProducto(alta)).rejects.toMatchObject({ codigo: 'sin_conexion' })
    expect(await p.crearProducto(alta)).toEqual({ etiquetaId: 9, productoId: 44 })
    expect(pedidos[1].cuerpo).toEqual({ nombre: 'Galletitas', precio_centavos: 235_000, categoria_id: 2, costo_centavos: 150_000, costo_iva_pb: 2100, clave_solicitud: 'clave-1' })
  })
})

describe('alta con otros impuestos (T-AND1-04)', () => {
  it('manda el neto, el IVA y los otros: el costo final lo arma el servidor', async () => {
    const enviados: unknown[] = []
    const api = {
      async pedir<T>(_m: string, _r: string, cuerpo?: unknown): Promise<T> {
        enviados.push(cuerpo)
        return { etiqueta_id: null } as T
      },
    }
    await crearProductosCelular(api, () => 'clave-x').crearProducto({ nombre: 'Galletitas', precioCentavos: 235_000, categoriaId: 2, costoCentavos: 120_000, costoIvaPb: 2100, costoOtrosImpuestosPb: 300 })
    expect(enviados[0]).toMatchObject({ costo_centavos: 120_000, costo_iva_pb: 2100, costo_otros_impuestos_pb: 300 })
  })
})

