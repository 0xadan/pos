// Búsqueda de la lista de Productos con el mismo criterio que la caja (T-DIS-17; RF-87: tolerante a errores de
// tipeo, con sinónimos y por más vendidos). Puro, sin DOM ni HTTP. Las filas de la búsqueda traen menos datos
// que la tabla; se completan con la lista común (una sola consulta) y lo que falte queda en blanco.
import type { FilaBusqueda } from './busqueda'
import type { Producto } from './productosApi'
import type { ChipLista } from './productosVista'

/** ¿Con este texto y estos filtros la lista usa la búsqueda de la caja? Solo ve activos y no filtra por proveedor, categoría, rubro ni marca. */
export function usaBusquedaCaja(texto: string, chip: ChipLista, filtrosActivos: number, codigoLeido: boolean): boolean {
  return texto.trim() !== '' && chip !== 'bajas' && filtrosActivos === 0 && !codigoLeido
}

/** Producto con lo que sabe la búsqueda; el resto queda vacío (categoría 0, sin fecha de precio ni nota). */
export function productoDeFilaBusqueda(f: FilaBusqueda): Producto {
  return {
    id: f.productoId,
    referencia: f.referencia,
    nombre: f.nombre,
    marca: f.marca,
    categoriaId: 0,
    proveedorId: null,
    tipo: f.tipo,
    codigoGenerico: f.codigoGenerico,
    plu: f.plu,
    costoCentavos: 0,
    costoReal: false,
    precioVentaCentavos: f.precioVentaCentavos,
    precioKgCentavos: f.precioKgCentavos,
    margenEstimadoPb: null,
    precioActualizadoEn: '',
    activo: true,
    createdAt: '',
    updatedAt: '',
    deletedAt: null,
    fotoUrl: null,
    contenidoMilesimas: null,
    unidadContenido: null,
    notaVencimiento: null,
    codigoPrincipal: f.codigo,
    controlaStock: false,
    controlaStockEfectivo: f.controlaStockEfectivo,
    stockMilesimas: f.stockMilesimas,
  }
}

/** Filas de la búsqueda en su orden, completadas con la ficha de la lista común cuando está (fecha de precio, nota, categoría). */
export function filasDeBusqueda(filas: readonly FilaBusqueda[], completas: readonly Producto[], soloPesables: boolean): Producto[] {
  const porId = new Map(completas.map((p) => [p.id, p]))
  return filas
    .filter((f) => !soloPesables || f.tipo === 'PESABLE')
    .map((f) => {
      const c = porId.get(f.productoId)
      return c === undefined ? productoDeFilaBusqueda(f) : { ...c, codigoPrincipal: c.codigoPrincipal ?? f.codigo }
    })
}

/** Rubro por producto, de las filas de la búsqueda (la tabla lo saca de la categoría y la búsqueda no la trae). */
export function rubrosDeBusqueda(filas: readonly FilaBusqueda[]): Map<number, string> {
  return new Map(filas.map((f) => [f.productoId, f.rubroNombre]))
}
