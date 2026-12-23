// Lógica pura de #/configuracion: textos de las opciones, umbral del lector y
// comparación de lo editado. T-PC1-24.
import type { Generico } from './configuracionApi'
import type { CuentaCobro, DatosCuenta } from './cuentasApi'
import { cuitConGuiones } from './conciliacionVista'
import { formatearPantalla } from './dinero'
import type { CertificadoFiscal } from './fiscalApi'
import { alertaCertificado } from './fiscalVista'
import { pbAEntrada } from './formProducto'
import { textoPorcentajePB, type NivelTope } from './topeVista'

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

// --- T-DIS-06 carril C: textos e insignias del lienzo Configuracion y de los bocetos (LEEME-2). ---

export type TonoInsigniaConfig = 'exito' | 'info' | 'aviso' | 'error' | 'neutra'
export interface InsigniaConfig {
  tono: TonoInsigniaConfig
  texto: string
}

/** Insignia de la tarjeta de cuenta: «✓ Conectada» con token, «Manual» sin él; `prueba` = resultado de «Probar». */
export function insigniaCuenta(c: CuentaCobro, prueba?: 'ok' | 'fallo'): InsigniaConfig {
  if (!c.activo) return { tono: 'neutra', texto: 'Dada de baja' }
  if (!c.tieneToken) return { tono: 'neutra', texto: 'Manual' }
  if (prueba === 'fallo') return { tono: 'aviso', texto: '! Revisar conexión' }
  return { tono: 'exito', texto: '✓ Conectada' }
}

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

/** Lo que hace la cuenta, una etiqueta por cosa (lienzo 64be, ConfCuentas); el CUIT va aparte. */
export function etiquetasCuenta(c: CuentaCobro): string[] {
  const e: string[] = []
  if (!c.tieneToken) {
    if (c.admiteTransferencia) e.push('Transferencia a mano')
    if (c.admiteQr) e.push('QR')
  } else {
    if (c.admiteTransferencia) e.push('Transferencia')
    if (c.admiteQr) e.push(c.mpExternalPosId ? 'QR de la caja' : 'QR sin caja elegida')
  }
  if (c.terminalId) e.push('Point')
  else if (c.admiteTarjeta) e.push('Tarjeta')
  if (c.tieneToken && c.verCobros) e.push('Cobros recibidos')
  return e
}

/** Insignia del certificado de ARCA (nunca solo color: lleva símbolo o palabra). null = vigente. */
export function insigniaCertificado(cert: CertificadoFiscal): InsigniaConfig | null {
  const a = alertaCertificado(cert)
  switch (a.nivel) {
    case 'ambar':
      return { tono: 'aviso', texto: `! ${a.texto}` }
    case 'rojo':
      return { tono: 'error', texto: `✕ ${a.texto}` }
    case 'gris':
      return { tono: 'neutra', texto: a.texto }
    default:
      return null
  }
}

/** Insignia del porcentaje del tope anual (lo calcula el backend). */
export function insigniaTope(nivel: NivelTope, pb: number | null): InsigniaConfig {
  if (pb === null || nivel === 'sin_tope') return { tono: 'neutra', texto: '— Sin tope' }
  const t = textoPorcentajePB(pb)
  if (nivel === 'amarilla') return { tono: 'aviso', texto: `! ${t}` }
  if (nivel === 'roja') return { tono: 'error', texto: `! ${t}` }
  if (nivel === 'superado') return { tono: 'error', texto: `✕ ${t}` }
  return { tono: 'neutra', texto: t }
}

/** Chips de 2 o 3 valores fijos (decisión 4 de LEEME-2): mismos valores que los select de antes. */
export const CHIPS_IMPRESION_MODO = [
  { id: 'preguntar', texto: 'Preguntar' },
  { id: 'siempre', texto: 'Siempre' },
  { id: 'nunca', texto: 'Nunca' },
] as const
/** Modos del lienzo 00f4 (ConfImpresion): «Solo si lo pido» es `nunca`; «Preguntar» solo se ofrece si ya estaba guardado. */
export function opcionesImpresionModo(guardado: string): readonly { id: string; texto: string }[] {
  const base = [
    { id: 'nunca', texto: 'Solo si lo pido' },
    { id: 'siempre', texto: 'Siempre' },
  ]
  return guardado === 'preguntar' ? [{ id: 'preguntar', texto: 'Preguntar' }, ...base] : base
}
export const CHIPS_IMPRESION_DEFAULT = [
  { id: 'imprimir', texto: 'Imprimir' },
  { id: 'no_imprimir', texto: 'No imprimir' },
] as const
export const CHIPS_COLUMNAS = [
  { id: '42', texto: '42' },
  { id: '48', texto: '48' },
] as const
export const CHIPS_PIN_CAJON = [
  { id: '2', texto: '2' },
  { id: '5', texto: '5' },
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
