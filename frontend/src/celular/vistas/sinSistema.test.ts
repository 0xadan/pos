// T-AND2-04, RF-95 RN-28, CP-111 CP-120 CP-122 CP-123 (láminas 04h): lo que dicen las pantallas de vender sin sistema.
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { SinSistema } from '../stores/sinSistema.svelte'
import type { VentaGuardada } from '../lib/ventaSinSistema'
import InicioSimple from './InicioSimple.svelte'
import Mas from './Mas.svelte'
import NoVinculado from './NoVinculado.svelte'
import PasarCaja from './PasarCaja.svelte'
import Pantalla from './SinSistema.svelte'

const nada = () => {}
const guardada = (clave: string, medio: string, total: number, o: object = {}): VentaGuardada =>
  ({
    clave,
    lote: { clave, hora: '2026-12-30T12:40:00.000Z', usuario_id: 3, sin_comprobar: true, renglones: [], total_centavos: total, medio, recibido_centavos: null, marca: null, cuotas: null },
    vendedor: 'Raúl',
    cuenta: 'Mercado Pago · Local',
    cliente: null,
    por_error: false,
    mandada: false,
    ...o,
  }) as unknown as VentaGuardada
const item = { id: 0, itemAjustadoId: null, tipo: 'PRODUCTO', descripcion: 'Yerba', cantidadMilesimas: 1000, unidadesPorPack: 1, precioUnitarioCentavos: 485_000, importeCentavos: 485_000 }
const resumen = { cantidad: 0, totalCentavos: 0, desde: null, hasta: null, medios: [] }
const store = (o: object = {}): SinSistema =>
  ({
    guardadas: [],
    porError: [],
    resumen,
    ticket: null,
    hecha: null,
    vendedor: { id: 3, nombre: 'Raúl', sinComprobar: true },
    vendedores: [{ id: 3, nombre: 'Raúl', rol: 'CAJERO' }],
    revision: null,
    elegidos: new Map(),
    resultado: null,
    cajaCerrada: false,
    seCorto: false,
    errorPasar: null,
    error: null,
    ocupado: false,
    conReceptor: new Set(),
    preciosDe: null,
    noAplican: [],
    ...o,
  }) as unknown as SinSistema
const pantalla = (o: object, partes: string[] = [], franja: 'conectado' | 'sin_red' = 'sin_red', hayCopia = true) =>
  render(Pantalla, { props: { venta: store(o), partes, rol: 'CAJERO', franja, hayCopia, elegirVendedor: nada, salir: nada, avisar: nada } as never }).body
const pasar = (o: object) => render(PasarCaja, { props: { venta: store(o), rol: 'CAJERO', franja: 'conectado', salir: nada } }).body

describe('vender', () => {
  it('sin nadie elegido pregunta quién vende', () => {
    const h = pantalla({ vendedor: null })
    for (const t of ['¿Quién vende?', 'Se elige sin PIN', 'Raúl', 'Cajero']) expect(h).toContain(t)
  })
  it('dice quién vende y que no puso el PIN', () => {
    const h = pantalla({ ticket: { items: [item], totalFinalCentavos: 485_000 } })
    for (const t of ['Vende Raúl', 'Sin PIN', 'Yerba', '$4.850,00', 'Total · 1 producto', 'Cancelar la venta']) expect(h).toContain(t)
    expect(h).not.toContain('Volvió la conexión')
    expect(pantalla({ vendedor: { id: 2, nombre: 'Marta', sinComprobar: false } })).not.toContain('Sin PIN')
  })
  it('con la conexión de vuelta pide terminar la venta', () => {
    expect(pantalla({ ticket: { items: [item], totalFinalCentavos: 485_000 } }, [], 'conectado')).toContain('se guarda en el celular y después la pasás a la caja')
  })
  it('sin copia no se vende', () => {
    expect(pantalla({}, [], 'sin_red', false)).toContain('Para vender hace falta conexión con el local')
  })
  it('una venta guardada muestra el vuelto y no ofrece imprimir', () => {
    const h = pantalla({ hecha: guardada('a', 'EFECTIVO', 1_567_650, { lote: { ...guardada('a', 'EFECTIVO', 1_567_650).lote, recibido_centavos: 2_000_000 } }) })
    for (const t of ['Venta guardada', '$20.000,00', '$4.323,50', 'Otra venta']) expect(h).toContain(t)
    expect(h).not.toContain('Imprimir')
  })
})

