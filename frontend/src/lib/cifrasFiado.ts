// Cifras del panel de fiado (T-DIS-03, tanda 4). Todo en centavos enteros, sin float; el «supera» es el de
// superaLimiteFiado (lib/cobro.ts), así el aviso y la validación del cobro no pueden discrepar. El backend valida igual.
import { superaLimiteFiado } from './cobro'

export interface CifrasFiado {
  debeHoyCentavos: number
  estaCompraCentavos: number
  vaADeberCentavos: number
  /** Lo que queda hasta el límite; null si no hay tope o si ya lo supera. */
  leQuedanCentavos: number | null
  sinTope: boolean
  supera: boolean
}

export function cifrasFiado(cliente: { saldoCentavos: number; limiteCentavos: number }, montoFiadoCentavos: number): CifrasFiado {
  const monto = Number.isSafeInteger(montoFiadoCentavos) && montoFiadoCentavos > 0 ? montoFiadoCentavos : 0
  const vaADeber = cliente.saldoCentavos + monto
  const sinTope = !(cliente.limiteCentavos > 0)
  const supera = superaLimiteFiado(cliente, monto)
  return {
    debeHoyCentavos: cliente.saldoCentavos,
    estaCompraCentavos: monto,
    vaADeberCentavos: vaADeber,
    leQuedanCentavos: sinTope || supera ? null : cliente.limiteCentavos - vaADeber,
    sinTope,
    supera,
  }
}
