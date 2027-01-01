// Datos de prueba de las láminas del descuento por monto (T-NUE-160): «5 % llevando $30.000 o más» y el ticket de
// $31.350 que paga $30.202,50. Importes en centavos, cantidades en milésimas.
import type { Partes } from '../cartelesApi'
import type { VentaJSON } from '../ticket'
import fixture from './oferta.json'

const afuera = (
  producto_id: number,
  nombre: string,
  situacion: string,
  motivo: string | null,
  extra: Record<string, unknown> = {},
) => ({
  producto_id,
  nombre,
  por_kilo: false,
  precio_centavos: 140_000,
  precio_oferta_centavos: 133_000,
  costo_centavos: 129_000 as number | null,
  margen_centavos: 4_000 as number | null,
  margen_pb: 310 as number | null,
  con_comision_centavos: null,
  costo_estimado: false,
  situacion,
  motivo,
  salio_en: null as string | null,
  subio_costo: false,
  ...extra,
})

export const AZUCAR = afuera(21, 'Azúcar Ledesma 1 kg', 'NO_CUMPLE', 'NO_LLEGA_AL_MARGEN', { salio_en: '2026-12-19T15:00:00.000Z', subio_costo: true })
export const PAPA = afuera(22, 'Papa negra', 'NO_CUMPLE', 'SIN_COSTO', { por_kilo: true, costo_estimado: true })
export const HIELO = afuera(23, 'Bolsa de hielo', 'NO_CUMPLE', 'PRECIO_LIBRE', {
  precio_centavos: 0,
  precio_oferta_centavos: 0,
  costo_centavos: null,
  margen_centavos: null,
  margen_pb: null,
})
export const ALFAJOR = afuera(24, 'Alfajor Guaymallén triple', 'NUEVO', null)
export const FIDEOS = afuera(25, 'Fideos Matarazzo 500 g', 'VUELVE_A_CUMPLIR', null, { salio_en: '2026-12-22T15:00:00.000Z' })

export const PARTICIPANTES_MONTO_WIRE = {
  total: 1312,
  participan: 1248,
  para_sumar: 0,
  por_motivo: { NO_LLEGA_AL_MARGEN: 41, SIN_COSTO: 19, PRECIO_LIBRE: 4 } as Record<string, number>,
  ultima_salida_id: 0,
  comision: { pb: 630, medio: 'TARJETA' as string | null, cuotas_pb: 0 },
  menos_dejan: [],
  mas_deja: null,
  afuera: [AZUCAR, PAPA, HIELO],
}

const linea = (descripcion: string, cantidad: number, importe: number, descuento: number, motivo: string | null, gana: number, pesable = false) => ({
  descripcion,
  cantidad_milesimas: cantidad,
  pesable,
  importe_centavos: importe,
  descuento_centavos: descuento,
  motivo,
  gana_centavos: gana,
})

export const EJEMPLO_WIRE = {
  lineas: [
    linea('Coca-Cola 2,25 L', 2000, 700_000, 0, 'YA_TIENE_OFERTA', 99_840),
    linea('Yerba Playadito 1 kg', 1000, 465_000, 23_250, null, 101_750),
    linea('Jamón cocido Paladini', 300, 447_000, 22_350, null, 112_650, true),
    linea('Azúcar Ledesma 1 kg', 1000, 140_000, 0, 'NO_LLEGA_AL_MARGEN', 11_000),
  ],
  total_centavos: 3_135_000,
  base_centavos: 2_295_000,
  descuento_centavos: 114_750,
  paga_centavos: 3_020_250,
  gana_centavos: 648_340,
  gana_pb: 2733,
  sin_descuento_gana_centavos: 763_090,
  con_comision_gana_centavos: 458_064,
}

export const TITULO_MONTO = '5 % llevando $30.000 o más'

export const OFERTA_MONTO_WIRE = {
  ...fixture.oferta,
  titulo: TITULO_MONTO,
  tipo: 'MONTO',
  precio_centavos: null,
  cantidad_minima: null,
  descuento_centavos: null,
  descuento_pb: 500,
  monto_minimo_centavos: 3_000_000,
  margen_minimo_pb: 1000,
  items: [],
  participantes: PARTICIPANTES_MONTO_WIRE,
  ejemplo: EJEMPLO_WIRE,
}

