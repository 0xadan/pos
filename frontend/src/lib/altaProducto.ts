// Alta de producto con todo lo que la acompaña (RF-12, RF-56, RF-93): crea el producto (con el grupo elegido si ya existe),
// le agrega el código leído, crea el grupo nuevo con el producto adentro y sube o baja la foto elegida. Si falla algo de
// lo que va después del producto, el producto queda creado y se devuelve el aviso (nunca se pierde lo ya guardado).
import type { FotoAlta } from './fotoAlta.svelte'
import type { AvisoFoto } from './fotoProducto'
import type { ClienteFotos } from './fotosApi'
import type { EleccionGrupoAlta } from './grupoPrecio'
import { mensajeGrupo, type ClienteGruposPrecio } from './gruposPrecioApi'
import type { ClienteProductos, DatosProducto, Producto } from './productosApi'

export interface EntradaAlta {
  productosApi: ClienteProductos
  gruposApi: ClienteGruposPrecio
  fotos: ClienteFotos
  foto: FotoAlta
  datos: DatosProducto
  codigo: string
  grupo: EleccionGrupoAlta | null
  /** Mensaje de un error cualquiera (ya en castellano). */
  mensaje: (e: unknown) => string
}

export interface ResultadoAlta {
  producto: Producto
  /** «El producto se guardó, pero el código no: …» (o el grupo); null si todo salió bien. */
  error: string | null
  avisoFoto: AvisoFoto | null
}

export async function crearProductoCompleto(e: EntradaAlta): Promise<ResultadoAlta> {
  const datos = e.grupo?.id != null ? { ...e.datos, grupoPrecioId: e.grupo.id } : e.datos
  const p = await e.productosApi.crear(datos)
  let error: string | null = null
  const c = e.codigo.trim()
  if (c !== '') {
    await e.productosApi.agregarCodigo(p.id, { codigo: c, unidadesPorPack: 1, precioPackCentavos: null }).catch((x) => {
      error = `El producto se guardó, pero el código no: ${e.mensaje(x)}`
    })
  }
  if (e.grupo !== null && e.grupo.id === null) {
    await e.gruposApi.crear(e.grupo.nombre, p.id).catch((x) => {
      error = `El producto se guardó, pero el grupo no: ${mensajeGrupo(x)}`
    })
  }
  const r = await e.foto.aplicar(e.fotos, p)
  const producto = e.grupo !== null ? await e.productosApi.ver(p.id).catch(() => r.producto) : r.producto
  return { producto, error, avisoFoto: r.aviso }
}
