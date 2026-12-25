// Caja V: tickets en espera (F3 enviar a espera, Q listar y retomar). T-PC1-14.
// Acepta: CP-30 y @PC-1 HU-03 "Pausar y retomar un ticket".
// RF-02 (tickets en espera persistidos en SQLite), RF-05 (offline), RF-27
// (F3/Q y modos Escaneo/Búsqueda/Modal), RF-31 (sonido de error), RF-68
// (unidades y destacado al retomar), RN-15 (modal Q aísla letras y lector),
// CP-37 (lector ignorado en modal), CP-46 / RNF-16 (atajos capturados sin
// activar búsqueda del navegador), RNF-01 (< 300 ms), RNF-03 (sin internet),
// RNF-12 (centavos), RNF-14 (sin DELETE en auto-limpieza Supr) y RNF-15 (BA).
//
// Contrato de pantalla que asume la spec (CajaPC.svelte, ModalEspera.svelte):
//   - Indicador en caja: data-testid="indicador-espera" visible cuando
//     turno === 'abierto' && en_espera > 0, con el contador (N) dentro del botón «En espera»,
//     clicable para abrir Q.
//   - ModalEspera: role="dialog" con nombre "Tickets en espera"; contenedor
//     enfocable (tabindex="-1", foco al abrir); indicador-modo = "MODAL".
//     - Lista vacía: texto "No hay tickets en espera.".
//     - Con productos en el ticket, la primera fila es «Este ticket» (data-testid="espera-actual"), ya marcada (CP-98).
//     - Lista no vacía: filas data-testid="espera-fila" (más viejo arriba; con el ticket vacío arranca marcado el último guardado)
//       con aria-selected="true"|"false", mostrando hora BA, «N artículos · …»
//       y total en $ (lienzo Espera, T-DIS-04), con «Retomar» en cada fila.
//     - ↑/↓ navegan; Enter o «Retomar» retoman; Esc / Alt+V cierran sin tocar ticket.
//   - F3 con ticket vacío o vaciado por Supr: audio.error() y aviso
//     "No hay ítems en el ticket para enviar a espera.".
import { expect, test, type Page } from '@playwright/test'
import {
  EAN_CERVEZA,
  EAN_CERVEZA_PACK,
  EAN_COCA,
  MS_HUMANO,
  ORIGEN, ORIGEN_WS,
  PRODUCTO_CERVEZA,
  PRODUCTO_JAMON,
  abrirEmparejada,
  filaUltimo,
  asegurarCocaCola,
  asegurarProducto,
  asegurarTurnoAbierto,
  contarTonosError,
  escanearConLector,
  limpiarTicketSiExiste,
  teclearHumano,
  tonosError,
  esperarConectada,
  esperarUltimoMarcado,
  TITULO_AYUDA,
} from './ayudas'

test.describe.configure({ mode: 'serial' })

const AVISO_MODAL = 'Cerrá esta ventana antes de escanear.'
const TXT_TICKET_VACIO = 'No hay ítems en el ticket para enviar a espera.'

interface PostCapturado {
  ruta: string
  cuerpo: unknown
}

