// Precio, alta y etiquetas desde el celular (RF-15, RF-23, HU-09). Nada queda en cola ni se reintenta solo.
// Los errores son el ErrorApi de la API, sin envolver.
import { ErrorApi, type Api } from '../../lib/api'
import { crearClienteModelosEtiqueta, pngABase64, sirvePara, soloPesables, type DatosEtiqueta, type ModeloEtiqueta } from '../../lib/modelosEtiquetaApi'
import type { ApiCelular } from './apiCelular'
import { crearSolicitud } from './solicitud'

/** La impresora está lejos y 7 etiquetas tardan más que un pedido común. */
export const ESPERA_IMPRIMIR_MS = 15_000

export interface Encolada {
  id: number
  yaEstaba: boolean
}

export interface CambioDePrecio {
  productoId: number
  precioCentavos: number
  precioVistoCentavos: number
  confirmarGrupo?: boolean
}

export interface AltaCelular {
  codigo?: string
  nombre: string
  precioCentavos: number
  categoriaId: number
  marca?: string
  /** RF-92: sin IVA para sumar (0), el costo ya es el final. Solo Dueño y Encargado. */
  costoCentavos?: number
  costoIvaPb?: number
  costoOtrosImpuestosPb?: number
  /** «AAAA-MM-DD»; sin fecha no se manda (RF-36). */
  venceEl?: string
}

export interface Impresion {
  impresas: number[]
  fallidaId: number | null
  mensaje: string
  /** Algo salió con la clásica y no con el modelo elegido en la PC. */
  aviso?: string
}

/** El PNG de una etiqueta con modelo: la rasterización de la PC, que se carga solo al imprimir. */
type Dibujar = (svg: string, altoPx: number, datos: DatosEtiqueta) => Promise<Uint8Array>
const dibujarComoLaPC: Dibujar = async (...p) => (await import('../../lib/etiquetaModeloRaster')).etiquetaAPng(...p)

/** El servidor acepta hasta 20 por pedido. */
const tandas = <T>(l: T[]): T[][] => Array.from({ length: Math.ceil(l.length / 20) }, (_, i) => l.slice(i * 20, i * 20 + 20))
const sinConexion = (e: unknown): boolean => e instanceof ErrorApi && e.codigo === 'sin_conexion'

