// T-DIS-05, tanda 6: cobro de cuenta (Alt+W) como el lienzo. RF-21, RNF-12 (centavos enteros), ADR 0028.
// Entrada en pesos con formato mientras se escribe, teclado numérico, línea de saldo, iniciales y buscador.
import { describe, expect, it } from 'vitest'
import { centavosDeEntradaCC, entradaDeCentavosCC, filtrarDeudoresCC, inicialesCC, lineaSaldoCC, vueltoTextoCC, imprimirCC } from './cobroCuentaVista'
// Pasada 4b: el cobro de cuenta usa la entrada y el teclado del cobro; los vectores de la tanda 6 siguen valiendo.
import { entradaDesdeTexto as entradaCC, formatearEntrada as formatearEntradaCC } from './montoEntrada'
import { TECLAS_NUMERICAS as TECLAS_CC, aplicarTeclaNumerica as aplicarTeclaCC } from './tecladoNumerico'

describe('entradaCC (texto tecleado o pegado → entrada canónica)', () => {
  it.each([
    ['', ''],
    ['12500', '12500'],
    ['$12.500', '12500'],
    ['1.234,50', '1234,50'],
    ['1234,567', '1234,56'],
    ['007', '7'],
    [',5', '0,5'],
    ['12,', '12,'],
    ['abc', ''],
    ['1234567890123', '123456789'],
  ])('%j → %j', (texto, esperado) => {
    expect(entradaCC(texto)).toBe(esperado)
  })
})

describe('formatearEntradaCC', () => {
  it.each([
    ['', ''],
    ['12500', '$12.500'],
    ['1234,50', '$1.234,50'],
    ['1234,', '$1.234,'],
    ['0', '$0'],
  ])('%j → %j', (entrada, esperado) => {
    expect(formatearEntradaCC(entrada)).toBe(esperado)
  })
})

describe('centavos ↔ entrada (enteros, sin float)', () => {
  it.each([
    ['12500', 1_250_000],
    ['1234,50', 123_450],
    ['1234,5', 123_450],
    ['1234,', 123_400],
    ['0', 0],
  ])('%j → %d centavos', (entrada, c) => {
    expect(centavosDeEntradaCC(entrada)).toBe(c)
  })
  it('vacío → null', () => {
    expect(centavosDeEntradaCC('')).toBeNull()
  })
  it('de centavos a entrada y vuelta', () => {
    for (const c of [0, 50, 123_450, 1_250_000, 1_000_000_000]) {
      expect(centavosDeEntradaCC(entradaDeCentavosCC(c))).toBe(c)
    }
    expect(formatearEntradaCC(entradaDeCentavosCC(123_450))).toBe('$1.234,50')
  })
  it('un cliente con saldo a favor no debe nada: se precarga 0 (I10, ADR 0102)', () => {
    expect(entradaDeCentavosCC(-300_000)).toBe('0')
  })
})

describe('teclado numérico (orden del lienzo)', () => {
  it('12 teclas: 7 8 9 / 4 5 6 / 1 2 3 / 00 0 ⌫', () => {
    expect([...TECLAS_CC]).toEqual(['7', '8', '9', '4', '5', '6', '1', '2', '3', '00', '0', '⌫'])
  })
  it('agrega dígitos, 00 y borra el último', () => {
    let e = ''
    for (const t of ['1', '2', '5', '00'] as const) e = aplicarTeclaCC(e, t)
    expect(e).toBe('12500')
    e = aplicarTeclaCC(e, '⌫')
    expect(e).toBe('1250')
    expect(aplicarTeclaCC('', '⌫')).toBe('')
    expect(aplicarTeclaCC('', '0')).toBe('0')
    expect(aplicarTeclaCC('0', '5')).toBe('5')
    expect(aplicarTeclaCC('1234,50', '⌫')).toBe('1234,5')
  })
  it('respeta el tope de dígitos', () => {
    expect(aplicarTeclaCC('123456789', '0')).toBe('123456789')
  })
})

