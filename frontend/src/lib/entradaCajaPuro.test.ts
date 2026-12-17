// T-DIS-01 Tanda 4c. Módulo nuevo `lib/entradaCajaPuro.ts`: lo puro de stores/entradaCaja de CajaPC.svelte
// (enviarCodigoActual, confirmarGenerico, confirmarProductoRapido, cargarCategoriasParaRapido, alEditarCodigo).
// Sin runas ni DOM. RF-12 RF-63 RN-15 CP-40 (pesable), alta rápida. Mensajes idénticos al código actual.
//
// Contrato fijado:
//   export const AVISO_PESABLE_SIN_PRECIO = 'Ese pesable no tiene precio por kilo cargado.'
//   export const MSG_IMPORTE_GENERICO = 'Ingresá un importe mayor a $0.'
//   export function mensajeErrorApi(e: unknown): string
//     // ErrorApi 'sin_conexion' -> MENSAJE_SIN_CONEXION; otro ErrorApi -> e.message; lo demás -> MENSAJE_GENERICO
//   export function precioKgValido(precioKgCentavos: number | null): boolean   // no null y > 0
//   export function validarImporteGenerico(texto: string): { ok: true; centavos: number } | { ok: false; mensaje: string }
//     // parsearCentavos: null o <= 0 -> MSG_IMPORTE_GENERICO
//   export function categoriaPorDefecto(cats: readonly { id: number; nombre: string }[]): number | null
//     // la de nombre 'general' (sin distinguir mayúsculas) o, si no, la primera; vacío -> null
//   export interface FormAltaRapida { codigo: string; nombre: string; precio: string; categoriaId: number | null; marca: string; costo: string }
//   export interface PedidoAltaRapida { codigo: string; nombre: string; precioVentaCentavos: number; categoriaId: number; marca: string | null; costoCentavos: number }
//   export function validarAltaRapida(f: FormAltaRapida): { ok: true; pedido: PedidoAltaRapida } | { ok: false; mensaje: string }
//     // orden: código vacío 'Ingresá un código válido.' > nombre vacío 'Ingresá el nombre del producto.' >
//     // precio null o <= 0 'Ingresá un precio mayor a $0.' > categoría null 'Elegí una categoría.' >
//     // costo no vacío e ilegible 'Ingresá un costo válido.'. Textos con trim; marca vacía -> null; costo vacío -> 0
//   export function multiplicadorTipeado(filtrado: string): number | null
//     // 'N*' (solo dígitos y '*' final) con N entero 1..1000 -> N; cualquier otra cosa -> null
import { describe, expect, it } from 'vitest'
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from './api'
import {
  AVISO_PESABLE_SIN_PRECIO,
  MSG_IMPORTE_GENERICO,
  categoriaPorDefecto,
  mensajeErrorApi,
  multiplicadorTipeado,
  precioKgValido,
  validarAltaRapida,
  validarImporteGenerico,
  type FormAltaRapida,
} from './entradaCajaPuro'

