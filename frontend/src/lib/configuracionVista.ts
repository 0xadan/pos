// Lógica pura de #/configuracion: textos de las opciones, umbral del lector y
// comparación de lo editado. T-PC1-24.
import type { CuentaCobro } from './cuentasApi'
import { cuitConGuiones } from './conciliacionVista'
import { formatearPantalla } from './dinero'
import { pbAEntrada } from './formProducto'

export const UMBRAL_LECTOR_MIN_MS = 20
export const UMBRAL_LECTOR_MAX_MS = 100

export const MENSAJE_UMBRAL_LECTOR = `La velocidad del lector va de ${UMBRAL_LECTOR_MIN_MS} a ${UMBRAL_LECTOR_MAX_MS} ms.`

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

// --- T-DIS-06 carril C: textos e insignias. ---

/**
 * Segunda línea de la tarjeta de cuenta (lienzo Configuracion): CUIT y qué hace (medios, caja, Point, cobros sin venta).
 * Sin datos de Mercado Pago. «Point» si tiene terminal elegida (el id se ve en Editar).
 */
export function detalleCuenta(c: CuentaCobro): string {
  const partes = [`CUIT ${cuitConGuiones(c.cuit)}`]
  if (!c.tieneToken) {
    if (c.admiteTransferencia && !c.admiteQr && !c.admiteTarjeta && !c.terminalId) {
      partes.push('Solo transferencias cargadas a mano')
      return partes.join(' · ')
    }
    if (c.admiteTransferencia) partes.push('Transferencias cargadas a mano')
    if (c.admiteQr) partes.push('QR')
    if (c.terminalId) partes.push('Point')
    else if (c.admiteTarjeta) partes.push('Tarjeta')
    return partes.join(' · ')
  }
  if (c.admiteTransferencia) partes.push('Transferencia')
  if (c.admiteQr) partes.push(c.mpExternalPosId ? 'QR de la caja' : 'QR sin caja elegida')
  if (c.terminalId) partes.push('Point')
  else if (c.admiteTarjeta) partes.push('Tarjeta')
  if (c.verCobros) partes.push('avisa cobros que no son de una venta')
  return partes.join(' · ')
}

export const CHIPS_IMPRESION_DEFAULT = [
  { id: 'imprimir', texto: 'Imprimir' },
  { id: 'no_imprimir', texto: 'No imprimir' },
] as const

/** RF-87: días de los «más vendidos» de la búsqueda. */
export const MENSAJE_DIAS_MAS_VENDIDOS = 'Tiene que estar entre 1 y 365 días.'

/** Entero de 1 a 365 (sin vacío); null si no vale. */
export function parsearDiasMasVendidos(texto: string): number | null {
  const t = texto.trim()
  if (!/^[0-9]{1,3}$/.test(t)) return null
  const n = Number(t)
  return n >= 1 && n <= 365 ? n : null
}
