// Textos de muestra y ayudas de pantalla de los modelos de etiqueta (RF-15, T-PC6-21 tanda 4). Los textos de
// muestra son cadenas fijas del dibujo (no se calcula plata); el precio de un producto real sale del servidor.
import { formatearPantalla } from './dinero'
import type { DatosEtiqueta, MarcaEtiqueta, ModeloEtiqueta } from './modelosEtiquetaApi'
import type { Producto } from './productosApi'

export const MUESTRA: DatosEtiqueta = {
  producto_id: 0,
  pesable: false,
  codigo_barras: '7790580000332',
  textos: { nombre: 'FIDEOS MATARAZZO 500 g', precio: '$1.300', precio_kilo: '$2.600', precio_100g: '', antes: '$1.500', fecha: '18/12/26' },
  precio_centavos: 130000,
  version: '',
}

export const MUESTRA_PESABLE: DatosEtiqueta = {
  producto_id: 0,
  pesable: true,
  codigo_barras: null,
  textos: { nombre: 'JAMÓN COCIDO', precio: '$12.000', precio_kilo: '$12.000', precio_100g: '$1.200', antes: '', fecha: '18/12/26' },
  precio_centavos: 1200000,
  version: '',
}

export interface FilaQueTrae {
  tiene: boolean
  texto: string
}

/**
 * «Qué trae» un modelo: lo que tiene (✓) primero y lo que no (–) después. Por kilo y cada 100 g: si faltan los dos
 * se dice junto. «Precio de antes» solo se nombra si lo trae.
 */
export function queTrae(marcas: MarcaEtiqueta[], conCodigoBarras: boolean): FilaQueTrae[] {
  const t = (m: MarcaEtiqueta): boolean => marcas.includes(m)
  const si: FilaQueTrae[] = []
  const no: FilaQueTrae[] = []
  const poner = (tiene: boolean, nombre: string, ausente = `${nombre}: no tiene`): void => {
    if (tiene) si.push({ tiene: true, texto: nombre })
    else no.push({ tiene: false, texto: ausente })
  }
  poner(t('nombre'), 'Nombre')
  poner(t('precio'), 'Precio')
  if (t('antes')) si.push({ tiene: true, texto: 'Precio de antes' })
  poner(conCodigoBarras, 'Código de barras')
  const kilo = t('precio_kilo')
  const cien = t('precio_100g')
  if (kilo || cien) {
    poner(kilo, 'Precio por kilo', 'Precio por kilo: no tiene')
    poner(cien, 'Cada 100 g', 'Cada 100 g: no tiene')
  } else {
    no.push({ tiene: false, texto: 'Por kilo y cada 100 g: no tiene' })
  }
  poner(t('fecha'), 'Fecha')
  return [...si, ...no]
}

/** Muestra de un modelo: la de fiambre si sirve para fiambres y no trae código de barras. */
export function muestraDe(m: Pick<ModeloEtiqueta, 'para_pesables' | 'clasica' | 'tiene_codigo_barras'>): DatosEtiqueta {
  return m.para_pesables && !m.clasica && !m.tiene_codigo_barras ? MUESTRA_PESABLE : MUESTRA
}

/** «7790… · $1.300» o «… · $12.000 el kilo» (el precio con la única función de formato). */
export function lineaProducto(p: Producto): string {
  const codigo = p.codigoPrincipal ?? ''
  const precio =
    p.tipo === 'PESABLE'
      ? p.precioKgCentavos != null
        ? `${formatearPantalla(p.precioKgCentavos)} el kilo`
        : ''
      : p.precioVentaCentavos != null
        ? formatearPantalla(p.precioVentaCentavos)
        : ''
  return [codigo, precio].filter((x) => x !== '').join(' · ')
}

export function tienePrecio(p: Producto): boolean {
  return p.activo && (p.tipo === 'PESABLE' ? p.precioKgCentavos != null : p.precioVentaCentavos != null)
}

/** El producto con que arranca la vista previa: uno con precio; si el modelo no sirve para fiambres, uno no pesable. */
export function productoInicial(lista: Producto[], soloNoPesable: boolean): Producto | undefined {
  return lista.find((p) => tienePrecio(p) && p.tipo !== 'PRECIO_LIBRE' && (!soloNoPesable || p.tipo !== 'PESABLE'))
}

/** Nombre del archivo → nombre propuesto del modelo («gondola-almacen.svg» → «Gondola almacen»). */
export function nombreDeArchivo(archivo: string): string {
  const base = archivo.replace(/\.svg$/i, '').replace(/[-_]+/g, ' ').trim().slice(0, 60)
  return base === '' ? '' : base.charAt(0).toUpperCase() + base.slice(1)
}

/** Parte un mensaje del contrato en su primera oración (en negrita) y el resto. */
export function partirMensaje(m: string): { titulo: string; resto: string } {
  const i = m.search(/[.!?](\s|$)/)
  if (i < 0 || i === m.length - 1) return { titulo: m, resto: '' }
  return { titulo: m.slice(0, i + 1), resto: m.slice(i + 1).trim() }
}

/** Códigos de error que son del archivo SVG (validar, subir y prueba sin guardar). */
export function esErrorDeSvg(codigo: string): boolean {
  return codigo === 'modelo_muy_grande' || codigo.startsWith('svg_')
}

// --- Textos de un modelo en «Etiquetas» y «Mis modelos» (lienzo 00f4, ProdEtiquetas y ProdModelos) ---

type DatosDeModelo = Pick<ModeloEtiqueta, 'clasica' | 'alto_px' | 'marcas' | 'tiene_codigo_barras'>

const cm = (n: number): string => String(Math.round(n * 10) / 10).replace('.', ',')

/** La clásica usa todo el ancho del papel y su alto depende del nombre; los demás modelos, por su alto (el papel mide 576 puntos y se imprime a 8 por mm). */
export function medidaModelo(m: Pick<ModeloEtiqueta, 'clasica' | 'alto_px'>): string {
  if (m.clasica) return '7,2 cm de ancho'
  return m.alto_px === null ? '' : `${cm(576 / 80)} × ${cm(m.alto_px / 80)} cm`
}

/** «nombre, código de barras, precio y fecha»: lo que trae el modelo (el renglón «Trae:» de la vista previa). */
export function traeModelo(m: DatosDeModelo): string {
  const n = queTrae(m.marcas, m.tiene_codigo_barras)
    .filter((f) => f.tiene)
    .map((f) => f.texto.toLocaleLowerCase('es'))
  return n.length > 1 ? `${n.slice(0, -1).join(', ')} y ${n[n.length - 1]}` : (n[0] ?? '')
}

/** «Precio y precio por kilo · 6×3 cm»: el renglón de la tarjeta de «Mis modelos» (sin el nombre ni el código de barras). */
export function descripcionModelo(m: DatosDeModelo): string {
  const n = queTrae(m.marcas, m.tiene_codigo_barras)
    .filter((f) => f.tiene && f.texto !== 'Nombre' && f.texto !== 'Código de barras')
    .map((f) => f.texto.toLocaleLowerCase('es'))
  const que = n.length > 1 ? `${n.slice(0, -1).join(', ')} y ${n[n.length - 1]}` : (n[0] ?? '')
  const medida = medidaModelo(m).replace(/ × /g, '×')
  return [que.charAt(0).toLocaleUpperCase('es') + que.slice(1), medida].filter((x) => x !== '').join(' · ')
}
