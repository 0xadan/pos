// RF-53 RF-77 RN-16 (auditoría 2026-12-26, U-113; ADR 0130): cada terminal a mano es una cuenta de cobro propia. Al
// cargar la tarjeta a mano se propone la última usada en la sesión, no la del Point.
import { beforeEach, describe, expect, it } from 'vitest'
import { olvidarTerminalAMano, recordarTerminalAMano, terminalAMano, ultimaTerminalAMano, type TerminalOfrecida } from './terminalTarjeta'

const POINT: TerminalOfrecida = { id: 1, conPoint: true, admiteAMano: true, cuit: '20111111112' }
const PAYWAY: TerminalOfrecida = { id: 2, conPoint: false, admiteAMano: true, cuit: '20111111112' }
const NAVE: TerminalOfrecida = { id: 3, conPoint: false, admiteAMano: true, cuit: '20111111112' }

describe('terminalAMano (U-113)', () => {
  beforeEach(() => olvidarTerminalAMano())

  it('con la del Point elegida, propone la última terminal a mano usada', () => {
    recordarTerminalAMano(3)
    expect(terminalAMano(1, [POINT, PAYWAY, NAVE])).toBe(3)
  })

  it('sin ninguna usada todavía, la primera que no es del Point', () => {
    expect(terminalAMano(1, [POINT, PAYWAY, NAVE])).toBe(2)
    expect(terminalAMano(null, [POINT, PAYWAY])).toBe(2)
  })

  it('la última usada que ya no se ofrece (sin rubro, dada de baja o ya usada en otro pago) no se propone', () => {
    recordarTerminalAMano(9)
    expect(terminalAMano(1, [POINT, NAVE])).toBe(3)
  })

  it('sin otra terminal, queda la que estaba', () => {
    expect(terminalAMano(1, [POINT])).toBe(1)
    expect(terminalAMano(null, [])).toBeNull()
  })

  it('una que no es del Point y el cajero no usó antes no se pisa; con una usada, se propone esa', () => {
    expect(terminalAMano(3, [POINT, PAYWAY, NAVE])).toBe(3)
    recordarTerminalAMano(2)
    expect(terminalAMano(3, [POINT, PAYWAY, NAVE])).toBe(2)
  })

  it('una «solo Point» (sin modo a mano) nunca se propone', () => {
    recordarTerminalAMano(2)
    expect(terminalAMano(1, [POINT, { ...PAYWAY, admiteAMano: false }, NAVE])).toBe(3)
  })
})

// RN-16 (revisión de dinero de la Tanda 8): el CUIT que factura es el de la cuenta que cobró. La propuesta nunca cambia
// de CUIT sola: eso lo decide quien cobra, eligiendo la cuenta.
describe('terminalAMano: no cambia de CUIT sola (RN-16)', () => {
  const OTRO: TerminalOfrecida = { id: 4, conPoint: false, admiteAMano: true, cuit: '27222222223' }
  beforeEach(() => olvidarTerminalAMano())

  it('la última usada de otro CUIT no se propone', () => {
    recordarTerminalAMano(4)
    expect(terminalAMano(1, [POINT, PAYWAY, OTRO])).toBe(2)
    expect(ultimaTerminalAMano([POINT, PAYWAY, OTRO], POINT.cuit)).toBeNull()
    expect(ultimaTerminalAMano([POINT, PAYWAY, OTRO], OTRO.cuit)).toBe(4)
  })

  it('si las terminales a mano son todas de otro CUIT, queda la que estaba', () => {
    expect(terminalAMano(1, [POINT, OTRO])).toBe(1)
    recordarTerminalAMano(4)
    expect(terminalAMano(1, [POINT, OTRO])).toBe(1)
  })

  it('sin cuenta elegida no hay CUIT que cuidar: la última usada o la primera', () => {
    expect(terminalAMano(null, [OTRO, PAYWAY])).toBe(4)
    recordarTerminalAMano(2)
    expect(terminalAMano(null, [OTRO, PAYWAY])).toBe(2)
    expect(ultimaTerminalAMano([OTRO, PAYWAY], null)).toBe(2)
  })
})
