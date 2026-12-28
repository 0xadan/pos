// RF-53, CP-85 (T-NUE-131, lámina 0127-2): «Ver la venta» en el aviso de cuotas distintas. HTML de svelte/server; el clic va en e2e.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { CobroIntegradoCC } from '../../lib/cobroIntegradoCC'
import CajaAvisos from './CajaAvisos.svelte'

const nada = () => {}
function html(ventaAbiertaId: number | null): string {
  return render(CajaAvisos, {
    props: {
      modalAbierto: false, codigoInexistente: null, avisosImpresora: { ticket: null, cajon: null, caja: null },
      qrPagados: [], qrSinVenta: [], qrNoCobrado: null, resumenTope: null, turnoId: 1, mensajeReimpresion: null, avisoCaja: null,
      avisosCuotas: [{ intentoId: 8, ventaId: 12, mensaje: 'Ticket 12: se eligieron 3 cuotas y se pagó en 1.', detalle: 'Se cobró un recargo de $600.' }],
      ventaAbiertaId,
      onCrearProducto: nada, onDescartarCodigo: nada, onCerrarImpresora: nada, onEntendidoQR: nada, onCerrarNoCobrado: nada, onCerrarAvisoCaja: nada,
    },
  }).body
}

describe('CajaAvisos: cuotas distintas', () => {
  it('ofrece «Ver la venta» si esa venta ya no es el ticket en pantalla', () => {
    for (const abierta of [null, 13]) expect(html(abierta)).toContain('aviso-cuotas-ver')
  })
  it('mientras falta cobrar una parte, el aviso se ve sin el botón', () => {
    const h = html(12)
    expect(h).toContain('Ticket 12: se eligieron 3 cuotas y se pagó en 1.')
    expect(h).toContain('Cerrar aviso')
    expect(h).not.toContain('aviso-cuotas-ver')
  })
})

// CP-91, RN-03 (T-NUE-124, lámina 0131-6): el pago tardío de una deuda queda fijo, con sus dos botones y sin ✕.
describe('CajaAvisos: pago QR de una cuenta', () => {
  const COBRO: CobroIntegradoCC = {
    id: 7, clienteId: 3, clienteNombre: 'Marta Giménez', saldoCentavos: 1_840_000, medio: 'QR', estado: 'Aprobado', cuentaCobroId: 2, montoCentavos: 1_000_000,
    imprimir: false, venceEn: '', mensaje: 'Entró un pago QR de $10.000 de Marta Giménez sin anotar.', sinConexion: false, limitado: false, reintentoEn: null,
    revisarPago: false, pasadoManual: true, tardio: 'PENDIENTE', montoPagadoCentavos: 1_000_000, anotadosA: [], resultado: null,
  }
  const conAviso = (c: CobroIntegradoCC, avisoCaja: string | null = null) =>
    render(CajaAvisos, {
      props: {
        modalAbierto: false, codigoInexistente: null, avisosImpresora: { ticket: null, cajon: null, caja: null }, qrPagados: [], qrSinVenta: [], qrNoCobrado: null,
        resumenTope: null, turnoId: 1, mensajeReimpresion: { texto: 'Ticket reimpreso.', error: false }, avisoCaja, avisosCuentaQR: [c],
        onCrearProducto: nada, onDescartarCodigo: nada, onCerrarImpresora: nada, onEntendidoQR: nada, onCerrarNoCobrado: nada, onCerrarAvisoCaja: nada,
      },
    }).body

  it('gana a los demás avisos y no se puede cerrar', () => {
    const h = conAviso(COBRO)
    expect(h).toContain('Entró un pago QR de $10.000 de Marta Giménez sin anotar.')
    expect(h).toContain('Anotarlo en su cuenta')
    expect(h).toContain('Lo devolví en Mercado Pago')
    expect(h).not.toContain('Cerrar aviso')
    expect(h).toContain('Ver 1 aviso más')
  })

  it('si otro cliente ya tiene un cobro igual a mano, lo dice antes de anotarlo (RN-03, T-NUE-140)', () => {
    const solo = conAviso(COBRO)
    expect(solo).not.toContain('Ya hay un cobro igual')
    expect(solo).not.toContain('aviso-tardio-unir')
    const uno = conAviso({ ...COBRO, anotadosA: [{ pagoId: 5, clienteNombre: 'Gómez' }] })
    expect(uno).toContain('Ya hay un cobro igual anotado a mano a Gómez. Si es la misma plata, no lo anotes de nuevo.')
    // Propuesta 0139: se une desde ahí, sin perder las otras dos salidas.
    for (const b of ['Es el cobro de Gómez', 'Anotarlo en su cuenta', 'Lo devolví en Mercado Pago']) expect(uno).toContain(b)
    const dos = conAviso({ ...COBRO, anotadosA: [{ pagoId: 5, clienteNombre: 'Gómez' }, { pagoId: 6, clienteNombre: 'López' }] })
    expect(dos).toContain('Ya hay cobros iguales anotados a mano a Gómez, López.')
    expect(dos.match(/aviso-tardio-unir/g)).toHaveLength(2)
  })

  it('el que no se pudo confirmar dice de quién era y sale con «Entendido»', () => {
    const h = conAviso({ ...COBRO, estado: 'Cancelado', tardio: '', mensaje: 'No pudimos confirmar el cobro QR de $10.000: revisá en Mercado Pago.' })
    expect(h).toContain('Era de la cuenta de Marta Giménez.')
    expect(h).toContain('Entendido')
    expect(h).not.toContain('Anotarlo en su cuenta')
  })
})

