// Ayudas de Playwright (make test-e2e). El backend lo levanta el webServer de
// playwright.config.ts con e2e/servidor.sh: binario con -tags e2e, datos en
// una carpeta temporal, 127.0.0.1:7171 y `pos-server e2e-semilla` con
// POS_E2E_PIN = PIN_E2E. Las specs comparten ese backend: reemparejar
// invalida la cookie de los otros contextos, por eso el config tiene que
// correr con workers: 1 (sin fullyParallel). T-PC1-08 (a).
//
// Desde T-PC1-09 (decisión 11): el inicio es la vista de caja
// (views/CajaPC.svelte, git mv de Inicio.svelte) con el título «Caja», con o
// sin turno abierto. Solo caja-apertura.spec.ts abre turno (corre primero por
// orden alfabético y en modo serial); las demás specs ven la caja con o sin
// turno según el orden, por eso esperan el título y no un texto de estado.
//
// Textos y roles que asumen las specs (plan T-PC1-08 a, "Frontend"):
//   Emparejar.svelte: campo con etiqueta "PIN" (type=password, inputmode=numeric)
//                     y botón "Emparejar"; el error muestra el mensaje del backend.
//   CajaPC.svelte:    título (heading) "Caja" (T-PC1-09).
//   IndicadorConexion: "Conectado" / "Sin conexión con el sistema. Reintentando…".
//
// Desde T-PC1-11 (RN-15, plan "Plan de pruebas", convención Playwright): la
// caja distingue el lector por velocidad (ráfaga a menos de
// lector_umbral_ms = 50 ms terminada en Enter, ≥ 4 caracteres). Las specs
// simulan el lector con escanearConLector (5 ms entre teclas + Enter) y a la
// persona con teclearHumano (120 ms entre teclas) o fill(); escribir de un
// tirón 4 o más caracteres + Enter sería una lectura.
import { expect, type Locator, type Page } from '@playwright/test'

export const PIN_E2E = process.env.POS_E2E_PIN ?? '7391'
export const ORIGEN = 'http://127.0.0.1:7171'

export const TXT_CONECTADO = 'Conectado'
export const TXT_SIN_CONEXION = 'Sin conexión con el sistema. Reintentando…'

/** Título de la vista de caja (con o sin turno abierto). T-PC1-09. */
export function tituloCaja(page: Page): Locator {
  return page.getByRole('heading', { name: 'Caja', exact: true })
}

export async function emparejar(page: Page, pin = PIN_E2E): Promise<void> {
  await page.getByLabel('PIN').fill(pin)
  await page.getByRole('button', { name: 'Emparejar' }).click()
}

/** Abre la interfaz sin sesión, empareja y espera la caja conectada. */
export async function abrirEmparejada(page: Page): Promise<void> {
  await page.goto('/')
  await expect(page.getByRole('button', { name: 'Emparejar' })).toBeVisible()
  await emparejar(page)
  await expect(tituloCaja(page)).toBeVisible()
  await expect(page.getByText(TXT_CONECTADO, { exact: true })).toBeVisible()
}

/** Milisegundos entre teclas del lector simulado (muy por debajo de 50 ms). */
export const MS_LECTOR = 5
/** Milisegundos entre teclas de una persona (muy por encima de 50 ms). */
export const MS_HUMANO = 120

/**
 * Simula una lectura del lector: `codigo` a 5 ms por tecla y Enter enseguida,
 * sobre el elemento que tenga el foco. Devuelve performance.now() justo antes
 * del Enter (para medir RNF-01 desde el Enter). RN-15. T-PC1-11.
 */
export async function escanearConLector(page: Page, codigo: string): Promise<number> {
  await page.keyboard.type(codigo, { delay: MS_LECTOR })
  const t = performance.now()
  await page.keyboard.press('Enter')
  return t
}

/** Escribe `texto` en `loc` como una persona (120 ms entre teclas). T-PC1-11. */
export async function teclearHumano(loc: Locator, texto: string): Promise<void> {
  await loc.pressSequentially(texto, { delay: MS_HUMANO })
}

