// F-030: lo que se sube se controla antes de leer el archivo, con los textos del backend.
import { describe, expect, it } from 'vitest'
import { validarFotoProducto, validarModeloSVG, validarCsvImportar } from './subidaVista'
import foto from '../components/productos/FotoProducto.svelte?raw'
import ventana from '../components/productos/ModalFotoProducto.svelte?raw'
import etiqueta from '../components/productos/SubirModeloEtiqueta.svelte?raw'
import cartel from '../components/etiquetas/SubirModeloCartel.svelte?raw'
import importador from '../components/productos/importador/Importador.svelte?raw'

const MiB = 1024 * 1024
const f = (name: string, type: string, size: number) => ({ name, type, size })

describe('control de lo que se sube (F-030)', () => {
  it('foto de producto: JPG o PNG de hasta 5 MB', () => {
    expect(validarFotoProducto(f('a.jpg', 'image/jpeg', 5 * MiB))).toBeNull()
    expect(validarFotoProducto(f('a.jpg', 'image/jpeg', 5 * MiB + 1))).toBe('La foto pesa más de 5 MB. Elegí una más liviana.')
    expect(validarFotoProducto(f('a.gif', 'image/gif', 10))).toBe('La imagen no se pudo leer. Usá una foto JPG o PNG.')
    expect(validarFotoProducto(f('a.png', 'image/png', 0))).toBe('La imagen no se pudo leer. Usá una foto JPG o PNG.')
  })
  it('modelo: SVG de hasta 256 KB', () => {
    expect(validarModeloSVG(f('m.svg', 'image/svg+xml', 256 * 1024))).toBeNull()
    expect(validarModeloSVG(f('M.SVG', '', 10))).toBeNull()
    expect(validarModeloSVG(f('m.svg', 'image/svg+xml', 256 * 1024 + 1))).toBe('El archivo es muy pesado. Puede pesar hasta 256 KB.')
    expect(validarModeloSVG(f('m.pdf', 'application/pdf', 10))).toBe('Este archivo no es un modelo. Tiene que ser un archivo SVG.')
  })
  it('importador: CSV de hasta el tope configurado', () => {
    expect(validarCsvImportar(f('p.csv', 'text/csv', 10 * MiB), 10 * MiB)).toBeNull()
    expect(validarCsvImportar(f('p.CSV', 'application/vnd.ms-excel', 10), 10 * MiB)).toBeNull()
    expect(validarCsvImportar(f('p.csv', 'text/csv', 10 * MiB + 1), 10 * MiB)).toBe('El archivo supera el tamaño máximo permitido (10 MiB).')
    expect(validarCsvImportar(f('p.csv', 'text/csv', 20 * MiB), null)).toBeNull() // sin el tope, decide el servidor
    expect(validarCsvImportar(f('p.xlsx', 'application/zip', 10), null)).toBe('Ese archivo no es un CSV. Exportalo como CSV y volvé a elegirlo.')
  })
  it('las pantallas controlan antes de leer', () => {
    expect(foto).toContain('validarFotoProducto(')
    expect(ventana).toContain('validarFotoProducto(')
    expect(etiqueta.indexOf('validarModeloSVG(f)')).toBeGreaterThan(-1)
    expect(etiqueta.indexOf('validarModeloSVG(f)')).toBeLessThan(etiqueta.indexOf('await f.text()'))
    expect(cartel.indexOf('validarModeloSVG(f)')).toBeGreaterThan(-1)
    expect(cartel.indexOf('validarModeloSVG(f)')).toBeLessThan(cartel.indexOf('await f.text()'))
    expect(importador).toContain('validarCsvImportar(')
  })
})
