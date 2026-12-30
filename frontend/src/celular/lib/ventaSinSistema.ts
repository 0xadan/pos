// Vender sin conexión con el local (RF-95, RN-28): leer un código con la copia, armar la venta y lo que se manda al
// pasarla. Puro. El ticket y las ofertas están en lib/ofertas; dónde se guarda, en ventasIDB.
import type { FilaBusqueda } from '../../lib/busqueda'
import type { ItemTicket } from '../../lib/ticket'
import { filtrar, rubroDe, type ClienteCopia, type CodigoCopia, type Copia, type CuentaCopia, type FormatoBalanza, type ProductoCopia } from './copia'
import { digitoValido } from './lecturas'
import type { Renglon } from './ofertas'

export type MedioSinSistema = 'EFECTIVO' | 'TRANSFERENCIA' | 'QR' | 'TARJETA' | 'FIADO'
export const NOMBRE_MEDIO: Record<MedioSinSistema, string> = {
  EFECTIVO: 'Efectivo',
  TRANSFERENCIA: 'Transferencia',
  QR: 'QR',
  TARJETA: 'Tarjeta',
  FIADO: 'Fiado',
}
export const MEDIOS = Object.keys(NOMBRE_MEDIO) as MedioSinSistema[]
export const MARCAS = ['Visa', 'Mastercard', 'Cabal', 'Otra'] as const

/** Lo que recibe la PC (ventaLote en backend/internal/pos/adaptadores/http/contingencia.go). */
export interface VentaLote {
  clave: string
  hora: string
  usuario_id: number
  /** El nombre se eligió sin PIN. */
  sin_comprobar: boolean
  renglones: Renglon[]
  total_centavos: number
  medio: MedioSinSistema
  recibido_centavos: number | null
  cuenta_cobro_id: number | null
  marca: string | null
  cuotas: number | null
  lote: string | null
  cupon: string | null
  cliente_id: number | null
}

/** Una venta guardada en el celular. Lo vendido no cambia más: solo se la puede marcar como cargada por error. */
export interface VentaGuardada {
  clave: string
  lote: VentaLote
  /** Para mostrarla sin la copia. */
  vendedor: string
  cuenta: string | null
  cliente: string | null
  por_error: boolean
  /** Se mandó a la caja y no se sabe si entró: hasta saberlo no se puede marcar por error. */
  mandada: boolean
}

export interface Pago {
  medio: MedioSinSistema
  recibidoCentavos?: number
  cuenta?: CuentaCopia
  marca?: string
  lote?: string
  cupon?: string
  cliente?: ClienteCopia
}

/** Qué le falta al pago para poder guardar la venta; null = está completo. Son las reglas de validarPago en la PC. */
export function faltaEnPago(p: Pago, totalCentavos: number): string | null {
  switch (p.medio) {
    case 'EFECTIVO':
      return p.recibidoCentavos !== undefined && p.recibidoCentavos >= totalCentavos ? null : 'El efectivo no alcanza.'
    case 'FIADO':
      return p.cliente ? null : 'Elegí el cliente.'
    case 'TARJETA':
      if (!p.cuenta) return 'Elegí la cuenta que cobra.'
      if (!p.marca) return 'Elegí la marca de la tarjeta.'
      return (p.lote?.trim() ?? '') === '' ? ((p.cupon?.trim() ?? '') === '' ? null : 'Falta el lote.') : (p.cupon?.trim() ?? '') === '' ? 'Falta el cupón.' : null
    default:
      return p.cuenta ? null : 'Elegí la cuenta que cobra.'
  }
}

const texto = (t: string | undefined): string | null => t?.trim() || null