function capturarPosts(page: Page): PostCapturado[] {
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

async function pausaHumana(page: Page): Promise<void> {
  await page.waitForTimeout(MS_HUMANO)
}

async function limpiarEsperaYTicket(page: Page): Promise<void> {
  await limpiarTicketSiExiste(page)
  for (;;) {
    const r = await page.request.get('/api/caja/espera')
    if (r.status() !== 200) return
    const data = (await r.json()) as { tickets: Array<{ id: number }> }
    if (data.tickets.length === 0) return
    const ret = await page.request.post(`/api/caja/espera/${data.tickets[0].id}/retomar`, {
      headers: { Origin: ORIGEN },
    })
    expect(ret.status()).toBe(200)
    await limpiarTicketSiExiste(page)
  }
}

async function darDeBajaPLU101(page: Page): Promise<void> {
  const r = await page.request.get('/api/productos?tipo=PESABLE')
  if (r.status() !== 200) return
  const prods = (await r.json()) as Array<{ id: number; plu: number | null; activo: boolean }>
  for (const p of prods) {
    if (p.activo && p.plu === 101) {
      await page.request.post(`/api/productos/${p.id}/baja`, { headers: { Origin: ORIGEN } })
    }
  }
}

async function prepararCajaEspera(page: Page): Promise<void> {
  await contarTonosError(page)
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await asegurarProducto(page, PRODUCTO_CERVEZA)
  await asegurarProducto(page, PRODUCTO_JAMON)
  await limpiarEsperaYTicket(page)
  await page.reload()
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await esperarConectada(page)
  await expect(page.getByLabel('Código')).toBeFocused()
}

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    await limpiarEsperaYTicket(page)
    await darDeBajaPLU101(page)
  } finally {
    await page.close()
  }
})

// @PC-1 HU-03 "Pausar y retomar un ticket", RF-02, RF-27, RF-68, CP-46, RNF-01, RNF-12, RNF-15, RNF-16
test('espera: @PC-1 HU-03 pausar ticket de 4 ítems con F3, atender otro y retomar con Q', async ({ page }) => {
  await prepararCajaEspera(page)
  const campoCodigo = page.locator('#campo-codigo')

  // 1) Coca-Cola x2 ($3.000)
  await teclearHumano(campoCodigo, '2*')
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)

  // 2) Pack cerveza x6 ($5.000)
  await escanearConLector(page, EAN_CERVEZA_PACK)
  await expect(page.getByTestId('ticket-item')).toHaveCount(2)

  // 3) Genérico 02 Pan ($1.500)
  await teclearHumano(campoCodigo, '02')
  await page.keyboard.press('Enter')
  const modalGen = page.getByRole('dialog')
  await expect(modalGen).toBeVisible()
  await teclearHumano(modalGen.getByLabel('Importe'), '1500')
  await page.keyboard.press('Enter')
  await expect(modalGen).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(3)

  // 4) Pesable PLU 101 Jamón 250 g ($3.000) → total $12.500, 10 unidades, destacado Jamón.
  await teclearHumano(campoCodigo, '101')
  await page.keyboard.press('Enter')
  const modalPes = page.getByRole('dialog')
  await expect(modalPes).toBeVisible()
  await teclearHumano(modalPes.getByLabel('Gramos'), '250')
  await page.keyboard.press('Enter')
  await expect(modalPes).toHaveCount(0)

  await expect(page.getByTestId('ticket-item')).toHaveCount(4)
  await expect(page.getByTestId('ticket-total')).toHaveText('$12.500')
  await expect(page.getByTestId('contador-unidades')).toHaveText('10')
  await expect(filaUltimo(page)).toContainText('Jamón cocido')

  // Entrada parcial (2*) se limpia al pausar con F3; F3 responde en < 300 ms sin abrir búsqueda del navegador.
  await teclearHumano(campoCodigo, '2*')
  await expect(page.getByTestId('multiplicador-activo')).toHaveText('2×')

  const tPausa = performance.now()
  await page.keyboard.press('F3')
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
  await expect(page.getByTestId('indicador-espera')).toHaveText('· 1')
  expect(performance.now() - tPausa).toBeLessThan(300)

  await expect(page.getByTestId('ticket-total')).toHaveText('$0')
  await expect(page.getByTestId('contador-unidades')).toHaveText('0')
  await expect(page.getByTestId('multiplicador-activo')).toHaveCount(0)
  await expect(campoCodigo).toHaveValue('')
  await expect(campoCodigo).toBeFocused()
  await expect(page.getByRole('dialog')).toHaveCount(0)

  // Atiende otra venta mientras el ticket de 4 ítems está en espera.
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')

  // Presiona Q → ve el ticket en espera (hora BA, resumen); lo elige con ↑ (Enter solo guardaría este, CP-98) y lo retoma.
  await page.keyboard.press('q')
  const modal = page.getByRole('dialog', { name: 'Tickets en espera' })
  await expect(modal).toBeVisible()
  await expect(page.getByTestId('indicador-modo')).toHaveText(/Lector en pausa|Ventana abierta/)

  const filas = modal.getByTestId('espera-fila')
  await expect(filas).toHaveCount(1)
  await expect(modal.getByTestId('espera-actual')).toHaveAttribute('aria-selected', 'true')
  await page.keyboard.press('ArrowUp')
  await expect(filas.first()).toHaveAttribute('aria-selected', 'true')
  await expect(filas.first()).toContainText(/\d{2}:\d{2}/)
  await expect(filas.first()).toContainText('$12.500')
  // T-DIS-04 (lienzo Espera): «4 artículos · …, … y 2 más», sin panel de vista previa.
  await expect(filas.first()).toContainText('4 artículos · Coca-Cola, Cerveza y 2 más')

  // Un importe largo no toca los botones de la fila.
  const importe = modal.getByTestId('espera-importe')
  await importe.evaluate((e) => (e.textContent = '$1.042.682,50'))
  const a = (await importe.boundingBox())!
  const b = (await filas.first().getByTestId('poner-sena').boundingBox())!
  expect(b.x - (a.x + a.width)).toBeGreaterThanOrEqual(8)

  const tRetoma = performance.now()
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(4)
  expect(performance.now() - tRetoma).toBeLessThan(300)

  await expect(page.getByTestId('indicador-modo')).toHaveText('Modo Escaneo')
  await expect(campoCodigo).toBeFocused()
  await expect(page.getByTestId('ticket-total')).toHaveText('$12.500')
  await expect(page.getByTestId('contador-unidades')).toHaveText('10')
  await expect(filaUltimo(page)).toContainText('Jamón cocido')
  // El otro ticket que estaba activo quedó auto-pausado en espera.
  await expect(page.getByTestId('indicador-espera')).toHaveText('· 1')
})

