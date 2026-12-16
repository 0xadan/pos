// Qué ícono lleva el botón de un producto del panel (T-DIS-07 D4): genérico conocido >
// pesable por rubro > rubro > tipo > «etiqueta». Sin fotos hasta T-PC5-04.
import type { ProductoPanel } from './panel'
import { claveRubro, normalizarNombre } from './rubros'

export type NombreIcono = 'fiambre' | 'pan' | 'facturas' | 'verdura' | 'huevos' | 'oferta' | 'almacen' | 'bebida' | 'lacteo' | 'perfumeria' | 'balanza' | 'etiqueta'

const GENERICOS: Record<string, NombreIcono> = {
  fiambres: 'fiambre',
  pan: 'pan',
  facturas: 'facturas',
  verduleria: 'verdura',
  huevos: 'huevos',
  oferta: 'oferta',
}

const POR_RUBRO: Partial<Record<ReturnType<typeof claveRubro>, NombreIcono>> = {
  fiambreria: 'fiambre',
  panaderia: 'pan',
  verduleria: 'verdura',
  almacen: 'almacen',
  bebidas: 'bebida',
  lacteos: 'lacteo',
  perfumeria: 'perfumeria',
}

export function iconoDe(p: Pick<ProductoPanel, 'nombre' | 'tipo' | 'codigoGenerico' | 'rubroNombre'>): NombreIcono {
  if (p.tipo === 'PRECIO_LIBRE' && p.codigoGenerico !== null) {
    const g = GENERICOS[normalizarNombre(p.nombre)]
    if (g !== undefined) return g
  }
  const porRubro = POR_RUBRO[claveRubro(p.rubroNombre)]
  if (p.tipo === 'PESABLE') return porRubro === 'fiambre' || porRubro === 'verdura' ? porRubro : 'balanza'
  return porRubro ?? 'etiqueta'
}
