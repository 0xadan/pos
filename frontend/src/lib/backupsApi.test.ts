// T-PC4-03 (b). RF-25 RN-07 CP-19 @PC-4 HU-06: cliente de /api/backups (rutas.go del módulo backups).
// El PIN y el secreto de cliente viajan solo en el cuerpo del pedido: el cliente no los guarda.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi, crearApi } from './api'
import { crearClienteBackups, type BackupJSON, type EstadoDriveJSON, type EstadoFraseJSON } from './backupsApi'

const PIN = '7391'
const SECRETO = 'GOCSPX-secreto-de-prueba'

function armar(estado: number, cuerpo?: unknown) {
  const f = vi.fn(
    async (_url: RequestInfo | URL, _init?: RequestInit) =>
      new Response(cuerpo === undefined ? null : JSON.stringify(cuerpo), {
        status: estado,
        headers: { 'Content-Type': 'application/json' },
      }),
  )
  const api = crearApi({ fetch: f as unknown as typeof fetch })
  const llamada = () => {
    const [url, init] = f.mock.calls[0]
    return { url: String(url), metodo: init?.method, cuerpo: init?.body === undefined ? undefined : JSON.parse(String(init.body)) }
  }
  return { backups: crearClienteBackups(api), llamada }
}

const ESTADO: EstadoDriveJSON = {
  estado: 'DESCONECTADA',
  tiene_cliente: true,
  conexion: { codigo_usuario: 'FALS-OK12', url_verificacion: 'https://www.google.com/device', vence_en: '2026-12-15T01:10:00Z' },
}

const FILA: BackupJSON = {
  id: 7,
  turno_id: 214,
  estado: 'CREADO',
  archivo: 'backup-214.pos',
  en_disco: true,
  tamano_bytes: 3_355_443,
  error: '',
  creado_en: '2026-12-15T00:40:00Z',
  subida: { estado: 'PENDIENTE', ultimo_error: 'sin_red', intentos: 1, proximo_intento: '2026-12-15T00:52:00Z', subido_en: null },
}

