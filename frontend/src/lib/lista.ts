// Lógica pura de la revisión de una lista de corredor (RF-17, CU-03, CP-17, RN-24; plan T-PC6-01, tanda 1). El backend
// valida y calcula igual; acá solo se decide qué línea se puede tildar, qué motivos siguen vigentes después de editar y
// qué se manda al confirmar. Una lista es una cotización: no hay cantidad ni total y no cambia costos (RN-17). Los
// importes salen de `costoUnitarioDePack` (lib/dinero, aritmética entera). Lo que trae la IA es texto (RN-24).
//
// El estado se muta en el lugar (vive en un `$state` del store).
import type { CamposLinea } from './compra'
import { MAX_IMPORTE_CENTAVOS, centavosAEntrada, costoUnitarioDePack } from './dinero'
import { centavosDeCampo } from './formProducto'
import type { LecturaLista, LineaLista } from './listasApi'
import { MOTIVOS_LISTA } from './listaVista'

export type EstadoFila = 'buena' | 'dudosa' | 'bloqueada'

export const MAX_LINEAS_CONFIRMAR = 500
export const MENSAJE_FECHA = 'Elegí una fecha de vigencia válida.'
export const MENSAJE_CENTAVO = 'El costo por unidad queda en menos de un centavo. Revisá el pack.'
export const MENSAJE_PACK = 'El pack tiene que ser de 1 a 9999 unidades.'
export const MENSAJE_PESABLE = 'Los pesables se cotizan por kilo, no por pack.'
export const MENSAJE_NINGUNA = 'Confirmá al menos un producto de la lista.'

/** El producto asignado a la línea (el cruzado por el backend o el que eligió la persona). */
export interface ProductoLinea {
  id: number
  nombre: string
  tipo: 'NORMAL' | 'PESABLE' | 'PRECIO_LIBRE'
}

export interface LineaListaEstado {
  leida: LineaLista
  producto: ProductoLinea | null
  /** Unidades de la presentación cotizada (1 = por unidad); null = incompleta, se completa con «Editar». */
  unidadesPorPack: number | null
  /** Costo de la presentación en centavos (el del pack si hay pack); null = incompleta. */
  precioCostoCentavos: number | null
  tildada: boolean
  /** Alguien tocó la línea (Editar o elegir producto): la deja de gobernar `tildable` de la lectura. */
  corregida: boolean
  /** Eligió un producto a mano. */
  productoElegido: boolean
  /** Un «Listo» cambió de verdad pack o costo, o se cambió el producto. */
  editadaDeVerdad: boolean
}

export interface EstadoLista {
  listaToken: string
  /** UUID de la lectura: se reusa en todo reintento de confirmar. */
  claveSolicitud: string
  proveedorId: number
  vigenciaDesde: string
  aceptarListaRepetida: boolean
  lineas: LineaListaEstado[]
  /** Los precios de la lista traen IVA; ausente = no lo aclara (el costo por unidad queda estimado). */
  preciosConIva?: boolean
}

type Falla = { ok: false; error: string }

/** Campos de «Editar línea»: «Por unidad» (costo de una unidad) o «Por pack» (costo del pack y sus unidades). */
export type CamposLineaLista = Pick<CamposLinea, 'modo' | 'costo' | 'unidadesPorPack'>

/** Arma el estado de la revisión. Las dudosas y las bloqueadas nunca arrancan tildadas (CP-17). */
export function estadoInicial(lectura: LecturaLista, hoy: string, clave: string): EstadoLista {
  return {
    listaToken: lectura.listaToken,
    claveSolicitud: clave,
    proveedorId: lectura.proveedorId,
    vigenciaDesde: hoy,
    aceptarListaRepetida: false,
    lineas: lectura.lineas.map((l) => ({
      leida: l,
      producto: l.producto === null ? null : { id: l.producto.id, nombre: l.producto.nombre, tipo: l.producto.tipo },
      unidadesPorPack: l.propuesta?.unidadesPorPack ?? null,
      precioCostoCentavos: l.propuesta?.precioCostoCentavos ?? null,
      tildada: !l.dudosa && l.tildable && l.producto !== null && l.propuesta !== null,
      corregida: false,
      productoElegido: false,
      editadaDeVerdad: false,
    })),
  }
}

function pesablePorPack(l: LineaListaEstado): boolean {
  return l.producto?.tipo === 'PESABLE' && l.unidadesPorPack !== null && l.unidadesPorPack >= 2
}

