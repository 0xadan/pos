// Avisos agrupados (lienzo 00f4, GestAvisosSalud): «Hay que resolver» y «Para tener en cuenta». RF-75.
import { describe, expect, it } from 'vitest'
import type { Aviso } from './saludApi'
import { agruparAvisos, partirAviso } from './saludVista'

const aviso = (codigo: string, texto: string, nivel: Aviso['nivel'] = 'grave'): Aviso => ({ codigo, nivel, texto, datos: {} })

describe('saludVista', () => {
  it('parte el aviso en título y detalle', () => {
    const p = partirAviso(aviso('DISCO_CASI_LLENO', 'Queda poco espacio en el disco. Libre: 7,5 %.'))
    expect(p.titulo).toContain('Queda poco espacio')
    expect(p.titulo.length).toBeGreaterThan(0)
  })
  it('el disco y el certificado van en «Para tener en cuenta»; lo demás, en «Hay que resolver»', () => {
    const g = agruparAvisos([
      aviso('BACKUP_NO_SUBIDO', 'No llegó a Google Drive.'),
      aviso('DISCO_CASI_LLENO', 'Queda poco espacio.', 'advertencia'),
      aviso('CERTIFICADO_POR_VENCER', 'Vence en 12 días.', 'advertencia'),
    ])
    expect(g.map((x) => x.grupo)).toEqual(['resolver', 'tener-en-cuenta'])
    expect(g[0].avisos).toHaveLength(1)
    expect(g[1].avisos).toHaveLength(2)
    expect(agruparAvisos([])).toEqual([])
  })
})

it('RF-25: la restauración sin probar va en «Para tener en cuenta» y explica cómo se hace', () => {
  const [grupo] = agruparAvisos([{ codigo: 'RESTAURACION_SIN_PROBAR', nivel: 'advertencia', texto: 'Toca probar que el backup se puede restaurar.', datos: {} }])
  expect(grupo.grupo).toBe('tener-en-cuenta')
  expect(grupo.avisos[0].detalle).toBe('Es una vez por mes, en otra computadora y con la contraseña de las copias.')
})
