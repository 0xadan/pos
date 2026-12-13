// T-DIS-01 Tanda 0. F3. Cobertura de la tabla de despacho de atajos: cada acción
// de ACCIONES_IMPLEMENTADAS tiene una entrada en despachoCaja.json (ni una de
// más ni de menos), su `tecla` es la de config/atajos.json y su `observable` no
// está vacío. Detecta una acción agregada sin caso. RN-15 RF-27.
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import { ACCIONES_IMPLEMENTADAS } from './acciones'

interface Entrada {
  accion: string
  tecla: string
  preparacion?: unknown
  observable: unknown
  modo?: unknown
}

const tabla = JSON.parse(
  readFileSync(new URL('../lib/testdata/despachoCaja.json', import.meta.url), 'utf8'),
) as Record<string, Entrada>
const atajos = JSON.parse(readFileSync(new URL('../../../config/atajos.json', import.meta.url), 'utf8')) as {
  teclas: Record<string, string>
}

describe('despachoCaja.json cubre ACCIONES_IMPLEMENTADAS (T-DIS-01 F3)', () => {
  it('las claves son exactamente las acciones implementadas', () => {
    expect(Object.keys(tabla).sort()).toEqual([...ACCIONES_IMPLEMENTADAS].sort())
  })

  it.each(Object.entries(tabla))('%s: accion coincide con su clave, tecla de atajos.json y observable', (clave, e) => {
    expect(e.accion).toBe(clave)
    expect(atajos.teclas[clave]).toBeDefined()
    expect(e.tecla).toBe(atajos.teclas[clave])
    const o = e.observable
    expect(o === undefined || o === null || o === '').toBe(false)
    if (typeof o === 'object') expect(Object.keys(o as object).length).toBeGreaterThan(0)
  })
})
