// T-DIS-06 carril D: tarjetas de Facturación pendiente (lienzo FacturacionPendiente, boceto PendienteEventos).
// 7.4, RN-19, ADR 0045 y API T-DIS-06 §3 («Reintentar ahora» solo si el backend lo marca reintentable).
import { describe, expect, it } from 'vitest'
import {
  datosComprobante,
  presentarComprobante,
  presentarEvento,
  resumenComprobante,
  puedeReintentar,
  textoReenviar,
  textoResultadoReintento,
  tieneDetalle,
  tituloComprobante,
} from './pendientes'
import type { ComprobantePendiente } from './pendientesApi'

const ahora = new Date('2026-12-14T18:00:00Z')

function cbte(p: Partial<ComprobantePendiente> = {}): ComprobantePendiente {
  return {
    id: 9,
    ventaId: 84,
    pagoId: 3,
    cuit: '20300000011',
    puntoVenta: 3,
    tipoCbte: 11,
    numero: 45,
    fechaCbte: '2026-12-14',
    limiteFecha: null,
    montoCentavos: 610_000,
    estado: 'PendienteCAE',
    intentos: 2,
    creado: '2026-12-14T15:00:00Z',
    motivo: 'EN_TRAMITE',
    codigo: null,
    receptor: { docTipo: 96, docNroEnmascarado: '****1111', condicionIva: 5 },
    rechazo: [],
    acciones: [],
    alerta: false,
    ...p,
  }
}

describe('tituloComprobante', () => {
  it('tipo, monto en pesos, venta y antigüedad', () => {
    expect(tituloComprobante(cbte(), ahora)).toBe('Factura C · $6.100 · venta 84 · hace 3 h')
    expect(tituloComprobante(cbte({ ventaId: null, tipoCbte: 13 }), ahora)).toBe('Nota de crédito C · $6.100 · hace 3 h')
    expect(resumenComprobante(cbte())).toBe('Factura C · $6.100 · venta 84')
  })
})

describe('presentarComprobante (una frase por estado, con símbolo)', () => {
  it('reintentable con intentos: «!» Reintentando', () => {
    const p = presentarComprobante(cbte({ reintentable: true }), ahora)
    expect(p).toMatchObject({ estado: 'aviso', simbolo: '!', frase: 'Reintentando: ARCA no respondió. Se vuelve a probar sola.' })
  })
  it('en trámite sin intentos: «…» azul', () => {
    expect(presentarComprobante(cbte({ intentos: 0, reintentable: true }), ahora)).toMatchObject({
      estado: 'info',
      simbolo: '…',
      frase: 'Mandada. Esperando que ARCA la apruebe.',
    })
  })
  it('rechazado: «✕» con el texto de ARCA', () => {
    const p = presentarComprobante(cbte({ motivo: 'RECHAZADO', rechazo: [{ codigo: '10015', mensaje: 'El DNI no es válido.' }] }), ahora)
    expect(p).toMatchObject({ estado: 'error', simbolo: '✕', frase: 'ARCA la rechazó: El DNI no es válido. Corregilo y volvé a mandarla.' })
    expect(presentarComprobante(cbte({ motivo: 'RECHAZADO' }), ahora).frase).toBe('ARCA la rechazó. Corregilo y volvé a mandarla.')
  })
  it('serie trabada y vencido: «✕» (ADR 0045)', () => {
    expect(presentarComprobante(cbte({ motivo: 'SERIE_TRABADA' }), ahora)).toMatchObject({ estado: 'error', simbolo: '✕' })
    expect(presentarComprobante(cbte({ motivo: 'VENCIDO' }), ahora).frase).toBe('Vencido: pasaron más de 5 días.')
  })
  it('más de 24 h: «!»; dice que se prueba sola solo si es reintentable', () => {
    // ADR 0083: no dice que se reintenta sola.
    expect(presentarComprobante(cbte({ motivo: 'DETENIDA', reintentable: true }), ahora)).toMatchObject({
      estado: 'aviso',
      frase: 'Quedó detenida al restaurar un backup: puede que ya haya salido. Buscala en ARCA y, si no está, tocá «Reintentar ahora».',
    })
    expect(presentarComprobante(cbte({ motivo: 'MAS_DE_24H' }), ahora).frase).toBe('Sin CAE hace más de 24 horas.')
    expect(presentarComprobante(cbte({ motivo: 'MAS_DE_24H', reintentable: true }), ahora).frase).toContain('Se vuelve a intentar sola')
  })
})

