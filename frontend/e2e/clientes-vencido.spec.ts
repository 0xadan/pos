// T-PC4-07, tanda 1: deudores con antigüedad, plazo de pago del cliente y aviso de vencido al asignar (W).
// HU-07 @PC-4 (RF-86, CP-62, CP-63). Dibujos Almacén: Deudores, Deudores1920, DeudoresFiltro, DeudoresVacia,
// DeudoresVaciaFiltro, DeudoresError, ClienteEditarPlazo, ClienteEditarPlazoError, ClienteVencido.
// Lo que el backend de e2e no arma (deudas de hace 40 a 70 días) se simula con page.route.
//
// Contrato de pantalla (plan, tanda 1): deudor-fila con deudor-saldo, deudor-tramo-0-30, deudor-tramo-31-60,
// deudor-tramo-mas-60 y deudor-vencido; filtro-mas-30-dias, filtro-mas-60-dias, orden-deudores-(antiguedad|saldo);
// deudores-error; cli-plazo y cli-plazo-error; insignia-vencido en el modal «Cliente de la venta».
import { expect, test, type Page, type Route } from '@playwright/test'
import { ORIGEN, abrirEmparejada, asegurarTurnoAbierto, contarTonosError, tonosError, RUTA_GESTION, teclearHumano } from './ayudas'

const SUF = Date.now().toString(36).slice(-5)
const RANGO = 'El plazo de pago tiene que estar entre 1 y 365 días.'

interface Ant {
  t0: number
  t31: number
  t61: number
  vencido: number
  dias: number
}
interface DeudorFalso {
  id: number
  nombre: string
  tel: string | null
  saldo: number
  ant: Ant
}

const DEUDORES: DeudorFalso[] = [
  { id: 9001, nombre: 'Rosa Gómez', tel: '11 5555-8811', saldo: 1_425_050, ant: { t0: 240_000, t31: 310_000, t61: 875_050, vencido: 1_185_050, dias: 70 } },
  { id: 9002, nombre: 'Carlos Ruiz', tel: null, saldo: 525_050, ant: { t0: 0, t31: 125_050, t61: 400_000, vencido: 525_050, dias: 66 } },
  { id: 9003, nombre: 'Juan Pérez', tel: '11 4444-2020', saldo: 600_000, ant: { t0: 300_000, t31: 300_000, t61: 0, vencido: 300_000, dias: 40 } },
  { id: 9004, nombre: 'María Gómez', tel: '11 5555-1234', saldo: 1_250_000, ant: { t0: 930_000, t31: 320_000, t61: 0, vencido: 320_000, dias: 45 } },
  { id: 9005, nombre: 'Lucía Fernández', tel: '11 3333-7070', saldo: 482_000, ant: { t0: 482_000, t31: 0, t61: 0, vencido: 0, dias: 4 } },
  { id: 9006, nombre: 'Miguel Sosa', tel: '11 2222-9090', saldo: 125_050, ant: { t0: 125_050, t31: 0, t61: 0, vencido: 0, dias: 2 } },
]

function clienteJSON(d: DeudorFalso) {
  return {
    id: d.id,
    nombre: d.nombre,
    telefono: d.tel,
    doc_nro: null,
    limite_centavos: 2_000_000,
    saldo_centavos: d.saldo,
    estado_deuda: 'dentro_limite',
    activo: true,
    created_at: '2026-10-01T12:00:00.000Z',
    updated_at: '2026-12-10T12:00:00.000Z',
    deleted_at: null,
    plazo_dias: null,
    plazo_efectivo_dias: 30,
    antiguedad: {
      tramo_0_30_centavos: d.ant.t0,
      tramo_31_60_centavos: d.ant.t31,
      tramo_mas_60_centavos: d.ant.t61,
      vencido_centavos: d.ant.vencido,
      dias_deuda_mas_vieja: d.ant.dias,
      deuda_mas_vieja_desde: '2026-10-08T12:00:00.000Z',
    },
  }
}

function deudorJSON(d: DeudorFalso) {
  return { cliente: clienteJSON(d), ultimo_movimiento: '2026-12-10T12:00:00.000Z', dias_deuda: d.ant.dias }
}