export function armarVenta(v: {
  clave: string
  hora: Date
  vendedor: { id: number; nombre: string; sinComprobar: boolean }
  renglones: readonly Renglon[]
  totalCentavos: number
  pago: Pago
}): VentaGuardada {
  const { pago } = v
  const digital = pago.medio === 'TRANSFERENCIA' || pago.medio === 'QR' || pago.medio === 'TARJETA'
  const tarjeta = pago.medio === 'TARJETA'
  const cuenta = digital ? pago.cuenta : undefined
  const cliente = pago.medio === 'FIADO' ? pago.cliente : undefined
  return {
    clave: v.clave,
    lote: {
      clave: v.clave,
      hora: v.hora.toISOString(),
      usuario_id: v.vendedor.id,
      sin_comprobar: v.vendedor.sinComprobar,
      renglones: v.renglones.map((r) => ({ ...r })),
      total_centavos: v.totalCentavos,
      medio: pago.medio,
      recibido_centavos: pago.medio === 'EFECTIVO' ? (pago.recibidoCentavos ?? null) : null,
      cuenta_cobro_id: cuenta?.id ?? null,
      marca: tarjeta ? texto(pago.marca) : null,
      // Sin sistema, siempre 1: el recargo en cuotas lo decide el Dueño en la PC (RF-53).
      cuotas: tarjeta ? 1 : null,
      lote: tarjeta ? texto(pago.lote) : null,
      cupon: tarjeta ? texto(pago.cupon) : null,
      cliente_id: cliente?.id ?? null,
    },
    vendedor: v.vendedor.nombre,
    cuenta: cuenta?.nombre ?? null,
    cliente: cliente?.nombre ?? null,
    por_error: false,
    mandada: false,
  }
}

const suma = (l: readonly number[]): number => l.reduce((s, n) => s + n, 0)

export interface Resumen {
  cantidad: number
  totalCentavos: number
  desde: string | null
  hasta: string | null
  medios: { medio: MedioSinSistema; cantidad: number; totalCentavos: number }[]
}

export function resumenDe(ventas: readonly VentaGuardada[]): Resumen {
  const horas = ventas.map((v) => v.lote.hora).sort()
  return {
    cantidad: ventas.length,
    totalCentavos: suma(ventas.map((v) => v.lote.total_centavos)),
    desde: horas[0] ?? null,
    hasta: horas.at(-1) ?? null,
    medios: MEDIOS.flatMap((medio) => {
      const suyas = ventas.filter((v) => v.lote.medio === medio)
      return suyas.length === 0 ? [] : [{ medio, cantidad: suyas.length, totalCentavos: suma(suyas.map((v) => v.lote.total_centavos)) }]
    }),
  }
}

/** Lo que le queda del límite, contando lo que ya se le fió en este celular y no se pasó. null = sin límite. */
export function quedaDe(cliente: ClienteCopia, guardadas: readonly VentaGuardada[]): number | null {
  if (cliente.queda_centavos === null) return null
  const fiado = suma(guardadas.filter((v) => !v.por_error && v.lote.cliente_id === cliente.id).map((v) => v.lote.total_centavos))
  return Math.max(cliente.queda_centavos - fiado, 0)
}

const ADMITE = { TRANSFERENCIA: 'transferencia', QR: 'qr', TARJETA: 'tarjeta' } as const

/** Las cuentas que cobran con ese medio, primero la del rubro que más pesa en el ticket (RN-16). */
export function cuentasPara(c: Copia, medio: MedioSinSistema, renglones: readonly Renglon[]): CuentaCopia[] {
  if (medio === 'EFECTIVO' || medio === 'FIADO') return []
  const porRubro = new Map<number, number>()
  for (const r of renglones) {
    const cat = c.productos.get(r.producto_id ?? -1)?.categoria_id
    const rubro = c.partes.categorias.find((x) => x.id === cat)?.rubro_id
    if (rubro !== undefined) porRubro.set(rubro, (porRubro.get(rubro) ?? 0) + r.importe_centavos)
  }
  const principal = [...porRubro].sort((a, b) => b[1] - a[1])[0]?.[0]
  const orden = (x: CuentaCopia): number => (x.rubro_id === principal ? 0 : x.rubro_id === null ? 1 : 2)
  return c.partes.cuentas.filter((x) => x[ADMITE[medio]]).sort((a, b) => orden(a) - orden(b))
}

// ── Leer un código ──

export type Leido =
  | { tipo: 'producto'; producto: ProductoCopia; codigo?: CodigoCopia }
  | { tipo: 'pesado'; producto: ProductoCopia; gramos?: number; importeCentavos?: number }
  | { tipo: 'no_esta' }
  | { tipo: 'error'; mensaje: string }

const PLU_MIN = 100
const PLU_MAX = 399

