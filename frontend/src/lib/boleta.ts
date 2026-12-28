// Lógica pura de la revisión de la boleta (RF-72, RF-41, CU-03, CP-17; plan T-PC5-09, tanda 2). El backend calcula
// importes, propuestas y revisiones de costo; acá solo se decide qué línea se puede tildar, qué motivos siguen
// vigentes después de editar y qué se manda al confirmar. Nada de porcentajes ni de redondeos propios: los importes
// salen de `importeLinea` y `costoUnitarioDePack` (lib/dinero). Lo que trae la IA es texto (RN-24).
//
// El estado se muta en el lugar (vive en un `$state` del store); cada función documenta qué cambia.
import { armarLinea, MENSAJE_VENCE, pagoDeCuerpo, pagoPorDefecto, type CamposLinea, type LineaBorrador, type PagoBorrador, desglose, type Desglose, type RenglonDesglose } from './compra'
import type { Lectura, LineaLeida, ProductoLeido, PropuestaLinea } from './boletaApi'
import { MOTIVOS } from './boletaVista'
import type { Compra, RevisionCosto } from './comprasApi'
import type { LineaCosto, ResultadoCosto } from './costoImpuestos'
import { MAX_IMPORTE_CENTAVOS, centavosAEntrada, costoUnitarioDePack, importeLinea } from './dinero'
import { impuestosPorDefecto, lineaDeImpuestos, type ImpuestosBoleta } from './impuestosBoleta'

export type EstadoRevision = 'al_dia' | 'pendiente' | 'fallo'
export type EstadoFila = 'buena' | 'dudosa' | 'bloqueada'

/** El producto asignado a la línea (el cruzado por el backend o el que eligió la persona). */
export interface ProductoBoleta {
  id: number
  nombre: string
  tipo: 'NORMAL' | 'PESABLE' | 'PRECIO_LIBRE'
}

export interface LineaEstado {
  leida: LineaLeida
  producto: ProductoBoleta | null
  /** null = incompleta: hay que completarla con «Editar». */
  propuesta: PropuestaLinea | null
  /** El texto de `armarLinea` cuando elegir un producto invalidó la propuesta. */
  errorPropuesta: string | null
  tildada: boolean
  /** Revisión vigente (la última `al_dia`); null si no hay producto o propuesta. */
  revision: RevisionCosto | null
  estadoRev: EstadoRevision
  /** Contador de pedidos de revisión de esta línea: las respuestas viejas se descartan. */
  pedidoRev: number
  /** Alguien tocó la línea (Editar o elegir producto): la deja de gobernar `tildable` de la lectura. */
  corregida: boolean
  /** Eligió un producto a mano (`elegirProducto`). */
  productoElegido: boolean
  /** Un «Listo» cambió de verdad la propuesta, o se cambió el producto. */
  editadaDeVerdad: boolean
  /** Hubo un «Listo» válido o un producto distinto: la unidad ya se miró. */
  unidadResuelta: boolean
  /**
   * Precio del proveedor (RF-92): lo leído o lo que se tipeó en «Editar línea» (en PACK, el del pack). La propuesta
   * lleva siempre el costo FINAL; cambiar los impuestos recalcula desde este precio, nunca desde el final.
   */
  precioProveedorCentavos: number | null
  /** IVA de este producto si no es el de la boleta. */
  ivaPropioPb: number | null
  /** IVA que calculó el backend sobre el precio del proveedor (para el desglose). */
  ivaProveedorCentavos?: number
  /** Producto sumado a mano en la compra: no está en el papel. */
  agregada?: boolean
  /** Vencimiento de lo que llegó, «AAAA-MM-DD» o vacío: va a la ficha después de guardar (RF-36). */
  venceEl?: string
  venceAMedias?: boolean
}

export interface EstadoBoleta {
  boletaToken: string
  /** UUID de la lectura: se reusa en todo reintento de confirmar. */
  claveSolicitud: string
  proveedorId: number | null
  fecha: string
  numero: string
  /** Pedido enviado del proveedor al que se vincula la compra (RF-90); null = sin pedido. */
  pedidoId: number | null
  /** «Ya la pagué» (por defecto) o «Queda a pagar» con su vencimiento (RF-65, RF-43). */
  pago: PagoBorrador
  aceptarNumeroRepetido: boolean
  aceptarBoletaRepetida: boolean
  lineas: LineaEstado[]
  /** Impuestos de la boleta (RF-92): vale para todas las líneas. */
  impuestos: ImpuestosBoleta
}