// CP-30, RF-02, RF-05, RNF-03: pausar 2 tickets, recargar y abrir otro contexto
// de página sin red externa; ambos siguen en Q ordenados del más viejo al más nuevo.
test('espera: CP-30 2 tickets pausados sobreviven recarga y nuevo contexto sin red externa', async ({ page }) => {
  const ajenas: string[] = []
  page.on('request', (r) => {
    const u = r.url()
    if (!u.startsWith(ORIGEN + '/') && !u.startsWith(ORIGEN_WS + '/') && !u.startsWith('data:')) ajenas.push(u)
  })

  await prepararCajaEspera(page)
  const campoCodigo = page.locator('#campo-codigo')

  // Ticket A: Coca-Cola ($1.500)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await page.keyboard.press('F3')
  await expect(page.getByTestId('indicador-espera')).toHaveText('· 1')

  // Ticket B: 2* Cerveza ($2.000)
  await teclearHumano(campoCodigo, '2*')
  await escanearConLector(page, EAN_CERVEZA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$2.000')
  await page.keyboard.press('F3')
  await expect(page.getByTestId('indicador-espera')).toHaveText('· 2')

  // Recarga de página: el indicador y la lista persisten intactos.
  await page.reload()
  await esperarConectada(page)
  await expect(page.getByTestId('indicador-espera')).toHaveText('· 2')

  // Nuevo contexto de página (misma sesión del dispositivo) también ve ambos tickets en Q.
  const pagina2 = await page.context().newPage()
  await pagina2.goto('/')
  await esperarConectada(pagina2)
  await expect(pagina2.getByTestId('indicador-espera')).toHaveText('· 2')
  await pagina2.keyboard.press('q')
  const modal2 = pagina2.getByRole('dialog', { name: 'Tickets en espera' })
  await expect(modal2.getByTestId('espera-fila')).toHaveCount(2)
  await expect(modal2.getByTestId('espera-fila').nth(0)).toContainText('$1.500')
  await expect(modal2.getByTestId('espera-fila').nth(1)).toContainText('$2.000')
  await pagina2.close()

  // En la página principal: navegar con ↑ / ↓ y retomar Ticket A ($1.500), luego clic en indicador para retomar Ticket B.
  await page.keyboard.press('q')
  const modal = page.getByRole('dialog', { name: 'Tickets en espera' })
  const filas = modal.getByTestId('espera-fila')
  await expect(filas).toHaveCount(2)
  await expect(filas.nth(1)).toHaveAttribute('aria-selected', 'true')
  await expect(filas.nth(1)).toContainText('$2.000')
  await expect(filas.nth(0)).toContainText('$1.500')

  await page.keyboard.press('ArrowUp')
  await expect(filas.nth(0)).toHaveAttribute('aria-selected', 'true')
  await expect(filas.nth(0)).toContainText('Coca-Cola 2.25L')

  await page.keyboard.press('ArrowDown')
  await expect(filas.nth(1)).toHaveAttribute('aria-selected', 'true')
  await page.keyboard.press('ArrowUp')
  await expect(filas.nth(0)).toHaveAttribute('aria-selected', 'true')

  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await expect(page.getByTestId('indicador-espera')).toHaveText('· 1')

  // Clic en el indicador abre Q; «Retomar» en la fila también funciona (T-DIS-04).
  await page.getByTestId('indicador-espera').click()
  await expect(modal).toBeVisible()
  await modal.getByTestId('espera-fila').first().getByRole('button', { name: 'Retomar', exact: true }).click()
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$2.000')
  await expect(page.getByTestId('indicador-espera')).toHaveText('· 1')

  expect(ajenas).toEqual([])
})

// RN-15, CP-37, RF-27, RF-31: modos en modal Q (MODAL, letras aisladas,
// lector ignorado con sonido/aviso incl. lectura que arranca con Q, Esc/Alt+V,
// estado vacío), en Búsqueda Q escribe y F3 no pausa, H muestra Q y F3 habilitadas.
test('espera: RN-15 y CP-37 aislamiento en modal Q, Búsqueda y ayuda H', async ({ page }) => {
  await prepararCajaEspera(page)
  const posts = capturarPosts(page)
  const indicador = page.getByTestId('indicador-modo')
  const modal = page.getByRole('dialog', { name: 'Tickets en espera' })

  // 1) Q con lista vacía muestra "No hay tickets en espera." y cierra con Esc y Alt+V.
  await page.keyboard.press('q')
  await expect(modal).toBeVisible()
  await expect(indicador).toHaveText(/Lector en pausa|Ventana abierta/)
  await expect(modal.getByText('No hay tickets en espera.')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await expect(indicador).toHaveText('Modo Escaneo')

  await pausaHumana(page)
  await page.keyboard.press('q')
  await expect(modal).toBeVisible()
  await page.keyboard.press('Alt+v')
  await expect(modal).toHaveCount(0)
  await expect(indicador).toHaveText('Modo Escaneo')

  // 2) Con ticket activo ($1.500), en modal Q las letras no son comandos y el lector se ignora con sonido y aviso.
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  const postsAntesModal = posts.length

  await pausaHumana(page)
  await page.keyboard.press('q')
  await expect(modal).toBeVisible()
  await expect(indicador).toHaveText(/Lector en pausa|Ventana abierta/)

  for (const letra of ['f', 'm', 'a', 'r', 'q', 'h']) {
    await pausaHumana(page)
    await page.keyboard.press(letra)
  }
  await expect(modal).toBeVisible()
  await expect(page.getByTestId('panel-busqueda')).toHaveCount(0)

  const tonosAntes = await tonosError(page)
  await escanearConLector(page, EAN_CERVEZA)
  await expect(page.getByTestId('aviso-lector')).toHaveText(AVISO_MODAL)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(tonosAntes)
  await expect(modal).toBeVisible()
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  expect(posts.slice(postsAntesModal).filter((p) => p.ruta === '/api/caja/ticket/escanear')).toEqual([])

  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('aviso-lector')).toHaveCount(0, { timeout: 6_000 })

  // 3) Protección ADR 0013: ráfaga que arranca con Q en ESCANEO no envía nada al ticket.
  await pausaHumana(page)
  const tonosQ = await tonosError(page)
  const postsAntesQ = posts.length
  await escanearConLector(page, `Q${EAN_COCA}`)
  await expect(modal).toBeVisible()
  await expect(page.getByTestId('aviso-lector')).toHaveText(AVISO_MODAL)
  await expect.poll(() => tonosError(page)).toBeGreaterThan(tonosQ)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  expect(posts.slice(postsAntesQ).filter((p) => p.ruta === '/api/caja/ticket/escanear')).toEqual([])
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)

  // 4) En Búsqueda, 'q' escribe letra y F3 no pausa el ticket.
  await page.keyboard.press('m')
  await expect(indicador).toHaveText('Modo Búsqueda')
  const buscar = page.getByTestId('panel-busqueda').getByLabel('Buscar')
  await teclearHumano(buscar, 'qu')
  await expect(buscar).toHaveValue('qu')
  await expect(modal).toHaveCount(0)
  await page.keyboard.press('F3')
  await expect(indicador).toHaveText('Modo Búsqueda')
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await page.keyboard.press('Escape')
  await expect(indicador).toHaveText('Modo Escaneo')

  // 5) Ayuda H muestra Q (ver_espera) y F3 (enviar_espera) habilitadas.
  await page.keyboard.press('h')
  const ayuda = page.getByRole('dialog', { name: TITULO_AYUDA })
  await expect(ayuda).toBeVisible()
  for (const [accion, tecla] of [
    ['ver_espera', 'Q'],
    ['enviar_espera', 'F3'],
  ]) {
    const fila = ayuda.locator(`[data-testid="ayuda-fila"][data-acciones~="${accion}"]`)
    await expect(fila).toHaveCount(1)
    await expect(fila).toContainText(tecla)
    await expect(fila).not.toContainText('Próximamente')
    await expect(fila).not.toHaveAttribute('aria-disabled', 'true')
  }
  await page.keyboard.press('Escape')
})

