// Lo que se lee del catálogo para la lista, la ficha y el escáner (RF-23, RF-30). Usa los clientes de la PC.
// El Cajero nunca recibe el costo: el backend lo saca y acá, además, no se guarda.
import { ErrorApi, type Api } from '../../lib/api'
import { formatearKg, formatearKgCorto, formatearPantalla, precioCada100g } from '../../lib/dinero'
import { crearClienteEtiquetas } from '../../lib/etiquetasApi'
import { crearClienteEAN } from '../../lib/ean'
import { diaMesDeFecha } from '../../lib/fechaAR'
import { crearClienteFaltantes, type NivelFaltante } from '../../lib/faltantesApi'
import { restarDias, fechaEnAR } from '../../lib/periodo'
import { crearClienteProductos, type Producto } from '../../lib/productosApi'
import type { Rol } from './apiCelular'

/** En el celular los importes van siempre con los centavos, como en las láminas. */
export function plata(centavos: number): string {
  return formatearPantalla(centavos) + (centavos % 100 === 0 ? ',00' : '')
}

export function precioVisible(p: { pesable: boolean; precio: number | null }): string {
  if (p.precio === null) return p.pesable ? 'Sin precio por kilo' : 'Sin precio fijo'
  return p.pesable ? `${plata(p.precio)} el kilo` : plata(p.precio)
}

export const los100g = (porKilo: number): string => `${plata(precioCada100g(porKilo))} los 100 g`

/** «gana 34 %» sobre el costo, con enteros. */
export function ganancia(precio: number, costo: number): string {
  const dif = precio - costo
  const pct = Math.floor((200 * Math.abs(dif) + costo) / (2 * costo))
  return dif < 0 ? `pierde ${pct} %` : `gana ${pct} %`
}

/** «hoy», «ayer» o «el 22/12», en hora de Buenos Aires. */
export function cuando(iso: string, ahora: Date = new Date()): string {
  const dia = fechaEnAR(new Date(iso))
  const hoy = fechaEnAR(ahora)
  if (dia === hoy) return 'hoy'
  if (dia === restarDias(hoy, 1)) return 'ayer'
  return `el ${diaMesDeFecha(dia)}`
}

export interface Renglon {
  id: number
  nombre: string
  detalle: string
  precio: string
  /** Salió de la copia guardada (RF-24). */
  deCopia?: Date
}

export interface Ficha {
  id: number
  nombre: string
  pesable: boolean
  sinPrecioFijo: boolean
  precio: number | null
  /** Solo para el Dueño y el Encargado, con costo cargado; si no, null. */
  costo: number | null
  /** La ganancia y el precio sugerido, solo para el Dueño (RN-30). */
  conGanancia: boolean
  codigo: string | null
  /** Cuántas unidades trae cada código de barras. */
  packs: Record<string, number>
  rubro: string
  stock: string | null
  grupo: { nombre: string; cantidad: number } | null
  etiqueta: { pendiente: true } | { pendiente: false; impresaEn: string } | null
  oferta: string | null
  anterior: string | null
  /** Cuándo cambió el precio por última vez, si se sabe. */
  cambioEn?: string
  faltante: { desde: string; nivel: NivelFaltante } | null
  categoriaId: number
  /** La ruta de la foto; null: no tiene, o no se sabe porque salió de la copia. */
  foto: string | null
  /** Los dos, solo para el Dueño; si no, null. */
  proveedor: string | null
  vendido7: string | null
  /** Salió de la copia guardada, de cuándo es (RF-24): no se puede cambiar nada. */
  deCopia?: Date
}

const precioDe = (p: Producto): number | null => (p.tipo === 'PESABLE' ? p.precioKgCentavos : p.tipo === 'NORMAL' ? p.precioVentaCentavos : null)

interface OfertaConsultor {
  precio_oferta_centavos?: number | null
  oferta_cantidad?: { cantidad: number; precio_centavos: number } | null
  oferta_escalera?: { cantidad_desde: number; precio_centavos: number } | null
}