type Falla = { ok: false; error: string }

const ORDEN_MOTIVOS: readonly string[] = MOTIVOS

function productoDe(p: ProductoLeido | null): ProductoBoleta | null {
  return p === null ? null : { id: p.id, nombre: p.nombre, tipo: p.tipo }
}

/** Arma el estado de la revisión con la lectura. Las dudosas y las bloqueadas nunca arrancan tildadas (CP-17). */
function precioDePropuesta(p: PropuestaLinea | null): number | null {
  return p === null ? null : p.modo === 'PACK' ? p.costoPackCentavos : p.costoUnitarioCentavos
}

export function estadoInicial(lectura: Lectura, hoy: string, clave: string): EstadoBoleta {
  return {
    boletaToken: lectura.boletaToken,
    claveSolicitud: clave,
    proveedorId: lectura.proveedorId,
    fecha: hoy,
    numero: '',
    pedidoId: null,
    pago: pagoPorDefecto(),
    aceptarNumeroRepetido: false,
    aceptarBoletaRepetida: false,
    lineas: lectura.lineas.map((l) => ({
      leida: l,
      producto: productoDe(l.producto),
      propuesta: l.propuesta,
      errorPropuesta: null,
      tildada: !l.dudosa && l.tildable && l.producto !== null && l.propuesta !== null,
      revision: l.revision,
      estadoRev: 'al_dia',
      pedidoRev: 0,
      corregida: false,
      productoElegido: false,
      editadaDeVerdad: false,
      unidadResuelta: false,
      precioProveedorCentavos: precioDePropuesta(l.propuesta),
      ivaPropioPb: null,
    })),
    impuestos: impuestosPorDefecto(),
  }
}

/** Suma a la compra un producto que no vino en la lectura; devuelve su renglón (si el producto ya está, el que tiene). */
export function agregarLineaBoleta(e: EstadoBoleta, p: ProductoBoleta): number {
  const ya = e.lineas.findIndex((l) => l.producto?.id === p.id)
  if (ya >= 0) return ya
  e.lineas.push({
    leida: {
      indice: e.lineas.reduce((m, l) => Math.max(m, l.leida.indice), 0) + 1,
      descripcion: p.nombre, codigo: null, precioTexto: null, cantidadTexto: null, packTexto: null, unidadPack: null,
      precioCostoCentavos: null, cantidadMilesimas: null, confianza: null, dudosa: false, tildable: true, motivos: [],
      producto: null, candidatos: [], propuesta: null, revision: null,
    },
    producto: { id: p.id, nombre: p.nombre, tipo: p.tipo },
    propuesta: null, errorPropuesta: null, tildada: false, revision: null, estadoRev: 'al_dia', pedidoRev: 0,
    corregida: true, productoElegido: true, editadaDeVerdad: false, unidadResuelta: true,
    precioProveedorCentavos: null, ivaPropioPb: null, agregada: true,
  })
  return e.lineas.length - 1
}

export function estadoRevision(l: LineaEstado): EstadoRevision {
  return l.estadoRev
}

function pesablePorPack(l: LineaEstado): boolean {
  return l.producto?.tipo === 'PESABLE' && l.propuesta?.modo === 'PACK'
}

function repetidoEn(e: EstadoBoleta, i: number): boolean {
  const l = e.lineas[i]
  if (l.producto === null) return false
  const id = l.producto.id
  return e.lineas.some((o, j) => j !== i && o.producto?.id === id)
}

/** Con `repetido` la marca el backend (la 2ª línea con el mismo producto) o la persona al elegir un producto ya usado. */
function repetidoVigente(e: EstadoBoleta, i: number): boolean {
  const l = e.lineas[i]
  return (l.leida.motivos.includes('repetido') || l.productoElegido) && repetidoEn(e, i)
}

