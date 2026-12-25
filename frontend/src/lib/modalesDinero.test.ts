// T-DIS-04 carril B: funciones puras de los modales de dinero (Ajuste, Movimiento, Proveedor, Fondo fijo,
// Seña/Envase). Importes en centavos enteros; los textos del lienzo (docs/tareas/T-DIS-04/01-relevamiento.md
// §§7–10 y 20.4). RF-20, RF-27, RF-35, RF-50, RF-69, RN-22.
import { describe, expect, it } from 'vitest'
import {
  ATAJOS_FONDO,
  conceptoMovimiento,
  conceptoProveedor,
  entradaDeCentavos,
  formatearPorcentajeEntrada,
  MOTIVOS_INGRESO,
  MOTIVOS_RETIRO,
  rotuloConImporte,
  textoPreviaAjuste,
  textoDesdeApertura,
  textoUltimoCierre,
} from './modalesDinero'

describe('formatearPorcentajeEntrada', () => {
  it('pone el % adentro del campo, como el lienzo («10 %»)', () => {
    expect(formatearPorcentajeEntrada('10')).toBe('10 %')
    expect(formatearPorcentajeEntrada('10,5')).toBe('10,5 %')
    expect(formatearPorcentajeEntrada('')).toBe('')
  })
})

describe('entradaDeCentavos', () => {
  it('centavos enteros → entrada canónica de montoEntrada', () => {
    expect(entradaDeCentavos(2_000_000)).toBe('20000')
    expect(entradaDeCentavos(125_050)).toBe('1250,5')
    expect(entradaDeCentavos(125_005)).toBe('1250,05')
    expect(entradaDeCentavos(0)).toBe('0')
  })
  it('los atajos del fondo son $10.000, $20.000 y $30.000', () => {
    expect(ATAJOS_FONDO.map((a) => a.nombre)).toEqual(['$10.000', '$20.000', '$30.000'])
    expect(ATAJOS_FONDO.map((a) => a.centavos)).toEqual([1_000_000, 2_000_000, 3_000_000])
  })
})

describe('rotuloConImporte', () => {
  it('suma el importe al botón cuando se entiende', () => {
    expect(rotuloConImporte('Retirar', 500_000)).toBe('Retirar $5.000')
    expect(rotuloConImporte('Pagar', 4_500_000)).toBe('Pagar $45.000')
    expect(rotuloConImporte('Abrir turno con', 2_000_000)).toBe('Abrir turno con $20.000')
  })
  it('sin importe, solo el verbo', () => {
    expect(rotuloConImporte('Retirar', null)).toBe('Retirar')
    expect(rotuloConImporte('Abrir turno con', null)).toBe('Abrir turno')
  })
})

describe('textoPreviaAjuste', () => {
  it('descuento: total actual menos el ajuste (lo calcula el backend)', () => {
    expect(textoPreviaAjuste({ totalActualCentavos: 2_320_000, ajusteCentavos: -232_000, totalNuevoCentavos: 2_088_000 })).toEqual({
      cuenta: '$23.200 − $2.320',
      nuevo: 'Nuevo total $20.880',
    })
  })
  it('recargo: con +', () => {
    expect(textoPreviaAjuste({ totalActualCentavos: 200_000, ajusteCentavos: 50_050, totalNuevoCentavos: 250_050 })).toEqual({
      cuenta: '$2.000 + $500,50',
      nuevo: 'Nuevo total $2.500,50',
    })
  })
})

