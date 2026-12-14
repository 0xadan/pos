// T-DIS-01 Tanda 2. RF-38 CP-11 RN-21 F5 @PC-3 HU-17 «Devolución con nota de crédito».
// Los mensajes y el orden de chequeos son los de confirmarDevolucion() en ModalConsultarVentas.svelte (1c8e6bc),
// fijados por e2e/caracterizacion-devolucion-errores.spec.ts.
//
// CONTRATO de `src/lib/devolucionForm.ts` (función pura, sin runas, sin DOM, sin audio):
//
//   export type FocoDevolucion = 'motivo' | 'pin' | null
//   export interface EntradaDevolucion {
//     itemsDevolvibles: Array<{ itemId: number; descripcion: string; tipo: string; disponibleMilesimas: number }>
//     devolucionTotal: boolean
//     cantidadesTexto: Record<number, string>               // por itemId
//     mostrarReparto: boolean
//     mediosActivos: Array<{ medio: string; disponible: number }>
//     tramosTexto: Record<string, string>                   // por medio, en pesos ('4000', '1.500,50')
//     elecciones: Record<string, EleccionMedio>             // de notaCredito.eleccionDelMedio
//     eleccionNC: Record<string, { comprobanteId: number | null; sin: boolean }>
//     bloqueo: { mensaje: string } | null                   // de notaCredito.bloqueoDeVenta
//     motivo: string
//     pin: string
//   }
//   export type ResultadoDevolucion =
//     | { ok: true; pedido: PedidoDevolucionVenta }          // { motivo, total, items, tramos, pin }
//     | { ok: false; mensaje: string; foco: FocoDevolucion }
//   export function validarDevolucion(e: EntradaDevolucion): ResultadoDevolucion
//
// Reglas:
//  - Orden: bloqueo > cantidades > medios > motivo > PIN. La guarda `detalle/enviando/puedeDevolver` sigue en el
//    componente (sin resultado, sin sonido).
//  - Cantidades (solo sin devolución total): se ignoran los ítems con disponible <= 0; vacío = 0 y se omite;
//    PESABLE admite decimales (parsearCantidadMilesimas). Sin ninguna > 0: «Ingresá al menos…».
//  - Medios (solo sin devolución total y con mostrarReparto): vacío o 0 se omite; sin ninguno: «Indicá cuánto…».
//    Medio en modo 'elegir': exige factura candidata o «Sin nota de crédito» permitido (puedeSinNotaCredito).
//  - Con devolución total o sin reparto: items = [] y tramos = [] (el backend reparte).
//  - Motivo y PIN con trim; motivo vacío o > 500 caracteres (por puntos de código) => foco 'motivo'; PIN vacío => 'pin'.
//  - Los demás errores y el bloqueo devuelven foco null. Importes en centavos int64 (parsearCentavos), sin float.
import { describe, expect, it } from 'vitest'
import { validarDevolucion, type EntradaDevolucion } from './devolucionForm'

const MSG_SIN_CANTIDAD = 'Ingresá al menos una cantidad a devolver o marcá devolución total.'
const MSG_SIN_MONTO = 'Indicá cuánto devolver por cada medio de pago.'
const MSG_MOTIVO = 'Ingresá un motivo de hasta 500 caracteres para registrar la devolución.'
const MSG_PIN = 'Ingresá el PIN del Dueño para registrar la devolución.'

// Venta del e2e: yerba $4.000 y aceite $6.000, cobradas con 2 transferencias (una factura cada una).
const ITEMS = [
  { itemId: 11, descripcion: 'Yerba 1 kg', tipo: 'UNITARIO', disponibleMilesimas: 1000 },
  { itemId: 12, descripcion: 'Aceite 900 ml', tipo: 'UNITARIO', disponibleMilesimas: 1000 },
]
const ELEGIR = {
  medio: 'TRANSFERENCIA',
  modo: 'elegir' as const,
  candidatos: [
    { comprobanteId: 501, pagoId: 71, montoCentavos: 400_000, saldoCentavos: 400_000 },
    { comprobanteId: 502, pagoId: 72, montoCentavos: 600_000, saldoCentavos: 600_000 },
  ],
  puedeSinNotaCredito: false,
  maxSinNotaCreditoCentavos: 0,
}

function entrada(p: Partial<EntradaDevolucion> = {}): EntradaDevolucion {
  return {
    itemsDevolvibles: ITEMS,
    devolucionTotal: false,
    cantidadesTexto: {},
    mostrarReparto: true,
    mediosActivos: [{ medio: 'TRANSFERENCIA', disponible: 1_000_000 }],
    tramosTexto: {},
    elecciones: { TRANSFERENCIA: ELEGIR },
    eleccionNC: {},
    bloqueo: null,
    motivo: 'Producto roto',
    pin: '1234',
    ...p,
  }
}

