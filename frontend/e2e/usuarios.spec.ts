// T-PC4-02 tanda 4 (RN-21, RF-32, HU-03 @PC-4): sección «Usuarios» de Configuración (solo con el Dueño verificado)
// y Configuración con un Cajero operando (ConfigCajero). El backend se comparte entre specs: NUNCA se le erra el PIN
// al Dueño; los cajeros tienen nombre al azar y se dan de baja al final; cada prueba deja el operador en el Dueño sin
// verificar.
//
// Contrato de pantalla que asume la spec (tanda 4):
//   - Sección «Usuarios y PIN» (#/configuracion/usuarios, región «Usuarios»), solo con el Dueño verificado. Filas
//     [data-testid="usuario-fila"] (el Dueño con «Cambiar el PIN»; cada cajero con «Cambiar el PIN» y «Dar de baja»).
//     Botón «Usuario nuevo».
//   - Alta: role="dialog" «Usuario nuevo» con «Nombre», «PIN», «Repetí el PIN» y «Crear el usuario» (deshabilitado hasta
//     tener un nombre y de 4 a 8 números). 409: «Ya hay alguien con ese nombre.» bajo Nombre. «Repetí el PIN»
//     distinto: «Los dos PIN no coinciden.» sin llamar a la API.
//   - Cambio de PIN: dialog «Cambiar el PIN de <nombre>» con «PIN nuevo», «Repetí el PIN» y «Cambiar el PIN».
//   - Baja: dialog «¿Dar de baja a <nombre>?» con «Dar de baja». Con el Dueño verificado no se pinta la ventana del PIN.
//   - PIN directo (RN-21): con el Dueño verificado, guardar en Configuración no pinta la ventana del PIN (va `pin: ""`);
//     si el backend contesta `pin_requerido` (se salió por otro lado) el operador se refresca y la ventana aparece.
//   - Con un Cajero, «Genéricos» es de solo lectura: sin «Guardar», «Dar de baja» ni «Nuevo genérico», y campos deshabilitados.
//   - Con un Cajero: la barra sin «Compras» y con «<nombre> · Cajero»; sin las secciones Usuarios,
//     Facturación ni Tope anual, y sin pedir GET /api/cuits ni /api/fiscal/cuits.
import { expect, test, type Locator, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, abrirEmparejada, ingresarPin, asegurarTurnoAbierto, esperarConectada, esperarLetra, irAConfiguracion, seccionesConfiguracion, tituloCaja, ventanaPin } from './ayudas'
import { bajarCajeros } from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 15_000 })

const PIN_CAJERO = '4321'
const PIN_NUEVO = '5678'
const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })

function letrasAlAzar(n: number): string {
  const abc = 'abcdefghijklmnopqrstuvwxyz'
  let s = ''
  for (let i = 0; i < n; i++) s += abc[Math.floor(Math.random() * abc.length)]
  return s
}

interface Cajero {
  id: number
  nombre: string
}

async function usuarios(page: Page): Promise<Array<{ id: number; nombre: string; rol: string; activo?: boolean }>> {
  const r = await page.request.get('/api/usuarios')
  return ((await r.json()) as { usuarios: Array<{ id: number; nombre: string; rol: string; activo?: boolean }> }).usuarios
}