// RF-02, RF-31, RNF-03, RNF-14: F3 vacío (y tras Delete) suena error y avisa;
// retomar con ticket vaciado por Delete funciona sin error; auto-pausa con
// ticket activo actualiza el contador N de «En espera»; sin errores de consola ni externas.
test('espera: auto-pausa, Supr vacío y F3 vacío sin errores de consola ni peticiones externas', async ({ page }) => {
  const erroresConsola: string[] = []
  const ajenas: string[] = []
  page.on('console', (m) => {
    const txt = m.text()
    if (m.type() === 'error' && !txt.includes('status of 409 (Conflict)')) erroresConsola.push(txt)
  })
  page.on('pageerror', (e) => erroresConsola.push(String(e)))
  page.on('request', (r) => {
    const u = r.url()
    if (!u.startsWith(ORIGEN + '/') && !u.startsWith(ORIGEN_WS + '/') && !u.startsWith('data:')) ajenas.push(u)
  })

  await prepararCajaEspera(page)

  // 1) F3 sin ítems → sonido de error y aviso.
  const tonos1 = await tonosError(page)
  await page.keyboard.press('F3')
  await expect.poll(() => tonosError(page)).toBeGreaterThan(tonos1)
  await expect(page.getByRole('alert')).toContainText(TXT_TICKET_VACIO)
  await expect(page.getByTestId('indicador-espera')).toHaveCount(0)
  await page.keyboard.press('Escape')
  await expect(page.getByRole('alert')).toHaveCount(0)

  // 2) Escanear, borrar con Delete hasta 0 y presionar F3 → mismo aviso sin pausar.
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await page.keyboard.press('Delete')
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)

  const tonos2 = await tonosError(page)
  await page.keyboard.press('F3')
  await expect.poll(() => tonosError(page)).toBeGreaterThan(tonos2)
  await expect(page.getByRole('alert')).toContainText(TXT_TICKET_VACIO)
  await expect(page.getByTestId('indicador-espera')).toHaveCount(0)
  await page.keyboard.press('Escape')

  // 3) Pausar Ticket 1 (Coca), iniciar Ticket 2 (Cerveza), vaciar Ticket 2 con Delete y retomar Ticket 1 sin error.
  await escanearConLector(page, EAN_COCA)
  await page.keyboard.press('F3')
  await expect(page.getByTestId('indicador-espera')).toHaveText('· 1')

  await escanearConLector(page, EAN_CERVEZA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.000')
  await page.keyboard.press('Delete')
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)

  await page.keyboard.press('q')
  const modal = page.getByRole('dialog', { name: 'Tickets en espera' })
  await esperarUltimoMarcado(page)
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await expect(page.getByTestId('indicador-espera')).toHaveCount(0)

  // 4) Auto-pausa: pausar Coca, cargar Cerveza activo y retomar Coca → Cerveza pasa a el contador 1.
  await page.keyboard.press('F3')
  await expect(page.getByTestId('indicador-espera')).toHaveText('· 1')
  await escanearConLector(page, EAN_CERVEZA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.000')

  await page.keyboard.press('q')
  await expect(modal.getByTestId('espera-fila')).toHaveCount(1)
  await page.keyboard.press('ArrowUp')
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  await expect(page.getByTestId('indicador-espera')).toHaveText('· 1')

  await page.keyboard.press('q')
  await expect(modal.getByTestId('espera-fila')).toHaveCount(1)
  await expect(modal.getByTestId('espera-fila').first()).toContainText('$1.000')
  await page.keyboard.press('Escape')

  expect(erroresConsola).toEqual([])
  expect(ajenas).toEqual([])
})