describe('entradaCajaPuro (T-DIS-01 4c)', () => {
  it('textos fijos', () => {
    expect(AVISO_PESABLE_SIN_PRECIO).toBe('Ese pesable no tiene precio por kilo cargado.')
    expect(MSG_IMPORTE_GENERICO).toBe('Ingresá un importe mayor a $0.')
  })

  // RF-63 "mensaje de error de API"
  it('mensajeErrorApi', () => {
    expect(mensajeErrorApi(new ErrorApi('sin_conexion', 'x', 0))).toBe(MENSAJE_SIN_CONEXION)
    expect(mensajeErrorApi(new ErrorApi('otro', 'Código repetido', 409))).toBe('Código repetido')
    expect(mensajeErrorApi(new Error('boom'))).toBe(MENSAJE_GENERICO)
    expect(mensajeErrorApi(null)).toBe(MENSAJE_GENERICO)
  })

  // CP-40 "Pesable sin precio por kilo"
  it('precioKgValido: null y no positivo se rechazan', () => {
    expect(precioKgValido(null)).toBe(false)
    expect(precioKgValido(0)).toBe(false)
    expect(precioKgValido(-1)).toBe(false)
    expect(precioKgValido(1)).toBe(true)
    expect(precioKgValido(1250000)).toBe(true)
  })

  // RF-02 "genérico con importe"
  it('validarImporteGenerico', () => {
    expect(validarImporteGenerico('1500')).toEqual({ ok: true, centavos: 150000 })
    expect(validarImporteGenerico('12,5')).toEqual({ ok: true, centavos: 1250 })
    expect(validarImporteGenerico('0,01')).toEqual({ ok: true, centavos: 1 })
    for (const t of ['', 'abc', '0', '0,00', '-5']) {
      expect(validarImporteGenerico(t)).toEqual({ ok: false, mensaje: MSG_IMPORTE_GENERICO })
    }
  })

  // RF-12 "categoría por defecto del alta rápida"
  it('categoriaPorDefecto', () => {
    expect(categoriaPorDefecto([])).toBeNull()
    expect(categoriaPorDefecto([{ id: 3, nombre: 'Bebidas' }, { id: 9, nombre: 'GENERAL' }])).toBe(9)
    expect(categoriaPorDefecto([{ id: 3, nombre: 'Bebidas' }, { id: 4, nombre: 'Lácteos' }])).toBe(3)
  })

  const base: FormAltaRapida = {
    codigo: ' 7790895000997 ',
    nombre: ' Coca-Cola 1,5 L ',
    precio: '2500',
    categoriaId: 2,
    marca: ' Coca-Cola ',
    costo: '',
  }

  // RN-21 (revisión F4): sin costo habilitado (Cajero o sin cargar) el costo es 0 aunque el campo tenga texto.
  it('validarAltaRapida sin conCosto: ignora el texto del costo', () => {
    expect(validarAltaRapida({ ...base, costo: '1800,50' }, false)).toMatchObject({ ok: true, pedido: { costoCentavos: 0 } })
    expect(validarAltaRapida({ ...base, costo: 'abc' }, false)).toMatchObject({ ok: true, pedido: { costoCentavos: 0 } })
  })

  // RF-12 "alta rápida desde el ticket"
  it('validarAltaRapida: pedido completo en centavos, con trim', () => {
    expect(validarAltaRapida(base)).toEqual({
      ok: true,
      pedido: {
        codigo: '7790895000997',
        nombre: 'Coca-Cola 1,5 L',
        precioVentaCentavos: 250000,
        categoriaId: 2,
        marca: 'Coca-Cola',
        costoCentavos: 0,
      },
    })
    const r = validarAltaRapida({ ...base, marca: '  ', costo: '1800,50' })
    expect(r).toMatchObject({ ok: true, pedido: { marca: null, costoCentavos: 180050 } })
  })

  it('validarAltaRapida: mensajes y orden de chequeos', () => {
    const err = (f: Partial<FormAltaRapida>) => validarAltaRapida({ ...base, ...f })
    expect(err({ codigo: '  ' })).toEqual({ ok: false, mensaje: 'Ingresá un código válido.' })
    expect(err({ nombre: ' ' })).toEqual({ ok: false, mensaje: 'Ingresá el nombre del producto.' })
    expect(err({ precio: '0' })).toEqual({ ok: false, mensaje: 'Ingresá un precio mayor a $0.' })
    expect(err({ precio: 'x' })).toEqual({ ok: false, mensaje: 'Ingresá un precio mayor a $0.' })
    expect(err({ categoriaId: null })).toEqual({ ok: false, mensaje: 'Elegí una categoría.' })
    expect(err({ costo: 'abc' })).toEqual({ ok: false, mensaje: 'Ingresá un costo válido.' })
    // costo 0 es válido (solo el precio exige > 0)
    expect(err({ costo: '0' })).toMatchObject({ ok: true, pedido: { costoCentavos: 0 } })
    // orden: todo mal -> gana el código; sin código ni nombre -> código; sin precio y sin categoría -> precio
    expect(err({ codigo: '', nombre: '', precio: '', categoriaId: null, costo: 'x' })).toMatchObject({ mensaje: 'Ingresá un código válido.' })
    expect(err({ nombre: '', precio: '' })).toMatchObject({ mensaje: 'Ingresá el nombre del producto.' })
    expect(err({ precio: '', categoriaId: null, costo: 'x' })).toMatchObject({ mensaje: 'Ingresá un precio mayor a $0.' })
    expect(err({ categoriaId: null, costo: 'x' })).toMatchObject({ mensaje: 'Elegí una categoría.' })
  })

  // RN-15 "multiplicador N* tipeado"
  it('multiplicadorTipeado', () => {
    expect(multiplicadorTipeado('3*')).toBe(3)
    expect(multiplicadorTipeado('007*')).toBe(7)
    expect(multiplicadorTipeado('1000*')).toBe(1000)
    for (const t of ['', '3', '*', '0*', '1001*', '3*5', '2,5*', '-3*', 'a3*', '3**']) {
      expect(multiplicadorTipeado(t)).toBeNull()
    }
  })
})