async function crearCajero(page: Page): Promise<Cajero> {
  const nombre = `Cajero${letrasAlAzar(8)}`
  await bajarCajeros(page)
  const r = await page.request.post('/api/usuarios', con({ nombre, pin_cajero: PIN_CAJERO, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(201)
  const { usuario } = (await r.json()) as { usuario: Cajero }
  return { id: usuario.id, nombre: usuario.nombre }
}

async function bajaPorNombre(page: Page, nombre: string): Promise<void> {
  // Con las bajas vienen también los encargados (la lista por defecto no los trae).
  const r = await page.request.get('/api/usuarios?incluir_bajas=1')
  const todos = ((await r.json()) as { usuarios: Array<{ id: number; nombre: string }> }).usuarios
  for (const u of todos) if (u.nombre === nombre) await page.request.post(`/api/usuarios/${u.id}/baja`, con({ pin: PIN_E2E }))
}

async function operarComo(page: Page, id: number, pin: string): Promise<void> {
  const r = await page.request.post('/api/operador', con({ usuario_id: id, pin }))
  expect(r.status(), await r.text()).toBe(200)
}

async function idDueno(page: Page): Promise<number> {
  return (await usuarios(page)).find((u) => u.rol === 'DUENO')!.id
}

/** Deja al Dueño sin verificar (PIN correcto) para no ensuciar otras specs. */
async function restaurarDueno(page: Page): Promise<void> {
  await operarComo(page, await idDueno(page), PIN_E2E)
  const s = await page.request.post('/api/operador/salir', con({}))
  expect(((await s.json()) as { operador: { dueno_verificado: boolean } }).operador.dueno_verificado).toBe(false)
}

async function prepararCaja(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await restaurarDueno(page)
}

async function recargar(page: Page): Promise<void> {
  await page.reload()
  await expect(tituloCaja(page)).toBeVisible()
  await esperarConectada(page)
  await esperarLetra(page)
}

test.afterEach(async ({ page }) => {
  await restaurarDueno(page).catch(() => undefined)
})

const region = (page: Page): Locator => page.getByRole('region', { name: 'Usuarios', exact: true })
const fila = (page: Page, nombre: string): Locator => region(page).getByTestId('usuario-fila').filter({ hasText: nombre })

async function abrirUsuarios(page: Page): Promise<void> {
  await irAConfiguracion(page, 'usuarios')
  await expect(region(page)).toBeVisible()
}

async function llenarAlta(modal: Locator, nombre: string, pin: string, repetido = pin): Promise<void> {
  await modal.getByLabel('Nombre', { exact: true }).fill(nombre)
  await modal.getByLabel('PIN', { exact: true }).fill(pin)
  await modal.getByLabel('Repetí el PIN', { exact: true }).fill(repetido)
}

// @PC-4 RN-21, HU-03: con el Dueño verificado, alta, nombre repetido (409), cambio de PIN y baja de un cajero.
test('usuarios: @PC-4 RN-21 alta, nombre repetido, cambio de PIN y baja de un cajero con el Dueño verificado', async ({ page }) => {
  await prepararCaja(page)
  const nombre = `Cajero${letrasAlAzar(8)}`
  try {
    await operarComo(page, await idDueno(page), PIN_E2E)
    await recargar(page)
    await abrirUsuarios(page)
    await expect(fila(page, 'Dueño')).toBeVisible()
    await expect(fila(page, 'Dueño').getByRole('link', { name: 'Cambiar el PIN', exact: true })).toBeVisible()
    await expect(fila(page, 'Dueño').getByRole('button', { name: 'Dar de baja', exact: true })).toHaveCount(0)

    // Alta.
    await bajarCajeros(page)
    await region(page).getByRole('button', { name: 'Usuario nuevo', exact: true }).click()
    const alta = page.getByRole('dialog', { name: 'Usuario nuevo', exact: true })
    await expect(alta).toBeVisible()
    const crear = alta.getByRole('button', { name: 'Crear el usuario', exact: true })
    await expect(crear).toBeDisabled()
    await llenarAlta(alta, nombre, PIN_CAJERO)
    await expect(crear).toBeEnabled()
    await crear.click()
    await expect(ventanaPin(page)).toHaveCount(0)
    await expect(alta).toHaveCount(0)
    await expect(fila(page, nombre)).toBeVisible()
    await expect(fila(page, nombre)).toContainText('Cajero')
    expect((await usuarios(page)).filter((u) => u.nombre === nombre)).toHaveLength(1)

    // Nombre repetido: 409 con el texto del dibujo, bajo Nombre, y el modal queda abierto. Con otro PIN: el mismo
    // daría antes «Ese PIN ya lo usa otra persona.» (T-NUE-95).
    await region(page).getByRole('button', { name: 'Usuario nuevo', exact: true }).click()
    await llenarAlta(alta, nombre, '5827')
    await alta.getByRole('button', { name: 'Crear el usuario', exact: true }).click()
    await expect(alta.getByRole('alert').filter({ hasText: 'Ya hay alguien con ese nombre.' })).toBeVisible()
    await expect(alta.getByLabel('Nombre', { exact: true })).toHaveAttribute('aria-invalid', 'true')
    await alta.getByRole('button', { name: 'Cerrar', exact: true }).click()
    await expect(alta).toHaveCount(0)

    // Cambio de PIN: entra con el PIN nuevo.
    await fila(page, nombre).getByRole('button', { name: 'Cambiar el PIN', exact: true }).click()
    const cambio = page.getByRole('dialog', { name: `Cambiar el PIN de ${nombre}`, exact: true })
    await expect(cambio).toBeVisible()
    await cambio.getByLabel('PIN nuevo', { exact: true }).fill(PIN_NUEVO)
    await cambio.getByLabel('Repetí el PIN', { exact: true }).fill(PIN_NUEVO)
    await cambio.getByRole('button', { name: 'Cambiar el PIN', exact: true }).click()
    await expect(cambio).toHaveCount(0)
    const id = (await usuarios(page)).find((u) => u.nombre === nombre)!.id
    await operarComo(page, id, PIN_NUEVO)
    await operarComo(page, await idDueno(page), PIN_E2E)

    // Baja: la fila desaparece y el cajero ya no figura.
    await fila(page, nombre).getByRole('button', { name: 'Dar de baja', exact: true }).click()
    const baja = page.getByRole('dialog', { name: `¿Dar de baja a ${nombre}?`, exact: true })
    await expect(baja).toBeVisible()
    await expect(baja).toContainText(`${nombre} no va a poder entrar más.`)
    await expect(baja).toContainText('Lo que vendió queda guardado.')
    await baja.getByRole('button', { name: 'Dar de baja', exact: true }).click()
    await expect(baja).toHaveCount(0)
    // La fila queda «De baja», con «Reactivar».
    await expect(fila(page, nombre)).toContainText('De baja')
    await expect(fila(page, nombre).getByRole('button', { name: 'Reactivar', exact: true })).toBeVisible()
    expect((await usuarios(page)).some((u) => u.nombre === nombre && u.activo !== false)).toBe(false)
  } finally {
    await bajaPorNombre(page, nombre)
  }
})

// @PC-4 RN-21: el Dueño sin verificar ve «Usuarios y PIN» en el menú y al entrar se le pide el PIN.
test('usuarios: @PC-4 RN-21 al Dueño sin verificar la sección Usuarios le pide el PIN', async ({ page }) => {
  await prepararCaja(page)
  await irAConfiguracion(page)
  // Lienzo 64be: «Comercio» pasó a «Local y equipos». Lienzo 00f4: «PIN del Dueño» cuelga de «Usuarios y PIN», que pide al Dueño verificado.
  await seccionesConfiguracion(page).getByRole('link', { name: 'Usuarios y PIN', exact: true }).click()
  await expect(page.getByTestId('usuarios-falta-pin')).toContainText('Falta tu PIN')
  await expect(page.getByTestId('usuarios-poner-pin')).toBeVisible()
  await expect(page.getByTestId('usuario-fila')).toHaveCount(0)
})

// @PC-4 RN-21 ConfigCajero: con un Cajero, «Ana · Cajero», barra sin «Compras» ni «Configuración», y no entra por la dirección.
test('usuarios: @PC-4 RN-21 ConfigCajero con un Cajero operando', async ({ page }) => {
  await prepararCaja(page)
  const cajero = await crearCajero(page)
  const pedidos: string[] = []
  try {
    await operarComo(page, cajero.id, PIN_CAJERO)
    await recargar(page)
    page.on('request', (r) => pedidos.push(new URL(r.url()).pathname))
    // ADR 0141: «Configuración» no está en su menú, y escribir la dirección lo devuelve a la caja.
    for (const ruta of ['configuracion', 'configuracion/comercio', 'configuracion/cuentas-de-cobro', 'configuracion/facturacion']) {
      await page.goto(`/#/${ruta}`)
      await expect(page).toHaveURL(/#\/$/)
      await expect(page.getByTestId('seccion-configuracion')).toHaveCount(0)
    }
    // Genéricos de solo lectura: no se puede pisar el margen que el backend le oculta al Cajero.
    await page.goto('/#/productos/genericos')
    await expect(page.getByTestId('barra-gestion')).toContainText(`${cajero.nombre} · Cajero`)
    await expect(page.getByTestId('nav-gestion-compras')).toHaveCount(0)
    await expect(page.getByTestId('nav-gestion-configuracion')).toHaveCount(0)
    await expect(page.getByTestId('tabla-genericos').getByTestId('generico-fila').first()).toBeVisible()
    const ficha = page.getByTestId('ficha-generico')
    await expect(ficha).toContainText('Solo el Dueño cambia los genéricos.')
    await expect(ficha.getByRole('button', { name: 'Guardar', exact: true })).toHaveCount(0)
    await expect(ficha.getByRole('button', { name: 'Dar de baja', exact: true })).toHaveCount(0)
    await expect(page.getByTestId('nuevo-generico')).toHaveCount(0)
    // Nada se puede editar y el margen ni se muestra.
    for (const campo of await ficha.locator('input, select').all()) await expect(campo).not.toBeEditable()
    await expect(ficha.getByLabel('Margen estimado')).toHaveCount(0)
    expect(pedidos).not.toContain('/api/cuits')
    expect(pedidos).not.toContain('/api/fiscal/cuits')
  } finally {
    await restaurarDueno(page).catch(() => undefined)
    await bajaPorNombre(page, cajero.nombre)
  }
})

// @PC-4 RN-21: «Repetí el PIN» distinto no llama a la API.
test('usuarios: @PC-4 RN-21 PIN distinto en «Repetí el PIN» no llama a la API', async ({ page }) => {
  await prepararCaja(page)
  const nombre = `Cajero${letrasAlAzar(8)}`
  const cajero = await crearCajero(page)
  const llamadas: string[] = []
  try {
    await operarComo(page, await idDueno(page), PIN_E2E)
    await recargar(page)
    await abrirUsuarios(page)
    page.on('request', (r) => {
      if (r.method() === 'POST' && /\/api\/usuarios/.test(r.url())) llamadas.push(r.url())
    })

    await region(page).getByRole('button', { name: 'Usuario nuevo', exact: true }).click()
    const alta = page.getByRole('dialog', { name: 'Usuario nuevo', exact: true })
    await llenarAlta(alta, nombre, PIN_CAJERO, '9999')
    await alta.getByRole('button', { name: 'Crear el usuario', exact: true }).click()
    await expect(alta.getByRole('alert').filter({ hasText: 'Los dos PIN no coinciden.' })).toBeVisible()
    await alta.getByRole('button', { name: 'Cerrar', exact: true }).click()

    await fila(page, cajero.nombre).getByRole('button', { name: 'Cambiar el PIN', exact: true }).click()
    const cambio = page.getByRole('dialog', { name: `Cambiar el PIN de ${cajero.nombre}`, exact: true })
    await cambio.getByLabel('PIN nuevo', { exact: true }).fill(PIN_NUEVO)
    await cambio.getByLabel('Repetí el PIN', { exact: true }).fill('1111')
    await cambio.getByRole('button', { name: 'Cambiar el PIN', exact: true }).click()
    await expect(cambio.getByRole('alert').filter({ hasText: 'Los dos PIN no coinciden.' })).toBeVisible()

    expect(llamadas).toEqual([])
    expect((await usuarios(page)).some((u) => u.nombre === nombre)).toBe(false)
  } finally {
    await bajaPorNombre(page, cajero.nombre)
    await bajaPorNombre(page, nombre)
  }
})

// @PC-4 RN-21: con el Dueño verificado, guardar en Configuración no muestra la ventana del PIN; si deja de estar
// verificado (backend), pide el PIN y se completa con el correcto. Nunca se le erra el PIN al Dueño.
test('usuarios: @PC-4 RN-21 Dueño verificado guarda en Configuración sin ventana del PIN y, sin verificar, la ventana vuelve', async ({ page }) => {
  await prepararCaja(page)
  const config = async () =>
    ((await (await page.request.get('/api/configuracion')).json()) as { comercio: { valores: { nombre_fantasia: string } } }).comercio.valores.nombre_fantasia
  const original = await config()
  try {
    await operarComo(page, await idDueno(page), PIN_E2E)
    await recargar(page)
    await irAConfiguracion(page, 'comercio')
    const reg = page.getByRole('region', { name: 'Local y equipos', exact: true })
    const campo = reg.getByLabel('Nombre del local')
    await campo.fill(`${original} directo`)
    await reg.getByRole('button', { name: /Guardar/ }).click()
    await expect(reg.getByRole('status').filter({ hasText: 'Guardado.' })).toBeVisible()
    await expect(ventanaPin(page)).toHaveCount(0)
    expect(await config()).toBe(`${original} directo`)

    // «Salir» por otro lado: la pantalla todavía se cree verificada; el backend pide el PIN y aparece la ventana.
    const s = await page.request.post('/api/operador/salir', con({}))
    expect(s.status()).toBe(200)
    await campo.fill(original)
    await reg.getByRole('button', { name: /Guardar/ }).click()
    await expect(ventanaPin(page)).toBeVisible()
    await ingresarPin(page, PIN_E2E)
    await expect(ventanaPin(page)).toHaveCount(0)
    await expect.poll(config).toBe(original)
  } finally {
    const r = await page.request.get('/api/configuracion')
    const c = ((await r.json()) as { comercio: { huella: string; valores: Record<string, unknown> } }).comercio
    if (c.valores.nombre_fantasia !== original) {
      await page.request.put('/api/configuracion/comercio', con({ huella: c.huella, valores: { ...c.valores, nombre_fantasia: original }, pin: PIN_E2E }))
    }
  }
})

// @AND-1 RF-26, RF-99, RN-30: alta de un Encargado, lo que puede, su vista simple y la baja (T-AND1-04).
test('usuarios: @AND-1 RF-26 RF-99 alta de un encargado, vista simple prendida y apagarla', async ({ page }) => {
  await prepararCaja(page)
  const nombre = `Enc${letrasAlAzar(8)}`
  try {
    await bajarCajeros(page)
    await operarComo(page, await idDueno(page), PIN_E2E)
    await recargar(page)
    await abrirUsuarios(page)

    await region(page).getByRole('button', { name: 'Usuario nuevo', exact: true }).click()
    const alta = page.getByRole('dialog', { name: 'Usuario nuevo', exact: true })
    await expect(alta.getByRole('radio', { name: /^Cajero/ })).toBeChecked()
    await expect(alta).not.toContainText('Entra con la vista simple prendida.')
    await alta.getByRole('radio', { name: /^Encargado/ }).check()
    await expect(alta).toContainText('Entra con la vista simple prendida.')
    await llenarAlta(alta, nombre, '6183')
    await alta.getByRole('button', { name: 'Crear el usuario', exact: true }).click()
    await expect(alta).toHaveCount(0)
    await expect(fila(page, nombre)).toContainText('Encargado')

    await fila(page, nombre).getByRole('button', { name: nombre, exact: true }).click()
    const derecha = page.getByTestId('usuario-encargado')
    await expect(derecha).toContainText(`${nombre} usa solo el celular.`)
    await expect(derecha).toContainText('Activar una oferta o mandar un pedido')
    await expect(page.getByTestId('usuario-permisos')).toHaveCount(0)

    // Los botones de cada renglón entran enteros, sin desplazamiento de costado.
    for (const [width, height] of [[1920, 1080], [1366, 768], [1024, 768]]) {
      await page.setViewportSize({ width, height })
      const sobra = await region(page)
        .getByRole('table', { name: 'Usuarios', exact: true })
        .evaluate((t) => t.parentElement!.scrollWidth - t.parentElement!.clientWidth)
      expect(sobra, `${width}×${height}`).toBeLessThanOrEqual(0)
    }

    const llave = region(page).getByRole('switch', { name: `Vista simple de ${nombre}`, exact: true })
    await expect(llave).toBeChecked()
    await llave.click()
    const ventana = page.getByRole('dialog', { name: `Apagar la vista simple de ${nombre}`, exact: true })
    await expect(ventana).toContainText(`${nombre} va a ver la app del celular con el menú de siempre.`)
    await ventana.getByRole('button', { name: 'Volver', exact: true }).click()
    await expect(ventana).toHaveCount(0)
    await expect(llave).toBeChecked()
    await llave.click()
    await ventana.getByRole('button', { name: 'Apagar', exact: true }).click()
    await expect(ventana).toHaveCount(0)
    await expect(llave).not.toBeChecked()

    await fila(page, nombre).getByRole('button', { name: 'Dar de baja', exact: true }).click()
    await page.getByRole('dialog', { name: `¿Dar de baja a ${nombre}?`, exact: true }).getByRole('button', { name: 'Dar de baja', exact: true }).click()
    await expect(fila(page, nombre)).toContainText('De baja')
    await expect(llave).toHaveCount(0)
  } finally {
    await bajaPorNombre(page, nombre)
  }
})
