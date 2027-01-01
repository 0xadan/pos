// Alta de producto con todo lo que la acompaña (RF-12, RF-56, RF-93): crea el producto (con el grupo elegido si ya existe),
// le agrega el código leído, crea el grupo nuevo con el producto adentro y sube o baja la foto elegida. Si falla algo de
// lo que va después del producto, el producto queda creado y se devuelve el aviso (nunca se pierde lo ya guardado).
import { ErrorApi } from './api'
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
  /** F-043: lo mandado en un alta cuya respuesta se perdió; lo guarda el formulario entre un «Guardar» y el otro. */
  pendiente?: AltaPendiente
}

export interface AltaPendiente {
  /** La clave de solicitud del alta y cada juego de datos que se mandó con ella sin saber si entró. */
  valor: { clave: string; enviados: DatosProducto[] } | null
}

const esRepetida = (x: unknown): boolean => x instanceof ErrorApi && x.codigo === 'clave_repetida'
/** El servidor contestó que no: seguro que no se guardó. Cualquier otra falla deja la duda. */
const esRechazo = (x: unknown): boolean => x instanceof ErrorApi && x.estado >= 400 && x.estado < 500

/** El producto que ya se creó con esa clave: repetir lo mismo que se mandó lo devuelve, sin crear otro. */
async function recuperarCreado(api: ClienteProductos, previo: NonNullable<AltaPendiente['valor']>): Promise<Producto | null> {
  for (const d of previo.enviados) {
    try {
      return await api.crear(d, previo.clave)
    } catch (x) {
      if (!esRepetida(x)) throw x
    }
  }
  return null
}

/**
 * Crea el producto sin repetir un alta que ya entró y cuya respuesta se perdió: el reintento lleva la misma clave. Si
 * entretanto cambiaron los datos del formulario, se corrige el que ya está creado.
 */
async function crearSinRepetir(e: EntradaAlta, datos: DatosProducto): Promise<Producto> {
  const previo = e.pendiente?.valor ?? { clave: crypto.randomUUID(), enviados: [] }
  let p: Producto
  try {
    p = await e.productosApi.crear(datos, previo.clave)
  } catch (x) {
    if (!esRepetida(x)) {
      if (e.pendiente && !esRechazo(x)) e.pendiente.valor = { ...previo, enviados: [...previo.enviados, datos] }
      throw x
    }
    const creado = await recuperarCreado(e.productosApi, previo)
    if (creado === null) throw x
    p = await e.productosApi.modificar(creado.id, datos)
  }
  if (e.pendiente) e.pendiente.valor = null
  return p
}

export interface ResultadoAlta {
  producto: Producto
  /** «El producto se guardó, pero el código no: …» (o el grupo); null si todo salió bien. */
  error: string | null
  avisoFoto: AvisoFoto | null
}

export async function crearProductoCompleto(e: EntradaAlta): Promise<ResultadoAlta> {
  const datos = e.grupo?.id != null ? { ...e.datos, grupoPrecioId: e.grupo.id } : e.datos
  const p = await crearSinRepetir(e, datos)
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
