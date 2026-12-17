// T-DIS-04, carril C — cierres e informe (Declaración, Cierre Z, Cierre X, Reimprimir cierre, Informe): los modales como el lienzo
// (docs/tareas/T-DIS-04/01-relevamiento.md §11–13 y §20). Archivo del carril C: solo lo edita ese carril. Textos y ayudantes
// en e2e/ayudas.ts (solo lectura para los carriles; si falta algo, lo agrega el integrador).
// RF-20, RN-22, RF-64, CP-42, CP-45, @PC-1. Contrato de pantalla:
//   - F2 y Z arrancan con «Contá el efectivo del cajón»: tabla por billete ($20.000 … $100 y Monedas, decisión 7), «Contado»
//     con la suma; Enter / ↓ pasan a la fila siguiente, ↑ a la anterior. Al backend va solo el total (sin API nueva).
//   - F2: «Declarar»; Z: «Seguir» → «Cierre del turno» con «Ventas por medio», «Efectivo en el cajón» («Debería haber»),
//     Declarado, Diferencia («Faltan $300»), «Solo imprimir (cierre X)» (solo imprime, decisión 9) y «Cerrar turno (cierre Z)».
//   - X aparte (arqueo ciego, maestro §10): las tarjetas sin «Debería haber», «Imprimir», nota «No cierra el turno.».
//   - F6: «Cierres», filas tipo Espera con «Enviar resumen» y «Reimprimir» por fila (T-PC4-04).
//   - Informe: segmentado Por día / Por medio / Por producto / Por rubro, píldoras Hoy / Ayer / Esta semana + «Otro rango»,
//     «Vendido hoy», «Ventas», «Ticket promedio» (de la API), barras sin style=, «Descargar CSV» e «Imprimir».
import { expect, test, type Locator, type Page } from '@playwright/test'
import {
  BOTON_CERRAR_TURNO,
  BOTON_DECLARAR,
  BOTON_DESCARGAR_CSV,
  BOTON_IMPRIMIR,
  BOTON_REIMPRIMIR,
  BOTON_SEGUIR,
  BOTON_SOLO_IMPRIMIR_X,
  DENOMINACIONES,
  FRASE_BACKUP_E2E,
  LABEL_FRASE_BACKUP,
  MS_HUMANO,
  NOMBRE_CERRAR_MODAL,
  ORIGEN,
  PESTANAS_INFORME,
  PILDORAS_PERIODO,
  TITULO_CIERRE_X,
  TITULO_CIERRE_Z,
  TITULO_DECLARACION,
  TITULO_INFORME,
  TITULO_REIMPRIMIR_CIERRE,
  TITULO_ARQUEO,
  EAN_COCA,
  abrirEmparejada,
  asegurarTurnoAbierto,
  contarTonosError,
  elegirOtroRango,
  escanearConLector,
  tonosError,
  terminarZ,
  esperarConectada,
  limpiarTicketSiExiste,
} from './ayudas'

test.use({ actionTimeout: 15_000 })
test.describe.configure({ mode: 'serial' })


interface Post {
  ruta: string
  cuerpo: unknown
}

function capturarPosts(page: Page): Post[] {
  const posts: Post[] = []
  page.on('request', (r) => {
    if (r.method() !== 'POST') return
    const ruta = new URL(r.url()).pathname
    let cuerpo: unknown
    try {
      cuerpo = r.postDataJSON()
    } catch {
      cuerpo = r.postData()
    }
    posts.push({ ruta, cuerpo })
  })
  return posts
}

async function cajaLista(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
  await expect(page.getByLabel('Código')).toBeFocused()
}

async function tecla(page: Page, t: string): Promise<void> {
  await page.waitForTimeout(MS_HUMANO)
  await page.keyboard.press(t)
}

function campoBillete(modal: Locator, rotulo: string): Locator {
  return modal.getByLabel(rotulo === 'Monedas' ? 'Monedas' : `Billetes de ${rotulo}`, { exact: true })
}

