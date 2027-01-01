// Datos de las láminas P-Sorteo* (T-NUE-161): «Canasta de Reyes», compras del 26/12/2026 al 05/01/2027, sorteo el
// 06/01, plazo de 7 días, un número cada $10.000 y tope 5. Es el contrato JSON que esta tanda propone para 02-plan.md
// («Contrato de la API»): importes en centavos, cantidades en milésimas, días «AAAA-MM-DD», momentos en UTC.
//   GET /api/sorteos            {sorteos: FILA[]}
//   GET /api/sorteos/en-marcha  {sorteo: EN_MARCHA | null, gratis_hoy, gratis_tope}
//   GET /api/sorteos/{id}       FICHA (sin envoltorio)
//   GET /api/sorteos/{id}/cupones?antes_de=  {cupones: CUPON[], total?}   (al Cajero sin total, importes, fiado ni devuelto)
//   POST/PUT … devuelven {sorteo: FICHA} · cupones-gratis {cupon, gratis_hoy} · reimprimir {cupon}
//   situacion: BORRADOR | PROGRAMADO | EN_MARCHA | LISTO_PARA_SORTEAR | SUSPENDIDO | SORTEADO | RETIRADO
//   anteriores[].motivo: NO_RETIRADO | ANULADO

export const NOMBRE = 'Canasta de Reyes'

export const PREMIO_WIRE = [
  { producto_id: 11, nombre: 'Fernet Branca 750 ml', cantidad_milesimas: 1000, costo_centavos: 980_000 },
  { producto_id: 12, nombre: 'Coca-Cola 2,25 L', cantidad_milesimas: 2000, costo_centavos: 300_080 },
  { producto_id: 13, nombre: 'Pan dulce Arcor 500 g', cantidad_milesimas: 1000, costo_centavos: 460_000 },
  { producto_id: 14, nombre: 'Sidra Real 720 ml', cantidad_milesimas: 1000, costo_centavos: 210_000 },
]

export const FICHA_WIRE = {
  id: 7,
  nombre: NOMBRE,
  situacion: 'EN_MARCHA',
  desde: '2026-12-26',
  hasta: '2027-01-05',
  fecha_sorteo: '2027-01-06',
  retira_hasta: '2027-01-13',
  plazo_dias: 7,
  monto_por_numero_centavos: 1_000_000,
  tope: 5,
  enlace: 'https://chat.whatsapp.com/AbCd1234' as string | null,
  premio: PREMIO_WIRE,
  costo_centavos: 2_250_160,
  margen_pb: 2100 as number | null,
  ventas_de_mas_centavos: 10_715_100 as number | null,
  en_juego: 211,
  anulados: 3,
  ventas: 91,
  gratis: 6,
  suspendido_el: null as string | null,
  motivo_suspension: null as string | null,
  resultado: null as Record<string, unknown> | null,
  retiro: null as Record<string, unknown> | null,
  anteriores: [] as Record<string, unknown>[],
  otro_desde: null as string | null,
}

export const RESULTADO_WIRE = {
  id: 31,
  numero: 147,
  numero_ticket: 4655 as number | null,
  venta_en: '2026-12-30T14:20:00Z' as string | null,
  venta_total_centavos: 4_230_000 as number | null,
  elegido_en: '2027-01-06T13:05:00Z',
  usuario: 'Carlos',
  retira_hasta: '2027-01-13',
  anulado_en: null as string | null,
}

export const SORTEADO_WIRE = { ...FICHA_WIRE, situacion: 'SORTEADO', resultado: RESULTADO_WIRE, otro_desde: '2027-01-14' }

export const OTRO_RESULTADO_WIRE = {
  ...RESULTADO_WIRE,
  id: 32,
  numero: 31,
  numero_ticket: 4512,
  venta_en: '2026-12-27T21:02:00Z',
  venta_total_centavos: 2_190_000,
  elegido_en: '2027-01-14T12:12:00Z',
  retira_hasta: '2027-01-21',
}

export const ANTERIOR_WIRE = {
  numero: 147,
  numero_ticket: 4655,
  venta_en: '2026-12-30T14:20:00Z',
  elegido_en: '2027-01-06T13:05:00Z',
  motivo: 'NO_RETIRADO',
}

