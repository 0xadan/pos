// RF-50 RF-69 RN-22 CP-15 (M6, ADR 0019): un retiro, ingreso o pago a proveedor con la respuesta perdida se reintenta
// con la misma clave, también si se cerró y reabrió la ventana, y nunca se registra dos veces.
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import { ErrorApi } from './api'
import type { MovimientoCaja, PedidoMovimiento } from './cajaApi'
import { ErrorNoGuardado, type AlmacenPendiente } from './cobroCuentaPendiente'
import { avisoMovimientoAnotado, enviarMovimiento, ErrorMovimientoIncierto, movimientoPendiente, textoIncierto, textoInciertoDeOtro, textoYaRegistrado } from './movimientoPendiente'

class Almacen implements AlmacenPendiente {
  datos = new Map<string, string>()
  getItem(k: string) { return this.datos.get(k) ?? null }
  setItem(k: string, v: string) { this.datos.set(k, v) }
  removeItem(k: string) { this.datos.delete(k) }
}

const MOV: MovimientoCaja = {
  id: 7, tipo: 'RETIRO', montoCentavos: 5_000_000, concepto: null, proveedorId: null, proveedorNombre: null, fechaHora: '2026-12-25T13:32:00.000Z',
}
const retiro = { tipo: 'RETIRO', montoCentavos: 5_000_000, concepto: null, proveedorId: null } as const
const form = { monto: '50000' }
const corte = () => new ErrorApi('sin_conexion', 'Sin conexión con el sistema.', 0)

/** Caja que contesta lo que se le da, en orden. */
function cajaCon(...respuestas: (MovimientoCaja | Error)[]) {
  const pedidos: PedidoMovimiento[] = []
  return {
    pedidos,
    registrarMovimiento: async (p: PedidoMovimiento) => {
      pedidos.push(p)
      const r = respuestas.shift()
      if (r === undefined || r instanceof Error) throw r ?? new Error('sin respuesta')
      return r
    },
  }
}

describe('enviarMovimiento', () => {
  it('sin respuesta guarda la clave y lo cargado; el reintento manda la misma clave y al saberse la suelta', async () => {
    const a = new Almacen()
    const caja = cajaCon(corte(), { ...MOV, yaRegistrado: true }, MOV)
    await expect(enviarMovimiento(caja, retiro, form, a)).rejects.toBeInstanceOf(ErrorMovimientoIncierto)
    expect(movimientoPendiente('RETIRO', a)).toEqual({ clave: caja.pedidos[0].claveSolicitud, montoCentavos: 5_000_000, formulario: form })
    expect(movimientoPendiente('INGRESO', a)).toBeNull()
    expect((await enviarMovimiento(caja, retiro, form, a)).yaRegistrado).toBe(true)
    expect(caja.pedidos[1].claveSolicitud).toBe(caja.pedidos[0].claveSolicitud)
    expect(movimientoPendiente('RETIRO', a)).toBeNull()
    await enviarMovimiento(caja, retiro, form, a)
    expect(caja.pedidos[2].claveSolicitud).not.toBe(caja.pedidos[0].claveSolicitud)
  })

  it('un 500 o una respuesta ilegible tampoco dicen si se registró', async () => {
    for (const e of [new ErrorApi('error_interno', 'x', 500), new ErrorApi('error_interno', 'x', 201), new Error('x')]) {
      const a = new Almacen()
      await expect(enviarMovimiento(cajaCon(e), retiro, form, a)).rejects.toBeInstanceOf(ErrorMovimientoIncierto)
      expect(movimientoPendiente('RETIRO', a)).not.toBeNull()
    }
  })

  it('un rechazo o «ya se registró con otros datos» sueltan la clave y muestran el mensaje del backend', async () => {
    for (const e of [new ErrorApi('sin_turno', 'x', 409), new ErrorApi('datos_invalidos', 'x', 400), new ErrorApi('clave_repetida', 'x', 409)]) {
      const a = new Almacen()
      const caja = cajaCon(corte(), e)
      await expect(enviarMovimiento(caja, retiro, form, a)).rejects.toBeInstanceOf(ErrorMovimientoIncierto)
      await expect(enviarMovimiento(caja, { ...retiro, montoCentavos: 1 }, form, a)).rejects.toBe(e)
      expect(caja.pedidos[1].claveSolicitud).toBe(caja.pedidos[0].claveSolicitud)
      expect(movimientoPendiente('RETIRO', a)).toBeNull()
    }
  })

  it('sin sesión: el primer envío no deja nada pendiente; tras un corte la clave sigue', async () => {
    const sinSesion = new ErrorApi('sin_sesion', 'x', 401)
    const a = new Almacen()
    await expect(enviarMovimiento(cajaCon(sinSesion), retiro, form, a)).rejects.toBe(sinSesion)
    expect(movimientoPendiente('RETIRO', a)).toBeNull()
    const caja = cajaCon(corte(), sinSesion)
    await expect(enviarMovimiento(caja, retiro, form, a)).rejects.toBeInstanceOf(ErrorMovimientoIncierto)
    await expect(enviarMovimiento(caja, retiro, form, a)).rejects.toBe(sinSesion)
    expect(movimientoPendiente('RETIRO', a)?.clave).toBe(caja.pedidos[0].claveSolicitud)
  })

  it('un reintento con otros datos que no llegó a la caja no pisa lo que quedó sin respuesta', async () => {
    const a = new Almacen()
    const caja = cajaCon(corte(), new ErrorApi('sin_sesion', 'x', 401))
    await expect(enviarMovimiento(caja, retiro, form, a)).rejects.toBeInstanceOf(ErrorMovimientoIncierto)
    await expect(enviarMovimiento(caja, { ...retiro, montoCentavos: 1 }, { monto: '0,01' }, a)).rejects.toBeInstanceOf(ErrorApi)
    expect(movimientoPendiente('RETIRO', a)).toEqual({ clave: caja.pedidos[0].claveSolicitud, montoCentavos: 5_000_000, formulario: form })
  })

  it('si no puede guardar la clave no manda nada; un pendiente ilegible se ignora', async () => {
    const caja = cajaCon(MOV)
    await expect(enviarMovimiento(caja, retiro, form, null)).rejects.toBeInstanceOf(ErrorNoGuardado)
    expect(caja.pedidos).toEqual([])
    const a = new Almacen()
    for (const v of ['{', '1', '{"clave":" "}', '{"clave":"a","montoCentavos":1.5,"formulario":{}}']) {
      a.setItem('pos.movimiento_pendiente.RETIRO', v)
      expect(movimientoPendiente('RETIRO', a)).toBeNull()
    }
  })

  it('textos', () => {
    expect(textoIncierto('RETIRO', 5_000_000)).toBe('No sabemos si se registró el retiro de $50.000. Reintentá: no se registra dos veces.')
    expect(textoInciertoDeOtro('Sur', 5_000_000)).toBe(
      'No sabemos si se registró el pago de $50.000 a Sur. Para saberlo, volvé a elegir ese proveedor y reintentá.',
    )
    expect(textoYaRegistrado(MOV)).toMatch(/^Ya se había registrado: \$50\.000, .*10:32.*\. No se registró otra vez\.$/)
  })

  it('las dos ventanas mandan por acá y recuperan lo que quedó sin resultado', () => {
    for (const f of ['ModalMovimientoCaja', 'ModalPagoProveedor']) {
      const fuente = readFileSync(new URL(`../components/${f}.svelte`, import.meta.url), 'utf8')
      expect(fuente).toContain('await enviarMovimiento<Cargado>(')
      expect(fuente).toContain('= movimientoPendiente<Cargado>(')
      expect(fuente).not.toContain('caja.registrarMovimiento(')
    }
  })
})