/** Bloqueada: vino `tildable:false` y nadie la corrigió; ya corregida, se vuelve a evaluar (pesable por pack o producto repetido). */
export function bloqueada(e: EstadoBoleta, i: number): boolean {
  const l = e.lineas[i]
  if (!l.corregida) return !l.leida.tildable
  return pesablePorPack(l) || repetidoVigente(e, i)
}

/** Se puede tildar: no bloqueada, con producto, con propuesta completa y con la revisión de costo al día. */
export function puedeTildar(e: EstadoBoleta, i: number): boolean {
  const l = e.lineas[i]
  return !bloqueada(e, i) && l.producto !== null && l.propuesta !== null && l.estadoRev === 'al_dia'
}

/** Tilda o destilda; una línea que no se puede tildar no se tilda nunca. */
export function tildar(e: EstadoBoleta, i: number, valor = true): void {
  e.lineas[i].tildada = valor && puedeTildar(e, i)
}

/**
 * Los motivos que siguen vigentes en la línea, en el orden de MOTIVOS (AdD 4). Salen de esta tabla y nada más:
 * `variacion_grande` y `factor_sospechoso` siempre de la revisión vigente (ni «Listo» ni otra acción los borra).
 */
export function motivosVigentes(e: EstadoBoleta, i: number): string[] {
  const l = e.lineas[i]
  const lei = l.leida.motivos
  const vigentes = new Set<string>()
  for (const m of ['sin_cruce', 'ambiguo', 'codigo_sin_nombre']) if (lei.includes(m) && !l.productoElegido) vigentes.add(m)
  for (const m of ['sin_costo', 'sin_cantidad']) if (lei.includes(m) && (l.propuesta === null || !l.editadaDeVerdad)) vigentes.add(m)
  if (pesablePorPack(l)) vigentes.add('pack_invalido')
  if (repetidoVigente(e, i)) vigentes.add('repetido')
  if (l.revision?.variacionGrande === true) vigentes.add('variacion_grande')
  if (l.revision?.factorSospechoso === true) vigentes.add('factor_sospechoso')
  if (lei.includes('unidad_distinta') && !l.unidadResuelta) vigentes.add('unidad_distinta')
  if (lei.includes('confianza_baja') && !l.editadaDeVerdad) vigentes.add('confianza_baja')
  return ORDEN_MOTIVOS.filter((m) => vigentes.has(m))
}

/** El estado de la fila: bloqueada, dudosa (algún motivo vigente o un error de propuesta) o buena. */
export function estadoFila(e: EstadoBoleta, i: number): EstadoFila {
  if (bloqueada(e, i)) return 'bloqueada'
  const l = e.lineas[i]
  return motivosVigentes(e, i).length > 0 || l.errorPropuesta !== null || l.estadoRev === 'fallo' ? 'dudosa' : 'buena'
}

function entradaCantidad(milesimas: number): string {
  const entero = Math.floor(milesimas / 1000)
  const resto = milesimas % 1000
  return resto === 0 ? String(entero) : `${entero},${String(resto).padStart(3, '0').replace(/0+$/, '')}`
}

function camposDePropuesta(p: PropuestaLinea): CamposLinea {
  return p.modo === 'PACK'
    ? { modo: 'PACK', cantidad: String(p.packs), costo: centavosAEntrada(p.costoPackCentavos), unidadesPorPack: String(p.unidadesPorPack) }
    : { modo: 'UNIDAD', cantidad: entradaCantidad(p.cantidadMilesimas), costo: centavosAEntrada(p.costoUnitarioCentavos), unidadesPorPack: '' }
}

function propuestaDeLinea(l: LineaBorrador): PropuestaLinea {
  return {
    modo: l.modo,
    cantidadMilesimas: l.cantidadMilesimas,
    costoUnitarioCentavos: l.costoUnitarioCentavos,
    packs: l.packs ?? 0,
    unidadesPorPack: l.unidadesPorPack,
    costoPackCentavos: l.costoPackCentavos ?? 0,
  }
}