export const PARTES_MONTO = {
  oferta_id: 30,
  version: '0123456789abcdef',
  tipo: 'MONTO',
  estado: 'ACTIVA',
  vigente_ahora: true,
  titulo: TITULO_MONTO,
  banda: 'OFERTA',
  comercio: 'El Molino',
  productos: [],
  precio_centavos: null,
  antes_centavos: null,
  ahorro_centavos: null,
  porcentaje: null,
  cada_una_centavos: null,
  condicion: 'en productos participantes',
  descuento_centavos: null,
  descuento_pb: 500,
  monto_minimo_centavos: 3_000_000,
  precio_unidad: null,
  vigencia: { desde: '2026-12-15T03:00:00Z', hasta: '2027-01-11T03:00:00Z', dias: 27, dias_semana: [], solo_hoy: false, texto: 'Del 15/12/2026 al 10/01/2027' },
  modelos: { vertical: ['monto'], horizontal: [], tira: [], a4: ['monto'] },
} as unknown as Partes

type ItemWire = VentaJSON['items'][number]

const renglon = (id: number, descripcion: string, cantidad: number, unitario: number, importe: number, extra: Record<string, unknown> = {}): ItemWire =>
  ({
    id,
    producto_id: id,
    tipo: 'PRODUCTO',
    descripcion,
    cantidad_milesimas: cantidad,
    unidades_por_pack: 1,
    precio_unitario_centavos: unitario,
    importe_centavos: importe,
    ...extra,
  }) as unknown as ItemWire

const ajuste = (id: number, sobre: number, importe: number): ItemWire =>
  renglon(id, 'Oferta: 5 % llevando $30.000 o más', 1000, importe, importe, {
    producto_id: null,
    tipo: 'AJUSTE',
    item_ajustado_id: sobre,
    oferta_id: 30,
    oferta_tipo: 'MONTO',
  })

const PESABLE = { tipo: 'PESABLE' }

/** El ticket de la lámina: $31.350, 5 % sobre $22.950 (−$1.147,50), paga $30.202,50. */
export const ITEMS_LAMINA: ItemWire[] = [
  renglon(1, 'Coca-Cola 2,25 L', 2000, 350_000, 700_000, { oferta_id: 9, oferta_tipo: 'PRECIO' }),
  renglon(2, 'Yerba Playadito 1 kg', 1000, 465_000, 465_000),
  ajuste(102, 2, -23_250),
  renglon(3, 'Jamón cocido Paladini', 300, 1_490_000, 447_000, PESABLE),
  ajuste(103, 3, -22_350),
  renglon(4, 'Pan lactal Fargo blanco', 1000, 320_000, 320_000),
  ajuste(104, 4, -16_000),
  renglon(5, 'Tomate redondo', 725, 240_000, 174_000, PESABLE),
  ajuste(105, 5, -8_700),
  renglon(6, 'Leche La Serenísima 1 L', 3000, 185_000, 555_000),
  ajuste(106, 6, -27_750),
  renglon(7, 'Banana', 450, 220_000, 99_000, PESABLE),
  ajuste(107, 7, -4_950),
  renglon(8, 'Azúcar Ledesma 1 kg', 1000, 140_000, 140_000),
  renglon(9, 'Galletitas Criollitas 3 u.', 1000, 235_000, 235_000),
  ajuste(109, 9, -11_750),
]

export const DESCUENTO_MONTO_WIRE = {
  oferta_id: 30,
  descuento_pb: 500,
  monto_minimo_centavos: 3_000_000,
  base_centavos: 2_295_000,
  importe_centavos: -114_750,
}

export const PAUSA_WIRE = { item_id: 200, descripcion: 'Descuento', importe_centavos: -50_000 }

export function ventaMontoWire(extra: Record<string, unknown> = {}): VentaJSON {
  return {
    id: 500,
    numero_ticket: 1291,
    turno_id: 1,
    estado: 'EnCurso',
    fecha_hora: '2027-01-01T15:00:00Z',
    total_bruto_centavos: 3_135_000,
    ajustes_centavos: -114_750,
    total_final_centavos: 3_020_250,
    unidades: 12,
    ultimo_item_id: 9,
    items: ITEMS_LAMINA,
    descuento_monto: DESCUENTO_MONTO_WIRE,
    descuentos_en_pausa: [],
    ...extra,
  } as unknown as VentaJSON
}
