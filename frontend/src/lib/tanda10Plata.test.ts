// Tanda 10 de la auditoría del 2026-12-26: hallazgos bajos de plata, facturas y configuración.
import { readFileSync } from 'node:fs'
import { describe, expect, it, vi } from 'vitest'
import { crearApi } from './api'
import { crearClienteBackups } from './backupsApi'
import { ventanaDeEspera } from './backupDrive'
import { crearClienteClientesApi } from './clientesApi'
import { avisoDeudaCorregida, puedeAcreditar, tituloCobroAnulado } from './clientesVista'
import { crearLecturaOpciones } from './cobroCuentaVista'
import * as densidad from './densidad'
import { crearClienteDevoluciones } from './devolucionesApi'
import { puedeRefacturar } from './facturaDeNuevo'
import { esHoyAR } from './fechaAR'
import { fechaHoraCorta } from './informeControl'
import { textoCantidad } from './reposicionVista'
import { montoExternoCentavos } from './topeVista'
import type { ComprobanteVenta } from './comprobantesApi'

const responde = (estado: number, cuerpo: unknown) =>
  crearApi({ fetch: vi.fn(async () => new Response(JSON.stringify(cuerpo), { status: estado })) as unknown as typeof fetch })

const CLIENTE = { id: 7, nombre: 'Juan', telefono: null, doc_nro: null, limite_centavos: 0, saldo_centavos: 0, estado_deuda: 'sin_deuda', activo: true, created_at: '', updated_at: '', deleted_at: null }

describe('F-025: «Facturado afuera» lee el importe como el resto', () => {
  // El punto son miles y la coma, los decimales.
  it.each<[string, number | null]>([
    ['1.50', 15_000],
    ['150.000', 15_000_000],
    ['$1.250,5', 125_050],
    ['1250,50', 125_050],
    ['1250,', 125_000],
    ['', null],
  ])('%s', (texto, centavos) => {
    expect(montoExternoCentavos(texto)).toBe(centavos)
  })
})

describe('F-036: el código de Google no se le muestra a quien no es Dueño', () => {
  const c = { codigoUsuario: 'ABCD-EFGH', urlVerificacion: 'https://google.com/device', venceEn: '2030-01-01T00:00:00Z' }
  it('solo al Dueño', () => {
    expect(ventanaDeEspera(c, false)).toBeNull()
    expect(ventanaDeEspera(c, true)).toEqual(c)
  })
  it.each([null, { codigo_usuario: '', url_verificacion: '', vence_en: '' }])('conectando sin código no se abre la ventana: %j', async (conexion) => {
    const api = responde(200, { estado: 'DESCONECTADA', tiene_cliente: true, espacio_usado_bytes: null, conexion })
    expect(ventanaDeEspera((await crearClienteBackups(api).estadoDrive()).conexion, true)).toBeNull()
  })
})