export const LISTA_WIRE = {
  sorteos: [
    { id: 7, nombre: NOMBRE, situacion: 'EN_MARCHA', desde: '2026-12-26', hasta: '2027-01-05', fecha_sorteo: '2027-01-06', en_juego: 211, premio_centavos: 2_250_160, ganador: null },
    { id: 6, nombre: 'Canasta navideña', situacion: 'RETIRADO', desde: '2026-12-10', hasta: '2026-12-23', fecha_sorteo: '2026-12-24', en_juego: 187, premio_centavos: 1_890_000, ganador: 93 },
    { id: 5, nombre: 'Día de la Madre', situacion: 'SUSPENDIDO', desde: '2026-10-05', hasta: '2026-10-17', fecha_sorteo: '2026-10-18', en_juego: 64, premio_centavos: 1_530_000, ganador: null },
    { id: 8, nombre: 'Vuelta al cole', situacion: 'BORRADOR', desde: null, hasta: null, fecha_sorteo: null, en_juego: 0, premio_centavos: 945_000, ganador: null },
  ],
}

export const EN_MARCHA_WIRE = {
  sorteo: {
    id: 7,
    nombre: NOMBRE,
    situacion: 'EN_MARCHA',
    premio: PREMIO_WIRE.map(({ nombre, cantidad_milesimas }) => ({ nombre, cantidad_milesimas })),
    desde: '2026-12-26',
    hasta: '2027-01-05',
    fecha_sorteo: '2027-01-06',
    retira_hasta: '2027-01-13',
    monto_por_numero_centavos: 1_000_000,
    tope: 5,
    en_juego: 211,
    anulados: 3,
    ventas: 91,
    gratis: 6,
  },
  gratis_hoy: 2,
  gratis_tope: 10,
}

const cupon = (p: Record<string, unknown> & { numeros: number[]; anulados?: number[] }) => {
  const { numeros, anulados = [], ...resto } = p
  return {
    gratis: false,
    total_centavos: null as number | null,
    tope_aplicado: false,
    sin_imprimir: false,
    venta_anulada: false,
    fiado_centavos: 0,
    devuelto_centavos: 0,
    numero_ticket: null as number | null,
    ...resto,
    numeros: numeros.map((numero) => ({ numero, anulado: anulados.includes(numero) })),
  }
}

/** Los renglones de la lámina, del último al primero. */
export const CUPONES_WIRE = [
  cupon({ id: 110, cuando: '2027-01-02T15:14:00Z', numero_ticket: 4871, total_centavos: 3_500_000, numeros: [212, 213, 214] }),
  cupon({ id: 109, cuando: '2027-01-02T14:52:00Z', gratis: true, numeros: [211] }),
  cupon({ id: 108, cuando: '2027-01-02T14:30:00Z', numero_ticket: 4866, total_centavos: 8_000_000, numeros: [206, 207, 208, 209, 210], tope_aplicado: true }),
  cupon({ id: 107, cuando: '2027-01-02T13:47:00Z', numero_ticket: 4861, total_centavos: 1_240_000, numeros: [205], sin_imprimir: true }),
  cupon({ id: 106, cuando: '2027-01-02T13:05:00Z', numero_ticket: 4858, total_centavos: 4_000_000, numeros: [203, 204], fiado_centavos: 1_500_000 }),
  cupon({ id: 105, cuando: '2026-12-31T22:38:00Z', numero_ticket: 4851, total_centavos: 2_500_000, numeros: [200, 201, 202], anulados: [202], devuelto_centavos: 1_000_000 }),
  cupon({ id: 104, cuando: '2026-12-31T21:11:00Z', numero_ticket: 4838, total_centavos: 1_870_000, numeros: [194], anulados: [194], venta_anulada: true, devuelto_centavos: 1_870_000 }),
  cupon({ id: 103, cuando: '2026-12-31T20:55:00Z', numero_ticket: 4833, total_centavos: 3_020_250, numeros: [191, 192, 193] }),
]
