// T-DIS-06 tanda 0: marco de las pantallas de gestión, navegación y PIN (relevamiento §(a), §(c), b.12; decisiones 3
// y 4 del Dueño). RN-21, RN-15, RNF-10, HU-04, ADR 0028, @PC-1. Contrato de pantalla que asume la spec:
//   - Las seis pantallas de gestión llevan la barra lateral «Gestión» (256 px a 1366 × 768; no crece en pantallas grandes, lib/densidad.ts):
//     «Volver a la caja» (verde, vuelve a #/), Productos, Clientes, Compras, Cobros recibidos, Facturación pendiente,
//     Configuración (la actual con aria-current="page") y, al pie, «Sesión: Dueño».
//   - El menú «Gestión» de la caja suma Cobros recibidos y Facturación pendiente (decisión 4).
//   - Las pestañas de Productos y Compras son subrutas (#/productos/aumento, #/compras/proveedores…); Esc fuera de un
//     campo y sin modal vuelve de la subruta a la lista y de la lista a la caja.
//   - Configuración: 13 secciones en la sub-navegación «Secciones», una por vez; entra por Comercio y la sección
//     queda en la ruta (#/configuracion/impresora sobrevive a una recarga).
//   - El PIN de gestión es la ventanita de la caja (dialog «PIN del Dueño», teclado en pantalla, «Aceptar»): PIN
//     incorrecto deja la ventanita abierta con role="alert" y no guarda; ✕ y Esc cancelan sin guardar. El envío
//     es el mismo pedido de antes (PUT /api/configuracion/<sección> con `pin`).
import { expect, test, type Page } from '@playwright/test'
import {
  NOMBRE_ACEPTAR_PIN,
  PANTALLAS_GESTION,
  PIN_E2E,
  RUTA_GESTION,
  SECCIONES_CONFIGURACION,
  TEXTO_SESION_GESTION,
  abrirEmparejada,
  barraGestion,
  cancelarPinGestion,
  confirmarPinGestion,
  irAConfiguracion,
  irAGestion,
  irAPantallaGestion,
  irASeccionConfiguracion,
  seccionesConfiguracion,
  tituloCaja,
  ventanaPin,
  volverALaCaja,
} from './ayudas'

test.use({ actionTimeout: 15_000, viewport: { width: 1366, height: 768 } })

const PIN_MALO = PIN_E2E === '0000' ? '1111' : '0000'

async function comercio(page: Page): Promise<{ huella: string; valores: Record<string, unknown> }> {
  const r = await page.request.get('/api/configuracion')
  expect(r.status()).toBe(200)
  return ((await r.json()) as Record<string, { huella: string; valores: Record<string, unknown> }>).comercio
}