function packFuera(l: LineaListaEstado): boolean {
  return l.unidadesPorPack !== null && (l.unidadesPorPack < 1 || l.unidadesPorPack > 9999)
}

function repetidoEn(e: EstadoLista, i: number): boolean {
  const l = e.lineas[i]!
  if (l.producto === null) return false
  const id = l.producto.id
  return e.lineas.some((o, j) => j !== i && o.producto?.id === id)
}

/** Con `repetido` la marca el backend (la 2ª línea con el mismo producto) o la persona al elegir un producto ya usado. */
function repetidoVigente(e: EstadoLista, i: number): boolean {
  const l = e.lineas[i]!
  return (l.leida.motivos.includes('repetido') || l.productoElegido) && repetidoEn(e, i)
}

/** Bloqueada: vino `tildable:false` y nadie la corrigió; ya corregida, se vuelve a evaluar. */
export function bloqueada(e: EstadoLista, i: number): boolean {
  const l = e.lineas[i]!
  if (!l.corregida) return !l.leida.tildable
  return pesablePorPack(l) || packFuera(l) || repetidoVigente(e, i)
}

/** El costo por unidad de la presentación; null si falta algo o no se puede calcular. */
export function costoUnitario(l: LineaListaEstado): number | null {
  if (l.unidadesPorPack === null || l.precioCostoCentavos === null || l.unidadesPorPack < 1 || l.precioCostoCentavos < 0) return null
  return costoUnitarioDePack(l.precioCostoCentavos, l.unidadesPorPack)
}

/** Se puede tildar: no bloqueada, con producto y con presentación completa. */
export function puedeTildar(e: EstadoLista, i: number): boolean {
  const l = e.lineas[i]!
  return !bloqueada(e, i) && l.producto !== null && l.unidadesPorPack !== null && l.precioCostoCentavos !== null
}

/** Tilda o destilda; una línea que no se puede tildar no se tilda nunca. */
export function tildar(e: EstadoLista, i: number, valor = true): void {
  e.lineas[i]!.tildada = valor && puedeTildar(e, i)
}

/**
 * La revisión de costo que sigue valiendo: la del backend mientras la línea tenga el producto que cruzó. Con otro
 * producto elegido, el costo vigente y sus avisos eran de otro artículo.
 */
export function revisionVigente(e: EstadoLista, i: number): LineaLista['revision'] {
  const l = e.lineas[i]!
  if (l.productoElegido && l.producto?.id !== l.leida.producto?.id) return null
  return l.leida.revision
}

/**
 * Los motivos que siguen vigentes en la línea, en el orden de MOTIVOS_LISTA. `variacion_grande` y `factor_sospechoso`
 * salen de la revisión del backend y terminan cuando la persona corrige pack o costo (ya lo miró).
 */
export function motivosVigentes(e: EstadoLista, i: number): string[] {
  const l = e.lineas[i]!
  const lei = l.leida.motivos
  const rev = revisionVigente(e, i)
  const vigentes = new Set<string>()
  for (const m of ['sin_cruce', 'ambiguo', 'codigo_sin_nombre']) if (lei.includes(m) && !l.productoElegido) vigentes.add(m)
  if (lei.includes('sin_costo') && (l.precioCostoCentavos === null || !l.editadaDeVerdad)) vigentes.add('sin_costo')
  if (pesablePorPack(l) || packFuera(l) || (lei.includes('pack_invalido') && !l.corregida) || packSinResolver(l)) vigentes.add('pack_invalido')
  if (repetidoVigente(e, i)) vigentes.add('repetido')
  if (rev?.variacionGrande === true && !l.editadaDeVerdad) vigentes.add('variacion_grande')
  if (rev?.factorSospechoso === true && !l.editadaDeVerdad) vigentes.add('factor_sospechoso')
  if (lei.includes('confianza_baja') && !l.editadaDeVerdad) vigentes.add('confianza_baja')
  return MOTIVOS_LISTA.filter((m) => vigentes.has(m))
}

/** El estado de la fila: bloqueada, dudosa (algún motivo vigente) o buena. */
export function estadoFila(e: EstadoLista, i: number): EstadoFila {
  if (bloqueada(e, i)) return 'bloqueada'
  return motivosVigentes(e, i).length > 0 ? 'dudosa' : 'buena'
}

/** `pack_invalido` de un pesable lleva su propio texto. */
export function esPesablePorPack(e: EstadoLista, i: number): boolean {
  return pesablePorPack(e.lineas[i]!)
}