test('carril C: F2 cuenta por billete como el lienzo y manda solo el total', async ({ page }) => {
  await cajaLista(page)
  const posts = capturarPosts(page)
  await tecla(page, 'F2')
  const modal = page.getByRole('dialog', { name: TITULO_DECLARACION })
  await expect(modal).toBeVisible()
  await expect(modal.getByText('Anotá cuántos billetes hay de cada uno.')).toBeVisible()
  await expect(modal.getByTestId('conteo-fila')).toHaveCount(DENOMINACIONES.length)
  for (const [i, d] of DENOMINACIONES.entries()) await expect(modal.getByTestId('conteo-fila').nth(i)).toContainText(d)
  await expect(modal.getByRole('button', { name: NOMBRE_CERRAR_MODAL })).toBeVisible()
  await expect(modal.getByRole('button', { name: BOTON_DECLARAR })).toBeVisible()
  await expect(modal.getByRole('button', { name: /Esc|Enter/ })).toHaveCount(0)
  await expect(modal.getByTestId('conteo-contado')).toHaveText('$0')

  // Enter y ↓ pasan a la fila siguiente; ↑ vuelve.
  const veinte = campoBillete(modal, '$20.000')
  await expect(veinte).toBeFocused()
  await page.keyboard.type('5')
  await expect(modal.getByTestId('conteo-fila').first()).toContainText('$100.000')
  await tecla(page, 'Enter')
  await expect(campoBillete(modal, '$10.000')).toBeFocused()
  await page.keyboard.type('1')
  await tecla(page, 'ArrowDown')
  await expect(campoBillete(modal, '$5.000')).toBeFocused()
  await tecla(page, 'ArrowUp')
  await expect(campoBillete(modal, '$10.000')).toBeFocused()
  await campoBillete(modal, '$2.000').fill('1')
  await campoBillete(modal, 'Monedas').fill('350,50')
  await expect(modal.getByTestId('conteo-contado')).toHaveText('$112.350,50')

  // Una cantidad que no se entiende no deja declarar.
  await campoBillete(modal, '$500').fill('2,5')
  await modal.getByRole('button', { name: BOTON_DECLARAR }).click()
  await expect(modal.getByRole('alert')).toBeVisible()
  expect(posts.filter((p) => p.ruta.includes('cierre-z'))).toEqual([])
  await campoBillete(modal, '$500').fill('')

  await modal.getByRole('button', { name: BOTON_DECLARAR }).click()
  const resultado = page.getByRole('dialog', { name: TITULO_ARQUEO })
  await expect(resultado).toBeVisible()
  await expect(resultado.getByTestId('declaracion-contado')).toHaveText('$112.350,50')
  expect(posts.filter((p) => p.ruta === '/api/caja/turno/cierre-z/previa').map((p) => p.cuerpo)).toEqual([
    { contado_efectivo_centavos: 11_235_050 },
  ])
  await tecla(page, 'Enter')
  await expect(resultado).toHaveCount(0)
  await expect(page.getByTestId('indicador-modo')).toHaveText('ESCANEO')
})

test('carril C: X es arqueo ciego con el marco del Z', async ({ page }) => {
  await cajaLista(page)
  const posts = capturarPosts(page)
  await tecla(page, 'x')
  const modal = page.getByRole('dialog', { name: TITULO_CIERRE_X })
  await expect(modal).toBeVisible()
  await expect(modal.getByText('Ventas por medio', { exact: true })).toBeVisible()
  await expect(modal.getByText('Movimientos del turno', { exact: true })).toBeVisible()
  await expect(modal.getByText(/Total vendido · \d+ ventas?/)).toBeVisible()
  await expect(modal.getByText('No cierra el turno.')).toBeVisible()
  // Arqueo ciego: nada de esperado, declarado ni diferencia.
  await expect(modal.getByText(/Debería haber|Declarado|Diferencia/)).toHaveCount(0)
  const caja = await modal.boundingBox()
  expect(caja?.width).toBe(980)
  await modal.getByRole('button', { name: BOTON_IMPRIMIR, exact: true }).click()
  await expect(modal).toHaveCount(0)
  expect(posts.filter((p) => p.ruta === '/api/caja/turno/cierre-x').map((p) => (p.cuerpo as { imprimir: boolean }).imprimir)).toEqual([
    false,
    true,
  ])
})