/**
 * Cuenta los tonos de error (RF-31): audio.error() usa osciladores
 * 'sawtooth'. Llamar antes de page.goto. Lee el total con tonosError(page).
 * T-PC1-11.
 */
export async function contarTonosError(page: Page): Promise<void> {
  await page.addInitScript(() => {
    const w = window as unknown as { __tonosError: number }
    w.__tonosError = 0
    const original = OscillatorNode.prototype.start
    OscillatorNode.prototype.start = function (this: OscillatorNode, ...args: [number?]) {
      if (this.type === 'sawtooth') w.__tonosError++
      return original.apply(this, args)
    }
  })
}

export async function tonosError(page: Page): Promise<number> {
  return page.evaluate(() => (window as unknown as { __tonosError?: number }).__tonosError ?? 0)
}

// --- Datos de caja compartidos por las specs de caja (T-PC1-10, movidos acá en T-PC1-11) ---

export const EAN_COCA = '7790895000997'

/** Abre el turno por API si no hay (con $20.000) y espera el resumen. T-PC1-10. */
export async function asegurarTurnoAbierto(page: Page): Promise<void> {
  const res = await page.request.get('/api/caja/turno')
  expect(res.status()).toBe(200)
  const data = (await res.json()) as { turno: null | { id: number } }
  if (data.turno === null) {
    const ap = await page.request.post('/api/caja/turno/apertura', {
      headers: { Origin: ORIGEN },
      data: { fondo_fijo_centavos: 2_000_000 },
    })
    expect(ap.status()).toBe(201)
    await page.reload()
    await expect(tituloCaja(page)).toBeVisible()
    await expect(page.getByText(TXT_CONECTADO, { exact: true })).toBeVisible()
  }
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
}

/** Vacía el ticket en curso con Supr por API. T-PC1-10. */
export async function limpiarTicketSiExiste(page: Page): Promise<void> {
  for (;;) {
    const r = await page.request.get('/api/caja/ticket')
    if (r.status() !== 200) return
    const data = (await r.json()) as { venta: null | { items: Array<{ id: number }> } }
    if (!data.venta || data.venta.items.length === 0) return
    const item = data.venta.items[0]
    const s = await page.request.post(`/api/caja/ticket/items/${item.id}/supr`, {
      headers: { Origin: ORIGEN },
    })
    expect(s.status()).toBe(200)
  }
}

/** Da de alta «Coca-Cola 2.25L» ($1.500, EAN_COCA) si no existe. T-PC1-10. */
export async function asegurarCocaCola(page: Page): Promise<void> {
  const catsRes = await page.request.get('/api/categorias')
  expect(catsRes.status()).toBe(200)
  const cats = (await catsRes.json()) as Array<{ id: number; nombre: string }>
  const general = cats.find((c) => c.nombre === 'General') ?? cats[0]

  const prodsRes = await page.request.get('/api/productos')
  expect(prodsRes.status()).toBe(200)
  const prods = (await prodsRes.json()) as Array<{ id: number; nombre: string }>
  const existente = prods.find((p) => p.nombre === 'Coca-Cola 2.25L')
  if (existente) return

  const creado = await page.request.post('/api/productos', {
    headers: { Origin: ORIGEN },
    data: {
      referencia: null,
      nombre: 'Coca-Cola 2.25L',
      marca: null,
      categoria_id: general.id,
      proveedor_id: null,
      tipo: 'NORMAL',
      codigo_generico: null,
      plu: null,
      costo_centavos: 95_000,
      precio_venta_centavos: 150_000,
      precio_kg_centavos: null,
      margen_estimado_pb: null,
    },
  })
  expect(creado.status()).toBe(201)
  const prod = (await creado.json()) as { id: number }
  const cod = await page.request.post(`/api/productos/${prod.id}/codigos`, {
    headers: { Origin: ORIGEN },
    data: {
      codigo: EAN_COCA,
      unidades_por_pack: 1,
      precio_pack_centavos: null,
    },
  })
  expect([201, 409]).toContain(cod.status())
}