describe('F-038: el tamaño guardado en la PC ya no hace nada', () => {
  it('se borra del almacenamiento', () => {
    const borrar = vi.fn()
    ;(densidad as unknown as { olvidarTamanoGuardado: (a: unknown) => void }).olvidarTamanoGuardado({ removeItem: borrar })
    expect(borrar).toHaveBeenCalledWith('pos.densidad')
  })
  it('app.css no mira el tamaño guardado y Gestión queda en 15 px', () => {
    const css = readFileSync(new URL('../app.css', import.meta.url), 'utf8')
    expect(css).not.toContain('data-densidad')
    expect(css).toMatch(/:root\[data-zona='gestion'\] \{\s*--caja-tope: 15px;/)
  })
})

describe('F-041: no se ofrece lo que va a fallar', () => {
  const f = { estado: 'emitida', comprobanteId: 4 }
  it('nota de crédito sobre un cobro de cuenta ya anulado', () => {
    expect(puedeAcreditar({ ...f, saldoCentavos: 0 })).toBe(false)
    expect(puedeAcreditar({ ...f, saldoCentavos: 100 })).toBe(true)
    expect(puedeAcreditar(f)).toBe(true)
  })
  it('el saldo de la factura llega de la cuenta', async () => {
    const factura = { estado: 'emitida', comprobante_id: 4, punto_venta: 3, numero: 9, cae: '1', monto_centavos: 800_000, saldo_centavos: 0 }
    const mov = { id: 1, tipo: 'PAGO', monto_centavos: -800_000, venta_id: null, fecha_hora: '', facturado: true, saldo_centavos: 0, factura }
    const r = await crearClienteClientesApi(responde(200, { cliente: CLIENTE, movimientos: [mov] })).listarMovimientos(7)
    expect(r.movimientos[0].factura?.saldoCentavos).toBe(0)
  })
  const nc = { id: 2, tipoCbte: 13, estado: 'FacturadaCAE', montoCentavos: 500, cbteAsociadoId: 1, pagoId: 5, medio: 'QR', ncConCaeCentavos: 0 }
  const anulada = { id: 1, tipoCbte: 11, estado: 'AnuladaConNC', montoCentavos: 500, cbteAsociadoId: null, pagoId: 5, medio: 'QR', ncConCaeCentavos: 500 }
  const comprobantes = [anulada, nc] as unknown as ComprobanteVenta[]
  const venta = { estado: 'Confirmada', conDevoluciones: false }
  it('«Facturar de nuevo» con el saldo ya usado', () => {
    const laC = [{ ...anulada, pagoId: null, medio: null }] as unknown as ComprobanteVenta[]
    expect(puedeRefacturar({ ...venta, refacturableCentavos: 0 } as never, laC)).toBe(false)
    expect(puedeRefacturar({ ...venta, refacturableCentavos: 500 } as never, comprobantes)).toBe(true)
    expect(puedeRefacturar(venta, comprobantes)).toBe(true)
  })
  it('con la nota en trámite o rechazada se sigue ofreciendo: la ventana dice qué falta', () => {
    for (const estado of ['PendienteCAE', 'RechazadaARCA']) {
      const c = [{ ...anulada, estado: 'FacturadaCAE', ncConCaeCentavos: 0 }, { ...nc, estado }] as unknown as ComprobanteVenta[]
      expect(puedeRefacturar({ ...venta, refacturableCentavos: 0 }, c)).toBe(true)
    }
  })
  it('el detalle de la venta trae cuánto queda por facturar', async () => {
    const cuerpo = { venta: { id: 1, items: [], ajustes: [] }, pagos: [], devoluciones: [], remanente_centavos: 0, medios_remanentes: {}, items_devolvibles: [], refacturable_centavos: 0 }
    const d = await crearClienteDevoluciones(responde(200, cuerpo)).detalleVenta(1)
    expect((d as { refacturableCentavos?: number }).refacturableCentavos).toBe(0)
  })
})

describe('F-048: una operación repetida no se muestra como nueva', () => {
  const pedido = { motivo: 'Error', claveSolicitud: 'c-1', pin: '1234' }
  it.each<[number, boolean]>([
    [201, false],
    [200, true],
  ])('anulación de un cobro con %i', async (estado, repetida) => {
    const api = responde(estado, { cliente: CLIENTE, anulacion: { monto_centavos: 800_000 }, saldo_actual_centavos: 0, otro_turno: false })
    const r = await crearClienteClientesApi(api).anularCobroCC(7, 31, pedido)
    expect((r as { yaRegistrado?: boolean }).yaRegistrado === true).toBe(repetida)
  })
  it.each<[number, boolean]>([
    [201, false],
    [200, true],
  ])('corrección de la deuda inicial con %i', async (estado, repetida) => {
    const api = responde(estado, { cliente: CLIENTE })
    const c = await crearClienteClientesApi(api).corregirDeudaInicial(7, { ...pedido, anteriorCentavos: 100, nuevaCentavos: 0 })
    expect((c as { yaRegistrado?: boolean }).yaRegistrado === true).toBe(repetida)
  })
  it('los textos', () => {
    expect(tituloCobroAnulado(800_000, true)).toBe('Ya estaba anulado: no se anuló dos veces.')
    expect(tituloCobroAnulado(800_000, false)).toBe('Se anuló el cobro de $8.000.')
    expect(avisoDeudaCorregida(0, true)).toBe('La corrección ya estaba registrada.')
    expect(avisoDeudaCorregida(0, false)).toBe('Deuda inicial corregida: ahora no figura ninguna.')
  })
})

describe('«Hoy» compara la fecha entera', () => {
  const ahora = new Date('2026-12-27T15:00:00Z')
  it('el mismo día de hace un año no es hoy', () => {
    expect(esHoyAR(new Date('2025-12-27T15:00:00Z'), ahora)).toBe(false)
    expect(esHoyAR(new Date('2026-12-27T04:00:00Z'), ahora)).toBe(true)
    expect(esHoyAR(new Date('x'), ahora)).toBe(false)
  })
})

describe('pesable con stock negativo', () => {
  it.each<[number, string]>([
    [-1500, '-1,5 kg'],
    [-2000, '-2 kg'],
    [-500, '-500 g'],
  ])('%i milésimas', (m, texto) => {
    expect(textoCantidad(m, 'PESABLE')).toBe(texto)
  })
  it('sin ser pesable', () => {
    expect(textoCantidad(-1500, 'NORMAL')).toBe('-1,5')
  })
})

describe('informe de control: la hora', () => {
  // El backend la manda ya en Buenos Aires (pos/adaptadores/http/informe_control.go).
  it('se muestra la que llega', () => {
    // `ahora` fijo: la fecha lleva el año cuando no es la del año en curso.
    expect(fechaHoraCorta('2026-12-27T00:05:00-03:00', new Date('2026-12-28T15:00:00Z'))).toBe('27/12 00:05')
  })
})

describe('cobro de cuenta: las opciones que no llegaron se vuelven a pedir', () => {
  it('una vez leídas no se piden más', async () => {
    const leer = vi.fn().mockRejectedValueOnce(new Error('sin red')).mockResolvedValue({ controlarLotes: true })
    const alLeer = vi.fn()
    const l = crearLecturaOpciones(leer, alLeer)
    await l.asegurar()
    expect(alLeer).not.toHaveBeenCalled()
    await l.asegurar()
    expect(alLeer).toHaveBeenCalledWith({ controlarLotes: true })
    await l.asegurar()
    expect(leer).toHaveBeenCalledTimes(2)
  })
})
