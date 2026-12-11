// T-PC3-01 tanda 3. RF-09, RN-21, RNF-04: cliente de /api/fiscal/cuits.
// Contrato HTTP: fiscal/adaptadores/http/rutas_test.go.
//
// Contrato (lib/fiscalApi.ts):
//   crearClienteFiscal(api): {
//     listar(): Promise<{ entorno: string; cuits: CuitFiscal[] }>        // GET /api/fiscal/cuits
//     guardarDatos(cuit, datos, pin): Promise<void>                       // PUT /api/fiscal/cuits/{cuit}
//     cargarCertificado(cuit, certPem, clavePem, pin): Promise<void>      // POST .../certificado
//     probar(cuit): Promise<{ vence: string; entorno: string }>           // POST .../wsaa/probar, sin PIN
//   }
//   CuitFiscal: cuit, razonSocial, activo, domicilio, inicioActividades, iibb,
//   puntoVenta (number | null), categoria, certificado { estado, vence, diasRestantes, huella }.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteFiscal } from './fiscalApi'

const PIN = '7391'
// Los PEM se arman con la etiqueta como variable: no hay claves reales ni literales en el repo.
const pem = (etiqueta: string, cuerpo: string) => `-----BEGIN ${etiqueta}-----\n${cuerpo}\n-----END ${etiqueta}-----\n`
const CLAVE = pem('RSA PRIV' + 'ATE KEY', 'SECRETO-centinela-vitest')
const CERT = pem('CERTIFICATE', 'AAAA')

const FILA_JSON = {
  cuit: '20300000011', razon_social: 'Almacén con certificado por vencer', activo: true,
  domicilio: 'Mitre 123', inicio_actividades: '2019-03-01', iibb: '901-123456-7', punto_venta: 3, categoria: 'C',
  certificado: { estado: 'POR_VENCER', vence: '2027-01-09T12:00:00Z', dias_restantes: 29, huella: 'ab12' },
}

function armar(estado: number, cuerpo: unknown) {
  const f = vi.fn(async (_url: RequestInfo | URL, _init?: RequestInit) =>
    new Response(JSON.stringify(cuerpo), { status: estado, headers: { 'Content-Type': 'application/json' } }),
  )
  const api = crearApi({ fetch: f as unknown as typeof fetch })
  const llamada = () => {
    const [url, init] = f.mock.calls[0]
    return { url: String(url), metodo: init?.method, cuerpo: init?.body === undefined ? undefined : JSON.parse(String(init.body)) }
  }
  return { fiscal: crearClienteFiscal(api), llamada }
}

describe('cliente fiscal (RF-09, RN-21)', () => {
  it('lista los CUITs con sus datos, el certificado y el entorno como texto', async () => {
    const { fiscal, llamada } = armar(200, { entorno: 'falso', cuits: [FILA_JSON] })
    const r = await fiscal.listar()
    expect(llamada()).toMatchObject({ url: '/api/fiscal/cuits', metodo: 'GET' })
    expect(r.entorno).toBe('falso')
    expect(r.cuits[0]).toEqual({
      cuit: '20300000011', razonSocial: 'Almacén con certificado por vencer', activo: true,
      domicilio: 'Mitre 123', inicioActividades: '2019-03-01', iibb: '901-123456-7', puntoVenta: 3, categoria: 'C',
      certificado: { estado: 'POR_VENCER', vence: '2027-01-09T12:00:00Z', diasRestantes: 29, huella: 'ab12' },
    })
  })

  it('un CUIT sin certificado llega con vence null y sin días', async () => {
    const sin = { ...FILA_JSON, punto_venta: null, certificado: { estado: 'SIN_CERTIFICADO', vence: null, dias_restantes: 0, huella: '' } }
    const { fiscal } = armar(200, { entorno: 'falso', cuits: [sin] })
    const [c] = (await fiscal.listar()).cuits
    expect(c.puntoVenta).toBeNull()
    expect(c.certificado).toEqual({ estado: 'SIN_CERTIFICADO', vence: null, diasRestantes: 0, huella: '' })
  })

  it('guarda los datos con PIN (PUT, cuerpo en snake_case)', async () => {
    const { fiscal, llamada } = armar(200, { cuit: '20300000011' })
    await fiscal.guardarDatos('20300000011', {
      domicilio: 'Mitre 123', inicioActividades: '2019-03-01', iibb: '901-123456-7', puntoVenta: 3, categoria: 'C',
    }, PIN)
    expect(llamada()).toEqual({
      url: '/api/fiscal/cuits/20300000011', metodo: 'PUT',
      cuerpo: { domicilio: 'Mitre 123', inicio_actividades: '2019-03-01', iibb: '901-123456-7', punto_venta: 3, categoria: 'C', pin: PIN },
    })
  })

  it('el punto de venta vacío viaja como null', async () => {
    const { fiscal, llamada } = armar(200, { cuit: '20300000011' })
    await fiscal.guardarDatos('20300000011', { domicilio: '', inicioActividades: '', iibb: '', puntoVenta: null, categoria: '' }, PIN)
    expect(llamada().cuerpo).toMatchObject({ punto_venta: null, pin: PIN })
  })

  it('carga el certificado y la clave con PIN (POST)', async () => {
    const { fiscal, llamada } = armar(200, { cuit: '27300000024' })
    await fiscal.cargarCertificado('27300000024', CERT, CLAVE, PIN)
    expect(llamada()).toEqual({
      url: '/api/fiscal/cuits/27300000024/certificado', metodo: 'POST',
      cuerpo: { cert_pem: CERT, clave_pem: CLAVE, pin: PIN },
    })
  })

  it('un error 400 llega con el mensaje del backend y sin la clave ni el PIN (RNF-04)', async () => {
    const { fiscal } = armar(400, { error: { codigo: 'clave_con_frase', mensaje: 'La clave tiene frase: sacásela y probá de nuevo.' } })
    const e = await fiscal.cargarCertificado('27300000024', CERT, CLAVE, PIN).catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect((e as ErrorApi).message).toBe('La clave tiene frase: sacásela y probá de nuevo.')
    expect(JSON.stringify(e)).not.toContain('SECRETO-centinela-vitest')
    expect(JSON.stringify(e)).not.toContain(PIN)
  })

  it('probar la conexión no manda PIN y devuelve vencimiento y entorno', async () => {
    const { fiscal, llamada } = armar(200, { vence: '2026-12-12T03:00:00Z', entorno: 'falso' })
    expect(await fiscal.probar('20300000011')).toEqual({ vence: '2026-12-12T03:00:00Z', entorno: 'falso' })
    expect(llamada()).toEqual({ url: '/api/fiscal/cuits/20300000011/wsaa/probar', metodo: 'POST', cuerpo: {} })
  })

  it('probar con el CUIT dado de baja muestra el error del backend (409)', async () => {
    const { fiscal } = armar(409, { error: { codigo: 'cuit_de_baja', mensaje: 'Ese CUIT está dado de baja.' } })
    const e = await fiscal.probar('20300000011').catch((x: unknown) => x)
    expect((e as ErrorApi).codigo).toBe('cuit_de_baja')
    expect((e as ErrorApi).estado).toBe(409)
  })
})
