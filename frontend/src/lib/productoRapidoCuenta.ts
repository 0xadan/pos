// Cuentas en pantalla del alta rápida (lienzo CajaProductoNuevo 00f4): costo final con IVA, ganancia y margen,
// y el precio que sale de un margen. Todo con enteros (centavos y puntos básicos); el backend valida el precio igual.

import { mensajeError } from './api'

/** IVA que se suma al costo: 0 = «Incluido». */
export type IvaPb = 0 | 2100 | 1050
export const OPCIONES_IVA: readonly { pb: IvaPb; texto: string }[] = [
  { pb: 0, texto: 'Incluido' },
  { pb: 2100, texto: '+ 21 %' },
  { pb: 1050, texto: '+ 10,5 %' },
]

/** Costo más IVA, redondeado al centavo (mitad lejos de cero). */
export function costoFinalCentavos(costoCentavos: number, ivaPb: IvaPb): number {
  return Math.floor((costoCentavos * (10_000 + ivaPb) + 5_000) / 10_000)
}

/** Margen sobre el costo final en puntos básicos, al `pasoPb` más cercano (100 = % entero, 10 = un decimal; mitad hacia arriba); null sin costo o sin precio. */
export function margenPb(precioCentavos: number, costoFinal: number, pasoPb: 100 | 10 = 100): number | null {
  if (costoFinal <= 0 || precioCentavos <= 0) return null
  return Math.floor(((precioCentavos - costoFinal) * (10_000 / pasoPb) + Math.floor(costoFinal / 2)) / costoFinal) * pasoPb
}

/** Margen como se escribe: hasta 4 cifras y un decimal; el punto vale como coma («12.5» → «12,5»). */
export function margenDesdeTexto(texto: string): string {
  const [enteros, ...resto] = texto.replace(/[^0-9.,]/g, '').split(/[.,]/)
  if (resto.length === 0) return enteros.slice(0, 4)
  return `${enteros.slice(0, 4) || '0'},${resto.join('').slice(0, 1)}`
}

/**
 * Precio desde el margen (RF-40): lo calcula el backend, como en la ficha, con el múltiplo de redondeo y el piso en el
 * costo. Vale solo la respuesta del último pedido; `descartar` la suelta (precio escrito a mano).
 */
export function crearPrecioDesdeMargen(deps: {
  precioSugerido: (costoCentavos: number, categoriaId: number | null, margenPb: number) => Promise<{ precioCentavos: number }>
  poner: (precioCentavos: number) => void
  fallar: (mensaje: string) => void
}): { calcular(costoCentavos: number, margenPb: number | null, categoriaId: number | null): void; descartar(): void; terminar(): Promise<void> | null } {
  let numero = 0
  let pendiente: Promise<void> | null = null
  return {
    calcular(costoCentavos, margenPb, categoriaId): void {
      const mio = ++numero
      pendiente = null
      if (margenPb === null || costoCentavos <= 0) return
      const pedido: Promise<void> = deps.precioSugerido(costoCentavos, categoriaId, margenPb).then(
        (s) => {
          if (mio !== numero) return
          pendiente = null
          deps.poner(s.precioCentavos)
        },
        (e: unknown) => {
          if (mio !== numero) return
          pendiente = null
          deps.fallar(mensajeError(e))
        },
      )
      pendiente = pedido
    },
    descartar(): void {
      numero++
      pendiente = null
    },
    /** Lo que falta esperar antes de guardar; null si no hay nada en camino. */
    terminar: () => pendiente,
  }
}

/**
 * «Enter» del alta rápida: espera todo lo que falte para que el precio a la vista sea el que corresponde. `cerrar` (Esc,
 * Volver o desmontar) hace que una espera en curso ya no guarde nada.
 */
export function crearConfirmacion(d: {
  /** Lo que está en camino; null si no hay nada. Si resuelve false, no se guarda. */
  falta: () => Promise<unknown> | null
  /** Deja que la pantalla se ponga al día después de cada respuesta. */
  asentar: () => Promise<void>
  confirmar: () => void
}): { confirmar(): Promise<void>; cerrar(): void } {
  let cerrada = false
  let esperando = false
  return {
    async confirmar() {
      if (cerrada || esperando) return
      esperando = true
      try {
        let p: Promise<unknown> | null
        while ((p = d.falta()) !== null) {
          const r = await p
          if (cerrada || r === false) return
          await d.asentar()
          if (cerrada) return
        }
        d.confirmar()
      } finally {
        esperando = false
      }
    },
    cerrar() {
      cerrada = true
    },
  }
}

/** Hay un margen escrito y el costo con impuestos todavía no llegó: el precio anterior no vale. */
export function precioSinCalcular(margenPedido: number | null, costoCentavos: number, costoFinal: number): boolean {
  return margenPedido !== null && costoCentavos > 0 && costoFinal <= 0
}

export function faltaParaGuardar(
  precioEnCamino: Promise<void> | null,
  margenPedido: number | null,
  costoCentavos: number,
  costoFinal: number,
  costoConIva: { terminar(): Promise<boolean> | null },
): Promise<unknown> | null {
  if (precioEnCamino !== null) return precioEnCamino
  return precioSinCalcular(margenPedido, costoCentavos, costoFinal) ? costoConIva.terminar() : null
}

/** Pausa antes de pedir el costo con impuestos mientras se escribe. */
const PAUSA_COSTO_MS = 250

/**
 * Costo con impuestos del alta rápida (lo calcula el backend). Vale solo la respuesta de lo último programado;
 * `terminar` lo pide sin esperar la pausa (o lo reintenta si había fallado) y resuelve false si falla.
 */
export function crearCostoConIva(d: {
  calcular: (costoCentavos: number, ivaPb: number) => Promise<number>
  poner: (clave: string, centavos: number) => void
  fallar: (mensaje: string) => void
}): { programar(clave: string, costoCentavos: number, ivaPb: number): () => void; terminar(): Promise<boolean> | null; descartar(): void } {
  let numero = 0
  let reloj: ReturnType<typeof setTimeout> | undefined
  let lanzar: (() => Promise<boolean>) | null = null
  return {
    programar(clave, costoCentavos, ivaPb) {
      const mio = ++numero
      let enCurso: Promise<boolean> | null = null
      const pedir = (): Promise<boolean> => {
        clearTimeout(reloj)
        enCurso ??= d.calcular(costoCentavos, ivaPb).then(
          (c) => {
            if (mio === numero) d.poner(clave, c)
            return true
          },
          (e: unknown) => {
            if (mio !== numero) return true
            enCurso = null
            d.fallar(mensajeError(e))
            return false
          },
        )
        return enCurso
      }
      lanzar = pedir
      clearTimeout(reloj)
      reloj = setTimeout(() => void pedir(), PAUSA_COSTO_MS)
      const mia = reloj
      return () => clearTimeout(mia)
    },
    terminar: () => lanzar?.() ?? null,
    descartar() {
      numero++
      clearTimeout(reloj)
      lanzar = null
    },
  }
}
