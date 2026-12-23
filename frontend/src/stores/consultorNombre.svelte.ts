// Resultados del consultor V por nombre (T-DIS-04 carril D, lienzo Precio; RF-30): cuando el texto coincide con
// varios productos, la lista para elegir. La escribe operacionesCaja (consultarPrecio) y la lee ModalConsultor,
// sin pasar por CajaPC. Elegir una fila muestra su ficha con los mismos datos (no hay otra consulta).
import type { FilaBusqueda, OrigenConsulta } from '../lib/busqueda'

function crearConsultorNombre() {
  let resultados = $state<FilaBusqueda[]>([])
  let hayMas = $state(false)
  /** Origen del código consultado: el consultor lo repite al pedir stock, grupo y oferta (RN-20). */
  let origen: OrigenConsulta = 'teclado'
  return {
    get origen(): OrigenConsulta {
      return origen
    },
    set origen(o: OrigenConsulta) {
      origen = o
    },
    get resultados(): FilaBusqueda[] {
      return resultados
    },
    get hayMas(): boolean {
      return hayMas
    },
    fijar(r: FilaBusqueda[], mas: boolean): void {
      resultados = r
      hayMas = mas
    },
    limpiar(): void {
      resultados = []
      hayMas = false
      origen = 'teclado'
    },
  }
}

export const consultorNombre = crearConsultorNombre()
