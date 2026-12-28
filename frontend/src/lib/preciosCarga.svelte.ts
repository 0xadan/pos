// La carga de «Precios sin cambiar» (RF-76, HU-19): páginas de un plazo, sin mezclarlas con las de otro.
import { FILAS_POR_PEDIDO } from './panelControl'
import type { crearClientePrecios, ProductoDesactualizado } from './preciosDesactualizadosApi'
import { crearVigencia } from './vigencia'

export function crearCargaPrecios(cliente: Pick<ReturnType<typeof crearClientePrecios>, 'obtener'>, alErrorMas: () => void) {
  const vigencia = crearVigencia()
  let filas = $state<ProductoDesactualizado[]>([])
  let total = $state<number | null>(null)
  let dias = $state(0)
  let error = $state(false)
  let cargando = $state(false)
  let cargandoMas = $state(false)
  // Una página siguiente que falló: lo ya cargado se conserva y el error va abajo, con «Reintentar».
  let errorMas = $state(false)
  // El plazo de las filas que se ven (null: el configurado) y el que se pidió último.
  let delasFilas: number | null = null
  let elegido: number | null = null

  async function cargar(): Promise<void> {
    const token = vigencia.nueva()
    const plazo = elegido
    error = false
    errorMas = false
    cargando = true
    try {
      const r = await cliente.obtener(0, FILAS_POR_PEDIDO, undefined, plazo ?? undefined)
      if (!vigencia.esVigente(token)) return
      filas = r.productos
      total = r.total
      dias = r.dias
      delasFilas = plazo
    } catch {
      if (!vigencia.esVigente(token)) return
      error = true
    } finally {
      if (vigencia.esVigente(token)) cargando = false
    }
  }

  async function verMas(): Promise<void> {
    if (cargandoMas || cargando) return
    const token = vigencia.nueva()
    cargandoMas = true
    errorMas = false
    try {
      const r = await cliente.obtener(filas.length, FILAS_POR_PEDIDO, undefined, delasFilas ?? undefined)
      if (!vigencia.esVigente(token)) return
      // Una página sin nada nuevo corta el pedido en cadena de los filtros.
      const nuevas = r.productos.filter((p) => !filas.some((f) => f.productoId === p.productoId))
      filas = [...filas, ...nuevas]
      total = nuevas.length === 0 ? filas.length : r.total
      dias = r.dias
    } catch {
      if (!vigencia.esVigente(token)) return
      alErrorMas()
      errorMas = true
    } finally {
      cargandoMas = false
    }
  }

  return {
    get filas() { return filas },
    get total() { return total },
    get dias() { return dias },
    get error() { return error },
    get errorMas() { return errorMas },
    get cargando() { return cargando },
    get cargandoMas() { return cargandoMas },
    cargar,
    verMas,
    elegirPlazo(d: number): Promise<void> {
      elegido = d
      return cargar()
    },
    /** Vuelve a pedir el plazo elegido último (el que falló). */
    reintentar: cargar,
    invalidar: () => vigencia.invalidar(),
  }
}
