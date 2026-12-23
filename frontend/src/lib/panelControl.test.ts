// HU-15 @PC-6 (parte de precio), RF-45: textos y reglas del panel Control (dibujos Almacén ControlPrecios*).
import { describe, expect, it } from 'vitest'
import {
  PESTANAS_CONTROL,
  TEXTO_ERROR_PRECIOS,
  hayMas,
  nombrePestana,
  pestanaControlDe,
  textoDias,
  textoPrecioFila,
  textoSobreTabla,
  textoVacioPrecios,
} from './panelControl'

describe('panel Control', () => {
  it('tiene tres subpestañas: Eventos (por defecto), Auditoría y Precios desactualizados', () => {
    expect(PESTANAS_CONTROL.map((p) => p.id)).toEqual(['eventos', 'auditoria', 'precios'])
  })
  it('la subruta de #/informes/control elige la subpestaña; sin ella o desconocida, Eventos', () => {
    expect(pestanaControlDe(['control', 'auditoria'])).toBe('auditoria')
    expect(pestanaControlDe(['control', 'precios'])).toBe('precios')
    expect(pestanaControlDe(['control'])).toBe('eventos')
    expect(pestanaControlDe(['control', 'x'])).toBe('eventos')
  })
  it('el nombre de la pestaña lleva el total cuando hay', () => {
    expect(nombrePestana(14)).toBe('Precios desactualizados · 14')
    expect(nombrePestana(0)).toBe('Precios desactualizados')
    expect(nombrePestana(null)).toBe('Precios desactualizados')
  })
  it('textoDias: singular y plural', () => {
    expect(textoDias(45)).toBe('45 días')
    expect(textoDias(1)).toBe('1 día')
  })
  it('textoPrecioFila: unidad en pesos, pesable con «/ kg», sin precio con raya', () => {
    expect(textoPrecioFila({ tipo: 'NORMAL', precioVentaCentavos: 115050, precioKgCentavos: null })).toBe('$1.150,50')
    expect(textoPrecioFila({ tipo: 'PESABLE', precioVentaCentavos: null, precioKgCentavos: 960000 })).toBe('$9.600 / kg')
    expect(textoPrecioFila({ tipo: 'PRECIO_LIBRE', precioVentaCentavos: null, precioKgCentavos: null })).toBe('—')
  })
  it('textos con los días de la configuración', () => {
    expect(textoSobreTabla(30, 41, 12)).toEqual({ titulo: '41 productos llevan más de 30 días con el mismo precio.', resto: 'En 12 subió el costo desde entonces.' })
    expect(textoSobreTabla(30, 1, null)).toEqual({ titulo: '1 producto lleva más de 30 días con el mismo precio.', resto: '' })
    expect(textoVacioPrecios(30)).toBe('Ningún precio lleva más de 30 días sin cambiar.')
    expect(textoVacioPrecios(1)).toBe('Ningún precio lleva más de 1 día sin cambiar.')
    expect(TEXTO_ERROR_PRECIOS).toBe('No se pudieron cargar los precios.')
  })
  it('hayMas: quedan sin traer mientras lo cargado no llega al total', () => {
    expect(hayMas(100, 140)).toBe(true)
    expect(hayMas(140, 140)).toBe(false)
    expect(hayMas(0, 0)).toBe(false)
  })
})