function falla(e: EntradaDevolucion) {
  const r = validarDevolucion(e)
  expect(r.ok).toBe(false)
  if (r.ok) throw new Error('se esperaba un error')
  return r
}

describe('validarDevolucion: errores con mensaje exacto y foco', () => {
  const conCantidad = { cantidadesTexto: { 11: '1' } }
  const conMonto = { ...conCantidad, tramosTexto: { TRANSFERENCIA: '4000' } }
  const conFactura = { ...conMonto, eleccionNC: { TRANSFERENCIA: { comprobanteId: 501, sin: false } } }

  const tabla: Array<[string, Partial<EntradaDevolucion>, string, 'motivo' | 'pin' | null]> = [
    ['bloqueo por factura en trámite', { bloqueo: { mensaje: 'Esta venta tiene una factura esperando el CAE de ARCA. Probá de nuevo cuando esté autorizada.' } }, 'Esta venta tiene una factura esperando el CAE de ARCA. Probá de nuevo cuando esté autorizada.', null],
    ['sin cantidades', {}, MSG_SIN_CANTIDAD, null],
    ['cantidad mayor a lo disponible', { cantidadesTexto: { 11: '2' } }, 'La cantidad a devolver de "Yerba 1 kg" supera lo disponible.', null],
    ['cantidad no numérica', { cantidadesTexto: { 11: 'abc' } }, 'Cantidad inválida para "Yerba 1 kg".', null],
    ['medio sin monto', conCantidad, MSG_SIN_MONTO, null],
    ['monto de medio inválido', { ...conCantidad, tramosTexto: { TRANSFERENCIA: 'abc' } }, 'Monto inválido para Transferencia.', null],
    ['factura sin elegir', conMonto, 'Elegí la factura de Transferencia que anula la devolución.', null],
    ['sin motivo', { ...conFactura, motivo: '' }, MSG_MOTIVO, 'motivo'],
    ['sin PIN', { ...conFactura, pin: '' }, MSG_PIN, 'pin'],
  ]
  it.each(tabla)('%s', (_n, parcial, mensaje, foco) => {
    const r = falla(entrada(parcial))
    expect(r.mensaje).toBe(mensaje)
    expect(r.foco).toBe(foco)
  })

  it('motivo solo con espacios y PIN solo con espacios cuentan como vacíos', () => {
    expect(falla(entrada({ ...conFactura, motivo: '   ' }))).toMatchObject({ mensaje: MSG_MOTIVO, foco: 'motivo' })
    expect(falla(entrada({ ...conFactura, pin: '  ' }))).toMatchObject({ mensaje: MSG_PIN, foco: 'pin' })
  })

  it('motivo de 501 caracteres se rechaza y el de 500 pasa (cuenta caracteres, no unidades UTF-16)', () => {
    expect(falla(entrada({ ...conFactura, motivo: 'x'.repeat(501) }))).toMatchObject({ mensaje: MSG_MOTIVO, foco: 'motivo' })
    expect(validarDevolucion(entrada({ ...conFactura, motivo: 'x'.repeat(500) })).ok).toBe(true)
    expect(validarDevolucion(entrada({ ...conFactura, motivo: '😀'.repeat(500) })).ok).toBe(true)
    expect(falla(entrada({ ...conFactura, motivo: '😀'.repeat(501) })).foco).toBe('motivo')
  })

  it('cantidad cero o vacía en un ítem se omite; un ítem sin disponible no se valida', () => {
    const r = validarDevolucion(
      entrada({
        itemsDevolvibles: [...ITEMS, { itemId: 13, descripcion: 'Agotado', tipo: 'UNITARIO', disponibleMilesimas: 0 }],
        cantidadesTexto: { 11: '1', 12: '0', 13: 'abc' },
        devolucionTotal: true,
      }),
    )
    expect(r.ok).toBe(true)
    const s = validarDevolucion(
      entrada({
        itemsDevolvibles: [...ITEMS, { itemId: 13, descripcion: 'Agotado', tipo: 'UNITARIO', disponibleMilesimas: 0 }],
        cantidadesTexto: { 11: '1', 12: '', 13: 'abc' },
        tramosTexto: { TRANSFERENCIA: '4000' },
        eleccionNC: { TRANSFERENCIA: { comprobanteId: 501, sin: false } },
      }),
    )
    expect(s).toMatchObject({ ok: true, pedido: { items: [{ itemId: 11, cantidadMilesimas: 1000 }] } })
  })

  it('«Sin nota de crédito» solo vale si el medio lo permite', () => {
    const base = { cantidadesTexto: { 11: '1' }, tramosTexto: { TRANSFERENCIA: '4000' }, eleccionNC: { TRANSFERENCIA: { comprobanteId: null, sin: true } } }
    expect(falla(entrada(base)).mensaje).toBe('Elegí la factura de Transferencia que anula la devolución.')
    const permitido = entrada({ ...base, elecciones: { TRANSFERENCIA: { ...ELEGIR, puedeSinNotaCredito: true } } })
    expect(validarDevolucion(permitido)).toMatchObject({
      ok: true,
      pedido: { tramos: [{ medio: 'TRANSFERENCIA', montoCentavos: 400_000, sinNotaCredito: true }] },
    })
  })

  it('una factura que no es candidata del medio no sirve', () => {
    const e = entrada({
      cantidadesTexto: { 11: '1' },
      tramosTexto: { TRANSFERENCIA: '4000' },
      eleccionNC: { TRANSFERENCIA: { comprobanteId: 999, sin: false } },
    })
    expect(falla(e).mensaje).toBe('Elegí la factura de Transferencia que anula la devolución.')
  })

  it('nombre del medio en el mensaje: Efectivo, QR, Tarjeta, Fiado', () => {
    const medios = [
      { medio: 'EFECTIVO', disponible: 100_000 },
      { medio: 'QR', disponible: 100_000 },
    ]
    const r = falla(entrada({ cantidadesTexto: { 11: '1' }, mediosActivos: medios, elecciones: {}, tramosTexto: { EFECTIVO: 'x' } }))
    expect(r.mensaje).toBe('Monto inválido para Efectivo.')
    const q = falla(entrada({ cantidadesTexto: { 11: '1' }, mediosActivos: medios, elecciones: {}, tramosTexto: { EFECTIVO: '0', QR: '1,' } }))
    expect(q.mensaje).toBe('Monto inválido para QR.')
  })
})