/** La propuesta con el costo de la línea cambiado por `precio` (en PACK, el del pack; el unitario sale de la división). */
function propuestaConPrecio(p: PropuestaLinea, precio: number): PropuestaLinea {
  return p.modo === 'PACK'
    ? { ...p, costoPackCentavos: precio, costoUnitarioCentavos: costoUnitarioDePack(precio, p.unidadesPorPack) }
    : { ...p, costoUnitarioCentavos: precio }
}

function igualesPropuestas(a: PropuestaLinea | null, b: PropuestaLinea): boolean {
  return (
    a !== null &&
    a.modo === b.modo &&
    a.cantidadMilesimas === b.cantidadMilesimas &&
    a.costoUnitarioCentavos === b.costoUnitarioCentavos &&
    a.packs === b.packs &&
    a.unidadesPorPack === b.unidadesPorPack &&
    a.costoPackCentavos === b.costoPackCentavos
  )
}

/** Los campos con que abre «Editar línea» (AdD 5): con `pack_invalido` o sin propuesta, «Por unidad» y vacíos. */
export function abrirEdicion(e: EstadoBoleta, i: number): CamposLinea {
  const l = e.lineas[i]
  if (l.propuesta === null || pesablePorPack(l)) return { modo: 'UNIDAD', cantidad: '', costo: '', unidadesPorPack: '' }
  const campos = camposDePropuesta(l.propuesta)
  // «Editar línea» muestra el precio del proveedor, nunca el final: así reabrir no compone los impuestos (RF-92).
  return l.precioProveedorCentavos === null ? campos : { ...campos, costo: centavosAEntrada(l.precioProveedorCentavos) }
}

/**
 * Pide una revisión de costo para la línea: la deja `pendiente`, la destilda y devuelve el número de pedido (los
 * anteriores quedan viejos). Sin producto o sin propuesta no hay nada que comparar: devuelve null.
 */
export function iniciarRevision(e: EstadoBoleta, i: number): number | null {
  const l = e.lineas[i]
  l.tildada = false
  if (l.producto === null || l.propuesta === null) {
    l.revision = null
    l.estadoRev = 'al_dia'
    l.pedidoRev++
    return null
  }
  l.estadoRev = 'pendiente'
  l.pedidoRev++
  return l.pedidoRev
}

/** Lo que hay que mandar a `revisar-costos` para esa línea. */
export function lineaARevisar(e: EstadoBoleta, i: number): { productoId: number; costoUnitarioCentavos: number } | null {
  const l = e.lineas[i]
  if (l.producto === null || l.propuesta === null) return null
  return { productoId: l.producto.id, costoUnitarioCentavos: l.propuesta.costoUnitarioCentavos }
}

/**
 * Aplica la respuesta de un pedido de revisión. `revision` null = el pedido falló. Una respuesta de un pedido que
 * ya no es el último de la línea se descarta (devuelve false).
 */
export function aplicarRevision(e: EstadoBoleta, i: number, pedido: number, revision: RevisionCosto | null): boolean {
  const l = e.lineas[i]
  if (pedido !== l.pedidoRev) return false
  if (revision === null) {
    l.estadoRev = 'fallo'
    l.tildada = false
    return true
  }
  l.revision = revision
  l.estadoRev = 'al_dia'
  return true
}

/**
 * Elige el producto de la línea (AdD 6). Destilda y vuelve a validar la propuesta con `armarLinea` contra el tipo del
 * producto elegido: si falla, la propuesta queda incompleta y el motivo es el error de `armarLinea`. Devuelve el
 * pedido de revisión (null si no hay nada que comparar).
 */
export function elegirProducto(e: EstadoBoleta, i: number, p: ProductoBoleta): number | null {
  const l = e.lineas[i]
  const cambia = l.producto?.id !== p.id
  l.producto = { id: p.id, nombre: p.nombre, tipo: p.tipo }
  l.corregida = true
  l.productoElegido = true
  l.tildada = false
  if (cambia) {
    l.editadaDeVerdad = true
    l.unidadResuelta = true
  }
  l.errorPropuesta = null
  if (l.propuesta !== null) {
    const r = armarLinea({ ...l.producto, activo: true }, camposDePropuesta(l.propuesta))
    if (r.ok) l.propuesta = propuestaDeLinea(r.linea)
    else {
      l.propuesta = null
      l.precioProveedorCentavos = null
      l.errorPropuesta = r.error
    }
  }
  return iniciarRevision(e, i)
}