// RF-95 RN-31 T-NUE-158 (04v, tanda 22).
describe('ofertas que sin sistema no se aplican', () => {
  const ROTULO = 'Sin sistema no se aplican estas ofertas'
  const oferta = (id: number, titulo: string, hasta: string, dias: number[] = []) => ({ id, titulo, vigencia_desde: '2026-12-15T03:00:00.000Z', vigencia_hasta: hasta, dias_semana: dias })
  const noAplican = [
    oferta(1, 'Leche La Serenísima 1 L: llevá más, pagá menos', '2027-01-06T02:59:59.999Z'),
    oferta(2, 'Yogur Ser 190 g: llevá más, pagá menos', '2027-02-01T02:59:59.999Z', [2, 4]),
  ]
  it('con ticket y con el ticket vacío: rótulo, título y hasta cuándo', () => {
    for (const ticket of [null, { items: [item], totalFinalCentavos: 485_000 }]) {
      const h = pantalla({ ticket, noAplican })
      for (const t of [ROTULO, 'data-testid="no-aplican"', 'Leche La Serenísima 1 L: llevá más, pagá menos', 'Hasta el 05/01', 'Martes y jueves · hasta el 31/01']) expect(h).toContain(t)
      expect(h.split('data-testid="no-aplican-oferta"')).toHaveLength(3)
    }
  })
  it('sin ninguna, nada', () => {
    expect(pantalla({})).not.toContain(ROTULO)
  })
})

describe('ventas guardadas', () => {
  it('la cargada por error se ve tachada y no cuenta', () => {
    const l = [guardada('a', 'EFECTIVO', 1_000), guardada('b', 'QR', 2_000, { por_error: true })]
    const h = pantalla({ guardadas: l, resumen: { ...resumen, cantidad: 1, totalCentavos: 1_000 } }, ['guardadas'])
    for (const t of ['1 venta', 'Por error', 'tildado', '$20,00']) expect(h).toContain(t)
  })
  it('el detalle dice sin PIN; una por error ya no se marca', () => {
    const h = pantalla({ guardadas: [guardada('a', 'TRANSFERENCIA', 1_000)] }, ['guardadas', 'a'])
    for (const t of ['Raúl · sin PIN', 'Mercado Pago · Local', 'Marcar como cargada por error']) expect(h).toContain(t)
    expect(pantalla({ guardadas: [guardada('a', 'QR', 1_000, { por_error: true })] }, ['guardadas', 'a'])).not.toContain('Marcar como')
  })
})

describe('pasar a la caja', () => {
  const ventas = [guardada('a', 'EFECTIVO', 1_000), guardada('b', 'QR', 2_000)]
  const base = { guardadas: ventas, resumen: { cantidad: 2, totalCentavos: 3_000, desde: ventas[0].lote.hora, hasta: ventas[0].lote.hora, medios: [{ medio: 'QR', cantidad: 1, totalCentavos: 2_000 }] } }
  const lista = (estados: string[]) => ({
    pidePin: true,
    ventas: new Map(ventas.map((v, i) => [v.clave, { clave: v.clave, estado: estados[i], supera_limite: false, espera_cobro: false, precios: [], cobros: [] }])),
  })
  it('el botón cuenta solo las que entran', () => {
    expect(pasar({ ...base, revision: lista(['lista', 'lista']) })).toContain('Pasar 2 ventas')
    expect(pasar({ ...base, revision: lista(['lista', 'ya_pasada']) })).toContain('Pasar 1 venta')
  })
  it('si se cortó, se pasa de nuevo sin repetir; con la caja cerrada, siguen guardadas', () => {
    const h = pasar({ ...base, seCorto: true })
    for (const t of ['Se cortó mientras pasaban', 'lo que ya entró no se repite', 'Pasar de nuevo']) expect(h).toContain(t)
    const c = pasar({ ...base, cajaCerrada: true })
    expect(c).toContain('Las 2 ventas siguen guardadas.')
    expect(c).not.toContain('Pasar 2')
  })
  it('el final dice qué entró, qué espera, qué quedó y el Point', () => {
    const t = guardada('c', 'TARJETA', 5_000)
    const h = pasar({ resultado: { entraron: [t, ventas[1]], yaEstaban: [], esperan: [ventas[1]], quedaron: [{ venta: ventas[0], motivo: 'Otros datos.' }] } })
    for (const x of ['Entraron 2 ventas', '$70,00', 'Espera su cobro en Facturas', 'Quedó en el celular', 'Otros datos.', 'Vinculá de nuevo el Point']) expect(h).toContain(x)
    expect(pasar({ resultado: { entraron: [ventas[0]], yaEstaban: [], esperan: [], quedaron: [] } })).not.toContain('Point')
  })
})

