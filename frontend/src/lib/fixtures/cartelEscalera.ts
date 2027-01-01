// Datos de prueba de la lámina P-Cartel-escalera-80mm (T-NUE-158, CP-133): $1.850 normal; 2 o más $1.750, 3 o más $1.650, 6 o más $1.490.
import type { Partes } from '../cartelesApi'

export const ESCALONES = [
  { cantidad_desde: 2, precio_centavos: 175_000 },
  { cantidad_desde: 3, precio_centavos: 165_000 },
  { cantidad_desde: 6, precio_centavos: 149_000 },
]

export const PARTES_ESCALERA: Partes = {
  oferta_id: 7,
  version: 'fedcba9876543210',
  tipo: 'ESCALERA',
  estado: 'ACTIVA',
  vigente_ahora: true,
  titulo: 'Leche La Serenísima 1 L: llevá más, pagá menos',
  banda: 'OFERTA',
  comercio: 'El Molino',
  productos: [
    { producto_id: 1, nombre: 'Leche La Serenísima 1 L', cantidad_milesimas: 1000, pesable: false, presentacion: null, codigo_barras: null, precio_normal_centavos: 185_000, importe_centavos: 185_000 },
  ],
  escalones: ESCALONES,
  precio_centavos: null,
  antes_centavos: 185_000,
  ahorro_centavos: null,
  porcentaje: null,
  cada_una_centavos: null,
  condicion: null,
  descuento_centavos: null,
  descuento_pb: null,
  precio_unidad: null,
  vigencia: { desde: '2026-12-15T03:00:00Z', hasta: '2027-01-06T03:00:00Z', dias: 22, dias_semana: [], solo_hoy: false, texto: 'Del 15/12/2026 al 05/01/2027' },
  modelos: { vertical: ['escalera'], horizontal: [], tira: [], a4: [] },
}