/** Turno nuevo por API (sin lotes de tarjeta de otras specs: con lotes el foco arranca en el primero). */
async function turnoLimpio(page: Page): Promise<void> {
  await limpiarTicketSiExiste(page)
  const t = (await (await page.request.get('/api/caja/turno')).json()) as { turno: null | { id: number } }
  if (t.turno !== null) {
    const pv = await page.request.post('/api/caja/turno/cierre-z/previa', { headers: { Origin: ORIGEN }, data: { contado_efectivo_centavos: 0 } })
    expect(pv.status(), await pv.text()).toBe(200)
    const esperado = ((await pv.json()) as { esperado_efectivo_centavos: number }).esperado_efectivo_centavos
    const z = await page.request.post('/api/caja/turno/cierre-z', {
      headers: { Origin: ORIGEN },
      data: { contado_efectivo_centavos: Math.max(esperado, 0), esperado_visto_centavos: esperado },
    })
    expect(z.status(), await z.text()).toBe(200)
  }
  const ap = await page.request.post('/api/caja/turno/apertura', { headers: { Origin: ORIGEN }, data: { fondo_fijo_centavos: 2_000_000 } })
  expect(ap.status(), await ap.text()).toBe(201)
}

test('carril C: Z como el lienzo, solo imprimir el X y cerrar el turno', async ({ page }) => {
  await contarTonosError(page)
  await cajaLista(page)
  await turnoLimpio(page)
  await page.reload()
  await esperarConectada(page)
  await expect(page.getByLabel('Código')).toBeFocused()
  const posts = capturarPosts(page)
  await tecla(page, 'z')
  const conteo = page.getByRole('dialog', { name: TITULO_DECLARACION })
  await expect(conteo).toBeVisible()
  await expect(conteo.getByRole('button', { name: BOTON_SEGUIR })).toBeVisible()
  const esperado = (await (await page.request.get('/api/caja/turno/efectivo-esperado')).json()) as { esperado_efectivo_centavos: number }
  // Declara $300 menos de lo esperado (en monedas, para no depender de los billetes).
  const contado = Math.max(esperado.esperado_efectivo_centavos - 30_000, 0)
  await campoBillete(conteo, 'Monedas').fill(String(contado / 100).replace('.', ','))
  await tecla(page, 'Enter')

  const z = page.getByRole('dialog', { name: TITULO_CIERRE_Z })
  await expect(z).toBeVisible()
  const caja = await z.boundingBox()
  expect(caja?.width).toBe(980)
  expect(caja?.height).toBe(660)
  await expect(z.getByText('Ventas por medio', { exact: true })).toBeVisible()
  await expect(z.getByText('Efectivo en el cajón', { exact: true })).toBeVisible()
  for (const m of ['Efectivo', 'Transferencia', 'QR', 'Tarjeta', 'Fiado']) await expect(z.getByTestId(`cierre-medio-${m}`)).toBeVisible()
  await expect(z.getByTestId('declaracion-esperado')).toBeVisible()
  await expect(z.getByText('Debería haber')).toBeVisible()
  await expect(z.getByText('Declarado', { exact: true })).toBeVisible()
  if (esperado.esperado_efectivo_centavos >= 30_000) await expect(z.getByTestId('declaracion-diferencia')).toHaveText('Faltan $300')
  await expect(z.getByText('Cerrar el turno no se puede deshacer.')).toBeVisible()

  // Solo imprimir (cierre X): imprime y no cierra.
  await z.getByRole('button', { name: BOTON_SOLO_IMPRIMIR_X }).click()
  await expect(z.getByRole('status')).toHaveText('Cierre X impreso.')
  await expect(z).toBeVisible()
  expect(posts.filter((p) => p.ruta === '/api/caja/turno/cierre-x').map((p) => (p.cuerpo as { imprimir: boolean }).imprimir)).toEqual([true])

  // Esc vuelve al conteo con lo escrito.
  await tecla(page, 'Escape')
  await expect(conteo).toBeVisible()
  await expect(campoBillete(conteo, 'Monedas')).not.toHaveValue('')
  await conteo.getByRole('button', { name: BOTON_SEGUIR }).click()
  await expect(z).toBeVisible()

  // Seguridad del Z: la frase es la única barrera. Esc la borra; Enter cierra solo desde la frase escrita.
  await expect(z.getByLabel(LABEL_FRASE_BACKUP)).toBeFocused()
  await z.getByLabel(LABEL_FRASE_BACKUP).fill(FRASE_BACKUP_E2E)
  await tecla(page, 'Escape')
  await expect(conteo).toBeVisible()
  await campoBillete(conteo, 'Monedas').focus()
  await tecla(page, 'Enter')
  await expect(z).toBeVisible()
  await expect(z.getByLabel(LABEL_FRASE_BACKUP)).toHaveValue('')
  await tecla(page, 'Enter')
  await expect(z.getByRole('alert')).toHaveText('Ingresá la frase del Dueño para crear el backup.')
  await expect(z).toBeVisible()
  // Con la frase escrita pero el foco fuera de ella, Enter no cierra: lleva el foco a la frase.
  await z.getByLabel(LABEL_FRASE_BACKUP).fill(FRASE_BACKUP_E2E)
  await z.focus()
  await tecla(page, 'Enter')
  await expect(z.getByLabel(LABEL_FRASE_BACKUP)).toBeFocused()
  await expect(z).toBeVisible()
  expect(posts.filter((p) => p.ruta === '/api/caja/turno/cierre-z')).toEqual([])
  await z.getByLabel(LABEL_FRASE_BACKUP).fill('')

  // Sin frase, el botón tampoco cierra.
  await z.getByRole('button', { name: BOTON_CERRAR_TURNO }).click()
  await expect(z.getByRole('alert')).toHaveText('Ingresá la frase del Dueño para crear el backup.')
  await z.getByLabel(LABEL_FRASE_BACKUP).fill(FRASE_BACKUP_E2E)

  // T-DIS-04 F4 (RN-15): una lectura del lector con el foco en la frase ya escrita no la ensucia ni cierra el turno.
  await expect(z.getByLabel(LABEL_FRASE_BACKUP)).toBeFocused()
  await page.waitForTimeout(MS_HUMANO)
  const tonos = await tonosError(page)
  await escanearConLector(page, EAN_COCA)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(tonos)
  await page.waitForTimeout(300)
  await expect(z).toBeVisible()
  await expect(z.getByLabel(LABEL_FRASE_BACKUP)).toHaveValue(FRASE_BACKUP_E2E)
  expect(posts.filter((p) => p.ruta === '/api/caja/turno/cierre-z')).toEqual([])

  await z.getByRole('button', { name: BOTON_CERRAR_TURNO }).click()
  await terminarZ(z)
  await expect(page.getByText('Sin turno abierto')).toBeVisible()
  expect(posts.filter((p) => p.ruta === '/api/caja/turno/cierre-z').map((p) => (p.cuerpo as { contado_efectivo_centavos: number }).contado_efectivo_centavos)).toEqual([
    contado,
  ])
})

