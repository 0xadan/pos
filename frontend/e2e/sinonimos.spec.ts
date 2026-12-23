// T-PC5-11 tanda 2 y 3 (RF-87, HU-01 @PC-5, CP-64, CP-65): Productos › Más › Sinónimos de búsqueda, los resultados
// de `M` en la caja (orden, tipeo, sentido inverso, categoría) y las dos opciones nuevas de Configuración › Caja y teclas.
// Testids de `Sinonimos.svelte`: sinonimo-<término>, sinonimo-alternar-<término>, sinonimo-estado-<término>,
// sinonimo-tipo-PALABRA|CATEGORIA, sinonimo-termino, sinonimo-equivalente, sinonimo-categoria, sinonimo-ambos,
// sinonimo-agregar, sinonimo-error (data-campo). Backend real con adaptadores falsos; nombres únicos por corrida.
import { expect, test, type Page } from '@playwright/test'
import { guardarFlagsMedios } from './ayudas-medios'
import { ORIGEN, PRODUCTO_YERBA_PLAYADITO, PRODUCTO_YERBA_MANANITA, abrirEmparejada, asegurarCocaCola, asegurarProducto, asegurarTurnoAbierto, confirmarPinGestion, irAConfiguracion, limpiarTicketSiExiste } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000, locale: 'es-AR' })

const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

/** Letras únicas por corrida (los sinónimos son de una sola palabra: sin dígitos ni espacios). */
const SUF = Array.from(String(Date.now()).slice(-8), (d) => 'abcdefghij'[Number(d)]).join('')
const CLORO = `cloro${SUF}`
const LAVANDINA = `lavandina${SUF}`
const FIAMBRE = `fiambre${SUF}`
const BIRRA = `birra${SUF}`
const CERVEZA = `cerveza${SUF}`
const SIN_CAT = `sincat${SUF}`

async function categoria(page: Page, nombre: string): Promise<number> {
  const cats = (await (await page.request.get('/api/categorias')).json()) as Array<{ id: number; nombre: string }>
  const c = cats.find((x) => x.nombre === nombre)
  if (!c) throw new Error(`falta la categoría ${nombre}`)
  return c.id
}

async function crearProducto(page: Page, nombre: string, categoriaNombre: string): Promise<void> {
  const r = await page.request.post(
    '/api/productos',
    con({
      referencia: null, nombre, marca: null, categoria_id: await categoria(page, categoriaNombre), proveedor_id: null, tipo: 'NORMAL',
      codigo_generico: null, plu: null, costo_centavos: 50_000, precio_venta_centavos: 100_000, precio_kg_centavos: null, margen_estimado_pb: null,
    }),
  )
  expect(r.status(), await r.text()).toBe(201)
}