// @PC-1 HU-03 «Guardar el ticket en espera con Q y Enter», «Retomar el último…» y «Seña para reconocer…»;
// CP-98, RF-02, RN-15 (propuesta 0138).
test('espera: CP-98 Q y Enter guardan y retoman, con seña y con números', async ({ page }) => {
  await prepararCajaEspera(page)
  const modal = page.getByRole('dialog', { name: 'Tickets en espera' })
  const filas = modal.getByTestId('espera-fila')
  const total = page.getByTestId('ticket-total')
  const enEspera = page.getByTestId('indicador-espera')
  const codigo = page.locator('#campo-codigo')

  // Con productos: Q y Enter lo guarda, cierra y el lector sigue en Código.
  await escanearConLector(page, EAN_COCA)
  await expect(total).toHaveText('$1.500')
  await page.keyboard.press('q')
  await expect(modal.getByTestId('espera-actual')).toHaveAttribute('aria-selected', 'true')
  await expect(modal.getByTestId('espera-confirmar')).toHaveText(/Guardar este ticket en espera/)
  await expect(modal.getByTestId('espera-teclas').getByText('Enter', { exact: true })).toBeVisible()
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
  await expect(enEspera).toHaveText('· 1')
  await expect(codigo).toBeFocused()

  // Vacío: Q y Enter lo retoma.
  await page.keyboard.press('q')
  await esperarUltimoMarcado(page)
  await expect(modal.getByTestId('espera-confirmar')).toHaveText(/Retomar el de las \d{2}:\d{2}/)
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  await expect(total).toHaveText('$1.500')
  await expect(enEspera).toHaveCount(0)

  // Q, Tab, la seña y Enter: guarda las dos cosas. Los números son de la seña.
  await page.keyboard.press('q')
  await page.keyboard.press('Tab')
  const campo = modal.getByTestId('sena-actual')
  await expect(campo).toBeFocused()
  await teclearHumano(campo, 'campera 1')
  await pausaHumana(page)
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  await expect(enEspera).toHaveText('· 1')

  // Otro ticket; en la lista la seña va en lugar de «Sin cliente». Se le pone una al segundo con el mouse.
  await escanearConLector(page, EAN_CERVEZA)
  await expect(total).toHaveText('$1.000')
  await page.keyboard.press('q')
  await page.keyboard.press('Enter')
  await expect(enEspera).toHaveText('· 2')
  await page.keyboard.press('q')
  await esperarUltimoMarcado(page)
  await expect(filas.nth(0)).toContainText('campera 1')
  await expect(filas.nth(0)).not.toContainText('Sin cliente')
  await expect(filas.nth(1)).toContainText('Sin cliente')
  await filas.nth(1).getByTestId('poner-sena').click()
  const campoFila = modal.getByTestId('sena-fila')
  await expect(campoFila).toBeFocused()
  await campoFila.fill('x'.repeat(29))
  await campoFila.pressSequentially('123', { delay: MS_HUMANO })
  await expect(campoFila).toHaveValue('x'.repeat(29) + '1') // hasta 30
  await campoFila.fill('remera azul')
  await page.keyboard.press('Enter')
  await expect(modal).toBeVisible()
  await expect(filas.nth(1)).toContainText('remera azul')
  // Esc deja la seña como estaba y no cierra; otro Esc cierra.
  await page.keyboard.press('Tab')
  await campoFila.fill('otra')
  await page.keyboard.press('Escape')
  await expect(campoFila).toHaveCount(0)
  await expect(filas.nth(1)).toContainText('remera azul')

  // Un número retoma el de esa fila; con otro abierto, el abierto queda en espera.
  await pausaHumana(page)
  await page.keyboard.press('1')
  await expect(modal).toHaveCount(0)
  await expect(total).toHaveText('$1.500')
  await page.keyboard.press('q')
  await expect(modal.getByTestId('sena-actual')).toHaveValue('campera 1')
  await expect(filas).toHaveCount(1)
  await pausaHumana(page)
  await page.keyboard.press('1')
  await expect(modal).toHaveCount(0)
  await expect(total).toHaveText('$1.000')
  await expect(enEspera).toHaveText('· 1')
})

