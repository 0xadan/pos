// Período elegido en Informes, compartido entre sus pestañas (Ganancia, Control, Mermas…): cambiar de pestaña ya no
// lo pierde. Mientras nadie eligió, vale null y cada informe arranca con su período por defecto (Ventas y Control,
// hoy; Ganancia y Mermas, el mes). Vive en memoria: se va al recargar la pantalla. Solo guarda períodos completos y en orden.
import { periodoCompleto } from '../lib/fecha'
import { rangoInvertido } from '../lib/rangoFechas'

export interface PeriodoElegido {
  desde: string
  hasta: string
}

export function crearPeriodoInformes() {
  const estado = $state<{ periodo: PeriodoElegido | null }>({ periodo: null })
  return {
    get periodo(): PeriodoElegido | null {
      return estado.periodo
    },
    /** Recuerda el período; uno a medio escribir no se guarda. */
    guardar(desde: string, hasta: string): void {
      if (!periodoCompleto(desde, hasta) || rangoInvertido(desde, hasta)) return
      estado.periodo = { desde, hasta }
    },
    limpiar(): void {
      estado.periodo = null
    },
  }
}

export const periodoInformes = crearPeriodoInformes()