const json = (r: Route, cuerpo: unknown, status = 200) => r.fulfill({ status, contentType: 'application/json', body: JSON.stringify(cuerpo) })

/** Registra los pedidos a /api/clientes/deudores y a wa.me, y las ventanas nuevas. */
function espiar(page: Page) {
  const deudores: string[] = []
  const wa: string[] = []
  let popups = 0
  page.on('request', (r) => {
    const u = r.url()
    if (/\/api\/clientes\/deudores/.test(u)) deudores.push(new URL(u).pathname + new URL(u).search)
    if (u.includes('wa.me')) wa.push(u)
  })
  page.on('popup', () => popups++)
  return { deudores, wa, popups: () => popups }
}

async function irAClientes(page: Page): Promise<void> {
  await page.goto(`/${RUTA_GESTION.clientes}`)
  await expect(page.getByRole('heading', { name: 'Clientes', level: 1 })).toBeVisible()
}

async function conDeudores(page: Page, lista: DeudorFalso[] | null): Promise<void> {
  await page.route(/\/api\/clientes\/deudores(\?.*)?$/, (r) => {
    if (lista === null) return json(r, { error: { codigo: 'error_interno', mensaje: 'Algo falló.' } }, 500)
    const u = new URL(r.request().url())
    const min = Number(u.searchParams.get('min_dias') ?? '0')
    const filtrados = lista.filter((d) => d.ant.dias >= min)
    if (u.searchParams.get('orden') === 'saldo') filtrados.sort((a, b) => b.saldo - a.saldo)
    return json(r, { deudores: filtrados.map(deudorJSON) })
  })
}

async function resumenAPI(page: Page): Promise<{ deuda: number; conDeuda: number; total: number }> {
  const r = await page.request.get('/api/clientes')
  const { clientes } = (await r.json()) as { clientes: Array<{ saldo_centavos: number; activo: boolean }> }
  const activos = clientes.filter((c) => c.activo)
  const deudores = activos.filter((c) => c.saldo_centavos > 0)
  return { deuda: deudores.reduce((s, c) => s + c.saldo_centavos, 0), conDeuda: deudores.length, total: activos.length }
}

function pesos(centavos: number): string {
  const p = Math.trunc(centavos / 100)
  const c = centavos % 100
  return `$${String(p).replace(/\B(?=(\d{3})+(?!\d))/g, '.')}${c === 0 ? '' : `,${String(c).padStart(2, '0')}`}`
}

async function crearCliente(
  page: Page,
  d: { nombre: string; telefono?: string | null; limite: number; saldoInicial: number },
): Promise<number> {
  const r = await page.request.post('/api/clientes', {
    headers: { Origin: ORIGEN },
    data: { nombre: d.nombre, telefono: d.telefono ?? null, doc_nro: null, limite_centavos: d.limite, saldo_inicial_centavos: d.saldoInicial },
  })
  expect(r.status(), await r.text()).toBe(201)
  return ((await r.json()) as { cliente: { id: number } }).cliente.id
}

/** Cambia `antiguedad` de un cliente (una lista o el objeto de una ficha) conservando el resto del backend real. */
function parcharAntiguedad(c: Record<string, unknown>, vencido: number): Record<string, unknown> {
  const saldo = c.saldo_centavos as number
  return {
    ...c,
    antiguedad: {
      tramo_0_30_centavos: saldo - vencido,
      tramo_31_60_centavos: vencido,
      tramo_mas_60_centavos: 0,
      vencido_centavos: vencido,
      dias_deuda_mas_vieja: 40,
      deuda_mas_vieja_desde: '2026-11-01T12:00:00.000Z',
    },
  }
}

const TEXTO_JUAN = 'Hola Juan Pérez, te recordamos tu saldo actual en cuenta corriente: $6.000.'