// RF-08, RF-80, RN-15 (propuesta 0128, láminas 0128-2 a 0128-5).
describe('CajaAvisos: transferencia de un ticket en espera', () => {
  const t = (ventaId: number, hora: string) => ({ ventaId, numeroTicket: ventaId, hora, totalCentavos: 850_000, enEspera: true })
  const con = (props: object): string =>
    render(CajaAvisos, {
      props: {
        modalAbierto: false, codigoInexistente: null, avisosImpresora: { ticket: null, cajon: null, caja: null },
        qrPagados: [], qrSinVenta: [], qrNoCobrado: null, resumenTope: null, turnoId: 1, mensajeReimpresion: null, avisoCaja: null,
        onCrearProducto: nada, onDescartarCodigo: nada, onCerrarImpresora: nada, onEntendidoQR: nada, onCerrarNoCobrado: nada, onCerrarAvisoCaja: nada,
        ...props,
      },
    }).body
  const cobro = (tickets: object[]) => [{ id: 5, montoCentavos: 850_000, cuentaCobroId: 1, nombrePagador: 'Juana P.', tickets }]

  it('«Ticket en espera» va en azul y no como problema', () => {
    const h = con({ avisoCaja: 'Ticket en espera. Te avisamos.', avisoBueno: { titulo: 'Ticket en espera.', texto: 'Te avisamos.' } })
    expect(h).toContain('data-testid="aviso-caja-info" data-tono="info"')
    expect(h).toContain('Cerrar aviso')
    expect(h).not.toContain('role="alert"')
  })

  it('«Cobro anotado.» es algo que salió bien: verde, sin triángulo ni alerta (T-NUE-140)', () => {
    const h = con({ avisoCaja: 'Cobro anotado.', avisoBueno: { titulo: 'Cobro anotado.', texto: '', hecho: true } })
    expect(h).toContain('data-testid="aviso-caja-info" data-tono="listo"')
    expect(h).not.toContain('role="alert"')
  })

  it('un botón por ticket, ninguno toma el foco y nunca dice quién pagó', () => {
    const uno = con({ avisosTicket: cobro([t(1, '2026-12-25T13:41:00Z')]) })
    expect(uno).toMatch(/>Retomar y cobrar</)
    const dos = con({ avisosTicket: cobro([t(1, '2026-12-25T13:41:00Z'), t(2, '2026-12-25T13:52:00Z')]), ocupaOtroTicket: () => true })
    expect(dos.match(/Dejar este en espera y cobrar el de las 10:(41|52) · \$8\.500/g)).toHaveLength(2)
    expect(dos).not.toContain('Juana')
    for (const h of [uno, dos]) for (const b of h.match(/<button[^>]*>/g) ?? []) expect(b).toContain('tabindex="-1"')
  })
})

