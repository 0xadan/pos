// El catálogo de las pantallas, que sin conexión contesta con la copia guardada (RF-24). Lo que escribe (faltantes,
// etiquetas, precio) sigue pidiendo conexión.
import { ErrorApi } from '../../lib/api'
import type { Catalogo, Ficha, Renglon } from './fichaCelular'

/** El código del error de un producto que no está guardado. */
export const NO_ESTA = 'no_esta_en_la_copia'

export interface ConsultaCopia {
  readonly hay: boolean
  listar(texto: string): Renglon[]
  ficha(id: number): Ficha | null
  porCodigo(codigos: string[], origen: 'lector' | 'teclado'): { id: number; nombre: string; codigo: string } | null
}

export function catalogoConCopia(base: Catalogo, copia: ConsultaCopia, sinRed: () => boolean, alCortar: () => void): Catalogo {
  async function con<T>(enLinea: () => Promise<T>, guardado: () => T): Promise<T> {
    if (sinRed() && copia.hay) return guardado()
    try {
      return await enLinea()
    } catch (e) {
      if (!(e instanceof ErrorApi) || e.codigo !== 'sin_conexion') throw e
      // Se cortó recién: la franja tiene que decirlo.
      alCortar()
      if (!copia.hay) throw e
      return guardado()
    }
  }
  return {
    ...base,
    listar: (texto) => con(() => base.listar(texto), () => copia.listar(texto)),
    porCodigo: (codigos, origen) => con(() => base.porCodigo(codigos, origen), () => copia.porCodigo(codigos, origen)),
    ficha: (id) =>
      con(
        () => base.ficha(id),
        () => {
          const f = copia.ficha(id)
          if (f === null) throw new ErrorApi(NO_ESTA, 'Este producto no está en los datos de este celular.', 0)
          return f
        },
      ),
    nombrePorCodigo: (codigo) => (sinRed() ? Promise.resolve(null) : base.nombrePorCodigo(codigo)),
  }
}
