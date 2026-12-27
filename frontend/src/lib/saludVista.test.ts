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

// Auditoría 2026-12-26, U-042: el detalle dice qué hacer y dónde, sin hablar del Dueño en tercera persona y con los
// nombres del menú.
describe('saludVista: qué hacer y dónde', () => {
  const detalle = (codigo: string, texto = 'Aviso.') => partirAviso(aviso(codigo, texto)).detalle

  it('las copias', () => {
    expect(detalle('BACKUP_NO_CREADO', 'Falta cargar la contraseña de las copias.')).toBe('Cargala en Copias de seguridad.')
    expect(detalle('BACKUP_NO_CREADO', 'El último backup no se pudo crear.')).toBe('No se pudo armar la copia. Revisalo en Copias de seguridad.')
    expect(detalle('BACKUP_NO_SUBIDO')).toBe('No llegó a Google Drive. Revisalo en Copias de seguridad.')
  })

  it('las facturas y el certificado', () => {
    expect(detalle('PENDIENTE_CAE')).toBe('Se destraban en Facturas.')
    expect(detalle('CERTIFICADO_VENCIDO')).toBe('Renovalo en Configuración › Facturación y tope.')
    expect(detalle('CERTIFICADO_POR_VENCER')).toBe('Renovalo en Configuración › Facturación y tope.')
  })
})

// Auditoría 2026-12-26: con una sola factura trabada, el detalle va en singular.
it('una sola factura trabada: «Se destraba»; con varias o sin el dato, «Se destraban»', () => {
  const con = (cantidad: number) => partirAviso({ codigo: 'PENDIENTE_CAE', nivel: 'advertencia', texto: 'Aviso.', datos: { cantidad } }).detalle
  expect(con(1)).toBe('Se destraba en Facturas.')
  expect(con(3)).toBe('Se destraban en Facturas.')
})
