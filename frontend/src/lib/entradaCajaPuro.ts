// Lo puro de stores/entradaCaja (T-DIS-01 Tanda 4c): validaciones del genérico, del pesable, del alta
// rápida y del multiplicador tipeado. Sin runas ni DOM; importes en centavos. RF-12 RF-63 RN-15 CP-40.
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from './api'
import { parsearCentavos, parsearMultiplicador } from './dinero'

export const AVISO_PESABLE_SIN_PRECIO = 'Ese pesable no tiene precio por kilo cargado.'
export const MSG_IMPORTE_GENERICO = 'Ingresá un importe mayor a $0.'

const PATRON_MULT_PARCIAL = /^([0-9]+)\*$/

export function mensajeErrorApi(e: unknown): string {
  if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
  return MENSAJE_GENERICO
}

export function precioKgValido(precioKgCentavos: number | null): boolean {
  return precioKgCentavos !== null && precioKgCentavos > 0
}

export function validarImporteGenerico(texto: string): { ok: true; centavos: number } | { ok: false; mensaje: string } {
  const centavos = parsearCentavos(texto)
  if (centavos === null || centavos <= 0) return { ok: false, mensaje: MSG_IMPORTE_GENERICO }
  return { ok: true, centavos }
}

export function categoriaPorDefecto(cats: readonly { id: number; nombre: string }[]): number | null {
  const general = cats.find((c) => c.nombre.toLowerCase() === 'general') ?? cats[0]
  return general ? general.id : null
}

export interface FormAltaRapida {
  codigo: string
  nombre: string
  precio: string
  categoriaId: number | null
  marca: string
  costo: string
}

export interface PedidoAltaRapida {
  codigo: string
  nombre: string
  precioVentaCentavos: number
  categoriaId: number
  marca: string | null
  costoCentavos: number
}

/** `conCosto` false (Cajero, RN-21): el costo no se carga y viaja 0. */
export function validarAltaRapida(f: FormAltaRapida, conCosto = true): { ok: true; pedido: PedidoAltaRapida } | { ok: false; mensaje: string } {
  const codigo = f.codigo.trim()
  if (codigo === '') return { ok: false, mensaje: 'Ingresá un código válido.' }
  const nombre = f.nombre.trim()
  if (nombre === '') return { ok: false, mensaje: 'Ingresá el nombre del producto.' }
  const precioCentavos = parsearCentavos(f.precio)
  if (precioCentavos === null || precioCentavos <= 0) return { ok: false, mensaje: 'Ingresá un precio mayor a $0.' }
  if (f.categoriaId === null) return { ok: false, mensaje: 'Elegí una categoría.' }
  let costoCentavos = 0
  if (conCosto && f.costo.trim() !== '') {
    const c = parsearCentavos(f.costo)
    if (c === null) return { ok: false, mensaje: 'Ingresá un costo válido.' }
    costoCentavos = c
  }
  const marca = f.marca.trim()
  return {
    ok: true,
    pedido: {
      codigo,
      nombre,
      precioVentaCentavos: precioCentavos,
      categoriaId: f.categoriaId,
      marca: marca === '' ? null : marca,
      costoCentavos,
    },
  }
}

/** `N*` tipeado en el campo Código: N entero de 1 a 1000; cualquier otra cosa, null. */
export function multiplicadorTipeado(filtrado: string): number | null {
  const m = PATRON_MULT_PARCIAL.exec(filtrado)
  return m === null ? null : parsearMultiplicador(m[1])
}