describe('presentarEvento', () => {
  it('error «✕», sin punto de venta «!», en espera «…»', () => {
    expect(presentarEvento({ motivo: 'ERROR' })).toEqual({ estado: 'error', simbolo: '✕', titulo: 'Falló y no se reintenta solo' })
    expect(presentarEvento({ motivo: 'SIN_PUNTO_VENTA' })).toMatchObject({ estado: 'aviso', simbolo: '!' })
    expect(presentarEvento({ motivo: 'EN_ESPERA' })).toMatchObject({ estado: 'info', simbolo: '…' })
  })
})

describe('datos, detalle y botones', () => {
  it('tercera línea con número, CUIT, punto de venta, intentos y cliente enmascarado', () => {
    expect(datosComprobante(cbte())).toBe('N° 0003-00000045 · CUIT 20300000011 · Punto de venta 3 · Intentos: 2 · Cliente: DNI ****1111')
    expect(datosComprobante(cbte({ numero: null, receptor: { docTipo: 80, docNroEnmascarado: '20*****11', condicionIva: 1 } }))).toBe(
      'CUIT 20300000011 · Punto de venta 3 · Intentos: 2 · Cliente: CUIT 20*****11',
    )
  })
  it('Ver detalle siempre: ahí van el número, el CUIT, el punto de venta, los intentos y el cliente (lienzo 00f4)', () => {
    expect(tieneDetalle(cbte())).toBe(true)
    expect(tieneDetalle(cbte({ acciones: ['descartar'], tipoCbte: 13 }))).toBe(true)
  })
  it('rechazado con fecha límite: «Tenés hasta el 24/12.»', () => {
    const p = presentarComprobante(cbte({ motivo: 'RECHAZADO', limiteFecha: '2026-12-24', rechazo: [{ codigo: '1', mensaje: 'El DNI no es válido.' }] }), ahora)
    expect(p.frase).toBe('ARCA la rechazó: El DNI no es válido. Corregilo y volvé a mandarla. Tenés hasta el 24/12.')
  })
  it('reenviar: se corrige el cliente salvo en la nota de crédito', () => {
    expect(textoReenviar(cbte())).toBe('Corregir y reenviar')
    expect(textoReenviar(cbte({ tipoCbte: 13 }))).toBe('Reenviar')
  })
  it('Reintentar ahora solo si el backend dice reintentable', () => {
    expect(puedeReintentar(cbte())).toBe(false)
    expect(puedeReintentar(cbte({ reintentable: false }))).toBe(false)
    expect(puedeReintentar(cbte({ reintentable: true }))).toBe(true)
  })
  // Revisión F4 (fiscal): ADELANTADO no garantiza que salga ya (la serie puede estar ocupada) y EN_CURSO incluye «se
  // probó hace menos de 30 s»: ninguno promete «ahora».
  it('Reintentar ahora: textos llanos según la respuesta, sin prometer «ahora»', () => {
    expect(textoResultadoReintento('ADELANTADO')).toBe('Listo: se vuelve a mandar a ARCA apenas se pueda.')
    expect(textoResultadoReintento('EN_CURSO')).toBe('Se está probando o se probó hace un momento. Sigue probando sola.')
    for (const r of ['ADELANTADO', 'EN_CURSO'] as const) expect(textoResultadoReintento(r)).not.toMatch(/ahora/i)
  })
})
