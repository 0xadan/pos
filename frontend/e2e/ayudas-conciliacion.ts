// Ayudas de la conciliación del mes (T-PC5-08): el mismo arnés que cobros-recibidos-facturacion.spec.ts (cuenta MP con
// CUIT facturable, token falso «-recibidos-<n>», cobros por API) sin tocar esa spec, y el lector de ZIP del paquete.
import { join } from 'node:path'
import { DatabaseSync } from 'node:sqlite'
import { inflateRawSync } from 'node:zlib'
import { expect, type Page } from '@playwright/test'
import { CUIT_FACTURABLE, ORIGEN, PIN_E2E, prepararCuitFacturable } from './ayudas'

const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

/** Mes en curso de Buenos Aires, AAAA-MM. */
export function mesActualBA(ahora: Date = new Date()): string {
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(ahora).slice(0, 7)
}

/** Crea una cuenta MP Manual con CUIT facturable, `ver_cobros` y un token falso. Devuelve su id. */
export async function crearCuentaMPConCobros(page: Page, nombre: string, token: string): Promise<number> {
  const lista = await page.request.get('/api/cuits?incluir_bajas=1')
  const { cuits } = (await lista.json()) as { cuits: Array<{ cuit: string; activo: boolean }> }
  const cuit = cuits.find((c) => c.cuit === CUIT_FACTURABLE)
  if (!cuit) {
    const r = await page.request.post('/api/cuits', con({ cuit: CUIT_FACTURABLE, razon_social: 'Almacén Facturable', pin: PIN_E2E }))
    expect(r.status(), await r.text()).toBe(201)
  } else if (!cuit.activo) {
    await page.request.post(`/api/cuits/${CUIT_FACTURABLE}/reactivar`, con({ pin: PIN_E2E }))
  }
  await prepararCuitFacturable(page)
  const r = await page.request.post(
    '/api/cuentas-cobro',
    con({
      cuit: CUIT_FACTURABLE, tipo: 'MANUAL', nombre, alias: null, cvu: null, terminal_id: null,
      admite_transferencia: true, admite_qr: false, admite_tarjeta: false, pin: PIN_E2E,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  const id = ((await r.json()) as { cuenta: { id: number } }).cuenta.id
  const mp = await page.request.post(`/api/cuentas-cobro/${id}/mp`, con({ token, pin: PIN_E2E }))
  expect(mp.status(), await mp.text()).toBe(200)
  const cfg = await page.request.put(`/api/cuentas-cobro/${id}/cobros`, con({ ver_cobros: true, sonido_cobros: false, pin: PIN_E2E }))
  expect(cfg.status(), await cfg.text()).toBe(200)
  return id
}

/**
 * Las specs comparten el backend y el falso trae siempre los mismos montos: una venta anotada a mano por otra spec (igual
 * o parecida, RN-23) apartaría estos cobros. Se les pone un id externo en la base de la e2e, como a un pago ya cruzado.
 */
export function apartarPagosAnotadosAjenos(): void {
  const tmp = process.env.POS_E2E_TMP
  if (!tmp) throw new Error('POS_E2E_TMP no está definida (la fija playwright.config.ts)')
  const base = new DatabaseSync(join(tmp, 'pos-e2e-datos', 'pos.db'))
  try {
    base.exec('PRAGMA busy_timeout = 5000')
    base.exec(
      `UPDATE pago SET id_externo = 'e2e-ajeno-' || id
       WHERE aprobado_manual = 1 AND id_externo IS NULL AND medio IN ('TRANSFERENCIA', 'QR', 'TARJETA')`,
    )
  } finally {
    base.close()
  }
}

export async function actualizarCobros(page: Page): Promise<void> {
  const r = await page.request.post('/api/cobros-recibidos/actualizar', con({}))
  expect(r.status(), await r.text()).toBe(200)
}

export async function borrarCuentaMP(page: Page, id: number): Promise<void> {
  await page.request.post(`/api/cuentas-cobro/${id}/mp/quitar`, con({ pin: PIN_E2E }))
  await page.request.post(`/api/cuentas-cobro/${id}/baja`, con({ pin: PIN_E2E }))
}

/** Deja elegido el rubro de la cuenta (sin activar la facturación automática): lo pide «Facturar» a mano. */
export async function elegirRubroAlmacen(page: Page, cuentaId: number): Promise<void> {
  const rubros = (await (await page.request.get('/api/rubros')).json()) as Array<{ id: number; nombre: string }>
  const almacen = rubros.find((x) => x.nombre === 'Almacén')
  if (!almacen) throw new Error('rubro Almacén no encontrado')
  const r = await page.request.put(`/api/cuentas-cobro/${cuentaId}/facturacion`, con({ activo: false, rubro_id: almacen.id, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(200)
}

export async function facturarCobroPorApi(page: Page, cobroId: number): Promise<void> {
  const r = await page.request.post(`/api/cobros-recibidos/${cobroId}/facturar`, con({ pin: PIN_E2E, confirmar: true }))
  expect(r.status(), await r.text()).toBeLessThan(300)
}

export interface EntradaZip {
  nombre: string
  datos: Buffer
}

/** Lee un ZIP en memoria (directorio central; stored o deflate) sin dependencias. */
export function leerZip(zip: Buffer): EntradaZip[] {
  let fin = -1
  for (let i = zip.length - 22; i >= 0; i--) {
    if (zip.readUInt32LE(i) === 0x06054b50) {
      fin = i
      break
    }
  }
  if (fin < 0) throw new Error('no es un ZIP')
  const total = zip.readUInt16LE(fin + 10)
  let p = zip.readUInt32LE(fin + 16)
  const salida: EntradaZip[] = []
  for (let n = 0; n < total; n++) {
    if (zip.readUInt32LE(p) !== 0x02014b50) throw new Error('directorio central dañado')
    const metodo = zip.readUInt16LE(p + 10)
    const comprimido = zip.readUInt32LE(p + 20)
    const largoNombre = zip.readUInt16LE(p + 28)
    const largoExtra = zip.readUInt16LE(p + 30)
    const largoComentario = zip.readUInt16LE(p + 32)
    const local = zip.readUInt32LE(p + 42)
    const nombre = zip.subarray(p + 46, p + 46 + largoNombre).toString('utf8')
    const inicio = local + 30 + zip.readUInt16LE(local + 26) + zip.readUInt16LE(local + 28)
    const crudo = zip.subarray(inicio, inicio + comprimido)
    salida.push({ nombre, datos: metodo === 0 ? Buffer.from(crudo) : inflateRawSync(crudo) })
    p += 46 + largoNombre + largoExtra + largoComentario
  }
  return salida
}