describe('conceptoMovimiento (RN-22: el ingreso pide concepto; el retiro no)', () => {
  it('las píldoras del lienzo y las del ingreso (decisión 9)', () => {
    expect(MOTIVOS_RETIRO.map((m) => m.nombre)).toEqual(['Pago de un servicio', 'Cambio', 'Otro'])
    expect(MOTIVOS_INGRESO.map((m) => m.nombre)).toEqual(['Cambio', 'Aporte del Dueño', 'Otro'])
  })
  it('la píldora manda su texto', () => {
    expect(conceptoMovimiento('RETIRO', 'servicio', '')).toEqual({ ok: true, concepto: 'Pago de un servicio' })
    expect(conceptoMovimiento('INGRESO', 'aporte', '')).toEqual({ ok: true, concepto: 'Aporte del Dueño' })
  })
  it('«Otro» manda lo escrito, recortado', () => {
    expect(conceptoMovimiento('RETIRO', 'otro', '  Flete ')).toEqual({ ok: true, concepto: 'Flete' })
    expect(conceptoMovimiento('INGRESO', 'otro', 'Cambio del banco')).toEqual({ ok: true, concepto: 'Cambio del banco' })
  })
  it('retiro sin motivo (o «Otro» vacío): sin concepto', () => {
    expect(conceptoMovimiento('RETIRO', null, '')).toEqual({ ok: true, concepto: null })
    expect(conceptoMovimiento('RETIRO', 'otro', '   ')).toEqual({ ok: true, concepto: null })
  })
  it('ingreso sin motivo o con «Otro» vacío: error, nunca un concepto vacío', () => {
    expect(conceptoMovimiento('INGRESO', null, '')).toEqual({ ok: false, mensaje: 'Elegí el motivo del ingreso.', foco: 'motivo' })
    expect(conceptoMovimiento('INGRESO', 'otro', ' ')).toEqual({ ok: false, mensaje: 'Escribí el motivo del ingreso.', foco: 'otro' })
  })
  it('una píldora de la otra pestaña no vale', () => {
    expect(conceptoMovimiento('INGRESO', 'servicio', '')).toEqual({ ok: false, mensaje: 'Elegí el motivo del ingreso.', foco: 'motivo' })
  })
})

describe('conceptoProveedor', () => {
  it('la factura del proveedor va en el concepto (sin columna propia)', () => {
    expect(conceptoProveedor(' A-0003-00012345 ')).toBe('Factura A-0003-00012345')
    expect(conceptoProveedor('')).toBeNull()
    expect(conceptoProveedor('   ')).toBeNull()
  })
})

describe('textoDesdeApertura (auditoría I45, hora de Buenos Aires)', () => {
  const ahora = new Date('2026-12-14T18:00:00Z')
  it.each([
    ['hoy, solo la hora', '2026-12-14T11:00:00Z', 'desde las 08:00'],
    ['ayer a la noche, que en UTC ya es hoy', '2026-12-14T00:10:00Z', 'desde ayer 21:10'],
    ['antes de ayer', '2026-12-12T11:00:00Z', 'desde el 12/12 08:00'],
    ['otro año', '2025-12-30T11:00:00Z', 'desde el 30/12/2025 08:00'],
  ])('%s', (_, apertura, quiero) => expect(textoDesdeApertura(apertura, ahora)).toBe(quiero))
})

describe('textoUltimoCierre (hora de Buenos Aires)', () => {
  // 2026-12-14 15:00 en Buenos Aires = 18:00 UTC.
  const ahora = new Date('2026-12-14T18:00:00Z')
  it('hoy', () => {
    expect(textoUltimoCierre('2026-12-14T12:05:00Z', ahora)).toBe('El último turno cerró hoy a las 09:05.')
  })
  it('ayer (el cierre de las 21:10 de Buenos Aires cae al día siguiente en UTC)', () => {
    expect(textoUltimoCierre('2026-12-14T00:10:00Z', ahora)).toBe('El último turno cerró ayer a las 21:10.')
  })
  it('antes de ayer: con la fecha', () => {
    expect(textoUltimoCierre('2026-12-02T23:30:00Z', ahora)).toBe('El último turno cerró el 02/12 a las 20:30.')
  })
  it('de otro año: con el año', () => {
    expect(textoUltimoCierre('2025-12-30T23:30:00Z', ahora)).toBe('El último turno cerró el 30/12/2025 a las 20:30.')
  })
  it('fecha ilegible: sin línea', () => {
    expect(textoUltimoCierre('no', ahora)).toBeNull()
  })
})