/** Guarda la línea que armó `armarLinea` («Listo»): destilda y pide la revisión. Devuelve el pedido. */
export function editarLinea(e: EstadoBoleta, i: number, linea: LineaBorrador, ivaPropioPb: number | null = null): number | null {
  const l = e.lineas[i]
  const nueva = propuestaDeLinea(linea)
  // Se compara con lo anterior a precio del proveedor (la propuesta guardada lleva el final).
  const antes = l.propuesta === null || l.precioProveedorCentavos === null ? l.propuesta : propuestaConPrecio(l.propuesta, l.precioProveedorCentavos)
  if (!igualesPropuestas(antes, nueva) || ivaPropioPb !== l.ivaPropioPb) l.editadaDeVerdad = true
  l.propuesta = nueva
  l.precioProveedorCentavos = precioDePropuesta(nueva)
  l.ivaPropioPb = ivaPropioPb === e.impuestos.ivaPb ? null : ivaPropioPb
  l.errorPropuesta = null
  l.corregida = true
  l.unidadResuelta = true
  return iniciarRevision(e, i)
}

/** «Listo» de «Editar línea»: valida con `armarLinea` (mismos textos que la compra a mano) y, si sirve, edita. */
export function listoLinea(e: EstadoBoleta, i: number, campos: CamposLinea, ivaPropioPb: number | null = null): { ok: true; pedido: number | null } | Falla {
  const p = e.lineas[i].producto
  if (p === null) return { ok: false, error: 'Elegí el producto.' }
  const r = armarLinea({ ...p, activo: true }, campos)
  if (!r.ok) return r
  return { ok: true, pedido: editarLinea(e, i, r.linea, ivaPropioPb) }
}

/** IVA con el que se calcula la línea: el propio o el de la boleta. */
export function ivaDeLineaBoleta(e: EstadoBoleta, i: number): number {
  return e.lineas[i].ivaPropioPb ?? e.impuestos.ivaPb
}

/**
 * Lo que se pide a la API para toda la boleta: una línea por cada renglón con producto y propuesta, con su precio del
 * proveedor y su IVA. Null si «Ya es el precio final» o no hay nada que calcular (máximo 200 líneas, como la API).
 */
export function pedidoImpuestosBoleta(e: EstadoBoleta): { indices: number[]; lineas: LineaCosto[] } | null {
  if (e.impuestos.modo !== 'SUMAR') return null
  const indices: number[] = []
  const lineas: LineaCosto[] = []
  e.lineas.forEach((l, i) => {
    if (l.propuesta === null || l.precioProveedorCentavos === null) return
    const c = lineaDeImpuestos(e.impuestos, l.precioProveedorCentavos, l.ivaPropioPb)
    if (c === null) return
    indices.push(i)
    lineas.push(c)
  })
  return indices.length === 0 || indices.length > 200 ? null : { indices, lineas }
}

/** Deja el costo final de cada línea indicada (los resultados vienen en el mismo orden que el pedido). */
export function aplicarFinalesBoleta(e: EstadoBoleta, indices: number[], resultados: ResultadoCosto[]): number[] {
  const tocadas: number[] = []
  indices.forEach((i, k) => {
    const l = e.lineas[i]
    const r = resultados[k]
    if (l === undefined || r === undefined || l.propuesta === null) return
    l.propuesta = propuestaConPrecio(l.propuesta, r.finalCentavos)
    l.ivaProveedorCentavos = r.ivaCentavos
    tocadas.push(i)
  })
  return tocadas
}

/** «Ya es el precio final»: la propuesta de cada línea vuelve al precio del proveedor. Devuelve las líneas tocadas. */
export function aplicarPrecioFinalBoleta(e: EstadoBoleta): number[] {
  const tocadas: number[] = []
  e.lineas.forEach((l, i) => {
    if (l.propuesta === null || l.precioProveedorCentavos === null) return
    l.propuesta = propuestaConPrecio(l.propuesta, l.precioProveedorCentavos)
    tocadas.push(i)
  })
  return tocadas
}