/** Una etiqueta EAN-13 de la balanza; null = no es una etiqueta (LeerEtiquetaBalanza en pos/dominio/balanza.go). */
function leerEtiqueta(codigo: string, f: FormatoBalanza): { plu: number; importeCentavos?: number; gramos?: number } | { error: string } | null {
  if (!/^\d{13}$/.test(codigo) || !f.prefijos.some((p) => p !== '' && codigo.startsWith(p))) return null
  const ini = 12 - f.plu_digitos - f.valor_digitos
  const maximo = f.valor === 'importe' ? 2 : 3
  if (!digitoValido(codigo, 'EAN13') || ini < 0 || f.plu_digitos < 1 || f.valor_digitos < 1 || f.decimales < 0 || f.decimales > maximo) {
    return { error: 'La etiqueta de la balanza no se leyó bien. Escaneala de nuevo.' }
  }
  const plu = Number(codigo.slice(ini, ini + f.plu_digitos))
  const valor = Number(codigo.slice(ini + f.plu_digitos, 12))
  if (valor === 0) return { error: 'La etiqueta de la balanza no trae el valor.' }
  const escalado = valor * 10 ** (maximo - f.decimales)
  return f.valor === 'importe' ? { plu, importeCentavos: escalado } : { plu, gramos: escalado }
}

/** Mismo orden que la PC (RN-20): el código de barras exacto y después la etiqueta de la balanza; a mano, genérico y PLU. */
export function leerCodigo(c: Copia, codigos: readonly string[], origen: 'lector' | 'teclado'): Leido {
  const todos = [...c.productos.values()]
  for (const codigo of codigos) {
    for (const producto of todos) {
      const suyo = producto.codigos.find((x) => x.codigo === codigo)
      if (suyo) return { tipo: 'producto', producto, codigo: suyo }
    }
  }
  if (origen === 'teclado') {
    const p = todos.find((x) => codigos.includes(x.codigo_generico ?? '')) ?? todos.find((x) => x.plu !== null && codigos.includes(String(x.plu)))
    return p ? { tipo: 'producto', producto: p } : { tipo: 'no_esta' }
  }
  const formato = c.partes.comoVende?.balanza
  // Un 13 que empieza con cero llega como UPC-A de 12: `codigos` trae las dos formas.
  for (const codigo of formato ? codigos : []) {
    const e = leerEtiqueta(codigo, formato!)
    if (e === null) continue
    if ('error' in e) return { tipo: 'error', mensaje: e.error }
    const producto = e.plu < PLU_MIN || e.plu > PLU_MAX ? undefined : todos.find((x) => x.plu === e.plu && x.tipo === 'PESABLE')
    if (!producto) return { tipo: 'error', mensaje: `No hay un producto con el PLU ${e.plu}.` }
    return { tipo: 'pesado', producto, gramos: e.gramos, importeCentavos: e.importeCentavos }
  }
  return { tipo: 'no_esta' }
}

// ── Lo que muestran las pantallas de Vender ──

export type FilaSumar = Pick<
  FilaBusqueda,
  'productoId' | 'nombre' | 'tipo' | 'codigo' | 'codigoGenerico' | 'plu' | 'rubroNombre' | 'precioVentaCentavos' | 'precioKgCentavos'
>

export const filaDe = (c: Copia, p: ProductoCopia): FilaSumar => ({
  productoId: p.id,
  nombre: p.nombre,
  tipo: p.tipo,
  codigo: p.codigos[0]?.codigo ?? null,
  codigoGenerico: p.codigo_generico,
  plu: p.plu,
  rubroNombre: rubroDe(c, p),
  precioVentaCentavos: p.tipo === 'NORMAL' ? p.precio_centavos : null,
  precioKgCentavos: p.tipo === 'PESABLE' ? p.precio_centavos : null,
})

const MAX_FILAS = 50

export const buscarParaSumar = (c: Copia, q: string): FilaSumar[] =>
  filtrar(c, q)
    .filter((p) => p.tipo === 'PRECIO_LIBRE' || p.precio_centavos !== null)
    .slice(0, MAX_FILAS)
    .map((p) => filaDe(c, p))

/** Un renglón como los muestra el ticket. El id es su posición: vale hasta el próximo cambio. */
export const itemDe = (r: Renglon, id: number): ItemTicket => ({
  id,
  productoId: r.producto_id,
  itemAjustadoId: r.ajusta_a,
  ofertaId: r.oferta_id,
  tipo: r.tipo,
  descripcion: r.descripcion,
  cantidadMilesimas: r.cantidad_milesimas,
  unidadesPorPack: r.unidades_por_pack,
  precioUnitarioCentavos: r.precio_unitario_centavos,
  importeCentavos: r.importe_centavos,
})
