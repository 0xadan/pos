// RN-09, RN-11, CP-08, CP-47 @PC-3 HU-08 (T-PC3-12): receptor en el cobro de cuenta (Alt+W). El repo no tiene librería de
// componentes: se prueba la lógica que usa ModalCobroCC.svelte (api + módulo puro); el flujo visible va en Playwright.
//
// Símbolos nuevos que esperan estas pruebas (frontend):
//   lib/clientesApi.ts:  PedidoCobroCC.receptor?: ReceptorCobro  (se envía como "receptor":{doc_tipo,doc_nro,condicion_iva})
//                        ClienteClientesApi.aptitudCobroCC(id, medio, montoCentavos): Promise<AptitudCobroCC>
//                        export interface AptitudCobroCC { exigeReceptor; facturableCentavos; topeCentavos }  (GET /api/clientes/{id}/aptitud-cobro-cc?medio=&monto=)
//   lib/receptorCobroCC.ts (nuevo, puro):
//     estadoReceptorCC({medio, aptitud: AptitudCobroCC|null, faltaReceptor: boolean}): {visible: boolean; obligatorio: boolean}
//     receptorAEnviarCC(estado, {docTipo, docNro, condicionIva}): {receptor?: ReceptorCobro; bloqueo?: string}
//     precargarReceptorCC(docNroCliente: string|null): ReceptorCobro|null   (DNI 7-8 -> 96; 11 con DV -> 80; si no valida, null)
//     crearConsultorAptitudCC(api): {consultar(clienteId, medio, montoCentavos): Promise<AptitudCobroCC|null>}  (descarta respuestas viejas y fallas -> null; efectivo o monto <= 0 no consulta)
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from '../lib/api'
import { CODIGO_FALTA_RECEPTOR } from '../lib/cobro'
import { crearClienteClientesApi, type AptitudCobroCC } from '../lib/clientesApi'
import {
  crearConsultorAptitudCC,
  estadoReceptorCC,
  precargarReceptorCC,
  receptorAEnviarCC,
} from '../lib/receptorCobroCC'

const TOPE = 500_000
const exige: AptitudCobroCC = { exigeReceptor: true, facturableCentavos: TOPE, topeCentavos: TOPE }
const noExige: AptitudCobroCC = { exigeReceptor: false, facturableCentavos: TOPE - 1, topeCentavos: TOPE }
const tope0: AptitudCobroCC = { exigeReceptor: false, facturableCentavos: 800_000, topeCentavos: 0 }
const facturable0: AptitudCobroCC = { exigeReceptor: false, facturableCentavos: 0, topeCentavos: TOPE }

function respuesta(estado: number, cuerpo: unknown): Response {
  return new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } })
}

function apiCon(f: ReturnType<typeof vi.fn>) {
  return crearClienteClientesApi(crearApi({ fetch: f as unknown as typeof fetch }))
}

const COBRO_JSON = {
  cliente: {
    id: 7, nombre: 'Juan Pérez', telefono: null, doc_nro: '30123456', limite_centavos: 0, saldo_centavos: 300_000,
    estado_deuda: 'dentro_limite', activo: true, created_at: '2026-12-02T00:30:00.000Z', updated_at: '2026-12-02T00:30:00.000Z', deleted_at: null,
  },
  movimiento: {
    id: 9, cliente_id: 7, venta_id: null, turno_id: 1, usuario_id: 1, tipo: 'PAGO', monto_centavos: -500_000, facturado: false,
    nota: null, fecha_hora: '2026-12-02T00:30:00.000Z', created_at: '2026-12-02T00:30:00.000Z',
  },
  pago: {
    id: 3, medio: 'QR', monto_centavos: 500_000, vuelto_centavos: 0, estado: 'APROBADO', cuenta_cobro_id: 1, aprobado_manual: true,
    movimiento_cc_id: 9, venta_id: null, created_at: '2026-12-02T00:30:00.000Z',
  },
  efectivo_recibido_centavos: null,
  saldo_anterior_centavos: 800_000,
  saldo_actual_centavos: 300_000,
}

