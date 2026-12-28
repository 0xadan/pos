import { fechaEnAR } from './fechaAR'

/** Hoy en Buenos Aires, como AAAA-MM-DD (nunca el día de la máquina). `ahora` se inyecta en pruebas. */
export function hoyLocal(ahora: Date = new Date()): string {
  return fechaEnAR(ahora)
}

/** Las dos fechas completas: al tipear el año, el campo pasa por 0002, 0020… */
export function periodoCompleto(desde: string, hasta: string): boolean {
  return [desde, hasta].every((f) => Number(f.slice(0, 4)) >= 2000)
}

export { fechaCorta, fechaHoraAR, hoyAR } from './fechaAR'
