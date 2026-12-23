// Lista de impuestos de compra (RF-92), compartida por la ficha, el alta de la caja y Configuración: se pide una vez
// y se vuelve a pedir cuando el Dueño la cambia.
import { crearClienteImpuestosCompra, type ImpuestoCompra } from '../lib/impuestosCompra'
import { api } from './sesion.svelte'

const estado = $state<{ lista: ImpuestoCompra[]; cargada: boolean }>({ lista: [], cargada: false })
let enCurso: Promise<void> | null = null

export const impuestosCompra = {
  get lista(): ImpuestoCompra[] {
    return estado.lista
  },
  get cargada(): boolean {
    return estado.cargada
  },
  /** Pide la lista si todavía no está; un error deja la lista vacía (el costo se carga como final). */
  cargar(): Promise<void> {
    if (estado.cargada) return Promise.resolve()
    enCurso ??= crearClienteImpuestosCompra(api)
      .listar()
      .then(
        (l) => {
          estado.lista = l
          estado.cargada = true
        },
        () => undefined,
      )
      .finally(() => (enCurso = null))
    return enCurso
  },
  fijar(l: ImpuestoCompra[]): void {
    estado.lista = l
    estado.cargada = true
  },
}
