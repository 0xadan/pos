// Auditoría 2026-12-26, U-043: en «Detalle» salían claves internas (emparejado, clave de la IA y cobros recibidos).
import { describe, expect, it } from 'vitest'
import type { EntradaAuditoria } from './auditoriaApi'
import { filaDe, resumenDetalle } from './auditoriaVista'

const entrada = (accion: string, detalle: Record<string, unknown>, resumen?: string): EntradaAuditoria =>
  ({
    id: 1,
    fechaHora: '2026-12-16T13:05:00Z',
    accion,
    usuario: { id: 1, nombre: 'Dueño' },
    autorizante: null,
    dispositivo: { id: 1, nombre: 'Caja PC' },
    detalle,
    ...(resumen === undefined ? {} : { resumen }),
  }) as unknown as EntradaAuditoria

/** Lo que se lee en la columna «Detalle». */
const columna = (e: EntradaAuditoria): string => {
  const f = filaDe(e)
  return f.resumen ?? resumenDetalle(f.detalle)
}

describe('Auditoría: el detalle sin claves internas', () => {
  it('emparejado', () => {
    const e = entrada('CONFIGURACION_CAMBIADA', { ajuste: 'dispositivo_emparejado', operacion: 'reemparejado' }, 'dispositivo_emparejado · reemparejado')
    expect(columna(e)).toBe('Caja emparejada de nuevo')
    expect(resumenDetalle(filaDe(e).detalle)).toBe('Ajuste: Caja emparejada · Operación: Emparejada de nuevo')
    expect(columna(entrada('CONFIGURACION_CAMBIADA', { ajuste: 'dispositivo_emparejado', operacion: 'emparejado' }, 'x'))).toBe('Caja emparejada')
  })

  it('clave de la IA', () => {
    for (const [operacion, frase] of [
      ['cargada', 'Clave de la IA cargada'],
      ['reemplazada', 'Clave de la IA cambiada'],
      ['borrada', 'Clave de la IA borrada'],
    ]) {
      const e = entrada('CONFIGURACION_CAMBIADA', { ajuste: 'ia_clave', operacion, origen: 'terminal' }, `ia_clave · ${operacion}`)
      expect(columna(e)).toBe(frase)
      expect(resumenDetalle(filaDe(e).detalle)).toContain('Origen: La terminal')
    }
  })

  it('cobros recibidos: «No es venta» y volver a revisar', () => {
    const d = { accion: 'no_es_venta', desde: 'ARevisar', hacia: 'NoEsVenta', cobro_recibido_id: 5 }
    expect(columna(entrada('COBRO_NO_ES_VENTA', d))).toBe('Acción: No es venta · Antes: Para revisar · Ahora: No es venta · Cobro recibido n.º: 5')
    expect(columna(entrada('COBRO_NO_ES_VENTA', { accion: 'volver_a_revisar', desde: 'NoEsVenta', hacia: 'ARevisar' }))).toBe(
      'Acción: Volver a revisar · Antes: No es venta · Ahora: Para revisar',
    )
  })

  it('cobros recibidos: las opciones de la cuenta', () => {
    expect(columna(entrada('CONFIGURACION_CAMBIADA', { cuenta_cobro_id: 2, nombre: 'Almacén MP', ver_cobros: true, sonido_cobros: false, accion: 'cobros_recibidos' }))).toBe(
      'Cuenta de cobro: 2 · Nombre: Almacén MP · Ver los cobros: Sí · Sonido al cobrar: No · Acción: Cobros recibidos',
    )
  })

  it('cobros recibidos: facturado a mano', () => {
    const t = columna(entrada('COBRO_FACTURADO_MANUAL', { estado: 'ARevisar', motivos: ['pago_anotado', 'ticket_en_espera'], pedido: true }))
    expect(t).toBe('Estado: Para revisar · Motivos: Puede ser un pago que ya anotaste, Coincide con un ticket sin cobrar · Pedido: Sí')
  })

  it('un texto de otra acción no se toca', () => {
    expect(columna(entrada('RETIRO_CAJA', { motivo: 'cargada', nombre: 'QR' }))).toBe('Motivo: cargada · Nombre: QR')
  })
})
