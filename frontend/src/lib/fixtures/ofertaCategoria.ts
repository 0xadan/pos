// Datos de prueba de las láminas P-Oferta-categoria-* (T-NUE-159, CP-134, CP-135): «Lácteos 10 % menos», 18 de 24 productos.
import fixture from './oferta.json'

const base = (producto_id: number, nombre: string, precio: number, oferta: number, costo: number | null, margen: number | null, pb: number | null, conComision: number | null) => ({
  producto_id,
  nombre,
  por_kilo: false,
  precio_centavos: precio,
  precio_oferta_centavos: oferta,
  costo_centavos: costo,
  margen_centavos: margen,
  margen_pb: pb,
  con_comision_centavos: conComision,
})

const afuera = (
  p: ReturnType<typeof base>,
  situacion: string,
  motivo: string | null,
  extra: { salio_en?: string | null; subio_costo?: boolean; costo_estimado?: boolean } = {},
) => ({ ...p, costo_estimado: false, situacion, motivo, salio_en: null as string | null, subio_costo: false, ...extra })

export const MANTECA_LS = base(9, 'Manteca La Serenísima 200 g', 320_000, 288_000, 260_000, 28_000, 1076, 9_856)
export const SERENITO = base(10, 'Postre Serenito 100 g', 90_000, 81_000, 62_000, 19_000, 3064, 13_897)

export const MANTECA_SANCOR = afuera(base(11, 'Manteca Sancor 100 g', 170_000, 153_000, 145_000, 8_000, 551, -1_639), 'NO_CUMPLE', 'NO_CUBRE_COMISION', {
  salio_en: '2026-12-20T15:00:00.000Z',
  subio_costo: true,
})
export const MARTONA = afuera(base(12, 'Leche La Martona 1 L', 150_000, 135_000, 130_000, 5_000, 384, -3_505), 'NO_CUMPLE', 'NO_LLEGA_AL_MARGEN')
export const YOGUR = afuera(base(13, 'Yogur casero La Granja 1 L', 240_000, 216_000, 170_000, 46_000, 2705, 32_392), 'NO_CUMPLE', 'SIN_COSTO', { costo_estimado: true })
export const QUESO = { ...afuera(base(14, 'Queso fresco', 580_000, 522_000, null, null, null, null), 'NO_CUMPLE', 'SIN_COSTO'), por_kilo: true }
export const FLAN = afuera(base(15, 'Flan Ser 2 u.', 130_000, 117_000, 90_000, 27_000, 3000, 19_629), 'NUEVO', null)

export const PARTICIPANTES_WIRE = {
  total: 24,
  participan: 18,
  ultima_salida_id: 345,
  comision: { pb: 630, medio: 'TARJETA' as string | null, cuotas_pb: 1800 },
  menos_dejan: [MANTECA_LS],
  mas_deja: SERENITO,
  afuera: [MANTECA_SANCOR, MARTONA, YOGUR, QUESO, FLAN],
}

export const LACTEOS = { id: 7, nombre: 'Lácteos' }

export const OFERTA_CATEGORIA_WIRE = {
  ...fixture.oferta,
  titulo: 'Lácteos 10 % menos',
  tipo: 'CATEGORIA',
  precio_centavos: null,
  cantidad_minima: null,
  descuento_centavos: null,
  descuento_pb: 1000,
  margen_minimo_pb: 1000,
  items: [],
  categoria: LACTEOS,
  participantes: PARTICIPANTES_WIRE,
}
