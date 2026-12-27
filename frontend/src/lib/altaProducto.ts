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
  valor: { desde: number; datos: DatosProducto } | null
}

/** Margen por el redondeo de las fechas del servidor. */
const MARGEN_MS = 2000

/** El que quedó creado por el alta perdida: mismo nombre, tipo y precio, sin códigos y creado desde ese intento. */
async function buscarCreado(api: ClienteProductos, previo: NonNullable<AltaPendiente['valor']>): Promise<Producto | undefined> {
  const d = previo.datos
  const lista = await api.listar({ texto: d.nombre })
  return lista.find(
    (p) =>
      p.nombre === d.nombre.trim() &&
      p.tipo === d.tipo &&
      p.precioVentaCentavos === (d.precioVentaCentavos ?? null) &&
      p.precioKgCentavos === (d.precioKgCentavos ?? null) &&
      (p.codigoPrincipal ?? null) === null &&
      Date.parse(p.createdAt) >= previo.desde - MARGEN_MS,
  )
}

/** Crea el producto sin repetir un alta que ya entró y cuya respuesta se perdió (el backend no acepta clave). */
async function crearSinRepetir(e: EntradaAlta, datos: DatosProducto): Promise<Producto> {
  const previo = e.pendiente?.valor ?? null
  if (previo !== null && previo.datos.nombre === datos.nombre) {
    const hallado = await buscarCreado(e.productosApi, previo)
    if (hallado !== undefined) {
      const igual = JSON.stringify(datos) === JSON.stringify(previo.datos)
      const p = igual ? hallado : await e.productosApi.modificar(hallado.id, datos)
      if (e.pendiente) e.pendiente.valor = null
      return p
    }
  }
  const desde = Date.now()
  try {
    const p = await e.productosApi.crear(datos)
    if (e.pendiente) e.pendiente.valor = null
    return p
  } catch (x) {
    if (e.pendiente && x instanceof ErrorApi && x.codigo === 'sin_conexion') {
      e.pendiente.valor = previo?.datos.nombre === datos.nombre ? previo : { desde, datos }
    }
    throw x
  }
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
