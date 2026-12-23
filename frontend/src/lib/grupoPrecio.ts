// Grupos de precio (RF-93, ADR 0081): lógica pura de la ficha, sin DOM. El precio y el costo de un producto agrupado
// son una copia de los del grupo; cambiarlos cambia todo el grupo, así que primero se confirma (CP-77) y, al sumar un
// producto con otro precio, se avisa (CP-79). Importes en centavos enteros. El backend valida igual.

export interface GrupoDeProducto {
  id: number
  nombre: string
  cantidadProductos: number
}

export interface PrecioYCosto {
  precioCentavos: number | null
  costoCentavos: number | null
}

/** Cambiar el precio o el costo de un producto agrupado pide confirmar (el cambio alcanza a todo el grupo). */
export function necesitaConfirmarGrupo(grupo: GrupoDeProducto | null, antes: PrecioYCosto, despues: PrecioYCosto): boolean {
  if (grupo === null) return false
  return antes.precioCentavos !== despues.precioCentavos || antes.costoCentavos !== despues.costoCentavos
}

export interface DiferenciaConGrupo {
  precioDistinto: boolean
  costoDistinto: boolean
  difiere: boolean
}

/** Producto contra grupo al sumarlo (CP-79). Un grupo vacío (sin precio ni costo) nunca difiere. */
export function diferenciaConGrupo(producto: PrecioYCosto, grupo: PrecioYCosto): DiferenciaConGrupo {
  const vacio = grupo.precioCentavos === null && grupo.costoCentavos === null
  const precioDistinto = !vacio && grupo.precioCentavos !== null && producto.precioCentavos !== grupo.precioCentavos
  const costoDistinto = !vacio && grupo.costoCentavos !== null && producto.costoCentavos !== grupo.costoCentavos
  return { precioDistinto, costoDistinto, difiere: precioDistinto || costoDistinto }
}

/** «los 3 productos» (o «el producto» si es uno solo): lo que se completa en «confirmá el cambio de …». */
export function textoConfirmacion(cantidad: number): string {
  return cantidad === 1 ? 'el producto' : `los ${cantidad} productos`
}

/** «3 productos», «1 producto». */
export function textoCantidad(cantidad: number): string {
  return cantidad === 1 ? '1 producto' : `${cantidad} productos`
}

/** Botón del modal de confirmación: «Cambiar los 3 precios». */
export function textoBotonCambiar(cantidad: number): string {
  return cantidad === 1 ? 'Cambiar el precio' : `Cambiar los ${cantidad} precios`
}

/** Saca las palabras que repiten todos los nombres al principio y al final («Coca-Cola Zero 1,5 L» → «Zero»). */
function parteQueDifiere(nombres: readonly string[]): string[] {
  if (nombres.length < 2) return [...nombres]
  const palabras = nombres.map((n) => n.trim().split(/\s+/))
  const minimo = Math.min(...palabras.map((p) => p.length))
  let ini = 0
  while (ini < minimo - 1 && palabras.every((p) => p[ini] === palabras[0][ini])) ini++
  let fin = 0
  while (fin < minimo - ini - 1 && palabras.every((p) => p[p.length - 1 - fin] === palabras[0][palabras[0].length - 1 - fin])) fin++
  return palabras.map((p) => p.slice(ini, p.length - fin).join(' '))
}

/**
 * Muestra de los productos de un grupo para la lista: «Original, Zero y Light»; con más de los que vienen,
 * «Tallarín, Spaghetti, Mostachol, Tirabuzón y 2 más». `nombres` es la muestra (hasta 4); `total` la cantidad real.
 */
export function textoMuestra(nombres: readonly string[], total: number = nombres.length): string {
  const n = parteQueDifiere(nombres)
  if (n.length === 0) return ''
  if (total > n.length) return `${n.join(', ')} y ${total - n.length} más`
  if (n.length === 1) return n[0]
  return `${n.slice(0, -1).join(', ')} y ${n[n.length - 1]}`
}

/** Grupo elegido en el alta, todavía sin producto: uno que ya existe (`id`) o uno nuevo que se crea al guardar (`id` null). */
export interface EleccionGrupoAlta {
  id: number | null
  nombre: string
  cantidadProductos: number
  precioCentavos: number | null
  costoCentavos: number | null
}

/** El alta toma el precio y el costo del grupo elegido si ya tiene productos; con un grupo vacío o nuevo, los propios. */
export function alTomaPrecioDelGrupo(e: EleccionGrupoAlta | null): boolean {
  return e !== null && e.id !== null && e.precioCentavos !== null
}

/** Ganancia de un grupo para la lista («35 %»): el margen sobre el costo en puntos básicos, redondeado a un decimal (P-Grupos) (mitad lejos de cero). */
export function textoGanancia(margenPb: number | null): string {
  if (margenPb === null) return '—'
  const decimas = Math.floor((Math.abs(margenPb) + 5) / 10)
  const resto = decimas % 10
  return `${margenPb < 0 && decimas > 0 ? '-' : ''}${Math.floor(decimas / 10)}${resto === 0 ? '' : `,${resto}`} %`
}
