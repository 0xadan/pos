// Lógica pura de la pantalla de Reposición y del pedido a proveedor (RF-18, RF-90, HU-14, RN-05, RNF-12).
// Todo con enteros (milésimas y centavos), sin float: lo tecleado pasa a milésimas con dígitos, nunca con
// parseFloat. El backend valida y calcula igual. Plan T-PC6-02, tanda 1.
import type { CuerpoPedido, EstadoPedido, GrupoReposicion, ItemReposicion, Pedido, Reposicion, ResumenPedido, TipoReposicion } from './reposicionApi'

/** Tope de una cantidad, en milésimas (cambio 6). */
export const TOPE_CANTIDAD_MILESIMAS = 999_999_999
export const MAX_PACK = 9999
export const MENSAJE_DIAS = 'Elegí entre 1 y 90 días.'

function sinCerosDeSobra(resto: bigint): string {
  return String(resto).padStart(3, '0').replace(/0+$/, '')
}

/** «24»; pesable «800 g» (menos de 1 kg) o «4,2 kg». */
export function textoCantidad(milesimas: number, tipo: TipoReposicion): string {
  const b = BigInt(milesimas)
  const enteros = b / 1000n
  const resto = b % 1000n
  if (tipo === 'PESABLE' && b < 1000n) return `${b} g`
  const base = resto === 0n ? String(enteros) : `${enteros},${sinCerosDeSobra(resto)}`
  return tipo === 'PESABLE' ? `${base} kg` : base
}

/** Lo que va dentro del campo editable: sin unidad (pesable en kilos con coma). */
export function textoCantidadCampo(milesimas: number, tipo: TipoReposicion): string {
  const b = BigInt(milesimas)
  const resto = b % 1000n
  const base = resto === 0n ? String(b / 1000n) : `${b / 1000n},${sinCerosDeSobra(resto)}`
  return tipo === 'PESABLE' ? base : String(b / 1000n)
}

/** «3 bultos»: solo con pack > 1 y la cantidad múltiplo exacto de `pack * 1000`; si no, null. */
export function textoBultos(milesimas: number, pack: number): string | null {
  if (!Number.isSafeInteger(pack) || pack <= 1 || milesimas <= 0) return null
  const paso = BigInt(pack) * 1000n
  const b = BigInt(milesimas)
  if (b % paso !== 0n) return null
  const n = b / paso
  return n === 1n ? '1 bulto' : `${n} bultos`
}

export function textoPack(pack: number, tipo: TipoReposicion): string {
  return tipo === 'PESABLE' ? '—' : String(pack)
}

function paso(pack: number, tipo: TipoReposicion): number {
  return tipo === 'PESABLE' ? 1000 : pack * 1000
}

export function puedeSumar(milesimas: number, pack: number, tipo: TipoReposicion): boolean {
  return milesimas + paso(pack, tipo) <= TOPE_CANTIDAD_MILESIMAS
}

export function puedeRestar(milesimas: number, pack: number, tipo: TipoReposicion): boolean {
  const queda = milesimas - paso(pack, tipo)
  return tipo === 'PESABLE' ? queda > 0 : queda >= 1000
}

/** «+»: de a un pack (NORMAL) o de a 1 kg (PESABLE). Si pasaría el tope, deja la cantidad como está. */
export function sumarPack(milesimas: number, pack: number, tipo: TipoReposicion): number {
  return puedeSumar(milesimas, pack, tipo) ? milesimas + paso(pack, tipo) : milesimas
}

/** «−»: lo inverso; si quedaría fuera de rango, deja la cantidad como está (el botón se apaga). */
export function restarPack(milesimas: number, pack: number, tipo: TipoReposicion): number {
  return puedeRestar(milesimas, pack, tipo) ? milesimas - paso(pack, tipo) : milesimas
}

/**
 * Cantidad tecleada → milésimas. NORMAL: solo enteros ≥ 1. PESABLE: kilos con coma y hasta 3 decimales, > 0.
 * Tope 999 999 999. Inválido → null (el campo se marca y no se guarda).
 */
