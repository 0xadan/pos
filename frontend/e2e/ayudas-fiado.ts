// Ayudas de las specs del panel de fiado (T-DIS-05, tanda 6, parte fiado). Aparte de e2e/ayudas.ts para no
// pisar el trabajo en paralelo de las otras partes de la tanda.
import { expect, type Locator, type Page } from '@playwright/test'
import { ORIGEN, TITULO_COBRO, teclearHumano } from './ayudas'

export const dialogoCobro = (page: Page): Locator => page.getByRole('dialog', { name: TITULO_COBRO })
export const dialogoCliente = (page: Page): Locator => page.getByRole('dialog', { name: 'Cliente de la venta' })

/** Da de alta un cliente con límite y saldo inicial (centavos) y devuelve su id. */
export async function crearClienteFiado(page: Page, nombre: string, limite: number, saldo: number): Promise<number> {
  const r = await page.request.post('/api/clientes', {
    headers: { Origin: ORIGEN },
    data: { nombre, telefono: null, doc_nro: null, limite_centavos: limite, saldo_inicial_centavos: saldo },
  })
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { cliente: { id: number } }).cliente.id
}

/** En el modal «Asignar cliente» ya abierto, busca por nombre y asigna el primero con Enter. */
export async function elegirEnAsignar(page: Page, nombre: string): Promise<void> {
  const w = dialogoCliente(page)
  await expect(w).toBeVisible()
  await teclearHumano(w.getByLabel('Buscar cliente'), nombre)
  await expect(w.getByTestId('cliente-opcion').first()).toContainText(nombre)
  await page.keyboard.press('Enter')
  await expect(w).toHaveCount(0)
}

/** Asigna el cliente con W, abre el cobro con Espacio y toca «Fiado» en la lista de medios. */
export async function abrirCobroFiado(page: Page, nombre: string): Promise<Locator> {
  await page.waitForTimeout(150)
  await page.keyboard.press('w')
  await elegirEnAsignar(page, nombre)
  await page.waitForTimeout(150)
  await page.keyboard.press(' ')
  const d = dialogoCobro(page)
  await expect(d).toBeVisible()
  await d.getByTestId('medio-fiado').click()
  await expect(d.getByTestId('cobro-fiado')).toBeVisible()
  return d
}