export function crearCatalogo(api: Api, rol: Rol) {
  const productos = crearClienteProductos(api)
  const etiquetas = crearClienteEtiquetas(api)
  const faltantes = crearClienteFaltantes(api)
  const ean = crearClienteEAN(api)

  /** Un dato de más que no contesta no deja la ficha sin abrir. */
  const siSePuede = <T>(p: Promise<T>): Promise<T | null> => p.catch(() => null)

  async function rubros() {
    const [rs, cs] = await Promise.all([productos.listarRubros(), productos.listarCategorias()])
    return { rubros: rs, categorias: cs }
  }

  const rubroDe = (r: Awaited<ReturnType<typeof rubros>> | null, categoriaId: number): string => {
    const c = r?.categorias.find((x) => x.id === categoriaId)
    return r?.rubros.find((x) => x.id === c?.rubroId)?.nombre ?? ''
  }

  const consultar = (codigo: string, origen: 'lector' | 'teclado') =>
    api.pedir<{ producto: OfertaConsultor & { producto_id: number; nombre: string } }>(
      'GET',
      `/api/caja/consultor/${encodeURIComponent(codigo)}?origen=${origen}`,
    )

  async function etiquetaDe(id: number): Promise<Ficha['etiqueta']> {
    if ((await etiquetas.pendientes()).some((e) => e.productoId === id)) return { pendiente: true }
    const impresas = await api.pedir<Array<{ producto_id: number; impresa_en: string | null }>>(
      'GET',
      `/api/etiquetas?estado=IMPRESA&producto_id=${id}`,
    )
    const fechas = impresas.filter((e) => e.producto_id === id && e.impresa_en !== null).map((e) => e.impresa_en as string)
    const ultima = fechas.sort().at(-1)
    return ultima === undefined ? null : { pendiente: false, impresaEn: ultima }
  }

  async function precioAnterior(id: number): Promise<{ texto: string; cambioEn: string } | null> {
    const h = await api.pedir<Array<{ fecha: string; precio_anterior_centavos: number | null }>>('GET', `/api/productos/${id}/historial-precios`)
    const ultimo = [...h].sort((a, b) => a.fecha.localeCompare(b.fecha)).at(-1)
    if (!ultimo || ultimo.precio_anterior_centavos === null) return null
    return { texto: `${plata(ultimo.precio_anterior_centavos)} hasta el ${diaMesDeFecha(fechaEnAR(new Date(ultimo.fecha)))}`, cambioEn: ultimo.fecha }
  }

  return {
    rubros,
    consultar,

    async listar(texto: string): Promise<Renglon[]> {
      const todos: Producto[] = []
      let desdeId: number | undefined
      do {
        const pagina = await productos.listar(texto === '' ? { desdeId } : { buscar: texto })
        todos.push(...pagina)
        desdeId = texto === '' && pagina.length === 500 ? pagina[pagina.length - 1].id : undefined
      } while (desdeId !== undefined)
      if (texto === '') todos.sort((a, b) => a.nombre.localeCompare(b.nombre, 'es'))
      const r = await siSePuede(rubros())
      return todos.map((p) => ({
        id: p.id,
        nombre: p.nombre,
        detalle: [p.codigoPrincipal ?? p.codigoGenerico ?? (p.plu === null ? null : String(p.plu)), rubroDe(r, p.categoriaId)]
          .filter(Boolean)
          .join(' · '),
        precio: precioVisible({ pesable: p.tipo === 'PESABLE', precio: precioDe(p) }),
      }))
    },

    async ficha(id: number): Promise<Ficha> {
      const p = await productos.ver(id)
      const [codigos, r, etiqueta, anterior, anotados, resumen] = await Promise.all([
        siSePuede(productos.codigos(id)),
        siSePuede(rubros()),
        siSePuede(etiquetaDe(id)),
        siSePuede(precioAnterior(id)),
        siSePuede(faltantes.listar()),
        rol === 'DUENO'
          ? siSePuede(api.pedir<{ vendido_7_dias_milesimas?: number }>('GET', `/api/productos/${id}/ventas-resumen`))
          : null,
      ])
      const vendido = resumen?.vendido_7_dias_milesimas
      const codigo = codigos?.[0]?.codigo ?? p.codigoGenerico ?? (p.plu === null ? null : String(p.plu))
      const c = codigo === null ? null : await siSePuede(consultar(codigo, codigos?.length ? 'lector' : 'teclado'))
      const o = c?.producto
      const oferta = !o || o.producto_id !== id
        ? null
        : o.oferta_cantidad
          ? `${o.oferta_cantidad.cantidad} × ${plata(o.oferta_cantidad.precio_centavos)}`
          : o.oferta_escalera
            ? `${o.oferta_escalera.cantidad_desde} o más: ${plata(o.oferta_escalera.precio_centavos)} c/u`
            : o.precio_oferta_centavos != null
              ? plata(o.precio_oferta_centavos)
              : 'Ninguna vigente'
      const pesable = p.tipo === 'PESABLE'
      const marca = anotados?.find((f) => f.productoId === id)
      let stock: string | null = null
      // Al Encargado no se le muestra el stock (lámina 04f).
      if (p.stockMilesimas !== null && rol !== 'ENCARGADO') {
        const saldo = p.stockMilesimas < 0 ? `-${formatearKg(-p.stockMilesimas)}` : formatearKg(p.stockMilesimas)
        stock = pesable ? saldo : `${p.stockMilesimas / 1000} u`
        if (rol === 'DUENO' && p.stockMinimo != null) stock += ` · avisar con ${pesable ? formatearKgCorto(p.stockMinimo * 1000) : p.stockMinimo}`
      }
      return {
        id: p.id,
        nombre: p.nombre,
        pesable,
        sinPrecioFijo: p.tipo === 'PRECIO_LIBRE',
        precio: precioDe(p),
        costo: rol !== 'CAJERO' && p.costoCentavos > 0 ? p.costoCentavos : null,
        conGanancia: rol === 'DUENO',
        codigo,
        packs: Object.fromEntries((codigos ?? []).map((x) => [x.codigo, x.unidadesPorPack])),
        rubro: rubroDe(r, p.categoriaId),
        stock,
        grupo: p.grupoPrecio ? { nombre: p.grupoPrecio.nombre, cantidad: p.grupoPrecio.cantidadProductos } : null,
        etiqueta,
        oferta,
        anterior: anterior?.texto ?? null,
        ...(anterior ? { cambioEn: anterior.cambioEn } : {}),
        faltante: marca ? { desde: marca.anotadoEn, nivel: marca.nivel } : null,
        categoriaId: p.categoriaId,
        foto: p.fotoUrl,
        proveedor: rol === 'DUENO' ? (p.proveedorNombre ?? null) : null,
        vendido7: typeof vendido !== 'number' ? null : pesable ? formatearKg(vendido) : `${vendido / 1000} u`,
      }
    },

    /** El nombre que las fuentes de códigos le dan a uno sin cargar, o null. Nunca falla (RF-12). */
    async nombrePorCodigo(codigo: string): Promise<string | null> {
      const r = await siSePuede(ean.consultar(codigo))
      return r?.estado === 'encontrado' && r.nombre.trim() !== '' ? r.nombre.trim() : null
    },

    /** El primer código que exista, o null si no está cargado. */
    async porCodigo(codigos: string[], origen: 'lector' | 'teclado'): Promise<{ id: number; nombre: string; codigo: string } | null> {
      for (const codigo of codigos) {
        try {
          const { producto } = await consultar(codigo, origen)
          return { id: producto.producto_id, nombre: producto.nombre, codigo }
        } catch (e) {
          if (!(e instanceof ErrorApi) || e.codigo !== 'codigo_inexistente') throw e
        }
      }
      return null
    },

    anotarFaltante: (id: number, nivel: NivelFaltante) => faltantes.anotar(id, nivel),
    quitarFaltante: (id: number) => faltantes.quitar(id),
    pendientes: () => etiquetas.pendientes(),
  }
}

export type Catalogo = ReturnType<typeof crearCatalogo>
