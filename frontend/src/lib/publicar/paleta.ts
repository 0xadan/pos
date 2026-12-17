// Colores de las piezas, sacados de los dibujos Almacén (Pieza*.dc.html). Excepción a «solo tokens»: es la imagen
// que se exporta para redes, no la interfaz (T-PC5-02).
import type { Plantilla } from './plantillas'

export interface Paleta {
  fondo: string
  /** Nombre del comercio. */
  comercio: string
  /** Sello «OFERTA» / «FIN DE SEMANA». */
  sello: string
  selloTexto: string
  /** Círculo detrás de la foto (o tarjeta de la Grilla). */
  disco: string
  /** Onda inferior. */
  onda: string
  /** Título, precio y «Antes» sobre la onda. */
  tinta: string
  /** Píldora «Ahorrás». */
  pildora: string
  pildoraTexto: string
  /** Banda de vigencia. */
  banda: string
  bandaTexto: string
  /** Círculo del «+» del Combo. */
  mas: string
  /** Texto de los rótulos bajo cada círculo del Combo. */
  rotulo: string
}

const CREMA = '#FFF8E8'
const TINTA = '#20251F'
const VERDE = '#123F33'
const AMARILLO = '#FFD34D'
const ROJO = '#D8412F'
const BORDO = '#6E1B34'
const NARANJA = '#F08A4B'
const RUBOR = '#FFF1E2'

export const PALETAS: Record<Plantilla, Paleta> = {
  unica: { fondo: VERDE, comercio: CREMA, sello: AMARILLO, selloTexto: TINTA, disco: AMARILLO, onda: CREMA, tinta: VERDE, pildora: ROJO, pildoraTexto: '#FFFFFF', banda: AMARILLO, bandaTexto: TINTA, mas: ROJO, rotulo: TINTA },
  combo: { fondo: AMARILLO, comercio: TINTA, sello: ROJO, selloTexto: '#FFFFFF', disco: '#FFF3C9', onda: VERDE, tinta: CREMA, pildora: ROJO, pildoraTexto: '#FFFFFF', banda: ROJO, bandaTexto: '#FFFFFF', mas: ROJO, rotulo: TINTA },
  grilla: { fondo: '#F6E9CF', comercio: TINTA, sello: AMARILLO, selloTexto: TINTA, disco: '#FFFFFF', onda: VERDE, tinta: CREMA, pildora: ROJO, pildoraTexto: '#FFFFFF', banda: AMARILLO, bandaTexto: TINTA, mas: ROJO, rotulo: TINTA },
  finde: { fondo: BORDO, comercio: RUBOR, sello: NARANJA, selloTexto: TINTA, disco: NARANJA, onda: RUBOR, tinta: BORDO, pildora: ROJO, pildoraTexto: '#FFFFFF', banda: NARANJA, bandaTexto: TINTA, mas: ROJO, rotulo: RUBOR },
}