export function milesimasDeTexto(texto: string, tipo: TipoReposicion): number | null {
  const t = texto.trim()
  let mil: number
  if (tipo === 'NORMAL') {
    if (!/^\d{1,6}$/.test(t)) return null
    mil = Number(t) * 1000
  } else {
    const m = /^(\d{1,6})(?:,(\d{1,3}))?$/.exec(t)
    if (m === null) return null
    mil = Number(m[1]) * 1000 + Number((m[2] ?? '').padEnd(3, '0'))
  }
  return mil >= 1 && mil <= TOPE_CANTIDAD_MILESIMAS ? mil : null
}

/** Unidades por pack tecleadas: entero de 1 a 9999, o null. */
export function packDeTexto(texto: string): number | null {
  const t = texto.trim()
  if (!/^\d{1,4}$/.test(t)) return null
  const n = Number(t)
  return n >= 1 && n <= MAX_PACK ? n : null
}

/** POST «Armar pedido»: cantidad = sugerida, pack de la reposición (pesable siempre 1), sin costos. */
export function cuerpoDesdeGrupo(g: GrupoReposicion): CuerpoPedido {
  return {
    proveedorId: g.proveedorId,
    incluyeCostos: false,
    items: g.items.map((i) => ({
      productoId: i.productoId,
      cantidadMilesimas: i.cantidadSugeridaMilesimas,
      unidadesPorPack: i.tipo === 'PESABLE' ? 1 : i.unidadesPorPack,
      cantidadSugeridaMilesimas: i.cantidadSugeridaMilesimas,
    })),
  }
}

/** PUT del guardado automático: reemplazo completo con lo que hay en pantalla. */
export function cuerpoDesdePedido(p: Pick<Pedido, 'proveedorId' | 'incluyeCostos' | 'items'>): CuerpoPedido {
  return {
    proveedorId: p.proveedorId,
    incluyeCostos: p.incluyeCostos,
    items: p.items.map((i) => ({
      productoId: i.productoId,
      cantidadMilesimas: i.cantidadMilesimas,
      unidadesPorPack: i.unidadesPorPack,
      cantidadSugeridaMilesimas: i.cantidadSugeridaMilesimas,
      ...(i.piezas === undefined ? {} : { piezas: i.piezas }),
    })),
  }
}

/** Campo «Otro» de los días: entero de 1 a 90, si no el error se muestra sin pedir al backend. */
export function validarDias(texto: string): { ok: true; dias: number } | { ok: false; mensaje: string } {
  const t = texto.trim()
  if (/^\d{1,6}$/.test(t)) {
    const n = Number(t)
    if (n >= 1 && n <= 90) return { ok: true, dias: n }
  }
  return { ok: false, mensaje: MENSAJE_DIAS }
}

function diaMes(fecha: string): string {
  const [, m, d] = fecha.split('-')
  return `${d}/${m}`
}

/** «Del 10/12 al 16/12». */
export function rangoTexto(desdeFecha: string, hastaFecha: string): string {
  return `Del ${diaMes(desdeFecha)} al ${diaMes(hastaFecha)}`
}

export function textoVacio(dias: number): string {
  return dias === 1 ? 'Sin ventas en este día.' : `Sin ventas en estos ${dias} días.`
}

export type ChipPedidos = 'Todos' | 'Borradores' | 'Enviados' | 'Recibidos' | 'Anulados'

export function estadoDeChip(chip: ChipPedidos): EstadoPedido | undefined {
  if (chip === 'Borradores') return 'BORRADOR'
  if (chip === 'Enviados') return 'ENVIADO'
  if (chip === 'Recibidos') return 'RECIBIDO'
  if (chip === 'Anulados') return 'ANULADO'
  return undefined
}

const FORMATO_FILA = new Intl.DateTimeFormat('es-AR', {
  timeZone: 'America/Argentina/Buenos_Aires',
  day: '2-digit',
  month: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
  hourCycle: 'h23',
})

/** «16/12 10:42» en hora de Buenos Aires: `enviadoEn`, y si no hay, `createdAt`. */
export function fechaFila(r: { enviadoEn: string | null; createdAt: string }): string {
  const partes = Object.fromEntries(FORMATO_FILA.formatToParts(new Date(r.enviadoEn ?? r.createdAt)).map((p) => [p.type, p.value]))
  return `${partes.day!.padStart(2, '0')}/${partes.month!.padStart(2, '0')} ${partes.hour}:${partes.minute}`
}

