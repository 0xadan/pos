// Datos de prueba de las láminas P-Cartel-categoria-* (T-NUE-159): «Lácteos 10 % menos, martes y jueves, hasta el 31/01/2027».
import type { Partes } from '../cartelesApi'

export const PARTES_CATEGORIA = {
  oferta_id: 12,
  version: '0123456789abcdef',
  tipo: 'CATEGORIA',
  estado: 'ACTIVA',
  vigente_ahora: true,
  titulo: 'Lácteos 10 % menos',
  banda: 'OFERTA',
  comercio: 'El Molino',
  productos: [],
  categoria: { id: 7, nombre: 'Lácteos' },
  precio_centavos: null,
  antes_centavos: null,
  ahorro_centavos: null,
  porcentaje: null,
  cada_una_centavos: null,
  condicion: null,
  descuento_centavos: null,
  descuento_pb: 1000,
  precio_unidad: null,
  vigencia: { desde: '2026-12-01T03:00:00Z', hasta: '2027-02-01T03:00:00Z', dias: 62, dias_semana: [2, 4], solo_hoy: false, texto: 'Del 01/12/2026 al 31/01/2027' },
  modelos: { vertical: ['categoria'], horizontal: [], tira: [], a4: ['categoria'] },
} as unknown as Partes
