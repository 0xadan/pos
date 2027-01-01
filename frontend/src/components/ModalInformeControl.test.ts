// Informe de control (RF-76, HU-19, T-PC4-05). Sin DOM (Vitest corre en node): las vistas se prueban con el
// HTML que genera Svelte en el servidor (`render` de svelte/server) y la carga, el error único, «Reintentar» y
// «✓ Descargado», con la lógica de lib/informeControl.ts. Los clics y la descarga real van en Playwright
// (e2e/informe-control.spec.ts, tanda 2).
import { render } from 'svelte/server'
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../lib/api'
import { crearCargaControl, crearMarcaDescarga, fechaHoraCorta, urlCsvControl, type EstadoControl } from '../lib/informeControl'
import type { InformeControl } from '../lib/informesApi'
import BotonCsvControl from './control/BotonCsvControl.svelte'
import CuerpoControl from './control/CuerpoControl.svelte'
import ModalInformeControl from './ModalInformeControl.svelte'

const PERIODO = { desde: '2026-12-07', hasta: '2026-12-13' }

// Orden de la API: del más viejo al más nuevo.
const SEMANA: InformeControl = {
  cajones: 3,
  anulaciones: 2,
  descuentos: 1,
  anuladoCentavos: 605_050,
  descontadoCentavos: 50_000,
  usuarios: [
    { usuario: 'Marta', cajones: 2, anulaciones: 1, descuentos: 1, anuladoCentavos: 125_050, descontadoCentavos: 50_000 },
    { usuario: 'Dueño', cajones: 1, anulaciones: 1, descuentos: 0, anuladoCentavos: 480_000, descontadoCentavos: 0 },
  ],
  eventos: [
    { id: 1, fechaHora: '2026-12-07T09:15:00-03:00', tipo: 'CAJON_SIN_VENTA', usuario: 'Marta', autorizante: 'Dueño', motivo: '', detalle: '', ventaId: null, montoCentavos: 0 },
    { id: 2, fechaHora: '2026-12-09T11:02:00-03:00', tipo: 'ANULACION', usuario: 'Marta', autorizante: 'Dueño', motivo: 'Producto vencido', detalle: 'Ticket 40', ventaId: 40, montoCentavos: 125_050 },
    { id: 3, fechaHora: '2026-12-10T17:48:00-03:00', tipo: 'DESCUENTO', usuario: 'Marta', autorizante: 'Dueño', motivo: '', detalle: '', ventaId: null, montoCentavos: 50_000 },
    { id: 4, fechaHora: '2026-12-10T19:20:00-03:00', tipo: 'CAJON_SIN_VENTA', usuario: 'Dueño', autorizante: '', motivo: '', detalle: '', ventaId: null, montoCentavos: 0 },
    { id: 5, fechaHora: '2026-12-11T10:30:00-03:00', tipo: 'ANULACION', usuario: 'Dueño', autorizante: '', motivo: 'Se cobró dos veces', detalle: 'Ticket 52', ventaId: 52, montoCentavos: 480_000 },
    { id: 6, fechaHora: '2026-12-12T13:41:00-03:00', tipo: 'CAJON_SIN_VENTA', usuario: 'Marta', autorizante: 'Dueño', motivo: '', detalle: '', ventaId: null, montoCentavos: 0 },
  ],
}
const VACIO: InformeControl = { cajones: 0, anulaciones: 0, descuentos: 0, anuladoCentavos: 0, descontadoCentavos: 0, usuarios: [], eventos: [] }

const noop = () => {}

function cuerpo(estado: EstadoControl): string {
  return render(CuerpoControl, { props: { estado, onReintentar: noop } }).body
}

const listo = (informe: InformeControl): EstadoControl => ({ tipo: 'listo', informe, periodo: PERIODO })