async function irASinonimos(page: Page): Promise<void> {
  await page.goto('/#/productos')
  await expect(page.getByRole('heading', { name: 'Productos', level: 1 })).toBeVisible()
  await page.getByRole('button', { name: 'Más' }).click()
  await page.getByRole('menu', { name: 'Más' }).getByRole('menuitem', { name: 'Sinónimos de búsqueda' }).click()
  await expect(page).toHaveURL(/#\/productos\/sinonimos$/)
  await expect(page.getByRole('heading', { name: 'Sinónimos de búsqueda', level: 1 })).toBeVisible()
}

async function agregarPalabra(page: Page, termino: string, equivalente: string, ambos = true): Promise<void> {
  await page.getByTestId('sinonimo-termino').fill(termino)
  await page.getByTestId('sinonimo-equivalente').fill(equivalente)
  if (!ambos) await page.getByTestId('sinonimo-ambos').uncheck()
  await page.getByTestId('sinonimo-agregar').click()
}

/** Caja con turno y ticket vacío; la página ya está emparejada. */
async function cajaLista(page: Page): Promise<void> {
  await page.goto('/')
  await asegurarTurnoAbierto(page)
  await asegurarCocaCola(page)
  await limpiarTicketSiExiste(page)
  await page.goto('/')
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
  await expect(page.getByLabel('Código')).toBeFocused()
}

/** Abre Búsqueda con `M`, escribe de una vez y devuelve los textos de las filas y vuelve a Escaneo. */
async function buscar(page: Page, texto: string): Promise<string[]> {
  await page.keyboard.press('m')
  const panel = page.getByTestId('panel-busqueda')
  await expect(panel).toBeVisible()
  await panel.getByLabel('Buscar').fill(texto)
  await expect(panel.getByTestId('resultado-busqueda').first().or(panel.getByText('No hay resultados'))).toBeVisible()
  const filas = await panel.getByTestId('resultado-busqueda').allTextContents()
  await page.keyboard.press('Escape')
  await expect(page.getByTestId('indicador-modo')).toHaveText('Modo Escaneo')
  return filas
}

test.describe('Sinónimos de búsqueda @PC-5', () => {
  test('HU-01 «Búsqueda por sinónimo» (CP-65): alta, sentido inverso, desactivar y activar', async ({ page }) => {
    await abrirEmparejada(page)
    await crearProducto(page, `Lavandina ${LAVANDINA} 1 L`, 'General')
    await crearProducto(page, `Cloro gel ${CLORO} 500 cc`, 'General')
    await irASinonimos(page)
    await agregarPalabra(page, CLORO, LAVANDINA)
    const fila = page.getByTestId(`sinonimo-${CLORO}`)
    await expect(fila).toBeVisible()
    await expect(fila).toContainText(LAVANDINA)
    await expect(fila.getByText('↔')).toBeAttached()
    await expect(page.getByTestId(`sinonimo-estado-${CLORO}`)).toContainText('Activo')

    await cajaLista(page)
    // Orden: la coincidencia exacta del nombre (cloro) va antes que la que llega por sinónimo.
    const directo = await buscar(page, CLORO)
    expect(directo.length).toBeGreaterThanOrEqual(2)
    expect(directo[0]).toContain(`Cloro gel ${CLORO}`)
    expect(directo.some((t) => t.includes(`Lavandina ${LAVANDINA}`))).toBe(true)
    // Sentido inverso (↔): buscar «lavandina» también trae el «cloro».
    const inverso = await buscar(page, LAVANDINA)
    expect(inverso[0]).toContain(`Lavandina ${LAVANDINA}`)
    expect(inverso.some((t) => t.includes(`Cloro gel ${CLORO}`))).toBe(true)

    // Desactivar: ya no llega por sinónimo.
    await irASinonimos(page)
    await page.getByTestId(`sinonimo-alternar-${CLORO}`).click({ force: true })
    await expect(page.getByTestId(`sinonimo-estado-${CLORO}`)).toContainText('Inactivo')
    await expect(fila).toHaveAttribute('data-activo', 'false')
    await cajaLista(page)
    const sin = await buscar(page, LAVANDINA)
    expect(sin.some((t) => t.includes(`Cloro gel ${CLORO}`))).toBe(false)

    // Activar: vuelve. Y repetirlo estando cargado no lo duplica: avisa y no cambia la fila.
    await irASinonimos(page)
    await agregarPalabra(page, CLORO, LAVANDINA)
    await expect(page.getByTestId('sinonimo-error')).toHaveText('✕ Ese sinónimo ya está cargado.')
    await expect(page.getByTestId(`sinonimo-${CLORO}`)).toHaveCount(1)
    await page.getByTestId(`sinonimo-alternar-${CLORO}`).click({ force: true })
    await expect(page.getByTestId(`sinonimo-estado-${CLORO}`)).toContainText('Activo')
    await cajaLista(page)
    const otra = await buscar(page, LAVANDINA)
    expect(otra.some((t) => t.includes(`Cloro gel ${CLORO}`))).toBe(true)
  })

  test('HU-01 «Búsqueda con un error de tipeo» (CP-64): «yerva playadito» y lo exacto va primero', async ({ page }) => {
    await abrirEmparejada(page)
    await asegurarProducto(page, PRODUCTO_YERBA_PLAYADITO)
    await asegurarProducto(page, PRODUCTO_YERBA_MANANITA)
    await cajaLista(page)
    await page.keyboard.press('m')
    const panel = page.getByTestId('panel-busqueda')
    const campo = panel.getByLabel('Buscar')
    await expect(campo).toBeFocused()
    // El texto entra de una vez (un solo evento `input`) y se mide hasta que Playadito es la primera fila.
    const ms = await page.evaluate(
      (texto) =>
        new Promise<number>((resolver) => {
          const campoDom = document.querySelector('[data-testid="panel-busqueda"] input') as HTMLInputElement
          const listo = (): boolean => {
            const f = document.querySelector('[data-testid="panel-busqueda"] [data-testid="resultado-busqueda"]')
            if (f === null || !(f.textContent ?? '').includes('Playadito')) return false
            obs.disconnect()
            resolver(performance.now() - t0)
            return true
          }
          const obs = new MutationObserver(() => void listo())
          obs.observe(document.body, { subtree: true, childList: true, characterData: true })
          const t0 = performance.now()
          campoDom.value = texto
          campoDom.dispatchEvent(new Event('input', { bubbles: true }))
        }),
      'yerva playadito',
    )
    expect(ms, `llegó en ${Math.round(ms)} ms`).toBeLessThan(300)
    const filas = await panel.getByTestId('resultado-busqueda').allTextContents()
    expect(filas[0]).toContain('Playadito')
    await page.keyboard.press('Escape')
    await expect(page.getByTestId('indicador-modo')).toHaveText('Modo Escaneo')
    // La escritura exacta también lo deja primero.
    const exacta = await buscar(page, 'yerba playadito')
    expect(exacta[0]).toContain('Playadito')
  })

  test('alta de categoría («fiambre» → Fiambrería) y errores del alta con los textos del backend', async ({ page }) => {
    await abrirEmparejada(page)
    await crearProducto(page, `Salame ${FIAMBRE} 200 g`, 'Fiambrería')
    const catBaja = await page.request.post('/api/rubros', con({ nombre: `Rubro ${SUF}` }))
    expect(catBaja.status(), await catBaja.text()).toBe(201)
    const rubroId = ((await catBaja.json()) as { id: number }).id
    const nuevaCat = await page.request.post('/api/categorias', con({ rubro_id: rubroId, nombre: `Baja ${SUF}`, margen_objetivo_pb: 3000 }))
    expect(nuevaCat.status(), await nuevaCat.text()).toBe(201)
    const bajaId = ((await nuevaCat.json()) as { id: number }).id

    await irASinonimos(page)
    await page.getByTestId('sinonimo-tipo-CATEGORIA').click()
    await page.getByTestId('sinonimo-termino').fill(FIAMBRE)
    await page.getByTestId('sinonimo-categoria').selectOption({ label: 'Fiambrería' })
    await expect(page.getByTestId('sinonimo-ambos')).toHaveCount(0)
    await page.getByTestId('sinonimo-agregar').click()
    const fila = page.getByTestId(`sinonimo-${FIAMBRE}`)
    await expect(fila).toBeVisible()
    await expect(fila).toContainText('Fiambrería')
    await expect(fila).toContainText('Categoría')
    await expect(fila.getByText('→')).toBeAttached()
    await expect(fila.getByText('↔')).toHaveCount(0)

    // Categoría en la caja: «fiambre…» trae los productos de Fiambrería.
    await cajaLista(page)
    const porCat = await buscar(page, FIAMBRE)
    expect(porCat.some((t) => t.includes(`Salame ${FIAMBRE}`))).toBe(true)

    // Un sentido (→): «birra» llega a «cerveza», pero no al revés (se prueba en backend; acá solo el símbolo).
    await irASinonimos(page)
    await agregarPalabra(page, BIRRA, CERVEZA, false)
    await expect(page.getByTestId(`sinonimo-${BIRRA}`).getByText('→')).toBeAttached()

    // Dos palabras: error local, campo «Equivale a»; el texto es el mismo que devuelve el backend.
    await page.getByTestId('sinonimo-termino').fill(SIN_CAT)
    await page.getByTestId('sinonimo-equivalente').fill('dos palabras')
    await page.getByTestId('sinonimo-agregar').click()
    const err = page.getByTestId('sinonimo-error')
    await expect(err).toHaveText('✕ Va una sola palabra.')
    await expect(err).toHaveAttribute('data-campo', 'equivalente')
    await expect(page.getByTestId('sinonimo-equivalente')).toHaveAttribute('aria-invalid', 'true')
    const api = await page.request.post('/api/sinonimos', con({ termino: SIN_CAT, tipo: 'PALABRA', equivalente: 'dos palabras', categoria_id: null, ambos_sentidos: true }))
    expect(api.status()).toBe(400)
    expect(await api.text()).toContain('Va una sola palabra.')

    // Repetido (409).
    await page.getByTestId('sinonimo-equivalente').fill(CERVEZA)
    await page.getByTestId('sinonimo-termino').fill(BIRRA)
    await page.getByTestId('sinonimo-agregar').click()
    await expect(err).toHaveText('✕ Ese sinónimo ya está cargado.')

    // Categoría dada de baja después de armar el desplegable (409 padre_inactivo).
    await page.getByTestId('sinonimo-tipo-CATEGORIA').click()
    await page.getByTestId('sinonimo-termino').fill(SIN_CAT)
    await page.getByTestId('sinonimo-categoria').selectOption({ label: `Baja ${SUF}` })
    const baja = await page.request.post(`/api/categorias/${bajaId}/baja`, con({}))
    expect(baja.status(), await baja.text()).toBeLessThan(300)
    await page.getByTestId('sinonimo-agregar').click()
    await expect(err).toHaveText('✕ Esa categoría está dada de baja.')
    await expect(err).toHaveAttribute('data-campo', 'categoria')
  })

  test('Caja y teclas: «Búsqueda: más vendidos (días)» y «Búsqueda tolerante» (RF-87)', async ({ page }) => {
    await abrirEmparejada(page)
    const flags = async () => ((await (await page.request.get('/api/configuracion')).json()) as { flags: { valores: Record<string, unknown> } }).flags.valores
    const original = (await flags()).busqueda ?? { tolerante: true, dias_mas_vendidos: 30 }
    await irAConfiguracion(page, 'caja-y-teclas')
    const op = page.getByRole('region', { name: 'Lector y búsqueda', exact: true })
    // T-DIS-19: un solo «Guardar · PIN» por sección, arriba a la derecha (región «Atajos»).
    const guardarCaja = page.getByRole('region', { name: 'Atajos', exact: true }).getByRole('button', { name: 'Guardar · PIN' })
    const bloque = op.getByTestId('flag-busqueda_dias')
    const dias = bloque.getByLabel('Días para ordenar la búsqueda', { exact: true })
    await expect(dias).toHaveValue('30')
    const casilla = op.getByTestId('flag-busqueda')
    await expect(casilla).toContainText('Encontrar aunque esté mal escrito')
    await expect(casilla.getByRole('checkbox')).toBeChecked()
    try {
      await dias.fill('0')
      await guardarCaja.click()
      await expect(bloque.getByRole('alert')).toHaveText('✕ Tiene que estar entre 1 y 365 días.')
      await expect(dias).toHaveAttribute('aria-invalid', 'true')
      await expect(page.getByRole('dialog', { name: 'PIN del Dueño' })).toHaveCount(0)

      await dias.fill('31')
      const put = page.waitForRequest((r) => r.method() === 'PUT' && r.url().endsWith('/api/configuracion/flags'))
      await guardarCaja.click()
      await confirmarPinGestion(page)
      const cuerpo = (await put).postDataJSON() as { valores: { busqueda: { tolerante: boolean; dias_mas_vendidos: number } } }
      expect(cuerpo.valores.busqueda).toEqual({ tolerante: true, dias_mas_vendidos: 31 })
      await expect(op.getByText('Se aplica al reiniciar el programa.')).toBeVisible()
    } finally {
      // Se deja como estaba (tolerante, 30) para no ensuciar otras specs.
      await guardarFlagsMedios(page, { busqueda: original })
    }
    expect((await flags()).busqueda).toEqual(original)
  })
})
