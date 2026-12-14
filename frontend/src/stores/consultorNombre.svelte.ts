// Resultados del consultor V por nombre (T-DIS-04 carril D, lienzo Precio; RF-30): cuando el texto coincide con
// varios productos, la lista para elegir. La escribe operacionesCaja (consultarPrecio) y la lee ModalConsultor,
// sin pasar por CajaPC. Elegir una fila muestra su ficha con los mismos datos (no hay otra consulta).
import type { FilaBusqueda } from '../lib/busqueda'

function crearConsultorNombre() {
  let resultados = $state<FilaBusqueda[]>([])
  let hayMas = $state(false)
  return {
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
    },
  }
}

export const consultorNombre = crearConsultorNombre()