// RF-20, HU-18, RN-15 (T-NUE-130, propuesta 0135, lámina 0135-1).
describe('CajaAvisos: conviene hacer un retiro', () => {
  const con = (props: object): string =>
    render(CajaAvisos, {
      props: {
        modalAbierto: false, codigoInexistente: null, avisosImpresora: { ticket: null, cajon: null, caja: null },
        qrPagados: [], qrSinVenta: [], qrNoCobrado: null, resumenTope: null, turnoId: 1, mensajeReimpresion: null, avisoCaja: null,
        onCrearProducto: nada, onDescartarCodigo: nada, onCerrarImpresora: nada, onEntendidoQR: nada, onCerrarNoCobrado: nada, onCerrarAvisoCaja: nada,
        ...props,
      },
    }).body

  it('va en azul, sin cifras, con su botón y la X; no suena ni toma el foco', () => {
    const h = con({ convieneRetiro: true })
    expect(h).toContain('data-testid="aviso-retiro" data-tono="info"')
    expect(h).toContain('Conviene hacer un retiro.')
    expect(h).toMatch(/>Hacer un retiro</)
    expect(h).toContain('Cerrar aviso')
    expect(h).not.toContain('$')
    expect(h).not.toContain('role="alert"')
    for (const b of h.match(/<button[^>]*>/g) ?? []) expect(b).toContain('tabindex="-1"')
  })

  it('sin aviso no hay banda', () => {
    expect(con({})).not.toContain('banda-avisos')
  })

  it('con otro aviso queda en «Ver 1 aviso más»', () => {
    const h = con({ convieneRetiro: true, avisoCaja: 'Cajón abierto.' })
    expect(h).toContain('data-testid="aviso-caja"')
    expect(h).not.toContain('Conviene hacer un retiro.')
    expect(h).toContain('Ver 1 aviso más')
  })

  it('no tapa un aviso del sistema (RF-75): también queda detrás', () => {
    const h = con({ convieneRetiro: true, avisosSalud: [{ codigo: 'BACKUP_FALLIDO', nivel: 'grave', texto: 'Falló la copia.', datos: {} }] })
    expect(h).toContain('Falló la copia.')
    expect(h).not.toContain('Conviene hacer un retiro.')
    expect(h).toContain('Ver 1 aviso más')
  })
})