export function crearProductosCelular(api: Pick<ApiCelular, 'pedir'>, nuevaClave: () => string, dibujar: Dibujar = dibujarComoLaPC) {
  const delPrecio = crearSolicitud(nuevaClave)
  const delAlta = crearSolicitud(nuevaClave)
  // Se cortó una impresión: antes de repetirla se mira qué sigue en la cola.
  let cortado = false

  const modelos = crearClienteModelosEtiqueta({
    pedir: (metodo: string, ruta: string, cuerpo?: unknown) =>
      api.pedir(metodo, ruta, cuerpo, ruta.endsWith('/imprimir-modelo') ? { esperaMs: ESPERA_IMPRIMIR_MS } : undefined),
  } as Api)

  /** El predeterminado; null si es la clásica o no se puede saber cuál es. */
  async function predeterminado(): Promise<ModeloEtiqueta | null> {
    try {
      const m = (await modelos.listar()).find((x) => x.predeterminado)
      return m && !m.clasica ? m : null
    } catch (e) {
      if (sinConexion(e)) throw e
      return null
    }
  }

  /** Como la PC (PestanaEtiquetas): con el modelo lo que sirve, y el resto con la clásica. */
  async function mandar(ids: number[], impresas: number[]): Promise<Omit<Impresion, 'impresas'>> {
    const m = await predeterminado()
    let clasicas = ids
    let aviso = ''
    if (m !== null) {
      const datos: DatosEtiqueta[] = []
      for (const t of tandas(ids)) datos.push(...(await modelos.datos(t)))
      // La que no vuelve ya no está en la cola.
      impresas.push(...ids.filter((id) => !datos.some((d) => d.etiqueta_id === id)))
      const sirven = datos.filter((d) => sirvePara(m, d.pesable))
      clasicas = datos.filter((d) => !sirvePara(m, d.pesable)).map((d) => d.etiqueta_id!)
      if (clasicas.length > 0) aviso = `El modelo «${m.nombre}» no sirve para ${soloPesables(m) ? 'lo que va por unidad' : 'lo que va por kilo'}: salió con la clásica.`
      const dibujo = sirven.length > 0 ? await modelos.ver(m.id) : null
      const lotes = tandas(sirven)
      for (let i = 0; i < lotes.length; i++) {
        const caer = () => {
          clasicas = [...lotes.slice(i).flat().map((d) => d.etiqueta_id!), ...clasicas]
          aviso = `El modelo «${m.nombre}» no se pudo armar: salió con la clásica.`
        }
        const imagenes = []
        try {
          if (dibujo === null || dibujo.svg === null || dibujo.alto_px === null) throw new Error('modelo sin dibujo')
          for (const d of lotes[i]) imagenes.push({ id: d.etiqueta_id!, version: d.version, png: pngABase64(await dibujar(dibujo.svg, dibujo.alto_px, d)) })
        } catch {
          caer()
          break
        }
        try {
          const r = await modelos.imprimirModelo(m.id, imagenes)
          impresas.push(...r.impresas)
          if (r.fallida_id !== null) return { fallidaId: r.fallida_id, mensaje: r.mensaje, aviso }
        } catch (e) {
          // El servidor revisa todo antes de mandar: no salió ninguna.
          if (!(e instanceof ErrorApi && (e.codigo === 'imagen_invalida' || e.codigo === 'imagen_muy_grande'))) throw e
          caer()
          break
        }
      }
    }
    if (clasicas.length === 0) return { fallidaId: null, mensaje: '', aviso }
    const r = await api.pedir<{ impresas: number[]; fallida_id: number | null; mensaje?: string }>(
      'POST',
      '/api/etiquetas/imprimir',
      { ids: clasicas },
      { esperaMs: ESPERA_IMPRIMIR_MS },
    )
    impresas.push(...r.impresas)
    return { fallidaId: r.fallida_id ?? null, mensaje: r.mensaje ?? '', aviso }
  }

  return {
    async encolarEtiqueta(productoId: number): Promise<Encolada> {
      const r = await api.pedir<{ id: number; ya_estaba?: boolean }>('POST', '/api/etiquetas', { producto_id: productoId })
      // Sin el dato se da por hecho que estaba: «Deshacer» nunca descarta una de más.
      return { id: r.id, yaEstaba: r.ya_estaba !== false }
    },

    async deshacerEtiqueta(et: Encolada): Promise<void> {
      if (!et.yaEstaba) await api.pedir('POST', `/api/etiquetas/${et.id}/descartar`)
    },

    async cambiarPrecio(c: CambioDePrecio) {
      const datos = {
        precio_centavos: c.precioCentavos,
        precio_visto_centavos: c.precioVistoCentavos,
        ...(c.confirmarGrupo === true ? { confirmar_grupo: true } : {}),
      }
      const clave = delPrecio.clave({ producto: c.productoId, ...datos })
      const r = await api.pedir<{
        precio_antes_centavos: number
        productos_cambiados: number
        etiqueta_id: number | null
        etiqueta_ids?: number[]
      }>('POST', `/api/celular/productos/${c.productoId}/precio`, { ...datos, clave_solicitud: clave })
      delPrecio.cerrar()
      return {
        precioAntesCentavos: r.precio_antes_centavos,
        productosCambiados: r.productos_cambiados,
        etiquetaId: r.etiqueta_id,
        /** Con grupo de precio, las de todos los que cambiaron. */
        etiquetaIds: r.etiqueta_ids ?? (r.etiqueta_id === null ? [] : [r.etiqueta_id]),
      }
    },

    /** RF-40: costo más el margen de la categoría, calculado por el servidor. Solo el Dueño; sin costo, nada. */
    async precioSugerido(costoCentavos: number | null, categoriaId: number): Promise<number | null> {
      if (costoCentavos === null) return null
      try {
        const r = await api.pedir<{ precio_centavos: number }>('POST', '/api/catalogo/precio-sugerido', {
          costo_centavos: costoCentavos,
          categoria_id: categoriaId,
        })
        return Number.isSafeInteger(r.precio_centavos) && r.precio_centavos > 0 ? r.precio_centavos : null
      } catch {
        return null
      }
    },

    async crearProducto(a: AltaCelular): Promise<{ etiquetaId: number | null; productoId?: number }> {
      const datos = {
        ...(a.codigo ? { codigo: a.codigo } : {}),
        nombre: a.nombre,
        precio_centavos: a.precioCentavos,
        categoria_id: a.categoriaId,
        ...(a.marca ? { marca: a.marca } : {}),
        ...(a.costoCentavos === undefined ? {} : { costo_centavos: a.costoCentavos, costo_iva_pb: a.costoIvaPb ?? 0 }),
        ...(a.costoCentavos === undefined || a.costoOtrosImpuestosPb === undefined ? {} : { costo_otros_impuestos_pb: a.costoOtrosImpuestosPb }),
        ...(a.venceEl ? { vence_el: a.venceEl } : {}),
      }
      const r = await api.pedir<{ producto?: { id: number }; etiqueta_id: number | null }>('POST', '/api/celular/productos', {
        ...datos,
        clave_solicitud: delAlta.clave(datos),
      })
      delAlta.cerrar()
      return { etiquetaId: r.etiqueta_id, ...(r.producto ? { productoId: r.producto.id } : {}) }
    },

    /** «+5 %», «+10 %», «+15 %»: el precio lo calcula el servidor, con el múltiplo (RF-40). */
    async precioSubido(productoId: number, porcentajePb: number, precioDesdeCentavos: number): Promise<number> {
      const r = await api.pedir<{ precio_centavos: number }>('POST', `/api/celular/productos/${productoId}/precio-subido`, {
        porcentaje_pb: porcentajePb,
        precio_desde_centavos: precioDesdeCentavos,
      })
      if (!Number.isSafeInteger(r?.precio_centavos) || r.precio_centavos <= 0) throw new ErrorApi('respuesta_invalida', 'No se pudo calcular. El precio no cambió.', 0)
      return r.precio_centavos
    },

    async imprimirEtiquetas(ids: number[]): Promise<Impresion> {
      let faltan = ids
      if (cortado) {
        const cola = new Set((await api.pedir<Array<{ id: number }>>('GET', '/api/etiquetas')).map((e) => e.id))
        faltan = ids.filter((id) => cola.has(id))
      }
      const impresas = ids.filter((id) => !faltan.includes(id))
      const salidas = impresas.length
      if (faltan.length === 0) {
        cortado = false
        return { impresas, fallidaId: null, mensaje: '' }
      }
      try {
        const { aviso, ...r } = await mandar(faltan, impresas)
        cortado = false
        return { impresas, ...r, ...(aviso ? { aviso } : {}) }
      } catch (e) {
        if (sinConexion(e) || impresas.length > salidas) cortado = true
        throw e
      }
    },
  }
}

export type ProductosCelular = ReturnType<typeof crearProductosCelular>
