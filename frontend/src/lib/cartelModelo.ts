// Modelos de cartel subidos por el Dueño en la galería del modal «Cartel» (RF-16, T-DIS-14, ADR 0078). Puro: sin
// DOM ni red. Los textos salen de `Partes` (calculadas en Go) con el formato único de la pantalla: no se hace plata.
import type { Partes } from './cartelesApi'
import { datosCartel } from './cartelesTextos'
import { esEpson, type Medio } from './cartelesModelos'
import { formatearPantalla } from './dinero'
import type { RellenoModelo } from './etiquetaModeloRaster'

/** Los modelos subidos van en la galería con este prefijo, para no chocar con las claves de los fijos. */
const PREFIJO = 'subido:'

export function idSubido(id: number): string {
  return `${PREFIJO}${id}`
}

/** El id del modelo subido de una clave de la galería, o null si es un modelo fijo. */
export function subidoDe(clave: string | null | undefined): number | null {
  if (clave == null || !clave.startsWith(PREFIJO)) return null
  const n = Number(clave.slice(PREFIJO.length))
  return Number.isSafeInteger(n) && n > 0 ? n : null
}

/** Los modelos subidos son para la Epson 80 mm: van en Góndola, Mostrador y Estante, no en la Vidriera (A4). */
export function vanEnMedio(medio: Medio): boolean {
  return esEpson(medio)
}

/** Textos de cada marca del cartel (las de `dominio.MarcasCartel` del backend). Lo que no aplica queda vacío. */
export function textosDeCartel(p: Partes): Record<string, string> {
  const d = datosCartel(p)
  const u = p.precio_unidad
  const kg = u?.unidad === 'KG' ? u : null
  const l = u?.unidad === 'L' ? u : null
  const importe = (c: number | null): string => (c === null ? '' : formatearPantalla(c))
  const uno = p.productos.length === 1 ? p.productos[0] : null
  return {
    nombre: d.nombre,
    // Por kilo son siempre los del kilo: el modelo puede no llevar la unidad y los 100 g tienen su marca (propuesta 0130).
    precio: importe(p.precio_centavos),
    precio_antes: importe(p.antes_centavos),
    ahorro: importe(p.ahorro_centavos),
    porcentaje: d.pct ?? '',
    condicion: p.condicion ?? (p.banda !== '' ? p.banda : ''),
    vigencia: p.vigencia.texto,
    precio_kilo: kg ? formatearPantalla(kg.por_unidad_centavos) : '',
    precio_100g: kg ? formatearPantalla(kg.por_100_centavos) : '',
    precio_litro: l ? formatearPantalla(l.por_unidad_centavos) : '',
    precio_100ml: l ? formatearPantalla(l.por_100_centavos) : '',
    presentacion: uno?.presentacion ?? (d.porPeso ? 'el kilo' : ''),
    comercio: p.comercio,
  }
}

/** Con qué se completa un modelo subido para esta oferta. */
export function rellenoDeCartel(p: Partes): RellenoModelo {
  return { textos: textosDeCartel(p), codigoBarras: datosCartel(p).codigo }
}

/** «Qué trae» un modelo de cartel, para la lista y la subida. */
export function queTraeCartel(marcas: readonly string[], conCodigoBarras: boolean): string[] {
  const nombres: [string, string][] = [
    ['nombre', 'Nombre'],
    ['precio', 'Precio'],
    ['precio_antes', 'Precio de antes'],
    ['ahorro', 'Ahorro'],
    ['porcentaje', 'Porcentaje'],
    ['condicion', 'Condición'],
    ['vigencia', 'Vigencia'],
    ['precio_kilo', 'Precio por kilo'],
    ['precio_100g', 'Cada 100 g'],
    ['precio_litro', 'Precio por litro'],
    ['precio_100ml', 'Cada 100 ml'],
    ['presentacion', 'Presentación'],
    ['comercio', 'Comercio'],
  ]
  const out = nombres.filter(([k]) => marcas.includes(k)).map(([, n]) => n)
  if (conCodigoBarras) out.push('Código de barras')
  return out
}
