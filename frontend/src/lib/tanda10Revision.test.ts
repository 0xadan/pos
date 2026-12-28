// Tanda 10, hallazgos del revisor de caja y de dinero sobre F-036, el alta rápida ($) y F-041.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { crearApi, ErrorApi } from './api'
import { cancelarEspera, conexionTrasSondeo, ventanaDeEspera } from './backupDrive'
import { crearClienteBackups } from './backupsApi'
import type { ComprobanteVenta } from './comprobantesApi'
import { puedeRefacturar } from './facturaDeNuevo'
import { crearConfirmacion, crearCostoConIva, crearPrecioDesdeMargen, faltaParaGuardar, precioSinCalcular } from './productoRapidoCuenta'

function responde(status: number, cuerpo?: unknown) {
  const llamadas: Array<{ url: string; cuerpo: unknown }> = []
  const f = vi.fn(async (url: string, init?: RequestInit) => {
    llamadas.push({ url, cuerpo: init?.body ? JSON.parse(String(init.body)) : undefined })
    return new Response(status === 204 ? null : JSON.stringify(cuerpo), { status, headers: { 'Content-Type': 'application/json' } })
  })
  return { backups: crearClienteBackups(crearApi({ fetch: f as unknown as typeof fetch })), llamadas }
}

const CODIGO = { codigoUsuario: 'ABCD-EFGH', urlVerificacion: 'https://google.com/device', venceEn: '2030-01-01T00:00:00Z' }
const SIN_CODIGO = { codigo_usuario: '', url_verificacion: '', vence_en: '2030-01-01T00:00:00Z' }

describe('F-036: un Cajero sondea la conexión y el backend no le repite el código', () => {
  const estado = (conexion: unknown) => responde(200, { estado: 'DESCONECTADA', tiene_cliente: true, espacio_usado_bytes: null, conexion }).backups.estadoDrive()

  it('el código en pantalla se conserva y se sigue esperando', async () => {
    const e = await estado(SIN_CODIGO)
    expect(conexionTrasSondeo(CODIGO, e.conexion)).toEqual(CODIGO)
  })
  it('sin conexión en curso, venció', async () => {
    expect(conexionTrasSondeo(CODIGO, (await estado(null)).conexion)).toBeNull()
  })
  it('con el código vacío no se reabre la ventana', () => {
    expect(ventanaDeEspera({ ...CODIGO, codigoUsuario: '' }, true)).toBeNull()
  })
})

describe('F-036: cancelar la conexión con un Cajero', () => {
  const pin = (p: string | null) => vi.fn(async (accion: (pin: string) => Promise<unknown>) => (p === null ? false : (await accion(p), true)))

  it('pide el PIN y lo manda', async () => {
    const { backups, llamadas } = responde(204)
    const pedirPin = pin('1234')
    const r = await cancelarEspera({ esDueno: false, caducado: false, cancelar: (p) => backups.cancelarConexion(p), pedirPin })
    expect(pedirPin).toHaveBeenCalledOnce()
    expect(llamadas).toEqual([{ url: '/api/backups/drive/conectar/cancelar', cuerpo: { pin: '1234' } }])
    expect(r).toEqual({ cerrar: true, error: '' })
  })
  it('sin poner el PIN, la ventana queda', async () => {
    const cancelar = vi.fn(async () => undefined)
    expect(await cancelarEspera({ esDueno: false, caducado: false, cancelar, pedirPin: pin(null) })).toEqual({ cerrar: false, error: '' })
    expect(cancelar).not.toHaveBeenCalled()
  })
  it('si el sistema rechaza, la ventana queda y muestra el error', async () => {
    const cancelar = async () => Promise.reject(new ErrorApi('error_interno', 'No se pudo cancelar.', 500))
    expect(await cancelarEspera({ esDueno: false, caducado: false, cancelar, pedirPin: pin('1234') })).toEqual({ cerrar: false, error: 'No se pudo cancelar.' })
  })
  it('vencido no hay nada que cancelar: se cierra sin PIN', async () => {
    const pedirPin = pin('1234')
    expect((await cancelarEspera({ esDueno: false, caducado: true, cancelar: vi.fn(), pedirPin })).cerrar).toBe(true)
    expect(pedirPin).not.toHaveBeenCalled()
  })
  it('el Dueño cancela como antes, sin ventana de PIN', async () => {
    const { backups, llamadas } = responde(204)
    const pedirPin = pin('1234')
    expect((await cancelarEspera({ esDueno: true, caducado: false, cancelar: (p) => backups.cancelarConexion(p), pedirPin })).cerrar).toBe(true)
    expect(pedirPin).not.toHaveBeenCalled()
    expect(llamadas[0].cuerpo).toBeUndefined()
  })
})

