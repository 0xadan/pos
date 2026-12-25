// Resultados del consultor V por nombre (T-DIS-04 carril D, lienzo Precio; RF-30): cuando el texto coincide con
// varios productos, la lista para elegir. La escribe operacionesCaja (consultarPrecio) y la lee ModalConsultor,
// sin pasar por CajaPC (que le pasa ↑/↓ y Enter). Elegir una fila muestra su ficha con los mismos datos (no hay otra consulta).
import type { FilaBusqueda, OrigenConsulta } from '../lib/busqueda'

function crearConsultorNombre() {
  let resultados = $state<FilaBusqueda[]>([])
  let hayMas = $state(false)
  /** Texto que trajo la lista: si el campo cambió, Enter consulta lo nuevo en vez de elegir. */
  let consultado = ''
  let marcada = $state(-1)
  let elegida = $state<FilaBusqueda | null>(null)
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
    /** Fila marcada con ↑/↓ (la primera al llegar la lista); -1 sin lista. */
    get marcada(): number {
      return marcada
    },
    /** Producto elegido de la lista, con Enter o tocándolo. */
    get elegida(): FilaBusqueda | null {
      return elegida
    },
    mover(delta: -1 | 1): void {
      if (elegida === null && resultados.length > 0) marcada = Math.max(0, Math.min(resultados.length - 1, marcada + delta))
    },
    elegir(i: number): void {
      elegida = resultados[i] ?? null
    },
    /** Enter: elige la fila marcada; false = no hay lista a la vista o el texto cambió (hay que consultar). */
    elegirMarcada(texto: string): boolean {
      if (elegida !== null || marcada < 0 || texto.trim() !== consultado.trim()) return false
      this.elegir(marcada)
      return elegida !== null
    },
    fijar(texto: string, r: FilaBusqueda[], mas: boolean): void {
      consultado = texto
      marcada = r.length > 0 ? 0 : -1
      elegida = null
      resultados = r
      hayMas = mas
    },
    limpiar(): void {
      consultado = ''
      marcada = -1
      elegida = null
      resultados = []
      hayMas = false
      origen = 'teclado'
    },
  }
}

export const consultorNombre = crearConsultorNombre()