describe('cliente de backups (RF-25)', () => {
  it('estadoDrive: GET /api/backups/drive y campos en camelCase', async () => {
    const { backups, llamada } = armar(200, ESTADO)
    const r = await backups.estadoDrive()
    expect(llamada()).toEqual({ url: '/api/backups/drive', metodo: 'GET', cuerpo: undefined })
    expect(r).toEqual({
      estado: 'DESCONECTADA',
      tieneCliente: true,
      conexion: { codigoUsuario: 'FALS-OK12', urlVerificacion: 'https://www.google.com/device', venceEn: '2026-12-15T01:10:00Z' },
    })
  })

  it('estadoDrive sin conexión en curso: conexion null', async () => {
    const { backups } = armar(200, { estado: 'CONECTADA', tiene_cliente: true, conexion: null })
    expect((await backups.estadoDrive()).conexion).toBeNull()
  })

  it('conectar con datos: POST con pin, client_id y client_secret; devuelve la conexión del 202', async () => {
    const { backups, llamada } = armar(202, ESTADO.conexion)
    const c = await backups.conectar(PIN, { clientId: 'id.apps.googleusercontent.com', clientSecret: SECRETO })
    expect(llamada()).toEqual({
      url: '/api/backups/drive/conectar',
      metodo: 'POST',
      cuerpo: { pin: PIN, client_id: 'id.apps.googleusercontent.com', client_secret: SECRETO },
    })
    expect(c).toEqual({ codigoUsuario: 'FALS-OK12', urlVerificacion: 'https://www.google.com/device', venceEn: '2026-12-15T01:10:00Z' })
  })

  it('conectar con los datos guardados: solo el pin', async () => {
    const { backups, llamada } = armar(202, ESTADO.conexion)
    await backups.conectar(PIN)
    expect(llamada().cuerpo).toEqual({ pin: PIN })
    expect(llamada().cuerpo).not.toHaveProperty('client_id')
    expect(llamada().cuerpo).not.toHaveProperty('client_secret')
  })

  it('conectar: el error trae su código y el mensaje del backend', async () => {
    const { backups } = armar(400, { error: { codigo: 'cliente_rechazado', mensaje: 'Google no aceptó esos datos. Revisalos.' } })
    const e = await backups.conectar(PIN, { clientId: 'x', clientSecret: 'y' }).catch((x: unknown) => x)
    expect(e).toBeInstanceOf(ErrorApi)
    expect((e as ErrorApi).codigo).toBe('cliente_rechazado')
    expect((e as ErrorApi).message).toBe('Google no aceptó esos datos. Revisalos.')
  })

  it('cancelarConexion: POST /api/backups/drive/conectar/cancelar sin cuerpo (204)', async () => {
    const { backups, llamada } = armar(204)
    await backups.cancelarConexion()
    expect(llamada()).toEqual({ url: '/api/backups/drive/conectar/cancelar', metodo: 'POST', cuerpo: undefined })
  })

  it('desconectar: POST con el pin (204)', async () => {
    const { backups, llamada } = armar(204)
    await backups.desconectar(PIN)
    expect(llamada()).toEqual({ url: '/api/backups/drive/desconectar', metodo: 'POST', cuerpo: { pin: PIN } })
  })

  it('listar: GET /api/backups?limite=10 y filas en camelCase', async () => {
    const { backups, llamada } = armar(200, { backups: [FILA, { ...FILA, id: 6, estado: 'FALLIDO', en_disco: false, subida: null }] })
    const r = await backups.listar()
    expect(llamada()).toEqual({ url: '/api/backups?limite=10', metodo: 'GET', cuerpo: undefined })
    expect(r).toHaveLength(2)
    expect(r[0]).toEqual({
      id: 7,
      turnoId: 214,
      estado: 'CREADO',
      archivo: 'backup-214.pos',
      enDisco: true,
      tamanoBytes: 3_355_443,
      error: '',
      creadoEn: '2026-12-15T00:40:00Z',
      subida: { estado: 'PENDIENTE', ultimoError: 'sin_red', intentos: 1, proximoIntento: '2026-12-15T00:52:00Z', subidoEn: null },
    })
    expect(r[1].subida).toBeNull()
    expect(r[1].enDisco).toBe(false)
  })

  it('listar con lista nula: vacía', async () => {
    const { backups } = armar(200, { backups: null })
    expect(await backups.listar()).toEqual([])
  })

  it('reintentar: POST /api/backups/{id}/reintentar (204)', async () => {
    const { backups, llamada } = armar(204)
    await backups.reintentar(7)
    expect(llamada()).toEqual({ url: '/api/backups/7/reintentar', metodo: 'POST', cuerpo: undefined })
  })

  it('el PIN y el secreto no quedan guardados en el cliente', async () => {
    const { backups } = armar(202, ESTADO.conexion)
    await backups.conectar(PIN, { clientId: 'id', clientSecret: SECRETO })
    const visto = JSON.stringify(Object.entries(backups).map(([k, v]) => [k, typeof v === 'function' ? 'fn' : v]))
    expect(visto).not.toContain(PIN)
    expect(visto).not.toContain(SECRETO)
  })

  // T-PC6-14 tanda 1 (RNF-04, RN-21, CP-44): frase del backup.
  it('estadoFrase: GET /api/backups/frase mapea cargada y cargada_en', async () => {
    const cuerpo: EstadoFraseJSON = { cargada: true, cargada_en: '2026-12-15T12:00:00Z' }
    const { backups, llamada } = armar(200, cuerpo)
    expect(await backups.estadoFrase()).toEqual({ cargada: true, cargadaEn: '2026-12-15T12:00:00Z' })
    expect(llamada()).toEqual({ url: '/api/backups/frase', metodo: 'GET', cuerpo: undefined })
  })

  it('estadoFrase sin cargar: cargadaEn nulo', async () => {
    const { backups } = armar(200, { cargada: false, cargada_en: null })
    expect(await backups.estadoFrase()).toEqual({ cargada: false, cargadaEn: null })
  })

  it('cargarFrase: POST con pin, frase y confirmacion (204)', async () => {
    const { backups, llamada } = armar(204)
    await backups.cargarFrase({ pin: PIN, frase: 'caballo verde', confirmacion: 'caballo verde' })
    expect(llamada()).toEqual({ url: '/api/backups/frase', metodo: 'POST', cuerpo: { pin: PIN, frase: 'caballo verde', confirmacion: 'caballo verde' } })
  })

  it('cargarFrase: errores con su código y mensaje', async () => {
    for (const [estado, codigo] of [
      [400, 'frase_vacia'],
      [400, 'frases_distintas'],
      [400, 'frase_invalida'],
      [403, 'pin_incorrecto'],
    ] as const) {
      const { backups } = armar(estado, { error: { codigo, mensaje: 'x' } })
      const e = await backups.cargarFrase({ pin: PIN, frase: 'a', confirmacion: 'a' }).catch((x: unknown) => x)
      expect(e).toBeInstanceOf(ErrorApi)
      expect((e as ErrorApi).codigo).toBe(codigo)
    }
  })

  it('la frase y el PIN no quedan guardados en el cliente', async () => {
    const { backups } = armar(204)
    await backups.cargarFrase({ pin: PIN, frase: 'frase-secreta-e2e', confirmacion: 'frase-secreta-e2e' })
    const visto = JSON.stringify(Object.entries(backups).map(([k, v]) => [k, typeof v === 'function' ? 'fn' : v]))
    expect(visto).not.toContain('frase-secreta-e2e')
    expect(visto).not.toContain(PIN)
  })
})
