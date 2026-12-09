// Lógica pura de #/configuracion: textos de las opciones, umbral del lector y
// comparación de lo editado. T-PC1-24.
import type { Generico } from './configuracionApi'
import type { CuentaCobro, DatosCuenta } from './cuentasApi'
import { formatearPantalla } from './dinero'
import { pbAEntrada } from './formProducto'

export const UMBRAL_LECTOR_MIN_MS = 20
export const UMBRAL_LECTOR_MAX_MS = 100

export function parsearUmbralLector(texto: string): number | null {
  const t = texto.trim()
  if (!/^\d{1,3}$/.test(t)) return null
  const n = Number(t)
  return n >= UMBRAL_LECTOR_MIN_MS && n <= UMBRAL_LECTOR_MAX_MS ? n : null
}

/** Mínimo de Mercado Pago para el vencimiento del QR. */
export const VENCIMIENTO_QR_MIN_S = 30

export function vencimientoASegundos(valor: string): string {
  const m = /^PT(?:(\d+)H)?(?:(\d+)M)?(?:(\d+)S)?$/.exec(valor)
  if (!m) return ''
  return String(Number(m[1] ?? 0) * 3600 + Number(m[2] ?? 0) * 60 + Number(m[3] ?? 0))
}

export function segundosAVencimiento(texto: string): string | null {
  const t = texto.trim()
  if (!/^\d{1,6}$/.test(t) || Number(t) < VENCIMIENTO_QR_MIN_S) return null
  return `PT${Number(t)}S`
}

/** Valor de una opción que no se edita, sin unidades internas ni JSON. */
export function textoValorFlag(clave: string, valor: unknown): string {
  if (typeof valor === 'number' && clave.endsWith('_centavos')) return formatearPantalla(valor)
  if (typeof valor === 'number' && clave.endsWith('_pb')) return `${pbAEntrada(valor)}%`
  if (clave.endsWith('_pct') && Array.isArray(valor)) return valor.map((v) => `${String(v)}%`).join(', ')
  if (clave === 'mp_qr_vencimiento') {
    const m = /^PT(\d+)M$/.exec(String(valor))
    if (m) return `${m[1]} minutos`
  }
  if (Array.isArray(valor)) return valor.join(', ')
  if (typeof valor !== 'object' || valor === null) return String(valor)
  const o = valor as Record<string, unknown>
  if (clave === 'transferencia_ventana') return `${String(o.antes_min)} min antes, ${String(o.despues_min)} min después`
  if (clave === 'balanza_ean') {
    const prefijos = (o.prefijos as string[]).join(', ')
    return `Prefijo ${prefijos}; PLU de ${String(o.plu_digitos)} dígitos; ${String(o.valor)} de ${String(o.valor_digitos)} dígitos; ${String(o.decimales)} decimales`
  }
  return Object.entries(o)
    .map(([k, v]) => `${k.replaceAll('_', ' ')}: ${textoValorFlag(k, v)}`)
    .join('; ')
}

/** La cuenta guardada ya tiene lo que se quiere guardar. */
export function mismaCuenta(c: CuentaCobro, d: DatosCuenta): boolean {
  return (
    c.cuit === d.cuit &&
    c.tipo === d.tipo &&
    c.nombre === d.nombre &&
    (c.alias ?? null) === (d.alias || null) &&
    (c.cvu ?? null) === (d.cvu || null) &&
    (c.terminalId ?? null) === (d.terminalId || null) &&
    c.admiteTransferencia === d.admiteTransferencia &&
    c.admiteQr === d.admiteQr &&
    c.admiteTarjeta === d.admiteTarjeta
  )
}

export interface FilaGenerico {
  codigo: string
  nombre: string
  categoriaId: number
  margen: string
}

export const filaDeGenerico = (g: Generico): FilaGenerico => ({
  codigo: g.codigo,
  nombre: g.nombre,
  categoriaId: g.categoriaId,
  margen: pbAEntrada(g.margenEstimadoPb),
})

/**
 * Filas tras recargar: la guardada y las que no se tocaron toman lo nuevo; las
 * demás conservan lo escrito.
 */
export function mezclarFilas(filas: FilaGenerico[], previos: Generico[], nuevos: Generico[], guardada: string): FilaGenerico[] {
  return nuevos.map((g) => {
    const fila = filas.find((f) => f.codigo === g.codigo)
    const previo = previos.find((p) => p.codigo === g.codigo)
    if (g.codigo === guardada || fila === undefined || previo === undefined) return filaDeGenerico(g)
    const base = filaDeGenerico(previo)
    const editada = fila.nombre !== base.nombre || fila.categoriaId !== base.categoriaId || fila.margen !== base.margen
    return editada ? fila : filaDeGenerico(g)
  })
}