test('carril C: F6 lista los cierres como filas de Espera con Reimprimir', async ({ page }) => {
  await abrirEmparejada(page)
  await esperarConectada(page)
  const l = (await (await page.request.get('/api/caja/cierres?limite=10')).json()) as Array<{ turno_id: number }>
  const posts = capturarPosts(page)
  await tecla(page, 'F6')
  const modal = page.getByRole('dialog', { name: TITULO_REIMPRIMIR_CIERRE })
  await expect(modal).toBeVisible()
  const caja = await modal.boundingBox()
  expect(caja?.width).toBe(780)
  if (l.length === 0) {
    await expect(modal.getByText('Todavía no hay cierres.')).toBeVisible()
    return
  }
  const filas = modal.getByTestId('cierre-fila')
  await expect(filas).toHaveCount(Math.min(l.length, 10))
  await expect(filas.first()).toContainText(`Nº ${l[0].turno_id}`)
  await expect(filas.first()).toContainText('Abrió')
  await filas.first().getByRole('button', { name: BOTON_REIMPRIMIR }).click()
  await expect(modal).toHaveCount(0)
  expect(posts.map((p) => p.ruta).filter((r) => r.startsWith('/api/caja/cierres/'))).toEqual([`/api/caja/cierres/${l[0].turno_id}/reimprimir`])
})