test.describe('deudores con antigüedad y plazo de pago (T-PC4-07, tanda 1)', () => {
  for (const [nombre, ancho, alto] of [['Deudores', 1366, 768], ['Deudores1920', 1920, 1080]] as const) {
    // HU-07 @PC-4 CP-62 RF-86 (dibujos Deudores y Deudores1920)
    test(`${nombre}: 6 deudores en orden, valores de CP-62, WhatsApp seguro y foco`, async ({ page, context }) => {
      await page.setViewportSize({ width: ancho, height: alto })
      await abrirEmparejada(page)
      await context.route(/^https:\/\/wa\.me\//, (r) => r.fulfill({ status: 200, body: 'ok' }))
      const espia = espiar(page)
      await conDeudores(page, DEUDORES)
      await irAClientes(page)
      await page.getByTestId('filtro-clientes-deuda').click()

      const filas = page.getByTestId('deudor-fila')
      await expect(filas).toHaveCount(6)
      for (const [i, d] of DEUDORES.entries()) await expect(filas.nth(i)).toContainText(d.nombre)
      await expect(page.getByTestId('tabla-deudores')).toContainText('0–30 días')
      await expect(page.getByTestId('tabla-deudores')).toContainText('31–60 días')
      await expect(page.getByTestId('tabla-deudores')).toContainText('Más de 60')

      const juan = filas.filter({ hasText: 'Juan Pérez' })
      await expect(juan.getByTestId('deudor-saldo')).toHaveText('$6.000')
      await expect(juan.getByTestId('deudor-tramo-0-30')).toHaveText('$3.000')
      await expect(juan.getByTestId('deudor-tramo-31-60')).toHaveText('$3.000')
      await expect(juan.getByTestId('deudor-tramo-mas-60')).toHaveText('—')
      await expect(juan.getByTestId('deudor-vencido')).toHaveText('! $3.000')
      const rosa = filas.filter({ hasText: 'Rosa Gómez' })
      await expect(rosa.getByTestId('deudor-saldo')).toHaveText('$14.250,50')
      await expect(rosa.getByTestId('deudor-tramo-mas-60')).toHaveText('$8.750,50')
      await expect(rosa.getByTestId('deudor-vencido')).toHaveText('! $11.850,50')
      await expect(filas.filter({ hasText: 'Lucía Fernández' }).getByTestId('deudor-vencido')).toHaveText('—')
      await expect(filas.filter({ hasText: 'Carlos Ruiz' }).getByRole('button', { name: 'Sin teléfono' })).toBeDisabled()

      const enlace = juan.getByRole('link', { name: 'Enviar WhatsApp' })
      const href = (await enlace.getAttribute('href')) ?? ''
      expect(decodeURIComponent(href)).toBe(`https://wa.me/5491144442020?text=${TEXTO_JUAN} Tu cuenta tiene $3.000 vencidos.`)
      await expect(enlace).toHaveAttribute('target', '_blank')
      await expect(enlace).toHaveAttribute('rel', /noopener/)

      expect(espia.wa).toEqual([])
      expect(espia.popups()).toBe(0)
      expect(espia.deudores.some((u) => u.includes('orden=antiguedad'))).toBe(true)
      await page.screenshot({ path: `test-results/T-PC4-07/${nombre}.png` })

      // (h) el clic en el enlace no deja el foco en él, y no abre la cuenta.
      await enlace.click()
      await expect(enlace).not.toBeFocused()
      await expect(page).toHaveURL(/#\/clientes$/)
    })
  }

  // HU-07 @PC-4 CP-62 RF-86 (dibujo DeudoresFiltro; (e) tarjetas sin filtrar)
  test('DeudoresFiltro: filtros por días y orden pegan al backend y las tarjetas no cambian', async ({ page }) => {
    await abrirEmparejada(page)
    const espia = espiar(page)
    await conDeudores(page, DEUDORES)
    await irAClientes(page)
    const r = await resumenAPI(page)
    await page.getByTestId('filtro-clientes-deuda').click()
    const tarjetas = async () => {
      await expect(page.getByTestId('resumen-deuda')).toContainText(pesos(r.deuda))
      await expect(page.getByTestId('resumen-con-deuda')).toContainText(String(r.conDeuda))
      await expect(page.getByTestId('resumen-clientes')).toContainText(String(r.total))
    }
    await expect(page.getByTestId('deudor-fila')).toHaveCount(6)
    await tarjetas()

    await page.getByTestId('filtro-mas-30-dias').click()
    await expect(page.getByTestId('filtro-mas-30-dias')).toHaveAttribute('aria-pressed', 'true')
    await expect(page.getByTestId('deudor-fila')).toHaveCount(4)
    expect(espia.deudores.at(-1)).toContain('min_dias=31&orden=antiguedad')
    await tarjetas()

    await page.getByTestId('orden-deudores-saldo').click()
    await expect.poll(() => espia.deudores.at(-1) ?? '').toContain('orden=saldo')
    await expect(page.getByTestId('deudor-fila').first()).toContainText('Rosa Gómez')

    await page.getByTestId('filtro-mas-60-dias').click()
    await expect(page.getByTestId('filtro-mas-60-dias')).toHaveAttribute('aria-pressed', 'true')
    await expect(page.getByTestId('filtro-mas-30-dias')).toHaveAttribute('aria-pressed', 'false')
    await expect.poll(() => espia.deudores.at(-1) ?? '').toContain('min_dias=61')
    await tarjetas()

    await page.getByLabel('Buscar clientes').fill('Rosa')
    await expect(page.getByTestId('deudor-fila')).toHaveCount(1)
    await tarjetas()
  })

  // HU-07 @PC-4 CP-62 (dibujos DeudoresVacia y DeudoresVaciaFiltro)
  test('DeudoresVacia y DeudoresVaciaFiltro: textos vacíos con los encabezados visibles', async ({ page }) => {
    await abrirEmparejada(page)
    await conDeudores(page, [])
    await irAClientes(page)
    const r = await resumenAPI(page)
    await page.getByTestId('filtro-clientes-deuda').click()
    await expect(page.getByTestId('clientes-vacio')).toContainText('Nadie debe nada.')
    await expect(page.getByTestId('tabla-deudores')).toContainText('0–30 días')
    await expect(page.getByTestId('tabla-deudores')).toContainText('Vencido')
    await page.getByTestId('filtro-mas-60-dias').click()
    await expect(page.getByTestId('clientes-vacio')).toContainText('Nadie debe hace más de 60 días.')
    await expect(page.getByTestId('tabla-deudores')).toContainText('Más de 60')
    await expect(page.getByTestId('resumen-deuda')).toContainText(pesos(r.deuda))
    await expect(page.getByTestId('resumen-con-deuda')).toContainText(String(r.conDeuda))
  })

  // HU-07 @PC-4 (dibujo DeudoresError)
  test('DeudoresError: con un 500 se ven el aviso y las tarjetas «—»; Reintentar trae las filas', async ({ page }) => {
    await abrirEmparejada(page)
    await conDeudores(page, null)
    await irAClientes(page)
    await page.getByTestId('filtro-clientes-deuda').click()
    await expect(page.getByTestId('deudores-error')).toContainText('No se pudieron cargar los deudores.')
    await expect(page.getByTestId('resumen-deuda')).toContainText('—')
    await expect(page.getByTestId('resumen-con-deuda')).toContainText('—')
    await expect(page.getByTestId('resumen-clientes')).toContainText('—')
    await page.unroute(/\/api\/clientes\/deudores(\?.*)?$/)
    await conDeudores(page, DEUDORES)
    await page.getByTestId('deudores-error').getByRole('button', { name: 'Reintentar' }).click()
    await expect(page.getByTestId('deudor-fila')).toHaveCount(6)
    await expect(page.getByTestId('deudores-error')).toHaveCount(0)
  })

  // HU-07 @PC-4 CP-62 + (1) CP-63 con backend real
  test('backend real: deuda de hoy en 0–30 sin vencido, la fila abre la cuenta y «Enviar saldo» lleva el vencido', async ({ page }) => {
    await abrirEmparejada(page)
    await asegurarTurnoAbierto(page)
    const nombre = `Juan Vencido ${SUF}`
    const id = await crearCliente(page, { nombre, telefono: '11 4444-2020', limite: 2_000_000, saldoInicial: 600_000 })
    await irAClientes(page)
    await page.getByTestId('filtro-clientes-deuda').click()
    const fila = page.getByTestId('deudor-fila').filter({ hasText: nombre })
    await expect(fila.getByTestId('deudor-tramo-0-30')).toHaveText('$6.000')
    await expect(fila.getByTestId('deudor-vencido')).toHaveText('—')
    await fila.click()
    await expect(page).toHaveURL(new RegExp(`#/clientes/${id}$`))

    // (1) Parcho antigüedad de Juan: vencido 300000 en la lista «Todos» y en la ficha.
    await page.route(/\/api\/clientes(\?.*)?$/, async (r) => {
      const res = await r.fetch()
      const cuerpo = (await res.json()) as { clientes: Array<Record<string, unknown>> }
      cuerpo.clientes = cuerpo.clientes.map((c) => (c.id === id ? parcharAntiguedad(c, 300_000) : c))
      await r.fulfill({ response: res, json: cuerpo })
    })
    await page.route(new RegExp(`/api/clientes/${id}$`), async (r) => {
      if (r.request().method() !== 'GET') return r.fallback()
      const res = await r.fetch()
      const cuerpo = (await res.json()) as { cliente: Record<string, unknown> }
      await r.fulfill({ response: res, json: { ...cuerpo, cliente: parcharAntiguedad(cuerpo.cliente, 300_000) } })
    })
    const esperado = `Hola ${nombre}, te recordamos tu saldo actual en cuenta corriente: $6.000. Tu cuenta tiene $3.000 vencidos.`
    await page.reload()
    await expect(page.getByRole('link', { name: 'Enviar saldo por WhatsApp' })).toBeVisible()
    const hrefFicha = (await page.getByRole('link', { name: 'Enviar saldo por WhatsApp' }).getAttribute('href')) ?? ''
    expect(decodeURIComponent(hrefFicha)).toContain(esperado)
    await irAClientes(page)
    const hrefLista = (await page.getByTestId('cliente-fila').filter({ hasText: nombre }).getByRole('link', { name: 'Enviar saldo' }).getAttribute('href')) ?? ''
    expect(decodeURIComponent(hrefLista)).toContain(esperado)
  })

  // HU-07 @PC-4 RF-86 (dibujos ClienteEditarPlazo y ClienteEditarPlazoError), backend real
  test('ClienteEditarPlazo y ClienteEditarPlazoError: plazo propio 45, general vacío, error de rango y alta con 60', async ({ page }) => {
    await abrirEmparejada(page)
    await asegurarTurnoAbierto(page)
    const nombre = `Plazo Propio ${SUF}`
    const id = await crearCliente(page, { nombre, telefono: null, limite: 500_000, saldoInicial: 0 })
    const plazoDe = async () => {
      const r = await page.request.get(`/api/clientes/${id}`)
      return ((await r.json()) as { cliente: { plazo_dias: number | null } }).cliente.plazo_dias
    }
    await page.goto(`/${RUTA_GESTION.cliente(id)}`)
    await page.getByRole('button', { name: 'Editar', exact: true }).click()
    const modal = page.getByRole('dialog', { name: 'Editar cliente' })
    const campo = modal.getByLabel('Plazo de pago (días)')
    await expect(campo).toHaveAttribute('placeholder', '30 (general)')
    await expect(campo).toHaveValue('')

    await campo.fill('45')
    await modal.getByRole('button', { name: 'Guardar cliente' }).click()
    await expect(modal).toHaveCount(0)
    expect(await plazoDe()).toBe(45)

    // Reabrir: se ve «45»; guardar sin tocar nada manda plazo_dias 45 (g).
    await page.getByRole('button', { name: 'Editar', exact: true }).click()
    await expect(modal.getByLabel('Plazo de pago (días)')).toHaveValue('45')
    const put = page.waitForRequest((r) => r.method() === 'PUT' && new RegExp(`/api/clientes/${id}$`).test(r.url()))
    await modal.getByRole('button', { name: 'Guardar cliente' }).click()
    expect((await put).postDataJSON().plazo_dias).toBe(45)
    await expect(modal).toHaveCount(0)

    // Vaciar el campo vuelve al general (null).
    await page.getByRole('button', { name: 'Editar', exact: true }).click()
    await modal.getByLabel('Plazo de pago (días)').fill('')
    await modal.getByRole('button', { name: 'Guardar cliente' }).click()
    await expect(modal).toHaveCount(0)
    expect(await plazoDe()).toBeNull()

    // Fuera de rango: error bajo el campo y ningún PUT.
    let puts = 0
    page.on('request', (r) => {
      if (r.method() === 'PUT' && new RegExp(`/api/clientes/${id}$`).test(r.url())) puts++
    })
    await page.getByRole('button', { name: 'Editar', exact: true }).click()
    const c2 = modal.getByLabel('Plazo de pago (días)')
    await c2.fill('366')
    await modal.getByRole('button', { name: 'Guardar cliente' }).click()
    await expect(modal.getByTestId('cli-plazo-error')).toHaveText(`✕ ${RANGO}`)
    await expect(c2).toHaveAttribute('aria-invalid', 'true')
    await expect(c2).toHaveAttribute('aria-describedby', /cli-plazo-error/)
    expect(puts).toBe(0)

    // El 400 del backend con ese texto va al mismo lugar.
    await page.route(new RegExp(`/api/clientes/${id}$`), (r) =>
      r.request().method() === 'PUT' ? json(r, { error: { codigo: 'invalid', mensaje: RANGO } }, 400) : r.fallback(),
    )
    await c2.fill('45')
    await modal.getByRole('button', { name: 'Guardar cliente' }).click()
    await expect(modal.getByTestId('cli-plazo-error')).toHaveText(`✕ ${RANGO}`)
    await page.keyboard.press('Escape')

    // Alta con plazo 60.
    const alta = `Plazo Alta ${SUF}`
    await irAClientes(page)
    await page.getByTestId('cabecera-gestion').getByRole('button', { name: '+ Nuevo cliente' }).click()
    const nuevo = page.getByRole('dialog', { name: 'Nuevo cliente' })
    await nuevo.getByLabel('Nombre').fill(alta)
    await nuevo.getByLabel('Plazo de pago (días)').fill('60')
    await nuevo.getByRole('button', { name: 'Guardar cliente' }).click()
    await expect(nuevo).toHaveCount(0)
    const lista = (await (await page.request.get(`/api/clientes?q=${encodeURIComponent(alta)}`)).json()) as {
      clientes: Array<{ nombre: string; plazo_dias: number | null }>
    }
    expect(lista.clientes.find((c) => c.nombre === alta)?.plazo_dias).toBe(60)
  })

  // HU-07 @PC-4 CP-63 (dibujo ClienteVencido): aviso en el modal de asignar cliente, no suena ni cambia la asignación
  test('ClienteVencido: insignia «! Tiene $3.000 vencidos» junto a «Debe $6.000»; Enter asigna sin sonido', async ({ page }) => {
    await contarTonosError(page)
    await abrirEmparejada(page)
    await asegurarTurnoAbierto(page)
    const nombre = `Vencida Pérez ${SUF}`
    const id = await crearCliente(page, { nombre, telefono: '11 4444-2020', limite: 2_000_000, saldoInicial: 600_000 })
    await page.route(/\/api\/clientes\?.*q=/, async (r) => {
      const res = await r.fetch()
      const cuerpo = (await res.json()) as { clientes: Array<Record<string, unknown>> }
      cuerpo.clientes = cuerpo.clientes.map((c) => (c.id === id ? parcharAntiguedad(c, 300_000) : c))
      await r.fulfill({ response: res, json: cuerpo })
    })
    await page.keyboard.press('w')
    const modal = page.getByRole('dialog', { name: 'Cliente de la venta' })
    await expect(modal).toBeVisible()
    await teclearHumano(modal.getByLabel('Buscar cliente'), `Vencida Pérez ${SUF}`)
    const opcion = modal.getByTestId('cliente-opcion').filter({ hasText: nombre })
    await expect(opcion).toBeVisible()
    await expect(opcion.getByTestId('insignia-vencido')).toHaveText('! Tiene $3.000 vencidos')
    await expect(opcion).toContainText('Debe $6.000')
    await page.keyboard.press('Enter')
    await expect(modal).toHaveCount(0)
    await expect(page.getByTestId('cliente-ticket')).toContainText(nombre)
    expect(await tonosError(page)).toBe(0)
    await page.request.post('/api/caja/ticket/cliente', { headers: { Origin: ORIGEN }, data: { cliente_id: null } })
  })
})