describe('validarDevolucion: orden de chequeos con dos errores', () => {
  it('cantidad inválida gana a motivo y PIN vacíos', () => {
    const r = falla(entrada({ cantidadesTexto: { 11: 'abc' }, motivo: '', pin: '' }))
    expect(r).toMatchObject({ mensaje: 'Cantidad inválida para "Yerba 1 kg".', foco: null })
  })
  it('cantidades vacías con motivo y PIN cargados siguen avisando las cantidades', () => {
    expect(falla(entrada()).mensaje).toBe(MSG_SIN_CANTIDAD)
  })
  it('el primer ítem inválido corta antes de mirar al segundo', () => {
    const r = falla(entrada({ cantidadesTexto: { 11: '9', 12: 'abc' } }))
    expect(r.mensaje).toBe('La cantidad a devolver de "Yerba 1 kg" supera lo disponible.')
  })
  it('medio sin monto gana a motivo vacío', () => {
    const r = falla(entrada({ cantidadesTexto: { 11: '1' }, motivo: '' }))
    expect(r).toMatchObject({ mensaje: MSG_SIN_MONTO, foco: null })
  })
  it('factura sin elegir gana a motivo y PIN vacíos', () => {
    const r = falla(entrada({ cantidadesTexto: { 11: '1' }, tramosTexto: { TRANSFERENCIA: '4000' }, motivo: '', pin: '' }))
    expect(r.mensaje).toBe('Elegí la factura de Transferencia que anula la devolución.')
  })
  it('motivo vacío gana al PIN vacío', () => {
    const r = falla(
      entrada({
        cantidadesTexto: { 11: '1' },
        tramosTexto: { TRANSFERENCIA: '4000' },
        eleccionNC: { TRANSFERENCIA: { comprobanteId: 501, sin: false } },
        motivo: '',
        pin: '',
      }),
    )
    expect(r).toMatchObject({ mensaje: MSG_MOTIVO, foco: 'motivo' })
  })
  it('el bloqueo gana a todo lo demás', () => {
    const r = falla(entrada({ bloqueo: { mensaje: 'Bloqueada.' }, cantidadesTexto: { 11: 'abc' }, motivo: '', pin: '' }))
    expect(r.mensaje).toBe('Bloqueada.')
  })
})