describe('lineaSaldoCC (debajo de los medios)', () => {
  it('monto igual a la deuda: queda al día', () => {
    expect(lineaSaldoCC(1_250_000, 1_250_000)).toEqual({ tipo: 'al_dia', texto: '✓ Queda al día.' })
  })
  it('monto menor: queda debiendo la diferencia', () => {
    expect(lineaSaldoCC(1_250_000, 1_000_000)).toEqual({ tipo: 'debe', texto: 'Queda debiendo $2.500.' })
    expect(lineaSaldoCC(123_450, 100_000)).toEqual({ tipo: 'debe', texto: 'Queda debiendo $234,50.' })
  })
  it('monto mayor: avisa que supera la deuda', () => {
    expect(lineaSaldoCC(1_250_000, 1_300_000)).toEqual({ tipo: 'supera', texto: 'Supera la deuda de $12.500.' })
  })
  it('sin monto o en cero: nada', () => {
    expect(lineaSaldoCC(1_250_000, null)).toBeNull()
    expect(lineaSaldoCC(1_250_000, 0)).toBeNull()
  })
})

describe('inicialesCC', () => {
  it.each([
    ['María Gómez', 'MG'],
    ['juan', 'J'],
    ['  Ana  de la Cruz ', 'AD'],
    ['', ''],
    ['Ñandú Ávila', 'ÑÁ'],
  ])('%j → %j', (nombre, esperado) => {
    expect(inicialesCC(nombre)).toBe(esperado)
  })
})

describe('filtrarDeudoresCC', () => {
  const d = (id: number, nombre: string) => ({ cliente: { id, nombre } })
  const lista = [d(1, 'María Gómez'), d(2, 'Juan Pérez'), d(3, 'José Martínez')]
  it('vacío devuelve todos en el mismo orden', () => {
    expect(filtrarDeudoresCC(lista, '  ').map((x) => x.cliente.id)).toEqual([1, 2, 3])
  })
  it('busca por partes del nombre, sin acentos ni mayúsculas', () => {
    expect(filtrarDeudoresCC(lista, 'perez').map((x) => x.cliente.id)).toEqual([2])
    expect(filtrarDeudoresCC(lista, 'jo mar').map((x) => x.cliente.id)).toEqual([3])
    expect(filtrarDeudoresCC(lista, 'MARÍA').map((x) => x.cliente.id)).toEqual([1])
    expect(filtrarDeudoresCC(lista, 'zzz')).toEqual([])
  })
})

// Relevamiento completo (T-DIS-05): el «Vuelto» de la caja (Alt+W) y el de Gestión salen de la misma función.
// RF-21, RF-71, RNF-12: centavos enteros.
describe('vueltoTextoCC', () => {
  it('sin monto: «—»', () => {
    expect(vueltoTextoCC(null, 1000)).toBe('—')
    expect(vueltoTextoCC(0, 1000)).toBe('—')
  })
  it('sin recibido (exacto): $0', () => {
    expect(vueltoTextoCC(1_250_000, null)).toBe('$0')
  })
  it('recibido menor: «Falta efectivo»', () => {
    expect(vueltoTextoCC(1_250_000, 1_249_999)).toBe('Falta efectivo')
  })
  it('recibido mayor: la diferencia, con centavos', () => {
    expect(vueltoTextoCC(123_450, 200_000)).toBe('$765,50')
    expect(vueltoTextoCC(500_000, 1_000_000)).toBe('$5.000')
  })
})

// RF-47 (propuesta 0161-13): el comprobante de la deuda sigue la misma configuración que el ticket.
describe('imprimirCC', () => {
  const f = (impresionModo: 'siempre' | 'nunca' | 'preguntar', impresionDefault: 'imprimir' | 'no_imprimir') => ({ impresionModo, impresionDefault })
  it('preguntando, arranca como diga Configuración y vale lo que se toque', () => {
    expect(imprimirCC(f('preguntar', 'no_imprimir'), null)).toBe(false)
    expect(imprimirCC(f('preguntar', 'imprimir'), null)).toBe(true)
    expect(imprimirCC(f('preguntar', 'no_imprimir'), true)).toBe(true)
  })
  it('con «siempre» o «nunca» no se elige', () => {
    expect(imprimirCC(f('siempre', 'no_imprimir'), false)).toBe(true)
    expect(imprimirCC(f('nunca', 'imprimir'), true)).toBe(false)
  })
  it('sin haber leído la configuración, no promete papel', () => {
    expect(imprimirCC(null, null)).toBe(false)
  })
})