/** Cambia los impuestos de la boleta. Las líneas se recalculan aparte (`pedidoImpuestosBoleta`). */
export function cambiarImpuestosBoleta(e: EstadoBoleta, impuestos: ImpuestosBoleta): void {
  e.impuestos = { ...impuestos }
}

/** Entra al pedido: tildada, que se pueda tildar y con la revisión al día. Lo mismo que cuenta el total. */
function enviable(e: EstadoBoleta, i: number): boolean {
  return e.lineas[i].tildada && puedeTildar(e, i)
}

function importeDe(l: LineaEstado): number {
  return l.propuesta === null ? 0 : importeLinea(l.propuesta.costoUnitarioCentavos, l.propuesta.cantidadMilesimas)
}

/** Las líneas que entran al pedido de confirmar (las mismas que cuenta el total). */
export function lineasEnviables(e: EstadoBoleta): LineaEstado[] {
  return e.lineas.filter((_, i) => enviable(e, i))
}

export function contarTildadas(e: EstadoBoleta): number {
  return e.lineas.filter((_, i) => enviable(e, i)).length
}

/** Suma de `importeLinea` de las tildadas (la vista previa; el backend calcula el total al guardar). */
export function totalTildadas(e: EstadoBoleta): number {
  return e.lineas.reduce((t, l, i) => (enviable(e, i) ? t + importeDe(l) : t), 0)
}

/** Las bonificaciones de la boleta: bajan el total y la deuda, no los costos. */
export function descuentoBoleta(e: EstadoBoleta): number {
  return e.lineas.reduce((t, l) => t + (l.leida.descuentoCentavos ?? 0), 0)
}

/** Lo que suman los renglones que se pudieron leer, menos las bonificaciones (para comparar con el total leído). */
export function sumaLeida(e: EstadoBoleta): number {
  return e.lineas.reduce((t, l, i) => (l.producto !== null && !l.agregada && !bloqueada(e, i) ? t + importeDe(l) : t), 0) - descuentoBoleta(e)
}

/** Desglose de lo tildado cuando se suman impuestos; null si son finales o falta el cálculo de algún renglón. */
export function desgloseBoleta(e: EstadoBoleta): Desglose | null {
  if (e.impuestos.modo !== 'SUMAR') return null
  const renglones: RenglonDesglose[] = []
  for (const l of lineasEnviables(e)) {
    if (l.propuesta === null || l.precioProveedorCentavos === null || l.ivaProveedorCentavos === undefined) return null
    renglones.push({ ...l.propuesta, precioCentavos: l.precioProveedorCentavos, ivaCentavos: l.ivaProveedorCentavos })
  }
  return renglones.length === 0 ? null : desglose(renglones, totalTildadas(e), e.impuestos.otros)
}

/** Cambiar proveedor, número o fecha reinicia la aceptación del número repetido (AdD 7). */
export function cambiarProveedor(e: EstadoBoleta, id: number | null): void {
  if (e.proveedorId === id) return
  e.proveedorId = id
  e.pedidoId = null
  e.aceptarNumeroRepetido = false
}

export function cambiarNumero(e: EstadoBoleta, numero: string): void {
  if (e.numero === numero) return
  e.numero = numero
  e.aceptarNumeroRepetido = false
}

export function cambiarFecha(e: EstadoBoleta, fecha: string): void {
  if (e.fecha === fecha) return
  e.fecha = fecha
  e.aceptarNumeroRepetido = false
}

export function aceptarNumeroRepetido(e: EstadoBoleta): void {
  e.aceptarNumeroRepetido = true
}

/** Con otra lectura nace un estado nuevo (`estadoInicial`), que la trae en false. */
export function aceptarBoletaRepetida(e: EstadoBoleta): void {
  e.aceptarBoletaRepetida = true
}

/**
 * Cuerpo de `POST /api/compras/boleta/confirmar`. Vuelve a filtrar aunque el estado diga otra cosa: solo van las
 * tildadas, con producto, con propuesta completa, con la revisión al día y no bloqueadas. Manda `pedido_id` (null = sin pedido).
 */
