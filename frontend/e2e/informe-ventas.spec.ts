// Informe básico de ventas (Alt+Z; T-PC1-22; RF-64, CP-42, RF-35, RN-15, HU-19).
// Fija, en ModalInformeVentas:
//   role="dialog" "Informe de ventas"; getByLabel('Desde'/'Hasta') (type=date, hoy);
//   role="tab" "Día" | "Medio" | "Producto" | "Rubro" (aria-selected), ←/→ cambian;
//   [data-testid="informe-neto"]; [data-testid="informe-tabla"] (<table>) con los
//   mismos encabezados, columnas, filas y orden que el CSV; botón "Descargar CSV".
//   La fecha se muestra DD/MM/AAAA; importes con formatearPantalla.
import { readFileSync } from 'node:fs'
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  MS_HUMANO,
  ORIGEN,
  TXT_CONECTADO,
  abrirEmparejada,
  asegurarProducto,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  limpiarTicketSiExiste,
  tonosError,
} from './ayudas'

const EAN = '7798001022026'
const hoy = () => new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date())

/** Iguala pantalla y CSV: "$1.234" = "1234,00", "07/12/2026" = "2026-12-07". */
function normalizar(celda: string): string {
  const s = celda.trim()
  const fecha = /^(\d{2})\/(\d{2})\/(\d{4})$/.exec(s)
  if (fecha) return `${fecha[3]}-${fecha[2]}-${fecha[1]}`
  const n = s.replace(/\$/g, '').replace(/\s?kg$/, '')
  if (/^-?\d{1,3}(\.\d{3})*(,\d+)?$|^-?\d+(,\d+)?$/.test(n)) {
    return String(Number(n.replace(/\./g, '').replace(',', '.')))
  }
  return s
}

async function filasPantalla(modal: Locator): Promise<string[][]> {
  const filas = await modal.getByTestId('informe-tabla').locator('tr').all()
  return Promise.all(filas.map(async (f) => (await f.locator('th, td').allInnerTexts()).map(normalizar)))
}

async function descargarCSV(page: Page, modal: Locator, vista: string): Promise<string[][]> {
  const [descarga] = await Promise.all([
    page.waitForEvent('download'),
    modal.getByRole('button', { name: 'Descargar CSV' }).click(),
  ])
  expect(descarga.suggestedFilename()).toBe(`ventas-${vista}-${hoy()}-a-${hoy()}.csv`)
  const texto = readFileSync(await descarga.path(), 'utf8')
  expect(texto.startsWith('﻿')).toBe(true)
  // Los nombres de las specs no llevan ";" ni comillas.
  return texto
    .slice(1)
    .trimEnd()
    .split('\r\n')
    .map((l) => l.split(';').map(normalizar))
}

async function netoAPI(page: Page): Promise<number> {
  const r = await page.request.get(`${ORIGEN}/api/informes/ventas?desde=${hoy()}&hasta=${hoy()}`)
  expect(r.status()).toBe(200)
  return ((await r.json()) as { neto_centavos: number }).neto_centavos
}

test('informe: CP-42 HU-19 cuatro vistas, CSV igual a la pantalla y seña fuera de las ventas', async ({ page }) => {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await asegurarProducto(page, { nombre: 'Arroz T22', precioCentavos: 230_000, codigos: [{ codigo: EAN }] })
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await expect(page.getByText(TXT_CONECTADO, { exact: true })).toBeVisible()
  const antes = await netoAPI(page)

  // Venta: Arroz $2.300 + seña $1.500 en efectivo.
  await escanearConLector(page, EAN)
  await expect(page.getByTestId('ticket-total')).toHaveText('$2.300')
  await page.getByTestId('btn-rapido-sena').click()
  const sena = page.getByRole('dialog', { name: 'Agregar seña' })
  await sena.getByLabel('Monto').fill('1500')
  await sena.getByLabel('Descripción').fill('Seña T22')
  await page.keyboard.press('Enter')
  await expect(page.getByTestId('ticket-total')).toHaveText('$3.800')
  const cobro = page.getByRole('dialog', { name: 'Cobrar venta' })
  for (const tecla of [' ', '1', 'j', 'Enter']) {
    await page.waitForTimeout(MS_HUMANO)
    await page.keyboard.press(tecla)
    if (tecla === ' ') await expect(cobro).toBeVisible()
  }
  await expect(cobro).toHaveCount(0)
  // RF-35: la seña no es venta.
  expect((await netoAPI(page)) - antes).toBe(230_000)

  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press('Alt+z')
  const modal = page.getByRole('dialog', { name: 'Informe de ventas' })
  await expect(modal).toBeVisible()
  await expect(page.getByTestId('indicador-modo')).toHaveText('MODAL')
  await expect(modal.getByLabel('Desde')).toHaveValue(hoy())
  await expect(modal.getByLabel('Hasta')).toHaveValue(hoy())
  const neto = await netoAPI(page)
  await expect
    .poll(async () => normalizar(await modal.getByTestId('informe-neto').innerText()))
    .toBe(String(neto / 100))

  // RN-15: el lector se ignora con aviso.
  const errores = await tonosError(page)
  await escanearConLector(page, EAN)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(errores)
  await expect(page.getByTestId('aviso-lector')).toHaveText('Cerrá esta ventana antes de escanear.')

  const tab = (name: string) => modal.getByRole('tab', { name, exact: true })
  await tab('Día').focus()
  for (const [i, [nombre, vista]] of [['Día', 'dia'], ['Medio', 'medio'], ['Producto', 'producto'], ['Rubro', 'rubro']].entries()) {
    if (i > 0) {
      await page.waitForTimeout(MS_HUMANO)
      await page.keyboard.press('ArrowRight')
    }
    await expect(tab(nombre)).toHaveAttribute('aria-selected', 'true')
    const csv = await descargarCSV(page, modal, vista)
    expect(csv.length, vista).toBeGreaterThan(1)
    expect(await filasPantalla(modal), vista).toEqual(csv)
    if (vista === 'medio') {
      const senas = csv.find((f) => f[0] === 'Señas y envases')
      expect(Number(senas?.[1])).toBeLessThan(0)
    }
    if (vista === 'producto') {
      expect(csv.map((f) => f[0])).toContain('Arroz T22')
      expect(csv.map((f) => f[0])).not.toContain('Seña T22')
    }
    // El botón se quedó con el foco: vuelve a la pestaña para las flechas.
    await tab(nombre).focus()
  }
  await page.keyboard.press('ArrowLeft')
  await expect(tab('Producto')).toHaveAttribute('aria-selected', 'true')
  // Año a medio tipear: ni consulta ni sonido de error.
  const consultas: string[] = []
  page.on('request', (r) => {
    if (r.url().includes('/api/informes/')) consultas.push(r.url())
  })
  const tonos = await tonosError(page)
  await modal.getByLabel('Desde').fill('0002-01-01')
  await expect(modal.getByRole('alert')).toHaveText('Completá las dos fechas.')
  expect(consultas).toEqual([])
  expect(await tonosError(page)).toBe(tonos)

  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('indicador-modo')).toHaveText('ESCANEO')
})
