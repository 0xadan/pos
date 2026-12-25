// Textos de los carteles (RF-16, ADR 0068, plan T-PC5-03). La pantalla no calcula plata: solo da forma a
// lo que trae `Partes` del backend (importes en centavos enteros, formato único de `formatearPantalla`).
// Fechas en America/Argentina/Buenos_Aires, como las del backend.
import { formatearPantalla } from './dinero'
import type { Partes, ProductoCartel, VigenciaCartel } from './cartelesApi'

const ZONA = 'America/Argentina/Buenos_Aires'

export interface PrecioPartido {
  /** Parte entera con puntos de miles: «3.990». */
  entero: string
  /** Centavos de dos cifras: «00». */
  centavos: string
}

/** $3.990 → { entero: '3.990', centavos: '00' }; sin cuentas: parte el texto de `formatearPantalla`. */
export function partirPrecio(centavos: number): PrecioPartido {
  const t = formatearPantalla(centavos).replace('$', '')
  const i = t.indexOf(',')
  return i < 0 ? { entero: t, centavos: '00' } : { entero: t.slice(0, i), centavos: t.slice(i + 1) }
}

/** Importe con espacio tras el `$` (fiambrería): «$ 12.000». */
export function importeConEspacio(centavos: number): string {
  return formatearPantalla(centavos).replace('$', '$ ')
}

const DIAS = ['domingo', 'lunes', 'martes', 'miércoles', 'jueves', 'viernes', 'sábado']

interface FechaLocal {
  anio: number
  mes: number
  dia: number
  /** 0 = domingo … 6 = sábado. */
  semana: number
}

/** Fecha civil de un instante en Buenos Aires. */
export function fechaLocal(iso: string): FechaLocal {
  const partes = new Intl.DateTimeFormat('en-CA', { timeZone: ZONA, year: 'numeric', month: '2-digit', day: '2-digit' }).formatToParts(new Date(iso))
  const n = (t: string): number => Number(partes.find((p) => p.type === t)?.value ?? '0')
  const anio = n('year')
  const mes = n('month')
  const dia = n('day')
  return { anio, mes, dia, semana: new Date(Date.UTC(anio, mes - 1, dia)).getUTCDay() }
}

const dos = (n: number): string => String(n).padStart(2, '0')

/** `2026-12-14T03:00:00Z` → `14/12/26`. */
export function fechaCorta(iso: string): string {
  const f = fechaLocal(iso)
  return `${dos(f.dia)}/${dos(f.mes)}/${dos(f.anio % 100)}`
}

/** `SÁBADO 19/12` del último día de la vigencia (`hasta` es el borde exclusivo: se resta 1 ms). */
export function diaYFecha(vigencia: VigenciaCartel): string {
  const f = fechaLocal(new Date(new Date(vigencia.hasta).getTime() - 1).toISOString())
  return `${DIAS[f.semana].toUpperCase()} ${dos(f.dia)}/${dos(f.mes)}`
}

/** Días de la semana (lunes primero) en que vale la oferta: los de la vigencia (hasta 7 desde `desde`) que además se eligieron. */
export function diasDeSemana(vigencia: VigenciaCartel): boolean[] {
  const f = fechaLocal(vigencia.desde)
  const lunes0 = (f.semana + 6) % 7
  const salida = [false, false, false, false, false, false, false]
  for (let i = 0; i < Math.min(vigencia.dias, 7); i++) {
    const d = (lunes0 + i) % 7
    salida[d] = vigencia.dias_semana.length === 0 || vigencia.dias_semana.includes(d + 1)
  }
  return salida
}

export const DIAS_CORTOS = ['LU', 'MA', 'MI', 'JU', 'VI', 'SÁ', 'DO']

/** 1250 puntos básicos → «12,5»; 2000 → «20». */
export function porcentajeDePB(pb: number): string {
  const signo = pb < 0 ? '-' : ''
  const abs = Math.abs(pb)
  const entero = Math.trunc(abs / 100)
  const resto = abs % 100
  if (resto === 0) return `${signo}${entero}`
  return `${signo}${entero},${dos(resto).replace(/0$/, '')}`
}

/** 100 → «100 g»; 1500 → «1,5 kg»; 2000 → «2 kg». */
export function cantidadPesable(milesimas: number): string {
  if (milesimas < 1000) return `${milesimas} g`
  const entero = Math.trunc(milesimas / 1000)
  const frac = String(milesimas % 1000).padStart(3, '0').replace(/0+$/, '')
  return frac === '' ? `${entero} kg` : `${entero},${frac} kg`
}

/** Cantidad de un producto por unidad: 2000 → «2 u». */
export function cantidadUnidad(milesimas: number): string {
  const entero = Math.trunc(milesimas / 1000)
  const frac = String(milesimas % 1000).padStart(3, '0').replace(/0+$/, '')
  return `${frac === '' ? entero : `${entero},${frac}`} u`
}

/** «$ 12.000 el kilo · 100 g = $ 1.200»: solo para un pesable con precio y importe del backend. */
export function lineaFiambre(p: ProductoCartel): string | null {
  if (!p.pesable) return null
  return `${importeConEspacio(p.precio_normal_centavos)} el kilo · ${cantidadPesable(p.cantidad_milesimas)} = ${importeConEspacio(p.importe_centavos)}`
}

export const TEXTOS_CARTEL = {
  ahorras: 'Ahorrás',
  antes: 'Antes',
  porSeparado: 'Por separado',
  hastaAgotar: 'o hasta agotar stock.',
  hastaAgotarMayus: 'O HASTA AGOTAR STOCK',
  listaTitulo: 'OFERTAS',
  listaPie: 'HASTA AGOTAR STOCK',
  listaNota: 'Precios por kilo o litro en la góndola de cada producto.',
  fiambreria: 'FIAMBRERÍA',
  ofertaSemana: ['OFERTA DE LA', 'SEMANA'],
} as const