// RN-09, CP-08: el modal consulta la aptitud al elegir medio y monto (GET, centavos enteros).
describe('clientesApi: aptitud del cobro de cuenta y receptor', () => {
  it('aptitudCobroCC hace GET con medio y monto y mapea a camelCase', async () => {
    const f = vi.fn(async (_u: RequestInfo | URL, _i?: RequestInit) =>
      respuesta(200, { exige_receptor: true, facturable_centavos: 500_000, tope_centavos: 500_000 }),
    )
    const a = await apiCon(f).aptitudCobroCC(7, 'QR', 500_000)
    expect(a).toEqual(exige)
    const [url, init] = f.mock.calls[0]
    expect(String(url)).toContain('/api/clientes/7/aptitud-cobro-cc?')
    expect(String(url)).toContain('medio=QR')
    expect(String(url)).toContain('monto=500000')
    expect((init?.method ?? 'GET').toUpperCase()).toBe('GET')
  })

  it('rechaza ids y montos inválidos sin llamar al backend', async () => {
    const f = vi.fn()
    for (const op of [() => apiCon(f).aptitudCobroCC(0, 'QR', 100), () => apiCon(f).aptitudCobroCC(7, 'QR', 0), () => apiCon(f).aptitudCobroCC(7, 'QR', 10.5)]) {
      await expect(op()).rejects.toBeInstanceOf(ErrorApi)
    }
    expect(f).not.toHaveBeenCalled()
  })

  it('registrarPago envía el receptor en snake_case solo si se pasa', async () => {
    const f = vi.fn(async (_u: RequestInfo | URL, _i?: RequestInit) => respuesta(201, COBRO_JSON))
    const api = apiCon(f)
    const base = { claveSolicitud: 'k-1', montoCentavos: 500_000, medio: 'QR' as const, cuentaCobroId: 1 }
    await api.registrarPago(7, { ...base, receptor: { docTipo: 96, docNro: '30123456', condicionIva: 5 } })
    await api.registrarPago(7, base)
    const cuerpo = (i: number) => JSON.parse(String(f.mock.calls[i][1]?.body))
    expect(cuerpo(0).receptor).toEqual({ doc_tipo: 96, doc_nro: '30123456', condicion_iva: 5 })
    expect('receptor' in cuerpo(1)).toBe(false)
  })

  it('el efectivo nunca manda receptor aunque se pase', async () => {
    const f = vi.fn(async (_u: RequestInfo | URL, _i?: RequestInit) => respuesta(201, COBRO_JSON))
    await apiCon(f).registrarPago(7, { claveSolicitud: 'k-1', montoCentavos: 500_000, receptor: { docTipo: 96, docNro: '30123456', condicionIva: 5 } })
    expect('receptor' in JSON.parse(String(f.mock.calls[0][1]?.body))).toBe(false)
  })

  it('falta_receptor llega como ErrorApi con el código (el modal reacciona al código, no al texto)', async () => {
    const f = vi.fn(async () => respuesta(400, { error: { codigo: 'falta_receptor', mensaje: 'Pedí DNI, CUIT o CUIL.' } }))
    const e = await apiCon(f).registrarPago(7, { claveSolicitud: 'k-1', montoCentavos: 500_000, medio: 'QR', cuentaCobroId: 1 }).catch((x) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect(e.codigo).toBe(CODIGO_FALTA_RECEPTOR)
    expect(e.estado).toBe(400)
  })
})

// RN-09: el bloque aparece solo si exige (obligatorio) o con tope 0 (opcional); nunca en efectivo.
describe('estadoReceptorCC', () => {
  it('exige: visible y obligatorio (CP-08, igual al tope)', () => {
    expect(estadoReceptorCC({ medio: 'QR', aptitud: exige, faltaReceptor: false })).toEqual({ visible: true, obligatorio: true })
  })
  it('bajo el tope: no se muestra (CP-47)', () => {
    expect(estadoReceptorCC({ medio: 'QR', aptitud: noExige, faltaReceptor: false })).toEqual({ visible: false, obligatorio: false })
  })
  it('tope 0: visible y opcional', () => {
    expect(estadoReceptorCC({ medio: 'TRANSFERENCIA', aptitud: tope0, faltaReceptor: false })).toEqual({ visible: true, obligatorio: false })
  })
  it('facturable 0 con medio digital: no se muestra', () => {
    expect(estadoReceptorCC({ medio: 'TARJETA', aptitud: facturable0, faltaReceptor: false })).toEqual({ visible: false, obligatorio: false })
  })
  it('efectivo: nunca, ni con aptitud que exige ni con falta_receptor', () => {
    for (const aptitud of [exige, tope0, null]) {
      for (const faltaReceptor of [false, true]) {
        expect(estadoReceptorCC({ medio: 'EFECTIVO', aptitud, faltaReceptor })).toEqual({ visible: false, obligatorio: false })
      }
    }
  })
  it('sin aptitud (offline) y sin error del backend: no se muestra; el backend manda', () => {
    expect(estadoReceptorCC({ medio: 'QR', aptitud: null, faltaReceptor: false })).toEqual({ visible: false, obligatorio: false })
  })
  it('falta_receptor del backend abre el bloque obligatorio aunque la aptitud no haya cargado o vaya vieja', () => {
    expect(estadoReceptorCC({ medio: 'QR', aptitud: null, faltaReceptor: true })).toEqual({ visible: true, obligatorio: true })
    expect(estadoReceptorCC({ medio: 'QR', aptitud: noExige, faltaReceptor: true })).toEqual({ visible: true, obligatorio: true })
  })
})

// RN-11: qué se envía y cuándo se bloquea el botón.
describe('receptorAEnviarCC', () => {
  const dni = { docTipo: 96 as const, docNro: '30123456', condicionIva: 5 }
  it('no envía nada si el bloque no corresponde, aunque haya un documento tipeado', () => {
    expect(receptorAEnviarCC({ visible: false, obligatorio: false }, dni)).toEqual({})
  })
  it('envía el receptor válido (documento normalizado sin puntos ni guiones)', () => {
    expect(receptorAEnviarCC({ visible: true, obligatorio: true }, { docTipo: 80, docNro: '20-12345678-6', condicionIva: 6 })).toEqual({
      receptor: { docTipo: 80, docNro: '20123456786', condicionIva: 6 },
    })
  })
  it('obligatorio: documento vacío o inválido bloquea con un mensaje', () => {
    for (const docNro of ['', '123', '20123456787']) {
      const r = receptorAEnviarCC({ visible: true, obligatorio: true }, { docTipo: docNro.length === 11 ? 80 : 96, docNro, condicionIva: 5 })
      expect(r.receptor).toBeUndefined()
      expect(r.bloqueo).toBeTruthy()
    }
  })
  it('opcional (tope 0): vacío no bloquea ni envía; tipeado inválido sí bloquea', () => {
    expect(receptorAEnviarCC({ visible: true, obligatorio: false }, { ...dni, docNro: '' })).toEqual({})
    expect(receptorAEnviarCC({ visible: true, obligatorio: false }, { ...dni, docNro: '12' }).bloqueo).toBeTruthy()
  })
})

// Precarga desde cliente.doc_nro solo si valida; si no, queda vacío y no frena (ADR 0041 #17). Condición 5 por defecto.
describe('precargarReceptorCC', () => {
  it('DNI de 7 y 8 dígitos', () => {
    expect(precargarReceptorCC('30123456')).toEqual({ docTipo: 96, docNro: '30123456', condicionIva: 5 })
    expect(precargarReceptorCC('1234567')).toEqual({ docTipo: 96, docNro: '1234567', condicionIva: 5 })
  })
  it('CUIT/CUIL de 11 dígitos con dígito verificador (tipo editable: arranca como CUIT)', () => {
    expect(precargarReceptorCC('20123456786')).toEqual({ docTipo: 80, docNro: '20123456786', condicionIva: 5 })
  })
  it('no valida: queda vacío (null)', () => {
    for (const x of [null, '', '123', 'abc', '20123456787', '123456789']) expect(precargarReceptorCC(x)).toBeNull()
  })
})

// Consulta de aptitud con descarte de respuestas viejas (el cajero cambia monto/medio más rápido que el backend).
describe('crearConsultorAptitudCC', () => {
  function diferido<T>() {
    let resolver!: (v: T) => void
    let rechazar!: (e: unknown) => void
    const p = new Promise<T>((res, rej) => {
      resolver = res
      rechazar = rej
    })
    return { p, resolver, rechazar }
  }

  it('consulta con medio digital y monto > 0', async () => {
    const aptitudCobroCC = vi.fn(async () => exige)
    const c = crearConsultorAptitudCC({ aptitudCobroCC })
    expect(await c.consultar(7, 'QR', 500_000)).toEqual(exige)
    expect(aptitudCobroCC).toHaveBeenCalledWith(7, 'QR', 500_000)
  })

  it('efectivo o monto <= 0: no consulta y devuelve null', async () => {
    const aptitudCobroCC = vi.fn(async () => exige)
    const c = crearConsultorAptitudCC({ aptitudCobroCC })
    expect(await c.consultar(7, 'EFECTIVO', 500_000)).toBeNull()
    expect(await c.consultar(7, 'QR', 0)).toBeNull()
    expect(aptitudCobroCC).not.toHaveBeenCalled()
  })

  it('descarta la respuesta vieja si llegó otra consulta después', async () => {
    const d1 = diferido<AptitudCobroCC>()
    const d2 = diferido<AptitudCobroCC>()
    const aptitudCobroCC = vi.fn().mockReturnValueOnce(d1.p).mockReturnValueOnce(d2.p)
    const c = crearConsultorAptitudCC({ aptitudCobroCC })
    const primera = c.consultar(7, 'QR', 500_000)
    const segunda = c.consultar(7, 'QR', 499_999)
    d2.resolver(noExige)
    d1.resolver(exige) // llega tarde
    expect(await segunda).toEqual(noExige)
    expect(await primera).toBeNull()
  })

  it('si la consulta falla (offline) devuelve null y no corta el cobro', async () => {
    const aptitudCobroCC = vi.fn(async () => {
      throw new ErrorApi('sin_conexion', 'Sin conexión.', 0)
    })
    expect(await crearConsultorAptitudCC({ aptitudCobroCC }).consultar(7, 'QR', 500_000)).toBeNull()
  })
})