describe('validarDevolucion: pedido completo (RF-38, CP-11)', () => {
  it('devolución parcial con factura elegida: centavos enteros y motivo/PIN sin espacios', () => {
    const r = validarDevolucion(
      entrada({
        cantidadesTexto: { 11: '1' },
        tramosTexto: { TRANSFERENCIA: ' 4000 ' },
        eleccionNC: { TRANSFERENCIA: { comprobanteId: 501, sin: false } },
        motivo: '  Producto roto ',
        pin: ' 1234 ',
      }),
    )
    expect(r).toEqual({
      ok: true,
      pedido: {
        motivo: 'Producto roto',
        total: false,
        items: [{ itemId: 11, cantidadMilesimas: 1000 }],
        tramos: [{ medio: 'TRANSFERENCIA', montoCentavos: 400_000, comprobanteId: 501 }],
        pin: '1234',
      },
    })
  })

  it('pesable con decimales (0,250 kg = 250 milésimas) y monto con coma ($1.500,50 = 150050 centavos)', () => {
    const r = validarDevolucion(
      entrada({
        itemsDevolvibles: [{ itemId: 21, descripcion: 'Jamón cocido', tipo: 'PESABLE', disponibleMilesimas: 500 }],
        cantidadesTexto: { 21: '0,250' },
        mostrarReparto: true,
        mediosActivos: [{ medio: 'EFECTIVO', disponible: 150_050 }],
        elecciones: {},
        tramosTexto: { EFECTIVO: '1500,50' },
      }),
    )
    expect(r).toMatchObject({
      ok: true,
      pedido: { items: [{ itemId: 21, cantidadMilesimas: 250 }], tramos: [{ medio: 'EFECTIVO', montoCentavos: 150_050 }] },
    })
    if (r.ok) {
      for (const t of r.pedido.tramos ?? []) expect(Number.isSafeInteger(t.montoCentavos)).toBe(true)
    }
  })

  it('mixto: Efectivo y Transferencia, el monto 0 de un medio se omite', () => {
    const r = validarDevolucion(
      entrada({
        cantidadesTexto: { 11: '1', 12: '1' },
        mediosActivos: [
          { medio: 'EFECTIVO', disponible: 400_000 },
          { medio: 'TRANSFERENCIA', disponible: 600_000 },
        ],
        elecciones: { EFECTIVO: { ...ELEGIR, medio: 'EFECTIVO', modo: 'ninguna', candidatos: [] }, TRANSFERENCIA: { ...ELEGIR, modo: 'automatica' } },
        tramosTexto: { EFECTIVO: '0', TRANSFERENCIA: '6000' },
      }),
    )
    expect(r).toMatchObject({ ok: true, pedido: { tramos: [{ medio: 'TRANSFERENCIA', montoCentavos: 600_000 }] } })
  })

  it('devolución total: sin ítems ni tramos, no mira cantidades ni medios', () => {
    const r = validarDevolucion(entrada({ devolucionTotal: true, cantidadesTexto: { 11: 'abc' }, tramosTexto: { TRANSFERENCIA: 'abc' } }))
    expect(r).toEqual({ ok: true, pedido: { motivo: 'Producto roto', total: true, items: [], tramos: [], pin: '1234' } })
  })

  it('devolución total igual pide motivo y PIN', () => {
    expect(falla(entrada({ devolucionTotal: true, motivo: '' })).foco).toBe('motivo')
    expect(falla(entrada({ devolucionTotal: true, pin: '' })).foco).toBe('pin')
  })

  it('sin reparto (un solo medio sin elección): tramos vacíos y el backend reparte', () => {
    const r = validarDevolucion(entrada({ cantidadesTexto: { 12: '1' }, mostrarReparto: false, tramosTexto: { TRANSFERENCIA: 'abc' } }))
    expect(r).toMatchObject({ ok: true, pedido: { total: false, items: [{ itemId: 12, cantidadMilesimas: 1000 }], tramos: [] } })
  })
})

// T-DIS-04 (carril D, lienzo Devolución): cantidades de − / + en milésimas y PIN en la ventanita.
describe('validarDevolucion con − / + y sin PIN (ventanita)', () => {
  it('sin nada elegido avisa con el texto de la ventana nueva', () => {
    const r = falla(entrada({ cantidades: { 11: 0, 12: 0 }, pin: undefined }))
    expect(r.mensaje).toBe('Elegí con + qué productos vuelven.')
  })
  it('las cantidades en milésimas mandan sobre el texto; sin PIN no se valida y va vacío', () => {
    const r = validarDevolucion(
      entrada({ cantidades: { 11: 1000, 12: 0 }, cantidadesTexto: { 11: 'x' }, pin: undefined, mostrarReparto: false, elecciones: {} }),
    )
    expect(r).toEqual({ ok: true, pedido: { motivo: 'Producto roto', total: false, items: [{ itemId: 11, cantidadMilesimas: 1000 }], tramos: [], pin: '' } })
  })
  it('sin PIN igual exige el motivo', () => {
    expect(falla(entrada({ cantidades: { 11: 1000 }, pin: undefined, mostrarReparto: false, motivo: ' ' })).foco).toBe('motivo')
  })
})