test.describe('gestión: marco y navegación', () => {
  test('barra lateral en el orden del lienzo, la actual marcada y «Ir a la caja»', async ({ page }) => {
    await abrirEmparejada(page)
    await irAGestion(page, 'Productos')
    const barra = barraGestion(page)
    await expect(barra).toBeVisible()
    // Lienzo 64be: con «Hoy» arriba (Dueño) el rótulo «Día a día» no va.
    await expect(barra.getByTestId('grupo-nav-dia')).toHaveCount(0)
    await expect(barra.getByTestId('grupo-nav-plata')).toHaveText('Plata y facturas')
    await expect(barra.getByTestId('grupo-nav-dueno')).toHaveText('Dueño')
    // Las doce pantallas y los dos rótulos entran sin desplazamiento a 1366 × 768 (propuesta 0055).
    expect(await barra.evaluate((el) => el.scrollHeight <= el.clientHeight)).toBe(true)
    await expect(barra.getByRole('link')).toHaveText(['Ir a la caja', ...PANTALLAS_GESTION.map((p) => p.texto)].map((t) => new RegExp(`^${t}`)))
    await expect(barra).toContainText(TEXTO_SESION_GESTION)
    await expect(page.getByTestId('nav-gestion-productos')).toHaveAttribute('aria-current', 'page')
    const caja = await barra.boundingBox()
    expect(Math.round(caja!.width)).toBe(256)
    const volver = await page.getByTestId('volver-a-la-caja').boundingBox()
    expect(Math.round(volver!.height)).toBe(48)
    const item = await page.getByTestId('nav-gestion-clientes').boundingBox()
    // RNF-10 (T-DIS-15): ítems de 44 px o más (antes 40) y todo entra sin desplazar la lista a 1366 × 768.
    expect(item!.height).toBeGreaterThanOrEqual(44)
    const desborda = await page.getByTestId('lista-gestion').evaluate((el) => el.scrollHeight > el.clientHeight)
    expect(desborda).toBe(false)

    for (const p of PANTALLAS_GESTION) {
      await irAPantallaGestion(page, p.id)
      await expect(page).toHaveURL(new RegExp(`${p.ruta}(/.*)?$`))
      await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
    }
    await volverALaCaja(page)
    await expect(page).toHaveURL(/#\/$/)
  })

  test('menú Gestión de la caja: también Cobros recibidos y Facturación pendiente', async ({ page }) => {
    await abrirEmparejada(page)
    await irAGestion(page, 'Cobros recibidos')
    await expect(page.getByTestId('nav-gestion-cobros-recibidos')).toHaveAttribute('aria-current', 'page')
    await expect(page.getByRole('heading', { name: 'Cobros recibidos', level: 1 })).toBeVisible()
    await volverALaCaja(page)
    await irAGestion(page, 'Facturas pendientes')
    await expect(page.getByTestId('nav-gestion-facturacion-pendiente')).toHaveAttribute('aria-current', 'page')
    await expect(page.getByRole('heading', { name: 'Facturas pendientes', level: 1 })).toBeVisible()
  })

  test('subpantallas con miga y Esc: de la subruta a la lista y de la lista a la caja', async ({ page }) => {
    await abrirEmparejada(page)
    // T-DIS-06 carril A: Aumento masivo y Categorías y rubros son páginas con miga (ya no pestañas).
    await page.goto(`/${RUTA_GESTION.productosAumento}`)
    await expect(page.getByRole('heading', { name: 'Aumento masivo', level: 1 })).toBeVisible()
    await expect(page.getByTestId('miga-gestion')).toContainText(/Productos\s*›\s*Aumento masivo/)
    await page.getByTestId('miga-gestion').getByRole('link', { name: 'Productos' }).click()
    await expect(page).toHaveURL(/#\/productos$/)
    await page.getByRole('tab', { name: 'Categorías y rubros' }).click()
    await expect(page).toHaveURL(/#\/productos\/categorias$/)
    await expect(page.getByTestId('rubros-con-panel')).toBeVisible()
    await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur())
    await page.keyboard.press('Escape')
    await expect(page).toHaveURL(/#\/productos$/)
    await expect(page.getByRole('heading', { name: 'Productos', level: 1 })).toBeVisible()

    // Carril B (lienzo 00f4): Proveedores es una pestaña de Compras, sin miga: el título es «Compras».
    await page.goto(`/${RUTA_GESTION.comprasProveedores}`)
    await expect(page.getByRole('heading', { name: 'Compras', level: 1 })).toBeVisible()
    await expect(page.getByRole('tab', { name: 'Proveedores' })).toHaveAttribute('aria-selected', 'true')
    await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur())
    await page.keyboard.press('Escape')
    await expect(page).toHaveURL(/#\/compras$/)
    await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur())
    await page.keyboard.press('Escape')
    await expect(tituloCaja(page)).toBeVisible()
  })

  test('«Achicar menú»: menú corto de 76 px solo con íconos, la inicial de la sesión y la elección queda guardada (lienzo 00f4)', async ({ page }) => {
    await abrirEmparejada(page)
    await page.goto(`/${RUTA_GESTION.clientes}`)
    const barra = barraGestion(page)
    await page.getByTestId('achicar-menu').click()
    await expect(page.getByTestId('achicar-menu')).toHaveAttribute('aria-label', 'Agrandar menú')
    expect(Math.round((await barra.boundingBox())!.width)).toBe(76)
    await expect(page.getByTestId('sesion-corta')).toHaveText('D')
    await expect(barra.getByRole('link', { name: 'Productos' })).toBeVisible()
    await page.reload()
    expect(Math.round((await barraGestion(page).boundingBox())!.width)).toBe(76)
    await page.getByTestId('achicar-menu').click()
    expect(Math.round((await barraGestion(page).boundingBox())!.width)).toBe(256)
  })

  test('a 1920 × 1080 Gestión no se agranda: entra más (barra de 256 px, ítems de 44)', async ({ page }) => {
    await page.setViewportSize({ width: 1920, height: 1080 })
    await abrirEmparejada(page)
    await page.goto(`/${RUTA_GESTION.clientes}`)
    const barra = await barraGestion(page).boundingBox()
    expect(Math.round(barra!.width)).toBe(256)
    const item = await page.getByTestId('nav-gestion-clientes').boundingBox()
    expect(Math.round(item!.height)).toBe(44)
  })
})

// «Usuarios» solo se ve con el Dueño verificado (T-PC4-02; lo cubre usuarios.spec.ts).
// El menú del lienzo 64be tiene 11 (Comercio, Impresora, Impresión y Balanza son «Local y equipos»; los alias `en` no cuentan); «PIN del Dueño» cuelga de Usuarios (que el Dueño sin verificar no ve).
const SECCIONES_VISIBLES = SECCIONES_CONFIGURACION.filter((s) => s.id !== 'usuarios' && s.id !== 'pin' && s.en === undefined)
const ITEMS_DEL_MENU = SECCIONES_VISIBLES.filter((s) => s.madre === undefined)

test.describe('gestión: Configuración por secciones', () => {
  test('secciones del lienzo 64be (sin Usuarios: el Dueño sin verificar no la ve), una por vez; entra por «Local y equipos» y la sección queda en la ruta', async ({ page }) => {
    await abrirEmparejada(page)
    await irAConfiguracion(page)
    const nav = seccionesConfiguracion(page)
    await expect(nav.getByRole('link')).toHaveText(ITEMS_DEL_MENU.map((s) => s.texto))
    await expect(page.getByTestId('seccion-configuracion')).toHaveAttribute('data-seccion', 'comercio')
    await expect(page.getByRole('region', { name: 'Local y equipos', exact: true })).toBeVisible()
    await expect(page.getByRole('region', { name: 'Impresora', exact: true })).toHaveCount(0)

    for (const s of SECCIONES_VISIBLES) {
      await irASeccionConfiguracion(page, s.id)
      await expect(page).toHaveURL(new RegExp(`#/configuracion/${s.id}$`))
      // Balanza y Cobros recibidos dependen de la configuración del backend e2e (ambas vienen cargadas).
      await expect(page.getByRole('region', { name: s.region, exact: true })).toBeVisible()
      for (const otra of SECCIONES_VISIBLES.filter((x) => x.region !== s.region && x.region !== 'PIN del Dueño')) {
        await expect(page.getByRole('region', { name: otra.region, exact: true })).toHaveCount(0)
      }
    }

    // Lienzo 64be: la ruta vieja #/configuracion/impresora entra a «Local y equipos» y sobrevive a recargar.
    await page.goto('/#/configuracion/impresora')
    await page.reload()
    await expect(page.getByTestId('seccion-configuracion')).toHaveAttribute('data-seccion', 'comercio')
    await expect(page.getByRole('region', { name: 'Local y equipos', exact: true })).toBeVisible()
  })
})

test.describe('gestión: PIN del Dueño con la ventanita de la caja (RN-21)', () => {
  test('PIN incorrecto no guarda y sigue abierta; ✕ y Esc cancelan; el teclado en pantalla anda', async ({ page }) => {
    await abrirEmparejada(page)
    await irAConfiguracion(page, 'comercio')
    const antes = await comercio(page)
    const region = page.getByRole('region', { name: 'Local y equipos', exact: true })
    const campo = region.getByLabel('Nombre del local') // lienzo 64be (antes «Nombre de fantasía»)
    const original = await campo.inputValue()
    await campo.fill(`${original} prueba-pin`)
    await region.getByRole('button', { name: /Guardar/ }).click()

    const v = ventanaPin(page)
    await expect(v).toBeVisible()
    await expect(v.getByTestId('ventana-pin-que')).toHaveText('los cambios')
    await expect(v.getByTestId('ventana-pin-teclado')).toBeVisible()
    await expect(v.getByRole('button', { name: NOMBRE_ACEPTAR_PIN, exact: true })).toBeVisible()

    await confirmarPinGestion(page, PIN_MALO, 'pantalla')
    await expect(v.getByRole('alert')).toBeVisible()
    await expect(v).toBeVisible()
    expect((await comercio(page)).huella).toBe(antes.huella)

    await cancelarPinGestion(page)
    expect((await comercio(page)).huella).toBe(antes.huella)

    await region.getByRole('button', { name: /Guardar/ }).click()
    await expect(v).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(v).toHaveCount(0)
    // Esc cerró solo la ventanita: seguimos en Configuración.
    await expect(page).toHaveURL(/#\/configuracion\/comercio$/)
    expect((await comercio(page)).huella).toBe(antes.huella)
    await campo.fill(original)
  })
})
