// RF-12, RF-13, RF-43, RF-66, RF-82, RF-93 (FIX-20261229-simulacion-3, M4): si una pantalla no pudo leer sus datos lo dice y ofrece
// «Reintentar». No muestra «No hay…», «Todavía no…» ni un total en $0, que serían datos que no se saben.
import { expect, test, type Page } from '@playwright/test'
import { ORIGEN, PIN_E2E, abrirEmparejada } from './ayudas'

test.use({ actionTimeout: 15_000 })

const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const VACIOS = /No hay |No encontramos|Todavía no (hay|cargaste)|\$0|0 de 9|al día|Nada por pagar/

/** Hace fallar los GET de esos pedidos hasta que se llama a lo que devuelve. */
async function cortar(page: Page, rutas: RegExp): Promise<() => Promise<void>> {
  await page.route(rutas, (r) =>
    r.request().method() === 'GET' ? r.fulfill({ status: 500, json: { error: { codigo: 'interno', mensaje: 'Algo falló.' } } }) : r.fallback(),
  )
  return () => page.unroute(rutas)
}

interface Caso {
  nombre: string
  hash: string
  rutas: RegExp
  /** La parte de la pantalla que no se pudo leer. */
  zona: string
  mensaje: string
  boton?: string
  despues: (page: Page) => Promise<void>
}

const CASOS: Caso[] = [
  {
    nombre: 'grupos de precio', hash: '#/productos/grupos', rutas: /\/api\/grupos-precio(\?.*)?$/, zona: 'tabla-grupos', mensaje: 'No se pudieron leer los grupos.',
    despues: async (page) => expect(page.getByTestId('grupo-fila').or(page.getByText('Todavía no hay grupos.')).first()).toBeVisible(),
  },
  {
    nombre: 'genéricos', hash: '#/productos/genericos', rutas: /\/api\/configuracion\/genericos/, zona: 'genericos', mensaje: 'No se pudieron leer los genéricos.',
    despues: async (page) => expect(page.getByTestId('tabla-genericos')).toBeVisible(),
  },
  {
    nombre: 'categorías y rubros', hash: '#/productos/categorias', rutas: /\/api\/(rubros|categorias)(\?.*)?$/, zona: 'contenido-productos', mensaje: 'No se pudieron leer las categorías y los rubros.',
    despues: async (page) => expect(page.getByTestId('error-carga')).toHaveCount(0),
  },
  {
    nombre: 'cola de etiquetas', hash: '#/etiquetas', rutas: /\/api\/etiquetas(\?.*)?$/, zona: 'pestana-etiquetas', mensaje: 'No se pudieron leer las etiquetas.',
    despues: async (page) => expect(page.getByTestId('etiquetas-lista').or(page.getByTestId('etiquetas-vacio')).first()).toBeVisible(),
  },
  {
    nombre: 'proveedores', hash: '#/compras/proveedores', rutas: /\/api\/proveedores(\?.*)?$/, zona: 'proveedores-panel', mensaje: 'No se pudieron leer los proveedores.',
    despues: async (page) => expect(page.getByTestId('proveedor-fila').or(page.getByTestId('proveedores-vacio')).first()).toBeVisible(),
  },
  {
    nombre: 'pagos a proveedores', hash: '#/compras/reposicion/agenda', rutas: /\/api\/pagos-pendientes(\?.*)?$/, zona: 'agenda', mensaje: 'No se pudieron leer los pagos.', boton: 'agenda-no-carga-reintentar',
    despues: async (page) => expect(page.getByTestId('agenda-total')).toBeVisible(),
  },
]

for (const c of CASOS) {
  test(`M4: ${c.nombre} sin poder leer`, async ({ page }) => {
    await abrirEmparejada(page)
    const soltar = await cortar(page, c.rutas)
    await page.goto(`/${c.hash}`)
    const zona = page.getByTestId(c.zona)
    await expect(zona.getByText(c.mensaje)).toBeVisible()
    await expect(zona).not.toContainText(VACIOS)
    await soltar()
    await zona.getByTestId(c.boton ?? 'error-carga-reintentar').click()
    await expect(page.getByText(c.mensaje)).toHaveCount(0)
    await c.despues(page)
  })
}

test('M4: sin las deudas, un proveedor no figura «al día»', async ({ page }) => {
  await abrirEmparejada(page)
  const r = await page.request.post('/api/proveedores', con({ nombre: `Proveedor sin deudas ${Date.now()}`, cuit: null, telefono: null, contacto: null, dias_visita: null, notas: null }))
  expect(r.ok(), await r.text()).toBeTruthy()
  await cortar(page, /\/api\/pagos-pendientes(\?.*)?$/)
  await page.goto('/#/compras/proveedores')
  await expect(page.getByTestId('proveedor-fila').first()).toBeVisible()
  await expect(page.getByTestId('proveedor-deuda-texto')).toContainText('No se pudo leer')
  await expect(page.getByTestId('lista-proveedores')).not.toContainText('al día')
  await expect(page.getByTestId('proveedor-deuda-texto')).not.toContainText(VACIOS)
})

test('M4: historial del Asistente sin poder leer', async ({ page }) => {
  await abrirEmparejada(page)
  expect((await page.request.put('/api/ia/clave', con({ clave: 'clave-falsa-e2e-lecturas', pin: PIN_E2E }))).status()).toBe(204)
  try {
    const { usuarios } = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
    const dueno = usuarios.find((u) => u.rol === 'DUENO')!.id
    expect((await page.request.post('/api/operador', con({ usuario_id: dueno, pin: PIN_E2E }))).status()).toBe(200)
    const soltar = await cortar(page, /\/api\/asistente\/conversaciones(\?.*)?$/)
    await page.goto('/#/asistente')
    const zona = page.getByTestId('asistente')
    await expect(zona.getByText('No se pudieron leer las consultas.')).toBeVisible()
    await expect(zona).not.toContainText('Todavía no hay consultas.')
    await soltar()
    await zona.getByTestId('error-carga-reintentar').click()
    await expect(page.getByTestId('asistente-fila').or(page.getByTestId('asistente-sin-historial')).first()).toBeVisible()
  } finally {
    await page.request.post('/api/ia/clave/borrar', con({ pin: PIN_E2E }))
    await page.request.post('/api/operador/salir', con({}))
  }
})
