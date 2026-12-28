// T-DIS-03 Tanda 1. RF-06 RF-53 RN-15 CP-29 CP-31 @PC-1 @PC-2 «Lista fija de medios del cobro».
// Contrato de `src/lib/listaMedios.ts` (puro, sin DOM; la plantilla solo pinta lo que devuelve):
//
//   export interface EntradaListaMedios {
//     paso: PasoCobro                       // 'selector' | 'efectivo' | … | 'pin'
//     medio: MedioPago | null               // el del pago que se ve (null en 'selector')
//     enviando: boolean
//     fiadoEnabled: boolean
//     cliente: { nombre: string } | null
//     cuentas: { TRANSFERENCIA: number; QR: number; TARJETA: number }   // cuentas de cobro por medio
//   }
//   export interface ItemMedio {
//     medio: MedioPago; testid: string      // `medio-efectivo`…
//     etiqueta: string; atajo: string       // 'Efectivo' / '1'…'5' (el atajo va en un <kbd>)
//     elegido: boolean; deshabilitado: boolean
//     nota: string | null                   // texto visible (no solo color): 'Sin cuenta', '(Deshabilitado)', …
//   }
//   export function listaMedios(e: EntradaListaMedios): ItemMedio[]   // siempre 5, orden fijo
import { describe, expect, it } from 'vitest'
import { listaMedios, type EntradaListaMedios } from './listaMedios'

const base: EntradaListaMedios = {
  paso: 'selector',
  medio: null,
  enviando: false,
  fiadoEnabled: true,
  cliente: null,
  cuentas: { TRANSFERENCIA: 1, QR: 1, TARJETA: 1 },
}
const con = (p: Partial<EntradaListaMedios>): EntradaListaMedios => ({ ...base, ...p })
const de = (e: EntradaListaMedios, testid: string) => listaMedios(e).find((i) => i.testid === testid)!

describe('listaMedios: orden, etiquetas y atajos (RN-15)', () => {
  // T-DIS-05, decisión 13: el atajo es Alt+1…Alt+5 (los dígitos solos escriben el monto).
  it('siempre los 5 medios, en orden fijo, con su atajo Alt+1…Alt+5', () => {
    const l = listaMedios(base)
    expect(l.map((i) => i.testid)).toEqual(['medio-efectivo', 'medio-transferencia', 'medio-qr', 'medio-tarjeta', 'medio-fiado'])
    expect(l.map((i) => i.medio)).toEqual(['EFECTIVO', 'TRANSFERENCIA', 'QR', 'TARJETA', 'FIADO'])
    expect(l.map((i) => i.etiqueta)).toEqual(['Efectivo', 'Transferencia', 'QR', 'Tarjeta', 'Fiado'])
    expect(l.map((i) => i.atajo)).toEqual(['Alt+1', 'Alt+2', 'Alt+3', 'Alt+4', 'Alt+5'])
  })
})

describe('listaMedios: teclas cambiadas en Configuración (RF-27, D41)', () => {
  it('muestra la tecla vigente de cada medio', () => {
    const l = listaMedios(con({ teclas: { EFECTIVO: 'Alt+1', TRANSFERENCIA: 'T', QR: 'Alt+Q', TARJETA: 'Alt+4', FIADO: 'Alt+5' } }))
    expect(l.map((i) => i.atajo)).toEqual(['Alt+1', 'T', 'Alt+Q', 'Alt+4', 'Alt+5'])
  })
})

describe('listaMedios: sin medio elegido al abrir (decisión 1 del Dueño)', () => {
  it('en el paso selector ningún medio está elegido', () => {
    expect(listaMedios(base).some((i) => i.elegido)).toBe(false)
  })
  it('con cuentas y cliente, ninguno deshabilitado y sin notas salvo el fiado', () => {
    const l = listaMedios(con({ cliente: { nombre: 'María Gómez' } }))
    expect(l.every((i) => !i.deshabilitado)).toBe(true)
    expect(l.filter((i) => i.nota !== null).map((i) => [i.testid, i.nota])).toEqual([['medio-fiado', 'María Gómez']])
  })
})

describe('listaMedios: medio elegido según el paso', () => {
  it('efectivo en edición: solo Efectivo elegido', () => {
    const l = listaMedios(con({ paso: 'efectivo', medio: 'EFECTIVO' }))
    expect(l.filter((i) => i.elegido).map((i) => i.medio)).toEqual(['EFECTIVO'])
  })
  it('QR en edición: solo QR elegido', () => {
    const l = listaMedios(con({ paso: 'qr', medio: 'QR' }))
    expect(l.filter((i) => i.elegido).map((i) => i.medio)).toEqual(['QR'])
  })
  it('paso PIN: siguen elegidos los medios de los tramos (el PIN es del fiado sobre el límite)', () => {
    const l = listaMedios(con({ paso: 'pin', medio: 'FIADO', cliente: { nombre: 'Doña Rosa' } }))
    expect(l.filter((i) => i.elegido).map((i) => i.medio)).toEqual(['FIADO'])
  })
})

