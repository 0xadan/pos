// T-PC1-24, correcciones de revisión. RF-07 RF-40 RF-59 RN-15 RNF-10.
import { describe, expect, it } from 'vitest'
import type { Generico } from './configuracionApi'
import type { CuentaCobro, DatosCuenta } from './cuentasApi'
import { filaDeGenerico, mezclarFilas, mismaCuenta, parsearUmbralLector, textoValorFlag } from './configuracionVista'
import { centavosAEntrada, parsearCentavos } from './dinero'

describe('redondeo de precios en pantalla (RF-40)', () => {
  it.each([
    ['50', 5000],
    ['0', 0],
    ['12,50', 1250],
    ['-1', null],
    ['1.000', null],
  ])('%s → %s', (texto, quiero) => {
    expect(parsearCentavos(texto)).toBe(quiero)
  })

  it('5000 se muestra 50', () => {
    expect(centavosAEntrada(5000)).toBe('50')
  })
})

describe('umbral del lector (RN-15)', () => {
  it.each([
    ['20', 20],
    ['100', 100],
    [' 50 ', 50],
    ['19', null],
    ['101', null],
    ['', null],
    ['50,5', null],
  ])('%s → %s', (texto, quiero) => {
    expect(parsearUmbralLector(texto)).toBe(quiero)
  })
})

describe('opciones deshabilitadas (RNF-10)', () => {
  it.each([
    ['arca_tope_consumidor_final_centavos', 125050, '$1.250,50'],
    ['alerta_costo_pb', 1050, '10,5%'],
    ['monotributo_alerta_pct', [80, 95], '80%, 95%'],
    ['terminales', ['manual'], 'manual'],
    ['mp_qr_vencimiento', 'PT10M', '10 minutos'],
    ['transferencia_ventana', { antes_min: 3, despues_min: 5 }, '3 min antes, 5 min después'],
    [
      'balanza_ean',
      { prefijos: ['20'], plu_digitos: 5, valor: 'importe', valor_digitos: 5, decimales: 0 },
      'Prefijo 20; PLU de 5 dígitos; importe de 5 dígitos; 0 decimales',
    ],
  ])('%s', (clave, valor, quiero) => {
    expect(textoValorFlag(clave, valor)).toBe(quiero)
  })
})

describe('cuenta sin cambios (RF-07)', () => {
  const datos: DatosCuenta = {
    cuit: '20111111112',
    tipo: 'MANUAL',
    nombre: 'Cuenta',
    alias: null,
    cvu: null,
    terminalId: null,
    admiteTransferencia: true,
    admiteQr: false,
    admiteTarjeta: false,
  }
  const cuenta = { ...datos, id: 1, activo: true } as CuentaCobro

  it('igual a la guardada', () => {
    expect(mismaCuenta(cuenta, datos)).toBe(true)
  })

  it.each([{ nombre: 'Otra' }, { alias: 'mi.alias' }, { admiteQr: true }])('cambia %o', (cambio) => {
    expect(mismaCuenta(cuenta, { ...datos, ...cambio })).toBe(false)
  })
})

describe('genéricos: guardar una fila (RF-59)', () => {
  const g = (codigo: string, nombre: string): Generico => ({ id: Number(codigo), codigo, nombre, categoriaId: 1, margenEstimadoPb: 3000 })

  it('conserva lo editado en las otras', () => {
    const previos = [g('01', 'Uno'), g('02', 'Dos'), g('03', 'Tres')]
    const filas = previos.map(filaDeGenerico)
    filas[0].nombre = 'Uno guardado'
    filas[1].margen = '45'
    const nuevos = [g('01', 'Uno guardado'), g('02', 'Dos'), g('03', 'Tres nuevo')]
    const r = mezclarFilas(filas, previos, nuevos, '01')
    expect(r.map((f) => [f.nombre, f.margen])).toEqual([
      ['Uno guardado', '30'],
      ['Dos', '45'],
      ['Tres nuevo', '30'],
    ])
  })
})