/** Los campos con que abre «Editar línea»: sin presentación, o con un pack inválido, «Por unidad» y vacíos. */
export function abrirEdicion(e: EstadoLista, i: number): CamposLineaLista {
  const l = e.lineas[i]!
  if (l.unidadesPorPack === null || l.precioCostoCentavos === null || pesablePorPack(l) || packFuera(l)) {
    return { modo: 'UNIDAD', costo: '', unidadesPorPack: '' }
  }
  return l.unidadesPorPack === 1
    ? { modo: 'UNIDAD', costo: centavosAEntrada(l.precioCostoCentavos), unidadesPorPack: '' }
    : { modo: 'PACK', costo: centavosAEntrada(l.precioCostoCentavos), unidadesPorPack: String(l.unidadesPorPack) }
}

/** Se leyó el precio, pero no se puede saber de cuántas unidades es (pack que no se entendió, o menos de un centavo). */
function packSinResolver(l: LineaListaEstado): boolean {
  return l.productoElegido && l.producto?.tipo !== 'PRECIO_LIBRE' && l.precioCostoCentavos === null && l.leida.precioCostoCentavos !== null
}

/**
 * Sin producto el backend no manda propuesta: al elegirlo, la presentación es la que se leyó (sin pack escrito, por
 * unidad). Un pack que no se entendió no se toma como «por unidad»: la línea queda incompleta.
 */
function tomarLoLeido(l: LineaListaEstado): void {
  const { precioCostoCentavos: precio, unidadPack } = l.leida
  if (l.unidadesPorPack !== null || l.precioCostoCentavos !== null || precio === null || l.producto?.tipo === 'PRECIO_LIBRE') return
  if (unidadPack === null && l.leida.motivos.includes('pack_invalido')) return
  const unidades = unidadPack ?? 1
  if (precio <= 0 || unidades < 1 || costoUnitarioDePack(precio, unidades) === 0) return
  l.unidadesPorPack = unidades
  l.precioCostoCentavos = precio
}

/**
 * Elige el producto de la línea: toma el precio y el pack leídos si faltaban y la tilda si ya no le queda ninguna duda y el
 * importe se leyó sin dudas (U-138). Si ese producto no admite el pack, queda bloqueada hasta corregirla.
 */
export function elegirProducto(e: EstadoLista, i: number, p: ProductoLinea): void {
  const l = e.lineas[i]!
  const cambia = l.producto?.id !== p.id
  l.producto = { id: p.id, nombre: p.nombre, tipo: p.tipo }
  l.corregida = true
  l.productoElegido = true
  l.tildada = false
  // Sin propuesta, los importes son los leídos y nadie los miró todavía: una lectura dudosa lo sigue siendo.
  if (cambia && l.leida.propuesta !== null) l.editadaDeVerdad = true
  tomarLoLeido(l)
  tildar(e, i, estadoFila(e, i) === 'buena' && importeSinDudas(l))
}

/**
 * El tilde es «lo miré» (RN-17, CP-17): se pone solo únicamente si la lectura del importe no traía ninguna duda y la lista
 * decía el pack. Si no, lo tilda la persona, después de mirar el costo.
 */
function importeSinDudas(l: LineaListaEstado): boolean {
  const lei = l.leida
  if (lei.unidadPack === null) return false
  if (['confianza_baja', 'sin_costo', 'pack_invalido'].some((m) => lei.motivos.includes(m))) return false
  return lei.revision?.variacionGrande !== true && lei.revision?.factorSospechoso !== true
}

/**
 * «Listo» de «Editar línea». Valida lo mismo que el backend (pack de 1 a 9999, pesable por kilo, costo mayor que cero,
 * costo por unidad de al menos un centavo) y, si sirve, guarda la presentación y destilda la línea.
 */
export function listoLinea(e: EstadoLista, i: number, campos: CamposLineaLista): { ok: true } | Falla {
  const l = e.lineas[i]!
  if (l.producto === null) return { ok: false, error: 'Elegí el producto.' }
  if (l.producto.tipo === 'PRECIO_LIBRE') return { ok: false, error: 'Los productos de precio libre no se cargan en listas.' }
  const costo = centavosDeCampo(campos.costo)
  if (costo === null) return { ok: false, error: 'Revisá el costo.' }
  if (costo === 0) return { ok: false, error: 'El costo tiene que ser mayor que cero.' }
  let unidades = 1
  if (campos.modo === 'PACK') {
    if (l.producto.tipo === 'PESABLE') return { ok: false, error: MENSAJE_PESABLE }
    const t = campos.unidadesPorPack.trim()
    unidades = /^[0-9]{1,4}$/.test(t) ? Number(t) : 0
    if (unidades < 1 || unidades > 9999) return { ok: false, error: MENSAJE_PACK }
  }
  if (costoUnitarioDePack(costo, unidades) === 0) return { ok: false, error: MENSAJE_CENTAVO }
  if (l.unidadesPorPack !== unidades || l.precioCostoCentavos !== costo) l.editadaDeVerdad = true
  l.unidadesPorPack = unidades
  l.precioCostoCentavos = costo
  l.corregida = true
  l.tildada = false
  return { ok: true }
}