describe('casos de la tanda 9 (láminas 04i)', () => {
  const v = guardada('a', 'TRANSFERENCIA', 1_000)
  const base = { guardadas: [v], resumen: { cantidad: 1, totalCentavos: 1_000, desde: v.lote.hora, hasta: v.lote.hora, medios: [] } }
  const revisada = (o: object) => ({
    pidePin: true,
    ventas: new Map([['a', { clave: 'a', estado: 'lista', supera_limite: false, espera_cobro: false, precios: [], cobros: [], cobro_seguro_id: null, falta_receptor: false, rubro_no_habilitado: false, ...o }]]),
  })
  it('RN-09: falta el documento y esa venta no entra', () => {
    const h = pasar({ ...base, revision: revisada({ falta_receptor: true }) })
    for (const t of ['Falta identificar al cliente', 'Tocá para cargarlo']) expect(h).toContain(t)
    expect(h).not.toContain('Pasar 1 venta')
  })
  it('solo cargadas por error: se ven tachadas y se informan', () => {
    const mal = guardada('b', 'QR', 329_000, { por_error: true })
    const h = pasar({ guardadas: [mal], porError: [mal], revision: { pidePin: true, ventas: new Map() } })
    for (const t of ['1 cargada por error', '$3.290,00', 'Por error', 'Informar a la caja']) expect(h).toContain(t)
    expect(h).not.toContain('No hay ventas para pasar')
  })
  it('el final de solo por error no dice que entraron ventas', () => {
    const h = pasar({ resultado: { entraron: [], yaEstaban: [], esperan: [], quedaron: [], anuladas: 2 } })
    expect(h).toContain('2 cargadas por error')
    expect(h).not.toContain('Entraron')
  })
  it('CP-109: en la venta empezada con un cobro en duda se avisa', () => {
    const t = { ticket: { items: [item], totalFinalCentavos: 485_000 } }
    expect(pantalla(t)).not.toContain('No la cargues de nuevo')
    expect(render(Pantalla, { props: { venta: store(t), partes: [], rol: 'CAJERO', franja: 'sin_red', hayCopia: true, hayPendiente: true } as never }).body).toContain('No la cargues de nuevo.')
  })
  const inicio = (o: object) =>
    render(InicioSimple, { props: { operador: { usuarioId: 1, nombre: 'Marta', rol: 'CAJERO' }, franja: 'sin_red', cambiar: nada, avisar: nada, vendeSinRed: true, ...o } as never }).body
  it('CP-109: Inicio simple con un cobro en duda no ofrece vender', () => {
    const h = inicio({ hayPendiente: true })
    for (const t of ['No sabemos si una venta quedó hecha', 'No la cargues de nuevo.']) expect(h).toContain(t)
    expect(h).not.toContain('Se guarda en el celular')
  })
  it('la venta a medias se puede volver a abrir', () => {
    const h = inicio({ franja: 'conectado', volverAlTicket: nada })
    for (const t of ['Tenés una venta sin sistema a medias', 'Volver']) expect(h).toContain(t)
    expect(inicio({ franja: 'conectado' })).not.toContain('a medias')
  })
  it('solo por error: Inicio ofrece informarlas', () => {
    expect(inicio({ franja: 'conectado', sinPasar: { cantidad: 0, totalCentavos: 0, porError: 1 } })).toContain('Informar 1 cargada por error')
  })
})

describe('entradas y avisos', () => {
  const simple = (rol: string, franja: string) =>
    render(InicioSimple, { props: { operador: { usuarioId: 1, nombre: 'Marta', rol }, franja, cambiar: nada, avisar: nada, sinPasar: { cantidad: 3, totalCentavos: 2_130_000 }, vendeSinRed: true } as never }).body
  it('inicio simple: vender sin conexión, pasar con conexión, y nada para el Encargado', () => {
    expect(simple('CAJERO', 'sin_red')).toContain('Se guarda en el celular')
    expect(simple('CAJERO', 'sin_red')).not.toContain('Pasar 3 ventas')
    expect(simple('CAJERO', 'conectado')).toContain('Pasar 3 ventas a la caja')
    expect(simple('CAJERO', 'conectado')).not.toContain('Se guarda en el celular')
    for (const f of ['sin_red', 'conectado']) for (const t of ['Vender', 'Pasar 3']) expect(simple('ENCARGADO', f)).not.toContain(t)
  })
  it('«Más» ofrece verlas siempre y pasarlas con conexión', () => {
    const mas = (puedePasar: boolean) =>
      render(Mas, {
        props: { operador: { usuarioId: 1, nombre: 'Marta', rol: 'CAJERO' }, nombre: 'C', vinculado: null, instalada: true, cambiar: nada, instalar: nada, guardadas: { ...resumen, cantidad: 3, totalCentavos: 2_130_000 }, puedePasar } as never,
      }).body
    expect(mas(true)).toContain('Tenés 3 ventas para pasar a la caja')
    expect(mas(false)).not.toContain('para pasar a la caja')
    expect(mas(false)).toContain('3 por $21.300,00')
  })
  it('dado de baja: dice cuántas quedaron (CP-122)', () => {
    expect(render(NoVinculado, { props: { vincular: nada, ventas: 2 } }).body).toContain('Hay 2 ventas guardadas sin pasar')
    expect(render(NoVinculado, { props: { vincular: nada } }).body).not.toContain('guardada')
  })
})