// CP-98, RN-15: el lector no retoma ni guarda, tampoco con un código corto; Q y Enter antes de cargar la lista, seguro.
test('espera: CP-98 el lector y un Enter apurado no tocan otro ticket', async ({ page }) => {
  await prepararCajaEspera(page)
  const modal = page.getByRole('dialog', { name: 'Tickets en espera' })
  const total = page.getByTestId('ticket-total')
  const enEspera = page.getByTestId('indicador-espera')
  await escanearConLector(page, EAN_COCA)
  await page.keyboard.press('F3')
  await expect(enEspera).toHaveText('· 1')
  await escanearConLector(page, EAN_CERVEZA)
  await expect(total).toHaveText('$1.000')

  const posts = capturarPosts(page)
  await page.keyboard.press('q')
  await expect(modal.getByTestId('espera-fila')).toHaveCount(1)
  for (const c of ['1790001000017', '101', '1']) {
    await pausaHumana(page)
    await escanearConLector(page, c)
  }
  await page.waitForTimeout(500)
  await expect(modal).toBeVisible()
  expect(posts).toEqual([])
  // Tampoco en el campo de la seña: suena y queda como estaba.
  await page.keyboard.press('Tab')
  const campo = modal.getByTestId('sena-actual')
  await campo.fill('gorra')
  const antes = await tonosError(page)
  await escanearConLector(page, '1790001000017')
  await expect.poll(() => tonosError(page)).toBeGreaterThan(antes)
  await expect(campo).toHaveValue('gorra')
  await expect(modal).toBeVisible()
  expect(posts).toEqual([])
  await page.keyboard.press('Escape')
  await page.keyboard.press('Escape')
  await expect(modal).toHaveCount(0)

  // La lista no llega: con productos, Q y Enter guarda este ticket; con el ticket vacío no hace nada.
  let soltar: () => void = () => {}
  const retenida = new Promise<void>((r) => (soltar = r))
  await page.route('**/api/caja/espera', async (route) => {
    await retenida
    await route.continue()
  })
  await pausaHumana(page)
  await page.keyboard.press('q')
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
  await expect(enEspera).toHaveText('· 2')
  await page.keyboard.press('q')
  await page.keyboard.press('Enter')
  await page.keyboard.press('1')
  await page.waitForTimeout(300)
  await expect(modal).toBeVisible()
  expect(posts.map((p) => p.ruta)).toEqual(['/api/caja/ticket/espera'])
  soltar()
  await esperarUltimoMarcado(page)
  expect(posts).toHaveLength(1)
  await page.keyboard.press('Escape')
})