/** Entra al pedido: tildada y que se pueda tildar. */
function enviable(e: EstadoLista, i: number): boolean {
  return e.lineas[i]!.tildada && puedeTildar(e, i)
}

/** Las líneas que entran al pedido de confirmar. */
export function lineasEnviables(e: EstadoLista): LineaListaEstado[] {
  return e.lineas.filter((_, i) => enviable(e, i))
}

export function contarTildadas(e: EstadoLista): number {
  return lineasEnviables(e).length
}

/** Cambiar la vigencia reinicia nada más que ella misma (la aceptación del archivo repetido no depende de la fecha). */
export function cambiarVigencia(e: EstadoLista, fecha: string): void {
  e.vigenciaDesde = fecha
}

export function aceptarListaRepetida(e: EstadoLista): void {
  e.aceptarListaRepetida = true
}

/** AAAA-MM-DD real (calendario), no futura. `hoy` en Argentina. */
export function vigenciaValida(fecha: string, hoy: string): boolean {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(fecha)
  if (m === null) return false
  const d = new Date(Date.UTC(Number(m[1]), Number(m[2]) - 1, Number(m[3])))
  if (d.getUTCFullYear() !== Number(m[1]) || d.getUTCMonth() !== Number(m[2]) - 1 || d.getUTCDate() !== Number(m[3])) return false
  return fecha <= hoy
}

/**
 * Cuerpo de `POST /api/compras/listas/confirmar`. Vuelve a filtrar aunque el estado diga otra cosa: solo van las
 * tildadas, con producto, con presentación completa y no bloqueadas. El proveedor es el de la lectura.
 */
export function pedidoConfirmarLista(e: EstadoLista, hoy: string): { ok: true; pedido: Record<string, unknown> } | Falla {
  if (!vigenciaValida(e.vigenciaDesde, hoy)) return { ok: false, error: MENSAJE_FECHA }
  const lineas: Record<string, unknown>[] = []
  const vistos = new Set<number>()
  for (const [i, l] of e.lineas.entries()) {
    if (!enviable(e, i) || l.producto === null || l.unidadesPorPack === null || l.precioCostoCentavos === null) continue
    if (l.precioCostoCentavos <= 0) return { ok: false, error: 'El costo tiene que ser mayor que cero.' }
    if (l.precioCostoCentavos > MAX_IMPORTE_CENTAVOS) return { ok: false, error: 'El costo es demasiado grande.' }
    if (costoUnitarioDePack(l.precioCostoCentavos, l.unidadesPorPack) === 0) return { ok: false, error: MENSAJE_CENTAVO }
    if (vistos.has(l.producto.id)) return { ok: false, error: 'Ese producto está dos veces en la lista. Elegí una sola cotización.' }
    vistos.add(l.producto.id)
    lineas.push({
      producto_id: l.producto.id,
      codigo_proveedor: l.leida.codigoProveedor ?? '',
      descripcion: l.leida.descripcion,
      unidades_por_pack: l.unidadesPorPack,
      precio_costo_centavos: l.precioCostoCentavos,
      confianza_pb: l.leida.confianzaPb ?? 0,
    })
  }
  if (lineas.length === 0) return { ok: false, error: MENSAJE_NINGUNA }
  if (lineas.length > MAX_LINEAS_CONFIRMAR) return { ok: false, error: 'Son demasiados productos para guardar juntos.' }
  return {
    ok: true,
    pedido: {
      clave_solicitud: e.claveSolicitud,
      lista_token: e.listaToken,
      proveedor_id: e.proveedorId,
      vigencia_desde: e.vigenciaDesde,
      aceptar_lista_repetida: e.aceptarListaRepetida,
      ...(e.preciosConIva === undefined ? {} : { precios_con_iva: e.preciosConIva }),
      lineas,
    },
  }
}
