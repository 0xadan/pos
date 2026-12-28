// T-CERO-08: tablas de «Facturas» (láminas I-Facturas-pendientes y I-Facturas-todo-en-orden).
// 7.4, RN-19, ADR 0045 y API T-DIS-06 §3 («Reintentar ahora» solo si el backend lo marca reintentable).
import { describe, expect, it } from 'vitest'
import {
  accionDeFila,
  cuandoFue,
  datosParaCopiar,
  numeroDeVenta,
  porQueSeHizo,
  porQueSinFactura,
  puedeReintentar,
  quePasa,
  resumenComprobante,
  textoReenviar,
  textoResultadoReintento,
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

describe('renglón del comprobante', () => {
  it('por qué se hizo: venta, devolución, cobro de cuenta o cobro recibido', () => {
    expect(porQueSeHizo(cbte(), ahora)).toBe('Venta 84 · hoy 12:00')
    expect(porQueSeHizo(cbte({ tipoCbte: 13, creado: '2026-12-12T15:00:00Z' }), ahora)).toBe('Devolución · venta 84 · 12/12')
    expect(porQueSeHizo(cbte({ ventaId: null }), ahora)).toBe('Cobro de cuenta · hoy 12:00')
    expect(porQueSeHizo(cbte({ ventaId: null, pagoId: null }), ahora)).toBe('Cobro recibido · hoy 12:00')
    expect(cuandoFue('no es fecha', ahora)).toBe('')
    expect(resumenComprobante(cbte())).toBe('Factura C · $6.100 · venta 84')
  })

  it('qué pasa: ícono y palabra; el reloj solo para lo que espera (ADR 0045)', () => {
    expect(quePasa(cbte({ reintentable: true }))).toEqual({ tono: 'apagado', icono: 'reloj', texto: 'Reintentando: ARCA no respondió' })
    expect(quePasa(cbte({ intentos: 0 }))).toMatchObject({ icono: 'reloj', texto: 'En trámite: esperando a ARCA' })
    const r = cbte({ motivo: 'RECHAZADO', rechazo: [{ codigo: '10015', mensaje: 'El DNI no es válido.' }] })
    expect(quePasa(r)).toEqual({ tono: 'error', icono: 'atencion', texto: 'Rechazada: El DNI no es válido' })
    expect(quePasa(cbte({ motivo: 'RECHAZADO' })).texto).toBe('Rechazada por ARCA')
    expect(quePasa(cbte({ motivo: 'VENCIDO', limiteFecha: '2026-12-15' }))).toMatchObject({ tono: 'error', texto: 'Vencido 15/12' })
    expect(quePasa(cbte({ motivo: 'SERIE_TRABADA' })).texto).toContain('Trabada')
    // ADR 0083: la detenida no dice que se reintenta sola.
    expect(quePasa(cbte({ motivo: 'DETENIDA' }))).toMatchObject({ tono: 'atencion', texto: 'Detenida al restaurar un backup' })
    expect(quePasa(cbte({ motivo: 'MAS_DE_24H' })).texto).toBe('Lleva más de 24 horas sin salir')
  })

  it('espera a la anterior: «Ver por qué»; el número de venta lleva separador', () => {
    const c = cbte({ motivo: 'ESPERA_ANTERIOR' })
    expect(quePasa(c).texto).toBe('Trabada: espera a la anterior')
    expect(accionDeFila(c)).toBe('ver')
    expect(numeroDeVenta(1281)).toBe('1.281')
    expect(numeroDeVenta(84)).toBe('84')
  })

  it('el botón del renglón', () => {
    expect(accionDeFila(cbte({ acciones: ['reenviar', 'descartar'] }))).toBe('reenviar')
    expect(accionDeFila(cbte({ reintentable: true, acciones: ['destrabar'] }))).toBe('reintentar')
    expect(accionDeFila(cbte({ acciones: ['destrabar'] }))).toBe('destrabar')
    expect(accionDeFila(cbte())).toBe('ver')
  })

  it('sin factura: por qué', () => {
    expect(porQueSinFactura('SIN_PUNTO_VENTA').texto).toBe('El negocio no tiene punto de venta cargado')
    expect(porQueSinFactura('ERROR')).toMatchObject({ tono: 'error', texto: 'Falló y no se reintenta solo' })
    expect(porQueSinFactura('EN_ESPERA').icono).toBe('reloj')
    expect(porQueSinFactura('OMITIDA').texto).toBe('Faltan los datos del cliente')
  })

  it('copiar los datos: con el código de ARCA y el documento enmascarado', () => {
    const texto = datosParaCopiar(cbte({ rechazo: [{ codigo: '10015', mensaje: 'No válido.' }] }), 'El Molino')
    expect(texto).toContain('El Molino · CUIT 20300000011 · Punto de venta 3 · número 0003-00000045')
    expect(texto).toContain('Cliente: DNI ****1111 · Consumidor final')
    expect(texto).toContain('ARCA (10015): No válido.')
  })
})

describe('botones', () => {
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