// RF-20, RNF-12 (auditoría 2026-12-26, U-053): retiro, ingreso y pago a proveedor cerraban la ventana sin decir nada.
// Si el cajón no se abría, el cajero no sabía si había quedado anotado y podía cargarlo dos veces.
describe('avisoMovimientoAnotado (U-053)', () => {
  const mov = (tipo: MovimientoCaja['tipo'], extra: Partial<MovimientoCaja> = {}): MovimientoCaja => ({
    id: 1, tipo, montoCentavos: 500_000, concepto: null, proveedorId: null, proveedorNombre: null, fechaHora: '2026-12-27T15:00:00Z', ...extra,
  })

  it('dice qué quedó anotado y por cuánto, como algo ya hecho', () => {
    expect(avisoMovimientoAnotado(mov('RETIRO'))).toEqual({ titulo: 'Retiro de $5.000 anotado.', texto: '', hecho: true })
    expect(avisoMovimientoAnotado(mov('INGRESO'))).toEqual({ titulo: 'Ingreso de $5.000 anotado.', texto: '', hecho: true })
  })

  it('el pago nombra al proveedor', () => {
    expect(avisoMovimientoAnotado(mov('PAGO_PROVEEDOR', { proveedorId: 3, proveedorNombre: 'La Serenísima', montoCentavos: 1_250_050 }))).toEqual({
      titulo: 'Pago de $12.500,50 a La Serenísima anotado.', texto: '', hecho: true,
    })
    expect(avisoMovimientoAnotado(mov('PAGO_PROVEEDOR')).titulo).toBe('Pago de $5.000 anotado.')
  })

  it('si ya estaba anotado de un intento anterior, dice que no se cargó de nuevo', () => {
    expect(avisoMovimientoAnotado(mov('RETIRO', { yaRegistrado: true }))).toEqual({
      titulo: 'Retiro de $5.000 anotado.', texto: 'Ya estaba de antes: no se cargó dos veces.', hecho: true,
    })
  })
})