/** El alta rápida como la arma la ventana: precio y costo viven en variables y los pedidos se resuelven a mano. */
function alta() {
  const v = { costo: 100_000, final: 121_000, precio: 130_000, margen: 3_000 as number | null, error: '', guardados: [] as number[] }
  const precios: Array<(p: number) => void> = []
  const costos: Array<{ costo: number; ok: (c: number) => void; mal: (e: unknown) => void }> = []
  const desdeMargen = crearPrecioDesdeMargen({
    precioSugerido: () => new Promise((r) => precios.push((p) => r({ precioCentavos: p }))),
    poner: (p) => (v.precio = p),
    fallar: (m) => ((v.error = m), (v.precio = 0)),
  })
  const calcular = (): void => desdeMargen.calcular(v.final, v.margen, null)
  const conIva = crearCostoConIva({
    calcular: (costo) => new Promise((ok, mal) => costos.push({ costo, ok, mal })),
    poner: (_clave, c) => ((v.final = c), calcular()),
    fallar: (m) => ((v.error = m), (v.precio = 0)),
  })
  const confirmacion = crearConfirmacion({
    falta: () => faltaParaGuardar(desdeMargen.terminar(), v.margen, v.costo, v.final, conIva),
    asentar: async () => undefined,
    confirmar: () => v.guardados.push(v.precio),
  })
  const cambiarCosto = (c: number): void => {
    v.costo = c
    v.final = 0
    if (precioSinCalcular(v.margen, v.costo, v.final)) v.precio = 0
    calcular()
    conIva.programar(`${c}|2100`, c, 2100)
  }
  return { v, precios, costos, confirmacion, calcular, cambiarCosto }
}
const asentar = async (): Promise<void> => {
  await vi.advanceTimersByTimeAsync(0)
}

describe('RF-40: Enter en el alta rápida con pedidos en camino', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  it('espera el precio pedido antes de guardar', async () => {
    const a = alta()
    a.calcular()
    void a.confirmacion.confirmar()
    await asentar()
    expect(a.v.guardados).toEqual([])
    a.precios[0](157_300)
    await asentar()
    expect(a.v.guardados).toEqual([157_300])
  })
  it('Esc (o desmontar) mientras espera: no se crea nada', async () => {
    const a = alta()
    a.calcular()
    void a.confirmacion.confirmar()
    a.confirmacion.cerrar()
    a.precios[0](157_300)
    await asentar()
    expect(a.v.guardados).toEqual([])
  })
  it('si el margen cambia durante la espera, se guarda el precio nuevo y una sola vez', async () => {
    const a = alta()
    a.calcular()
    void a.confirmacion.confirmar()
    void a.confirmacion.confirmar()
    a.v.margen = 5_000
    a.calcular()
    a.precios[0](157_300)
    await asentar()
    expect(a.v.guardados).toEqual([])
    a.precios[1](181_500)
    await asentar()
    expect(a.v.guardados).toEqual([181_500])
  })
  it('costo con IVA de $1.000 a $2.000 y Enter enseguida: se guarda el precio para $2.000', async () => {
    const a = alta()
    a.cambiarCosto(200_000)
    void a.confirmacion.confirmar()
    await asentar()
    expect(a.v.guardados).toEqual([])
    expect(a.costos).toHaveLength(1) // no espera los 250 ms
    a.costos[0].ok(242_000)
    await asentar()
    a.precios[0](314_600)
    await asentar()
    expect(a.v.guardados).toEqual([314_600])
    await vi.advanceTimersByTimeAsync(500)
    expect(a.costos).toHaveLength(1)
  })
  it('mientras se calcula el costo, el precio anterior no queda', () => {
    const a = alta()
    a.cambiarCosto(200_000)
    expect(a.v.precio).toBe(0)
  })
  it('si falla el costo con impuestos: precio vacío, error a la vista y Enter no guarda; el siguiente reintenta', async () => {
    const a = alta()
    a.cambiarCosto(200_000)
    await vi.advanceTimersByTimeAsync(250)
    a.costos[0].mal(new ErrorApi('error_interno', 'No se pudo calcular.', 500))
    await asentar()
    expect(a.v).toMatchObject({ precio: 0, error: 'No se pudo calcular.' })
    void a.confirmacion.confirmar()
    await asentar()
    expect(a.costos).toHaveLength(2)
    a.costos[1].mal(new ErrorApi('error_interno', 'No se pudo calcular.', 500))
    await asentar()
    expect(a.v.guardados).toEqual([])
  })
})

describe('F-041: la duda de «puede estar facturada» sigue teniendo botón', () => {
  const venta = { estado: 'Confirmada', conDevoluciones: false, refacturableCentavos: 0 }
  const anulada = { id: 1, tipoCbte: 11, estado: 'AnuladaConNC', montoCentavos: 500, cbteAsociadoId: null, pagoId: 5, medio: 'TRANSFERENCIA', ncConCaeCentavos: 500 }
  const lista = (...c: object[]) => c as unknown as ComprobanteVenta[]

  it('pago digital anulado y sin factura nueva: se ofrece y la ventana explica', () => {
    expect(puedeRefacturar(venta, lista(anulada))).toBe(true)
  })
  it('ya vuelto a facturar: no se ofrece', () => {
    expect(puedeRefacturar(venta, lista(anulada, { ...anulada, id: 3, estado: 'FacturadaCAE', ncConCaeCentavos: 0 }))).toBe(false)
  })
  it('la «C» con el saldo ya usado: no se ofrece', () => {
    expect(puedeRefacturar(venta, lista({ ...anulada, pagoId: null, medio: null }))).toBe(false)
  })
})
