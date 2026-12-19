// Grupo de precio en la ficha de producto (RF-93, ADR 0081), estado sin DOM: el grupo elegido en el alta, el detalle del
// grupo del producto (sus hermanos, para el aviso ámbar y la confirmación de CP-77) y el guardado que espera confirmación.
import { centavosAEntrada } from './dinero'
import type { CamposProducto } from './formProducto'
import { alTomaPrecioDelGrupo, type EleccionGrupoAlta } from './grupoPrecio'
import type { ClienteGruposPrecio, GrupoConProductos } from './gruposPrecioApi'
import type { DatosProducto } from './productosApi'

export class FichaGrupo {
  /** Alta: el grupo elegido en el modal, todavía sin producto. */
  alta = $state<EleccionGrupoAlta | null>(null)
  detalle = $state<GrupoConProductos | null>(null)
  /** Sube cuando el grupo cambió en el servidor: vuelve a pedir el detalle. */
  version = $state(0)
  /** Guardado de un producto agrupado que espera la confirmación de «Cambiar los N precios». */
  pendiente = $state<DatosProducto | null>(null)

  constructor(private readonly api: ClienteGruposPrecio) {}

  /** Para un `$effect`: pide el detalle del grupo (solo el Dueño) y devuelve cómo descartar una respuesta vieja. */
  seguir(grupoId: number | null, activo: boolean): () => void {
    void this.version
    if (grupoId === null || !activo) {
      this.detalle = null
      return () => {}
    }
    let vigente = true
    this.api.ver(grupoId).then(
      (g) => vigente && (this.detalle = g),
      () => vigente && (this.detalle = null),
    )
    return () => (vigente = false)
  }

  /** Alta: un grupo con productos copia su precio y costo (solo lectura); uno vacío o nuevo deja lo tipeado. Devuelve si copió. */
  elegirAlta(e: EleccionGrupoAlta | null, campos: CamposProducto): boolean {
    this.alta = e
    if (e === null || !alTomaPrecioDelGrupo(e)) return false
    campos.precio = centavosAEntrada(e.precioCentavos ?? 0)
    campos.costo = centavosAEntrada(e.costoCentavos ?? 0)
    return true
  }
}