export function pedidoConfirmarBoleta(
  e: EstadoBoleta,
  aceptaciones: { aceptarNumeroRepetido?: boolean; aceptarBoletaRepetida?: boolean } = {},
): { ok: true; pedido: Record<string, unknown> } | Falla {
  if (e.proveedorId === null) return { ok: false, error: 'Elegí el proveedor.' }
  if (e.fecha === '') return { ok: false, error: 'Poné la fecha.' }
  const lineas: Record<string, unknown>[] = []
  let total = 0
  e.lineas.forEach((l, i) => {
    if (!enviable(e, i) || l.producto === null || l.propuesta === null) return
    const p = l.propuesta
    total += importeDe(l)
    lineas.push({
      // Sin impuestos (por unidad o del pack), solo para mostrarlo después en el detalle.
      ...(e.impuestos.modo === 'SUMAR' && l.precioProveedorCentavos !== null && desgloseBoleta(e) !== null ? { neto_centavos: l.precioProveedorCentavos } : {}),
      ...(p.modo === 'PACK'
        ? { producto_id: l.producto.id, modo: 'PACK', packs: p.packs, unidades_por_pack: p.unidadesPorPack, costo_pack_centavos: p.costoPackCentavos }
        : { producto_id: l.producto.id, modo: 'UNIDAD', cantidad_milesimas: p.cantidadMilesimas, costo_unitario_centavos: p.costoUnitarioCentavos }),
    })
  })
  if (lineas.length === 0) return { ok: false, error: 'Tildá al menos un producto.' }
  if (total > MAX_IMPORTE_CENTAVOS) return { ok: false, error: 'El total es demasiado grande.' }
  const pago = pagoDeCuerpo(e.pago)
  if (pago === null) return { ok: false, error: MENSAJE_VENCE }
  const numero = e.numero.trim()
  const descuento = descuentoBoleta(e)
  const partes = desgloseBoleta(e)
  return {
    ok: true,
    pedido: {
      clave_solicitud: e.claveSolicitud,
      boleta_token: e.boletaToken,
      proveedor_id: e.proveedorId,
      fecha: e.fecha,
      numero_comprobante: numero === '' ? null : numero,
      pedido_id: e.pedidoId,
      pago,
      aceptar_numero_repetido: aceptaciones.aceptarNumeroRepetido ?? e.aceptarNumeroRepetido,
      aceptar_boleta_repetida: aceptaciones.aceptarBoletaRepetida ?? e.aceptarBoletaRepetida,
      lineas,
      ...(descuento > 0 && descuento < total ? { descuento_centavos: descuento } : {}),
      ...(partes === null ? {} : { iva_centavos: partes.ivaCentavos, percepciones_centavos: partes.percepcionesCentavos }),
    },
  }
}

/**
 * Con la misma clave el backend devuelve la compra anterior (200): dice si es la que se acaba de mandar. Compara
 * proveedor, fecha, número y, por producto, cantidad, costo unitario y unidades por pack; no mira el orden ni
 * el pedido: el que vuelve es el de ahora, que pudo cambiar después (propuesta 0136); si no es el original, da 409.
 */
export function esLaMismaConfirmacion(pedido: Record<string, unknown>, c: Compra): boolean {
  if (pedido.proveedor_id !== c.proveedorId || pedido.fecha !== c.fecha) return false
  if (((pedido.numero_comprobante as string | null) ?? '') !== (c.numeroComprobante ?? '')) return false
  const enviadas = pedido.lineas as Record<string, number | string>[]
  if (enviadas.length !== c.items.length) return false
  const guardados = new Map(c.items.map((i) => [i.productoId, i]))
  return enviadas.every((l) => {
    const i = guardados.get(l.producto_id as number)
    if (i === undefined) return false
    const pack = l.modo === 'PACK'
    const unidades = pack ? (l.unidades_por_pack as number) : 1
    const cantidad = pack ? (l.packs as number) * unidades * 1000 : (l.cantidad_milesimas as number)
    const costo = pack ? costoUnitarioDePack(l.costo_pack_centavos as number, unidades) : (l.costo_unitario_centavos as number)
    return i.cantidadMilesimas === cantidad && i.costoUnitarioCentavos === costo && i.unidadesPorPack === unidades
  })
}