// Auditoría 2026-12-26, U-002: una sola zona de avisos en la caja (C-Errores: «un aviso por vez»).
describe('CajaAvisos: una sola zona', () => {
  const salud = [{ codigo: 'arca', nivel: 'aviso' as const, texto: 'ARCA no responde.' }]
  const oferta = { texto: 'Llevando 100 g: $300 menos.', faltaUna: false, bloqueada: false }
  const base = {
    modalAbierto: false, codigoInexistente: null, avisosImpresora: { ticket: null, cajon: null, caja: null }, qrPagados: [], qrSinVenta: [], qrNoCobrado: null,
    resumenTope: null, turnoId: 1, mensajeReimpresion: null, avisoCaja: null,
    onCrearProducto: nada, onDescartarCodigo: nada, onCerrarImpresora: nada, onEntendidoQR: nada, onCerrarNoCobrado: nada, onCerrarAvisoCaja: nada,
  }
  const h = (extra: Record<string, unknown>) => render(CajaAvisos, { props: { ...base, ...extra } }).body

  it('el error del ticket y lo que falta devolver van en la misma banda; el error no se tapa ni tapa', () => {
    const s = h({ errorTicket: 'No se pudo agregar.', devoluciones: 'Falta devolver $500 de un cobro.' })
    expect(s).toContain('data-testid="banda-avisos"')
    expect(s).toContain('aviso-ticket-error')
    expect(s).toContain('aviso-devoluciones-pendientes')
    expect(s).not.toContain('avisos-ocultos')
    expect(h({ devoluciones: 'Falta devolver $500 de un cobro.' })).toContain('aviso-devoluciones-pendientes')
  })

  // Revisión de caja de la Tanda 8: un aviso que no se va solo no puede tapar el error de lo que se acaba de escanear.
  it('con un aviso que no se va solo a la vista, el error del ticket y el código inexistente se siguen viendo', () => {
    const fijo = { nota: { notas: [{ id: 1, texto: 'Llamar al sodero.', creadaEn: '2026-12-27T12:00:00Z', autor: 'Dueño' }], error: null }, convieneRetiro: true }
    const s = h({ ...fijo, errorTicket: 'No se pudo agregar.' })
    expect(s).toContain('aviso-ticket-error')
    expect(s).toContain('Llamar al sodero.')
    expect(s).toContain('Ver 1 aviso más')
    // El código inexistente sigue tapando a los de menor prioridad (como antes); lo que nunca pasa es que quede tapado él.
    const c = h({ ...fijo, codigoInexistente: '7790001' })
    expect(c).toContain('aviso-codigo-inexistente')
    expect(c).not.toContain('Llamar al sodero.')
    expect(c).toContain('Ver 2 avisos más')
    const q = h({ codigoInexistente: '7790001', qrNoCobrado: 'No se cobró el QR.' })
    expect(q).toContain('aviso-codigo-inexistente')
    expect(q).toContain('No se cobró el QR.')
  })

  it('el aviso del sistema que queda detrás de una oferta se cuenta en «Ver N avisos más»', () => {
    const s = h({ oferta, avisosSalud: salud })
    expect(s).toContain('tarjeta-cruzada')
    expect(s).not.toContain('linea-aviso-texto')
    expect(s).toContain('Ver 1 aviso más')
    expect(s).toContain('cómo está el sistema')
  })

  it('«Ver N avisos más» cuenta los avisos, no los renglones: dos del sistema tapados son dos', () => {
    const dos = [...salud, { codigo: 'disco', nivel: 'aviso' as const, texto: 'Queda poco disco.' }]
    const s = h({ codigoInexistente: '123', avisosSalud: dos })
    expect(s).not.toContain('linea-aviso-texto')
    expect(s).toContain('Ver 2 avisos más')
    expect(s).not.toContain('Ver los')
  })

  it('la oferta gana sobre el aviso del sistema', () => {
    const s = h({ oferta, avisosSalud: salud, convieneRetiro: true })
    expect(s).toContain('tarjeta-cruzada')
    expect(s).not.toContain('aviso-salud')
    expect(s).not.toContain('aviso-retiro')
    expect(s).toContain('Ver 2 avisos más')
    expect(h({ avisosSalud: salud })).toContain('aviso-salud')
  })

  it('lo que frena la venta gana sobre la oferta', () => {
    const s = h({ oferta, codigoInexistente: '123' })
    expect(s).toContain('aviso-codigo-inexistente')
    expect(s).not.toContain('tarjeta-cruzada')
    const t = h({ oferta, devoluciones: 'Falta devolver $500 de un cobro.' })
    expect(t).toContain('aviso-devoluciones-pendientes')
    expect(t).not.toContain('tarjeta-cruzada')
    expect(t).toContain('Ver 1 aviso más')
  })
})

// Auditoría 2026-12-26, U-004: los avisos que no anotan nada se cierran con la ✕.
describe('CajaAvisos: la ✕', () => {
  const base = {
    modalAbierto: false, codigoInexistente: null, avisosImpresora: { ticket: null, cajon: null, caja: null }, qrPagados: [], qrSinVenta: [],
    qrNoCobrado: null, resumenTope: null, turnoId: 1, mensajeReimpresion: null, avisoCaja: null,
    onCrearProducto: nada, onDescartarCodigo: nada, onCerrarImpresora: nada, onEntendidoQR: nada, onCerrarNoCobrado: nada, onCerrarAvisoCaja: nada,
  }
  it.each([
    ['el aviso de la caja', { avisoCaja: 'Hay un cobro en curso.' }],
    ['«No se cobró»', { qrNoCobrado: 'No se cobró: la orden venció.' }],
  ])('%s', (_, extra) => {
    const h = render(CajaAvisos, { props: { ...base, ...extra } }).body
    expect(h).toContain('aria-label="Cerrar aviso"')
    expect(h).not.toMatch(/>\s*Cerrar\s*</)
  })
})
