// T-DIS-01 Tanda 0: ayudas de las specs caracterizacion-*.spec.ts. No es una spec
// (no termina en .spec.ts) y no toca e2e/ayudas.ts. Todo se calculó mirando
// CajaPC.svelte, ModalCobro.svelte y ModalConsultarVentas.svelte en 1c8e6bc.
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { expect, type Page } from '@playwright/test'
import {
  EAN_COCA,
  MS_HUMANO,
  ORIGEN,
  abrirEmparejada,
  asegurarCocaCola,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  limpiarTicketSiExiste,
  tituloCaja,
} from './ayudas'

export const AVISO_MODAL = 'Cerrá esta ventana antes de escanear.'
export const AVISO_COBRO = 'Terminá el cobro antes de escanear'
export const TXT_ESPERA = 'Esperá un momento y volvé a escanear.'

/**
 * audio.error() y audio.ok() suenan dos notas (dos osciladores): `contarTonosError` y
 * `contarTonosOk` de ayudas.ts suman 2 por cada sonido. Un «tono» = OSC_POR_SONIDO.
 */
export const OSC_POR_SONIDO = 2

/** Lee una tabla de src/lib/testdata (el e2e corre siempre desde frontend/). */
export function leerTabla<T>(archivo: string): T {
  return JSON.parse(readFileSync(join(process.cwd(), 'src', 'lib', 'testdata', archivo), 'utf8')) as T
}

/** Pausa de persona entre dos teclas (más que lector_umbral_ms). */
export async function pausaHumana(page: Page): Promise<void> {
  await page.waitForTimeout(MS_HUMANO)
}

/** Aprieta una tecla después de una pausa de persona (para que no cuente como ráfaga). */
export async function tecla(page: Page, t: string): Promise<void> {
  await pausaHumana(page)
  await page.keyboard.press(t)
}

export interface PostCapturado {
  ruta: string
  cuerpo: unknown
}

/** Registra los POST que salen de la página (ruta y cuerpo JSON). */
export function capturarPosts(page: Page): PostCapturado[] {
  const out: PostCapturado[] = []
  page.on('request', (r) => {
    if (r.method() !== 'POST') return
    let cuerpo: unknown
    try {
      cuerpo = r.postDataJSON()
    } catch {
      cuerpo = r.postData()
    }
    out.push({ ruta: new URL(r.url()).pathname, cuerpo })
  })
  return out
}

/** Los POST capturados a una ruta dada (para afirmar que no salió ninguno). */
export function postsA(posts: PostCapturado[], ruta: string): PostCapturado[] {
  return posts.filter((p) => p.ruta === ruta)
}

/** Caja emparejada, con turno, Coca-Cola en el catálogo y ticket vacío; cuenta tonos de error. */
export async function cajaLista(page: Page): Promise<void> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await expect(page.getByLabel('Código')).toBeFocused()
}

/** La página pasa a creer que no hay turno (GET /api/caja/turno simulado {"turno":null}). */
export async function simularSinTurno(page: Page): Promise<void> {
  await page.route('**/api/caja/turno', (r) =>
    r.fulfill({ status: 200, contentType: 'application/json', body: '{"turno":null}' }),
  )
  await page.reload()
  await expect(tituloCaja(page)).toBeVisible()
  await expect(page.getByText('El turno está cerrado')).toBeVisible()
}

/** Agrega una Coca-Cola con el lector y espera $1.500. */
export async function ticketConCoca(page: Page): Promise<void> {
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
}

/** id del elemento con el foco (F7: después de cerrar, vuelve a campo-codigo). */
export async function idEnFoco(page: Page): Promise<string> {
  return page.evaluate(() => document.activeElement?.id ?? '')
}

export const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

/** Crea una cuenta de cobro Manual (con PIN) y devuelve su id. */
export async function crearCuenta(
  page: Page,
  d: { cuit: string; nombre: string; transferencia?: boolean; qr?: boolean; tarjeta?: boolean },
  pin: string,
): Promise<number> {
  const r = await page.request.post(
    '/api/cuentas-cobro',
    con({
      cuit: d.cuit,
      tipo: 'MANUAL',
      nombre: d.nombre,
      alias: null,
      cvu: null,
      terminal_id: null,
      admite_transferencia: d.transferencia ?? false,
      admite_qr: d.qr ?? false,
      admite_tarjeta: d.tarjeta ?? false,
      pin,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { cuenta: { id: number } }).cuenta.id
}

export async function bajaCuenta(page: Page, id: number, pin: string): Promise<void> {
  await page.request.post(`/api/cuentas-cobro/${id}/baja`, con({ pin }))
}
