// RF-75 (avisos de salud en la caja y el Cierre Z), RF-58; @PC-4 HU-19. Decisiones del Dueño 1–3 de T-PC4-04:
// «facturas trabadas» no va en la banda ni cuenta en «Ver los N»; una línea con el más grave (el primero de la API).
import { describe, expect, it } from 'vitest'
import { avisosParaCaja, avisosParaCierre, claveDescarteSalud, iconoNivel, principal, textoAvisosCierre, textoVerLos } from './salud'
import type { Aviso } from './saludApi'

const av = (codigo: string, nivel: Aviso['nivel'] = 'advertencia'): Aviso => ({ codigo, nivel, texto: `texto ${codigo}`, datos: {} })

describe('avisosParaCaja', () => {
  it('saca PENDIENTE_CAE y conserva el orden de la API', () => {
    const r = avisosParaCaja([av('BACKUP_NO_CREADO', 'grave'), av('PENDIENTE_CAE'), av('DISCO_CASI_LLENO')])
    expect(r.map((a) => a.codigo)).toEqual(['BACKUP_NO_CREADO', 'DISCO_CASI_LLENO'])
  })
  // D10: son de «Hoy»; en la caja no se puede hacer nada con ellos.
  it('saca lo que falta cargar del tope', () => {
    expect(avisosParaCaja([av('FACTURADO_AFUERA_SIN_CARGAR'), av('TOPE_ANUAL_ALTO'), av('TOPE_SIN_CARGAR')]).map((a) => a.codigo)).toEqual(['TOPE_ANUAL_ALTO'])
  })
  // RF-75, RN-26 (propuesta 0132): solo en «Hoy» y solo para el Dueño.
  it('saca la comisión distinta de la cargada, en la caja y en el Cierre Z', () => {
    expect(avisosParaCaja([av('COMISION_DISTINTA'), av('TOPE_ANUAL_ALTO')]).map((a) => a.codigo)).toEqual(['TOPE_ANUAL_ALTO'])
    expect(avisosParaCierre([av('COMISION_DISTINTA'), av('TOPE_ANUAL_ALTO')]).map((a) => a.codigo)).toEqual(['TOPE_ANUAL_ALTO'])
  })
  // RF-75, RN-22 (propuesta 0132): solo en «Hoy» y solo para el Dueño.
  it('saca los lotes sin controlar, en la caja y en el Cierre Z', () => {
    expect(avisosParaCaja([av('LOTES_SIN_CONTROLAR'), av('TOPE_ANUAL_ALTO')]).map((a) => a.codigo)).toEqual(['TOPE_ANUAL_ALTO'])
    expect(avisosParaCierre([av('LOTES_SIN_CONTROLAR'), av('TOPE_ANUAL_ALTO')]).map((a) => a.codigo)).toEqual(['TOPE_ANUAL_ALTO'])
  })
  it('no muta la entrada y devuelve [] si solo hay facturas trabadas', () => {
    const entrada = [av('PENDIENTE_CAE')]
    expect(avisosParaCaja(entrada)).toEqual([])
    expect(entrada).toHaveLength(1)
  })
})

describe('avisosParaCierre', () => {
  it('en el Cierre Z no van el turno sin cerrar ni la hora sin confirmar; las facturas trabadas sí (auditoría I45, M122)', () => {
    const r = avisosParaCierre([av('RELOJ_SIN_CONFIRMAR', 'grave'), av('PENDIENTE_CAE'), av('TURNO_SIN_CERRAR'), av('DISCO_CASI_LLENO')])
    expect(r.map((a) => a.codigo)).toEqual(['PENDIENTE_CAE', 'DISCO_CASI_LLENO'])
  })
  // D10 (ADR 0112): lo que falta cargar del tope se resuelve en «Hoy»; no desplaza a los avisos del Cierre Z.
  it('saca solo lo que falta cargar del tope y conserva las facturas trabadas y el orden', () => {
    const r = avisosParaCierre([av('FACTURADO_AFUERA_SIN_CARGAR'), av('PENDIENTE_CAE'), av('TOPE_ANUAL_ALTO'), av('TOPE_SIN_CARGAR')])
    expect(r.map((a) => a.codigo)).toEqual(['PENDIENTE_CAE', 'TOPE_ANUAL_ALTO'])
  })
})

// RF-20 (auditoría 2026-12-26, B-008; decisión D7 a): la hora que retrocedió se avisa al cerrar y en Hoy, no en la caja.
describe('hora posterior en el turno', () => {
  it('va en el Cierre Z y no en la caja', () => {
    expect(avisosParaCierre([av('HORA_POSTERIOR_EN_TURNO')]).map((a) => a.codigo)).toEqual(['HORA_POSTERIOR_EN_TURNO'])
    expect(avisosParaCaja([av('HORA_POSTERIOR_EN_TURNO'), av('TOPE_ANUAL_ALTO')]).map((a) => a.codigo)).toEqual(['TOPE_ANUAL_ALTO'])
  })
})

describe('principal', () => {
  it('es el primero de la lista (el más grave según la API) o null', () => {
    expect(principal([av('A', 'grave'), av('B')])?.codigo).toBe('A')
    expect(principal([])).toBeNull()
  })
})

describe('textoVerLos', () => {
  it('«Ver los N» desde 2 avisos; con 1 o ninguno no hay botón', () => {
    expect(textoVerLos(2)).toBe('Ver los 2')
    expect(textoVerLos(3)).toBe('Ver los 3')
    expect(textoVerLos(1)).toBeNull()
    expect(textoVerLos(0)).toBeNull()
  })
  it('en la caja el N no cuenta las facturas trabadas', () => {
    const paraCaja = avisosParaCaja([av('BACKUP_NO_CREADO', 'grave'), av('PENDIENTE_CAE'), av('CERTIFICADO_POR_VENCER')])
    expect(textoVerLos(paraCaja.length)).toBe('Ver los 2')
    expect(textoVerLos(avisosParaCaja([av('DISCO_CASI_LLENO'), av('PENDIENTE_CAE')]).length)).toBeNull()
  })
})

describe('claveDescarteSalud', () => {
  it('es por turno: vuelve en el próximo', () => {
    expect(claveDescarteSalud(7)).toBe('pos.salud.descarte.7')
    expect(claveDescarteSalud(7)).not.toBe(claveDescarteSalud(8))
  })
})

describe('iconoNivel', () => {
  it('«!» para advertencia y «✕» para grave', () => {
    expect(iconoNivel('advertencia')).toBe('!')
    expect(iconoNivel('grave')).toBe('✕')
  })
})

// Propuesta 0161-9: en el Cierre Z los avisos van en un renglón, con la cantidad.
describe('textoAvisosCierre', () => {
  it('dice cuántos avisos hay', () => {
    expect(textoAvisosCierre([])).toBeNull()
    expect(textoAvisosCierre([av('A')])).toBe('1 aviso del sistema')
    expect(textoAvisosCierre([av('A'), av('B'), av('C')])).toBe('3 avisos del sistema')
  })
})