test('carril C: Informe como el lienzo con píldoras, ticket promedio, barras e Imprimir', async ({ page }) => {
  await cajaLista(page)
  const hoy = new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date())
  const api = (await (await page.request.get(`${ORIGEN}/api/informes/ventas?desde=${hoy}&hasta=${hoy}`)).json()) as {
    tickets: number
    ticket_promedio_pesos: number
  }
  const posts = capturarPosts(page)
  await tecla(page, 'Alt+z')
  const modal = page.getByRole('dialog', { name: TITULO_INFORME })
  await expect(modal).toBeVisible()
  const caja = await modal.boundingBox()
  expect(caja?.width).toBe(960)
  expect(caja?.height).toBe(680) // 660 del lienzo + 20 para que entren los cinco medios con las píldoras de período
  for (const p of PESTANAS_INFORME) await expect(modal.getByRole('tab', { name: p, exact: true })).toBeVisible()
  for (const p of PILDORAS_PERIODO) await expect(modal.getByRole('radio', { name: p, exact: true })).toBeVisible()
  await expect(modal.getByRole('radio', { name: 'Hoy', exact: true })).toHaveAttribute('aria-checked', 'true')
  await expect(modal.getByText('Vendido hoy')).toBeVisible()
  await expect(modal.getByTestId('informe-tickets')).toHaveText(String(api.tickets))
  // Relevamiento completo 50: en pesos enteros, como el lienzo; los redondea el backend (ticket_promedio_pesos).
  const pesos = new Intl.NumberFormat('es-AR').format(api.ticket_promedio_pesos)
  await expect(modal.getByTestId('informe-promedio')).toHaveText(`$${pesos}`)

  // Por medio: barras sin style= (CSP).
  await modal.getByRole('tab', { name: 'Por medio', exact: true }).click()
  await expect(modal.getByRole('tab', { name: 'Por medio', exact: true })).toHaveAttribute('aria-selected', 'true')
  // Un medio sin ventas (o con devoluciones) tiene barra de ancho 0: alcanza con que alguna se vea.
  if (api.tickets > 0) await expect(modal.locator('[data-testid="informe-barra"]:visible').first()).toBeVisible()
  expect(await modal.locator('[style]').count()).toBe(0)

  // Imprimir: la vista y el período en pantalla.
  await modal.getByRole('button', { name: BOTON_IMPRIMIR, exact: true }).click()
  await expect.poll(() => posts.filter((p) => p.ruta === '/api/informes/ventas/imprimir').map((p) => p.cuerpo)).toEqual([
    { desde: hoy, hasta: hoy, vista: 'medio' },
  ])
  await expect(modal.getByRole('button', { name: BOTON_DESCARGAR_CSV })).toBeVisible()

  // Ayer y Otro rango.
  await modal.getByRole('radio', { name: 'Ayer', exact: true }).click()
  await expect(modal.getByText('Vendido ayer')).toBeVisible()
  await elegirOtroRango(modal, 'informe', hoy, hoy)
  await expect(modal.getByText('Vendido hoy')).toBeVisible()
  await tecla(page, 'Escape')
  await expect(modal).toHaveCount(0)
})