// RF-02 (propuesta 0138): si no entran los dos, en la lista se corta el nombre del cliente y no la seña.
test('espera: con un cliente de nombre largo la seña se lee entera', async ({ page }) => {
  await prepararCajaEspera(page)
  const nombre = 'María de los Ángeles Fernández'
  const sena = 'señora de campera roja y perro' // 30 letras
  const con = (data: unknown) => ({ headers: { Origin: ORIGEN }, data })
  const alta = await page.request.post('/api/clientes', con({ nombre, telefono: null, doc_nro: null, limite_centavos: 0, saldo_inicial_centavos: 0 }))
  expect(alta.status(), await alta.text()).toBe(201)
  const { id } = ((await alta.json()) as { cliente: { id: number } }).cliente
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
  expect((await page.request.post('/api/caja/ticket/cliente', con({ cliente_id: id }))).ok()).toBe(true)
  await page.keyboard.press('q')
  await page.keyboard.press('Tab')
  const modal = page.getByRole('dialog', { name: 'Tickets en espera' })
  await modal.getByTestId('sena-actual').fill(sena)
  await pausaHumana(page)
  await page.keyboard.press('Enter')
  await expect(modal).toHaveCount(0)

  await page.keyboard.press('q')
  await esperarUltimoMarcado(page)
  const fila = modal.getByTestId('espera-fila')
  await expect(fila).toContainText(`${nombre} · ${sena}`)
  // scrollWidth redondea y no ve un «…» por menos de un píxel: se compara con el ancho del texto suelto.
  const cortado = (el: Element): boolean => {
    const suelto = el.cloneNode(true) as HTMLElement
    suelto.style.cssText = 'position:absolute;width:max-content;max-width:none'
    el.parentElement!.append(suelto)
    const falta = suelto.getBoundingClientRect().width - el.getBoundingClientRect().width
    suelto.remove()
    return falta > 0.001
  }
  const cliente = fila.getByTestId('espera-cliente')
  const seLee = async (): Promise<void> => {
    expect(await cliente.evaluate(cortado)).toBe(true)
    expect((await cliente.boundingBox())!.width).toBeGreaterThanOrEqual(48)
    expect(await fila.getByTestId('espera-sena').evaluate(cortado)).toBe(false)
  }
  await seLee()
  await page.keyboard.press('Escape')

  // De otro día (la hora lleva la fecha).
  await page.route('**/api/caja/espera', async (route) => {
    const r = await route.fetch()
    const j = (await r.json()) as { tickets: Array<{ fecha_hora: string }> }
    for (const t of j.tickets) t.fecha_hora = '2026-01-24T22:10:00Z'
    await route.fulfill({ response: r, json: j })
  })
  await page.keyboard.press('q')
  await esperarUltimoMarcado(page)
  await expect(fila).toContainText('24/01 19:10')
  await seLee()
  await page.keyboard.press('Escape')
})