export const SIN_PROVEEDOR = 0

export interface ProveedorReposicion {
  /** `SIN_PROVEEDOR` para los que no tienen. */
  id: number
  nombre: string
  items: ItemReposicion[]
  grupo: GrupoReposicion | null
  /** Cuántos están anotados con «Se acabó». */
  anotados: number
}

/** Proveedores de la izquierda, en el orden del backend; «Sin proveedor» va último, salvo que tenga algo anotado (RF-18). */
export function proveedoresReposicion(r: Reposicion): ProveedorReposicion[] {
  const fila = (id: number, nombre: string, items: ItemReposicion[], grupo: GrupoReposicion | null): ProveedorReposicion => ({
    id,
    nombre,
    items,
    grupo,
    anotados: items.filter((i) => i.anotado != null).length,
  })
  const lista = r.grupos.map((g) => fila(g.proveedorId, g.proveedorNombre, g.items, g))
  if (r.sinProveedor.length > 0) lista.push(fila(SIN_PROVEEDOR, 'Sin proveedor', r.sinProveedor, null))
  return lista.sort((a, b) => Number(b.anotados > 0) - Number(a.anotados > 0))
}

/** El borrador abierto de un proveedor (el de id mayor si hubiera más de uno); null si no hay. */
export function borradorPorProveedor(pedidos: readonly ResumenPedido[], proveedorId: number): ResumenPedido | null {
  let mejor: ResumenPedido | null = null
  for (const p of pedidos) {
    if (p.estado !== 'BORRADOR' || p.proveedorId !== proveedorId) continue
    if (mejor === null || p.id > mejor.id) mejor = p
  }
  return mejor
}

/** Insignias de la fila de grupo y texto de su botón. */
export function insigniasGrupo(g: Pick<GrupoReposicion, 'telefonoValido'>, borrador: unknown | null): { insignias: string[]; boton: 'Editar pedido' | 'Armar pedido' } {
  const insignias: string[] = []
  if (borrador !== null) insignias.push('Borrador')
  if (!g.telefonoValido) insignias.push('Sin teléfono')
  return { insignias, boton: borrador !== null ? 'Editar pedido' : 'Armar pedido' }
}

export type AccionError = 'recargar_enviado' | 'aviso' | 'volver'

/** Qué hace la pantalla ante un error de la API (409 por pedido enviado → mostrar el enviado). */
export function accionError(codigo: string): AccionError {
  if (codigo === 'pedido_no_editable' || codigo === 'pedido_ya_enviado') return 'recargar_enviado'
  if (codigo === 'no_existe') return 'volver'
  return 'aviso'
}

export type Subvista =
  | { tipo: 'lista' }
  | { tipo: 'pedidos' }
  | { tipo: 'pedido'; id: number }
  | { tipo: 'agenda' }
  | { tipo: 'pagos-cerrados' }
  | { tipo: 'pedido-nuevo'; proveedorId: number }

function idPositivo(t: string | undefined): number | null {
  if (t === undefined || !/^\d{1,15}$/.test(t)) return null
  const n = Number(t)
  return n > 0 ? n : null
}

/**
 * Subpágina de `#/compras/reposicion/…` a partir de las partes que siguen a «reposicion»
 * (tolera que la primera sea «reposicion»). Un id que no sirve vuelve a la lista.
 */
export function subvista(partes: readonly string[]): Subvista {
  const p = partes[0] === 'reposicion' ? partes.slice(1) : partes
  if (p[0] === 'agenda') {
    if (p[1] === undefined) return { tipo: 'agenda' }
    return p[1] === 'cerrados' && p[2] === undefined ? { tipo: 'pagos-cerrados' } : { tipo: 'lista' }
  }
  if (p[0] !== 'pedidos') return { tipo: 'lista' }
  if (p[1] === undefined) return { tipo: 'pedidos' }
  if (p[1] === 'nuevo') {
    const prov = idPositivo(p[2])
    return prov === null || p[3] !== undefined ? { tipo: 'lista' } : { tipo: 'pedido-nuevo', proveedorId: prov }
  }
  const id = idPositivo(p[1])
  return id === null ? { tipo: 'lista' } : { tipo: 'pedido', id }
}
