// T-DIS-01 Tanda 0 (caracterización, F2): filas de alLeer() de CajaPC.svelte en 1c8e6bc que
// no tenían prueba e2e: lectura con una operación de espera en vuelo (paso 7), ráfaga que
// empieza en V con el consultor ya abierto (paso 3) y lectura con la ayuda abierta (paso 2).
// Las demás filas (cobro, genérico, fondo, F11, consultor, alta rápida enviando, 3*) las cubren
// caja-modos, caja-busqueda, validacion-cobro y productos-etiquetas. La tabla de pasos es
// src/lib/testdata/lecturaCaja.casos.json.
// RN-15 CP-37 ADR-0013 F2 @PC-1 HU-01 T-DIS-01 "Lecturas ignoradas con aviso y sonido de error".
import { expect, test } from '@playwright/test'
import { EAN_COCA, escanearConLector, tonosError, limpiarTicketSiExiste } from './ayudas'
import {
  AVISO_MODAL,
  OSC_POR_SONIDO,
  TXT_ESPERA,
  cajaLista,
  capturarPosts,
  leerTabla,
  pausaHumana,
  postsA,
  tecla,
  ticketConCoca,
} from './caracterizacion-ayudas'

test.describe.configure({ mode: 'serial' })

interface Caso {
  id: string
  paso: number
  resultado: { tipo: string; aviso?: string; codigo?: string }
}
const CASOS = leerTabla<{ casos: Caso[] }>('lecturaCaja.casos.json').casos
const caso = (id: string): Caso => {
  const c = CASOS.find((x) => x.id === id)
  if (!c) throw new Error(`falta el caso ${id} en lecturaCaja.casos.json`)
  return c
}

// Paso 7 (caso 7-operandoEspera): F3 en vuelo → la lectura avisa «Esperá…», suena y no toca el ticket.
test('lectura: con F3 (poner en espera) en vuelo avisa «Esperá…», suena el error y el ticket no cambia', async ({ page }) => {
  const esperado = caso('7-operandoEspera').resultado
  expect(esperado).toEqual({ tipo: 'error', aviso: TXT_ESPERA })
  await cajaLista(page)
  await ticketConCoca(page)

  let liberar: () => void = () => {}
  const retenida = new Promise<void>((r) => (liberar = r))
  await page.route('**/api/caja/ticket/espera', async (route) => {
    if (route.request().method() !== 'POST') return route.continue()
    await retenida
    await route.continue()
  })
  const posts = capturarPosts(page)

  await tecla(page, 'F3')
  await expect.poll(() => postsA(posts, '/api/caja/ticket/espera').length).toBe(1)
  await pausaHumana(page)
  const antes = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('aviso-lector')).toHaveText(esperado.aviso!)
  await expect.poll(() => tonosError(page)).toBe(antes + OSC_POR_SONIDO)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  expect(postsA(posts, '/api/caja/ticket/escanear')).toEqual([])

  liberar()
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
  await page.unroute('**/api/caja/ticket/espera')

  // Se retoma el ticket en espera para no dejar basura (Q, Enter) y se vacía.
  await tecla(page, 'q')
  await expect(page.getByRole('dialog', { name: /espera/i })).toBeVisible()
  await tecla(page, 'Enter')
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await limpiarTicketSiExiste(page)
})

// Paso 3 (caso 3-consultor-con-V): la ráfaga arrancó en Escaneo con la V, que abrió el consultor.
// La lectura entera va al consultor sin esa letra y no toca el ticket (RF-30, límite de ADR 0013).
test('lectura: una ráfaga que empieza en V con el consultor ya abierto consulta sin la V', async ({ page }) => {
  const esperado = caso('3-consultor-con-V').resultado
  expect(esperado.tipo).toBe('consultor')
  await cajaLista(page)
  const posts = capturarPosts(page)

  await pausaHumana(page)
  await escanearConLector(page, `V${EAN_COCA}`)
  const consultor = page.locator('[role="dialog"][aria-labelledby="titulo-consultor"]')
  await expect(consultor).toBeVisible()
  await expect(consultor.getByLabel('Código')).toHaveValue(esperado.codigo!)
  await expect(page.getByTestId('aviso-lector')).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
  expect(postsA(posts, '/api/caja/ticket/escanear')).toEqual([])
  await tecla(page, 'Escape')
  await expect(consultor).toHaveCount(0)
})

// Paso 2 (caso 2-espera, ayuda): CP-37, la lectura con la ayuda abierta se ignora con aviso y sonido.
test('lectura: con la ayuda H abierta se ignora con el aviso de ventana y sonido de error', async ({ page }) => {
  const esperado = caso('2-espera').resultado
  expect(esperado.aviso).toBe(AVISO_MODAL)
  await cajaLista(page)
  await ticketConCoca(page)

  await tecla(page, 'h')
  const ayuda = page.locator('[role="dialog"][aria-labelledby="titulo-ayuda"]')
  await expect(ayuda).toBeVisible()
  await pausaHumana(page)
  const antes = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('aviso-lector')).toHaveText(esperado.aviso!)
  await expect.poll(() => tonosError(page)).toBe(antes + OSC_POR_SONIDO)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await expect(ayuda).toBeVisible()
  await tecla(page, 'Escape')
  await expect(ayuda).toHaveCount(0)
})