function limpio(h: string): string {
  return h.replace(/<!--[\s\S]*?-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
}

/** Texto de cada fila con ese data-testid. */
function textos(h: string, testid: string): string[] {
  return [...h.matchAll(new RegExp(`data-testid="${testid}"[^>]*>([\\s\\S]*?)</tr>`, 'g'))].map((m) => limpio(m[1]))
}

describe('Informe de control: vistas (RF-76, HU-19)', () => {
  it('tarjetas de la lámina: cajones sin importe, tickets cancelados «—» sin dato y descuentos con importe', () => {
    // RF-76
    const h = cuerpo(listo(SEMANA))
    expect(h).toMatch(/data-testid="control-tarjeta-cajones-cantidad"[^>]*>3</)
    expect(h).not.toContain('control-tarjeta-cajones-importe')
    expect(h).toMatch(/data-testid="control-tarjeta-cancelados-cantidad"[^>]*>—</)
    expect(h).not.toContain('control-tarjeta-cancelados-importe')
    expect(h).toMatch(/data-testid="control-tarjeta-descuentos-cantidad"[^>]*>1</)
    expect(limpio(h)).toContain('$500')
    expect(h).not.toContain('role="alert"')
    const con = cuerpo(listo({ ...SEMANA, cancelados: 8, canceladoCentavos: 6_140_000 }))
    expect(con).toMatch(/data-testid="control-tarjeta-cancelados-cantidad"[^>]*>8</)
    expect(limpio(con)).toContain('$61.400')
  })

  it('eventos del más nuevo al más viejo, con «—» en vacíos y en el importe del cajón', () => {
    // RF-76
    // Reloj fijo: la fecha lleva el año cuando no es la del año en curso.
    vi.useFakeTimers({ toFake: ['Date'] })
    vi.setSystemTime(new Date('2026-12-28T15:00:00Z'))
    const h = cuerpo(listo(SEMANA))
    vi.useRealTimers()
    const filas = textos(h, 'control-evento')
    expect(filas).toEqual([
      '12/12 13:41 Cajón abierto sin venta — — Marta Dueño',
      '11/12 10:30 Devolución Se cobró dos veces $4.800 Dueño —',
      '10/12 19:20 Cajón abierto sin venta — — Dueño —',
      '10/12 17:48 Descuento — $500 Marta Dueño',
      '09/12 11:02 Devolución Producto vencido $1.250,50 Marta Dueño',
      '07/12 09:15 Cajón abierto sin venta — — Marta Dueño',
    ])
    expect(limpio(cuerpo(listo(SEMANA)))).toContain('Cuándo Qué pasó Detalle Importe Quién Autorizó')
  })

  it('no muestra detalle ni número de venta (quedan en el CSV)', () => {
    // RF-76
    const h = cuerpo(listo(SEMANA))
    expect(h).not.toContain('Ticket 52')
    expect(h).not.toContain('Ticket 40')
  })

  it('«Hoy HH:MM» o «dd/mm HH:MM», con el año solo si no es este', () => {
    // RF-76
    const ahora = new Date('2026-12-28T15:00:00Z')
    expect(fechaHoraCorta('2026-12-12T23:59:00-03:00', ahora)).toBe('12/12 23:59')
    expect(fechaHoraCorta('2026-01-02T00:05:00-03:00', ahora)).toBe('02/01 00:05')
    expect(fechaHoraCorta('2026-12-28T10:40:00-03:00', ahora)).toBe('Hoy 10:40')
    expect(fechaHoraCorta('2025-12-31T10:40:00-03:00', ahora)).toBe('31/12/2025 10:40')
  })

  it('por usuario: una fila por usuario, cancelados «—» sin dato y marcado quien más abrió el cajón', () => {
    // RF-76
    const h = cuerpo(listo(SEMANA))
    expect(limpio(h)).toContain('Usuario Cajón Cancelados Descuentos')
    expect(textos(h, 'control-usuario')).toEqual(['Marta 2 — 1', 'Dueño 1 — 0'])
    expect(limpio(h)).not.toContain('Total')
  })

  it('vacío: el texto de la lámina y tarjetas en 0', () => {
    // RF-76
    const h = cuerpo(listo(VACIO))
    expect(h).toContain('data-testid="control-vacio"')
    // Con «Todo» no se habla de «este tipo».
    expect(limpio(h)).toContain('No hubo movimientos en este período.')
    expect(h).toMatch(/data-testid="control-tarjeta-cajones-cantidad"[^>]*>0</)
    expect(h).toMatch(/data-testid="control-tarjeta-descuentos-cantidad"[^>]*>0</)
    expect(h).not.toContain('control-evento"')
  })

  it('error: solo el aviso con «Reintentar», sin tarjetas ni tabla', () => {
    // RF-76
    const h = cuerpo({ tipo: 'error' })
    expect(h).toContain('role="alert"')
    expect(limpio(h)).toContain('No se pudo cargar el informe.')
    expect(h).toContain('data-testid="control-reintentar"')
    expect(h).not.toContain('control-tabla')
    expect(h).not.toContain('control-tarjeta-')
  })

  it('cargando: tarjetas «—» y el aviso de carga', () => {
    // RF-76
    const h = cuerpo({ tipo: 'cargando' })
    expect(h).toMatch(/data-testid="control-tarjeta-descuentos-cantidad"[^>]*>—</)
    expect(h).toContain('data-testid="control-cargando"')
    expect(h).not.toContain('role="alert"')
  })

  it('la pantalla abre cargando: título, período «Este mes», planilla apagada e «Imprimir»', () => {
    // RF-76
    const h = render(ModalInformeControl, { props: {} }).body
    const t = limpio(h)
    expect(t).toContain('Informes')
    expect(t).toContain('Este mes')
    expect(t).toContain('Imprimir')
    expect(h).toMatch(/<button[^>]*\sdisabled=""[^>]*data-testid="control-csv"|<button[^>]*data-testid="control-csv"[^>]*\sdisabled=""/)
    expect(h).toMatch(/data-testid="control-tarjeta-cajones-cantidad"[^>]*>—</)
  })
})

describe('Informe de control: CSV (RF-76)', () => {
  // RF-76: el CSV sale solo con el informe cargado y con eventos, con el período en pantalla.
  it('urlCsvControl: URL solo listo y con eventos; apagado vacío, error, cargando e incompleto', () => {
    const urlDe = (p: { desde: string; hasta: string }) => `/api/informes/control.csv?desde=${p.desde}&hasta=${p.hasta}`
    expect(urlCsvControl(listo(SEMANA), urlDe)).toBe('/api/informes/control.csv?desde=2026-12-07&hasta=2026-12-13')
    expect(urlCsvControl(listo(VACIO), urlDe)).toBeNull()
    expect(urlCsvControl({ tipo: 'error' }, urlDe)).toBeNull()
    expect(urlCsvControl({ tipo: 'cargando' }, urlDe)).toBeNull()
    expect(urlCsvControl({ tipo: 'incompleto' }, urlDe)).toBeNull()
  })

  it('con URL es un botón que baja con fetch (no un enlace suelto); sin URL, apagado', () => {
    // RF-76: un <a download> no sabe si falló; el botón baja el archivo y recién ahí dice «✓ Descargado».
    const url = '/api/informes/control.csv?desde=2026-12-07&hasta=2026-12-13'
    const con = render(BotonCsvControl, { props: { url } }).body
    expect(con).toMatch(/<button[^>]*data-testid="control-csv"/)
    expect(con).not.toMatch(/<button[^>]*\sdisabled=""/)
    expect(con).not.toContain('<a')
    expect(limpio(con)).toBe('Descargar planilla')
    const sin = render(BotonCsvControl, { props: { url: null } }).body
    expect(sin).toMatch(/<button[^>]*\sdisabled=""/)
    expect(sin).not.toContain('<a')
  })

  it('«✓ Descargado» dura unos 2 s y vuelve, sin agregar avisos', () => {
    // RF-76
    vi.useFakeTimers()
    try {
      const cambios: boolean[] = []
      const marca = crearMarcaDescarga((d) => cambios.push(d))
      marca.marcar()
      expect(cambios).toEqual([true])
      vi.advanceTimersByTime(1999)
      expect(cambios).toEqual([true])
      vi.advanceTimersByTime(1)
      expect(cambios).toEqual([true, false])
    } finally {
      vi.useRealTimers()
    }
  })
})

describe('Informe de control: carga y error único (RF-76)', () => {
  function cargador(pedir: (p: typeof PERIODO) => Promise<InformeControl>) {
    const estados: EstadoControl[] = []
    const carga = crearCargaControl({ pedir, alCambiar: (e) => estados.push(e), completo: (p) => p.desde !== '' && p.hasta !== '' })
    return { estados, carga }
  }

  it.each([
    ['403 sin_permiso (Cajero)', new ErrorApi('sin_permiso', 'No tenés permiso.', 403)],
    ['500', new ErrorApi('error_interno', 'Error interno', 500)],
    ['sin conexión', new ErrorApi('sin_conexion', 'Sin conexión', 0)],
  ])('%s → error único y «Reintentar» vuelve a pedir el mismo período', async (_n, falla) => {
    // RF-76
    const pedir = vi.fn<(p: typeof PERIODO) => Promise<InformeControl>>().mockRejectedValueOnce(falla).mockResolvedValueOnce(SEMANA)
    const { estados, carga } = cargador(pedir)
    await carga.cargar(PERIODO)
    expect(estados).toEqual([{ tipo: 'cargando' }, { tipo: 'error' }])
    await carga.reintentar()
    expect(pedir).toHaveBeenCalledTimes(2)
    expect(pedir.mock.calls[1][0]).toEqual(PERIODO)
    expect(estados.at(-1)).toEqual({ tipo: 'listo', informe: SEMANA, periodo: PERIODO })
  })

  it('descarta la respuesta de un pedido viejo', async () => {
    // RF-76
    let resolverViejo: (i: InformeControl) => void = noop
    const pedir = vi
      .fn<(p: typeof PERIODO) => Promise<InformeControl>>()
      .mockReturnValueOnce(new Promise((r) => (resolverViejo = r)))
      .mockResolvedValueOnce(VACIO)
    const { estados, carga } = cargador(pedir)
    const viejo = carga.cargar(PERIODO)
    await carga.cargar({ desde: '2026-12-13', hasta: '2026-12-13' })
    resolverViejo(SEMANA)
    await viejo
    expect(estados.at(-1)).toEqual({ tipo: 'listo', informe: VACIO, periodo: { desde: '2026-12-13', hasta: '2026-12-13' } })
  })

  it('período invertido: no pide, avisa «invertido» y «Reintentar» no repite un pedido inválido', async () => {
    // RF-76: como Ganancia y Mermas, el error va junto a las fechas.
    const pedir = vi.fn<(p: typeof PERIODO) => Promise<InformeControl>>()
    const { estados, carga } = cargador(pedir)
    await carga.cargar({ desde: '2026-12-10', hasta: '2026-12-01' })
    await carga.reintentar()
    expect(pedir).not.toHaveBeenCalled()
    expect(estados).toEqual([{ tipo: 'invertido' }, { tipo: 'invertido' }])
  })

  it('«Otro rango» incompleto no pide nada', async () => {
    // RF-76
    const pedir = vi.fn<(p: typeof PERIODO) => Promise<InformeControl>>()
    const { estados, carga } = cargador(pedir)
    await carga.cargar({ desde: '2026-12-01', hasta: '' })
    expect(pedir).not.toHaveBeenCalled()
    expect(estados).toEqual([{ tipo: 'incompleto' }])
  })
})