/** «Precio por kilo $1.666,67», «Precio por litro $…»; con `llevando`, «… llevando 3». */
export function textoPrecioUnidad(p: Partes): string | null {
  const u = p.precio_unidad
  if (u === null) return null
  const base = `Precio por ${u.unidad === 'KG' ? 'kilo' : 'litro'} ${formatearPantalla(u.por_unidad_centavos)}`
  return u.llevando === null ? base : `${base} llevando ${u.llevando}`
}

/** «LLEVANDO 3» → 3; otra banda → null. */
export function cantidadDeBanda(banda: string): number | null {
  const m = /^LLEVANDO (\d+)$/.exec(banda)
  return m === null ? null : Number(m[1])
}

/** Lo que un molde necesita de `Partes`, ya en texto. */
export interface DatosCartel {
  comercio: string
  fecha: string
  banda: string
  /** Producto (uno solo) o título de la oferta. */
  nombre: string
  detalle: string
  precio: PrecioPartido | null
  precioTexto: string | null
  antesTexto: string | null
  ahorroTexto: string | null
  /** «16 %» */
  pct: string | null
  cadaUnaTexto: string | null
  ppu: string | null
  /** N de «LLEVANDO N». */
  n: number | null
  vigencia: string
  vigenciaMayus: string
  /** Solo la vigencia («Del 14/12/2026 al 19/12/2026»). */
  vigenciaTexto: string
  pesable: boolean
  /** «c/u», «el kilo», «los 3», «el combo». */
  unidad: string
  /** Oferta por kilo: de cuánto es el precio grande («el kilo» o «los 100 g · $14.900 el kilo»); null en las demás. */
  porPeso: string | null
  /** Código de barras del único producto, o null. */
  codigo: string | null
  /** Nombres de todos los productos (combos). */
  nombres: string[]
}

export function datosCartel(p: Partes): DatosCartel {
  const uno = p.productos.length === 1 ? p.productos[0] : null
  const imp = (c: number | null): string | null => (c === null ? null : formatearPantalla(c))
  const u = p.precio_unidad
  const g = importesGrandes(p)
  const unidad = unidadPrecio(p)
  // En una oferta por kilo la unidad va al lado del precio: el renglón de abajo solo hace falta con los 100 g en grande.
  const ppu = u?.destacar ? (u.destacar === '100' ? `${formatearPantalla(u.por_unidad_centavos)} el kilo` : null) : textoPrecioUnidad(p)
  return {
    comercio: p.comercio,
    fecha: fechaCorta(p.vigencia.desde),
    banda: p.banda,
    nombre: uno?.nombre ?? p.titulo,
    detalle: uno?.presentacion ?? '',
    precio: g.precio === null ? null : partirPrecio(g.precio),
    precioTexto: imp(g.precio),
    antesTexto: imp(g.antes),
    ahorroTexto: imp(g.ahorro),
    pct: p.porcentaje === null ? null : `${p.porcentaje} %`,
    cadaUnaTexto: imp(p.cada_una_centavos),
    ppu,
    n: cantidadDeBanda(p.banda),
    vigencia: `${p.vigencia.texto} ${TEXTOS_CARTEL.hastaAgotar}`,
    vigenciaMayus: `${p.vigencia.texto.toUpperCase()} ${TEXTOS_CARTEL.hastaAgotarMayus}`,
    vigenciaTexto: p.vigencia.texto,
    pesable: uno?.pesable ?? false,
    unidad,
    porPeso: u?.destacar ? [unidad, ppu].filter((t) => t !== null).join(' · ') : null,
    codigo: uno?.codigo_barras ?? null,
    nombres: p.productos.map((x) => x.nombre),
  }
}

/** El precio que va en grande con su «antes» y su ahorro: los de los 100 g en la fiambrería por kilo, si no los de la oferta. */
export function importesGrandes(p: Partes): { precio: number | null; antes: number | null; ahorro: number | null } {
  const u = p.precio_unidad
  if (u?.destacar === '100') return { precio: u.por_100_centavos, antes: u.antes_por_100_centavos ?? null, ahorro: u.ahorro_por_100_centavos ?? null }
  return { precio: p.precio_centavos, antes: p.antes_centavos, ahorro: p.ahorro_centavos }
}

/** Lo que dice el precio grande: «el kilo» o «los 100 g» (pesable), «los 3» (por cantidad), «el combo» o «c/u». */
export function unidadPrecio(p: Partes): string {
  if (p.precio_unidad?.destacar === '100') return 'los 100 g'
  if (p.productos.length === 1 && p.productos[0].pesable) return 'el kilo'
  const n = cantidadDeBanda(p.banda)
  if (n !== null) return `los ${n}`
  if (p.tipo === 'COMBO') return 'el combo'
  return 'c/u'
}

/** «DEL 14/12 AL 19/12»: del primer `desde` al último día de las vigencias dadas. */
export function rangoFechas(vigencias: VigenciaCartel[]): string | null {
  if (vigencias.length === 0) return null
  const desde = vigencias.map((v) => new Date(v.desde).getTime()).reduce((a, b) => Math.min(a, b))
  const hasta = vigencias.map((v) => new Date(v.hasta).getTime() - 1).reduce((a, b) => Math.max(a, b))
  const d = fechaLocal(new Date(desde).toISOString())
  const h = fechaLocal(new Date(hasta).toISOString())
  const f = (x: FechaLocal): string => `${dos(x.dia)}/${dos(x.mes)}`
  return `DEL ${f(d)} AL ${f(h)}`
}