describe('listaMedios: deshabilitado y nota como texto (ADR 0028, nunca solo color)', () => {
  it('sin cuenta de transferencia: deshabilitada con «Sin cuenta»', () => {
    const i = de(con({ cuentas: { TRANSFERENCIA: 0, QR: 1, TARJETA: 1 } }), 'medio-transferencia')
    expect(i).toMatchObject({ deshabilitado: true, nota: 'Sin cuenta', elegido: false })
  })
  it('sin cuentas de QR ni de tarjeta: las dos deshabilitadas con «Sin cuenta»; Efectivo sigue libre', () => {
    const e = con({ cuentas: { TRANSFERENCIA: 2, QR: 0, TARJETA: 0 } })
    expect(de(e, 'medio-qr')).toMatchObject({ deshabilitado: true, nota: 'Sin cuenta' })
    expect(de(e, 'medio-tarjeta')).toMatchObject({ deshabilitado: true, nota: 'Sin cuenta' })
    expect(de(e, 'medio-transferencia')).toMatchObject({ deshabilitado: false, nota: null })
    expect(de(e, 'medio-efectivo')).toMatchObject({ deshabilitado: false, nota: null })
  })
  it('efectivo nunca lleva nota ni se deshabilita por falta de cuentas', () => {
    const e = con({ cuentas: { TRANSFERENCIA: 0, QR: 0, TARJETA: 0 }, fiadoEnabled: false })
    expect(de(e, 'medio-efectivo')).toMatchObject({ deshabilitado: false, nota: null })
  })
  it('fiado deshabilitado en la configuración: «(Deshabilitado)», aunque haya cliente', () => {
    const i = de(con({ fiadoEnabled: false, cliente: { nombre: 'María Gómez' } }), 'medio-fiado')
    expect(i).toMatchObject({ deshabilitado: true, nota: '(Deshabilitado)' })
  })
  it('fiado habilitado sin cliente: sigue tocable (el aviso lo da el modal) y dice «Sin cliente»', () => {
    const i = de(con({ fiadoEnabled: true, cliente: null }), 'medio-fiado')
    expect(i).toMatchObject({ deshabilitado: false, nota: 'Sin cliente' })
  })
  it('fiado con cliente: la nota es el nombre del cliente', () => {
    expect(de(con({ cliente: { nombre: 'María Gómez' } }), 'medio-fiado').nota).toBe('María Gómez')
  })
})

describe('listaMedios: enviando bloquea todo (RN-15, nada se toca mientras se confirma)', () => {
  it('con enviando, los 5 quedan deshabilitados y conservan sus notas', () => {
    const l = listaMedios(con({ enviando: true, cuentas: { TRANSFERENCIA: 0, QR: 1, TARJETA: 1 } }))
    expect(l.every((i) => i.deshabilitado)).toBe(true)
    expect(l.find((i) => i.testid === 'medio-transferencia')?.nota).toBe('Sin cuenta')
    expect(l.find((i) => i.testid === 'medio-fiado')?.nota).toBe('Sin cliente')
  })
  it('con enviando el medio elegido sigue marcado como elegido', () => {
    const l = listaMedios(con({ paso: 'efectivo', medio: 'EFECTIVO', enviando: true }))
    expect(l.find((i) => i.medio === 'EFECTIVO')).toMatchObject({ elegido: true, deshabilitado: true })
  })
})

describe('listaMedios: el PIN no deja tocar la lista', () => {
  it('con un medio elegido sigue tocable (cambiar medio)', () => {
    expect(listaMedios(con({ paso: 'efectivo', medio: 'EFECTIVO' })).every((i) => !i.deshabilitado)).toBe(true)
  })
  it('en el paso PIN la lista queda deshabilitada aun con 1 tramo', () => {
    const l = listaMedios(con({ paso: 'pin', medio: 'FIADO', cliente: { nombre: 'Doña Rosa' } }))
    expect(l.every((i) => i.deshabilitado)).toBe(true)
  })
  it('en el selector se ignoran los medios: ninguno elegido ni deshabilitado', () => {
    const l = listaMedios(con({ paso: 'selector', medio: 'EFECTIVO', cliente: { nombre: 'X' } }))
    expect(l.some((i) => i.elegido)).toBe(false)
    expect(l.every((i) => !i.deshabilitado)).toBe(true)
  })
})

// T-DIS-11 (propuesta 0059): un medio sin cuenta o con el fiado apagado se ve deshabilitado pero tocarlo avisa qué falta.
describe('listaMedios: avisaAlTocar (propuesta 0059)', () => {
  it('sin cuenta o fiado apagado avisan al tocar; el resto no', () => {
    const e = con({ cuentas: { TRANSFERENCIA: 0, QR: 1, TARJETA: 0 }, fiadoEnabled: false })
    expect(de(e, 'medio-transferencia').avisaAlTocar).toBe(true)
    expect(de(e, 'medio-tarjeta').avisaAlTocar).toBe(true)
    expect(de(e, 'medio-fiado').avisaAlTocar).toBe(true)
    expect(de(e, 'medio-qr').avisaAlTocar).toBe(false)
    expect(de(e, 'medio-efectivo').avisaAlTocar).toBe(false)
  })

  it('enviando, o en el PIN no avisa: queda bloqueado', () => {
    const cuentas = { TRANSFERENCIA: 0, QR: 1, TARJETA: 1 }
    expect(de(con({ cuentas, enviando: true }), 'medio-transferencia').avisaAlTocar).toBe(false)
    expect(de(con({ cuentas, paso: 'pin', medio: 'EFECTIVO' }), 'medio-transferencia').avisaAlTocar).toBe(false)
  })
})
