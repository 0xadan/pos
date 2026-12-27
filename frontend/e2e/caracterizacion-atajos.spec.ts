// T-DIS-01 Tanda 0 (caracterización, F3): cada acción de ACCIONES_IMPLEMENTADAS (42 en 1c8e6bc),
// apretada con la tecla de config/atajos.json, produce su efecto visible en la pantalla real.
// La tabla es src/lib/testdata/despachoCaja.json (un objeto por acción: tecla, preparacion,
// observable, modo). Vocabulario:
//   preparacion: ninguna | sin_turno | ayuda_abierta | ticket_con_item | ticket_2_items |
//     ticket_2_items_primera_seleccionada | cobro_efectivo (1 Coca-Cola $1.500 y cobro abierto en
//     Efectivo) | cobro_efectivo_justo (cobro_efectivo con J ya apretada) | venta_confirmada.
//   observable: dialogo:<id aria-labelledby> | busqueda | pestana:N (1..5) | linea:N (desde 0) |
//     items:N | factura:on | recibido:<valor> | venta:cerrada | impresora:crece | sin-dialogos.
// Al terminar cada acción se cierra con Esc (si abrió algo) y se verifica el foco en Código (F7).
// RN-15 RF-27 F3 F7 @PC-1 HU-01 T-DIS-01. Los diálogos solo se abren; ninguno se confirma, salvo
// el cobro en efectivo (P) y la reimpresión (Alt+P), que usan la impresora falsa.
import { expect, test, type Page } from '@playwright/test'
import {
  CUIT_FACTURABLE,
  EAN_COCA,
  ORIGEN,
  PIN_E2E,
  abrirEmparejada,
  asegurarProducto,
  contarTonosError,
  escanearConLector,
  esperarUltimoMarcado,
  leerImpresoraFalsa,
  limpiarTicketSiExiste,
  pagoAnotado,
  prepararCuitFacturable, TITULO_COBRO,} from './ayudas'
import { bajaCuenta, cajaLista, con, crearCuenta, idEnFoco, leerTabla, simularSinTurno, tecla, ticketConCoca } from './caracterizacion-ayudas'

test.describe.configure({ mode: 'serial' })

interface Entrada {
  accion: string
  tecla: string
  preparacion: string
  observable: string
  modo: 'ESCANEO' | 'BÚSQUEDA' | 'MODAL'
}

const TEXTO_MODO = { ESCANEO: 'Modo Escaneo', 'BÚSQUEDA': 'Modo Búsqueda', MODAL: /Lector en pausa|Ventana abierta/ } as const

// Los medios del cobro (medio_*) los cubren las specs del cobro con elegirMedio().
// T-DIS-18: Alt+E ya no abre un modal sino la pantalla #/etiquetas; esa fila la cubre e2e/etiquetas-y-carteles.spec.ts.
const TABLA = Object.values(leerTabla<Record<string, Entrada>>('despachoCaja.json')).filter((e) => e.accion !== 'etiquetas' && !e.accion.startsWith('medio_'))

const EAN_ALFAJOR = '7799999000777'
const ALFAJOR = { nombre: 'Alfajor carac T-DIS-01', precioCentavos: 80_000, codigos: [{ codigo: EAN_ALFAJOR }] }

/** Tecla del mapa → tecla de Playwright. */
function aPlaywright(t: string): string {
  const base: Record<string, string> = { Espacio: ' ', Supr: 'Delete', '↑': 'ArrowUp', '↓': 'ArrowDown' }
  if (base[t] !== undefined) return base[t]
  if (t.startsWith('Alt+')) return `Alt+${t.slice(4).toLowerCase()}`
  return /^[A-Z]$/.test(t) ? t.toLowerCase() : t
}

const indicador = (page: Page) => page.getByTestId('indicador-modo')
const filas = (page: Page) => page.getByTestId('ticket-item')

async function preparar(page: Page, prep: string): Promise<void> {
  if (prep === 'sin_turno') {
    await contarTonosError(page)
    await abrirEmparejada(page)
    await simularSinTurno(page)
    return
  }
  await cajaLista(page)
  switch (prep) {
    case 'ninguna':
      return
    case 'ayuda_abierta':
      await tecla(page, 'h')
      await expect(page.locator('[role="dialog"][aria-labelledby="titulo-ayuda"]')).toBeVisible()
      return
    case 'ticket_con_item':
      await ticketConCoca(page)
      return
    case 'ticket_2_items':
    case 'ticket_2_items_primera_seleccionada':
      await ticketConCoca(page)
      await page.waitForTimeout(150)
      await escanearConLector(page, EAN_ALFAJOR)
      await expect(filas(page)).toHaveCount(2)
      if (prep === 'ticket_2_items_primera_seleccionada') {
        await tecla(page, 'ArrowUp')
        await expect(filas(page).nth(0)).toHaveAttribute('data-seleccionado', 'true')
      }
      return
    case 'cobro_efectivo':
    case 'cobro_efectivo_justo':
      await ticketConCoca(page)
      await tecla(page, ' ')
      await expect(page.getByRole('dialog', { name: TITULO_COBRO })).toBeVisible()
      await tecla(page, 'Alt+1') // T-DIS-05, decisión 13: el medio se elige con Alt+N
      await expect(page.locator('[data-campo="recibido"]')).toBeVisible()
      if (prep === 'cobro_efectivo_justo') {
        // Vacío, J («Agregar») no anota nada: lo que sigue cobra justo (propuestas 0141 y 0142).
        await tecla(page, 'j')
        await expect(page.getByTestId('cobro-vuelto')).toHaveText('Enter: pagó justo')
        await expect(page.getByTestId('cobro-parte')).toHaveCount(0)
      }
      return
    case 'venta_confirmada': {
      // Una venta cobrada por API; la caja recarga y queda sin ticket.
      const e = await page.request.post('/api/caja/ticket/escanear', con({ codigo: EAN_COCA, origen: 'teclado', multiplicador: 1, importe_centavos: null }))
      expect(e.status(), await e.text()).toBe(200)
      const c = await page.request.post('/api/caja/ticket/cobrar', con({ pagos: [{ medio: 'EFECTIVO', monto_centavos: 150_000, efectivo_recibido_centavos: 150_000 }], imprimir: false }))
      expect(c.status(), await c.text()).toBe(200)
      await page.reload()
      await expect(page.getByTestId('resumen-turno')).toBeVisible()
      await expect(page.getByLabel('Código')).toBeFocused()
      return
    }
    default:
      throw new Error(`preparacion desconocida: ${prep}`)
  }
}

async function afirmar(page: Page, e: Entrada, impresoraAntes: number): Promise<void> {
  const [tipo, valor] = e.observable.split(/:(.*)/s)
  switch (tipo) {
    case 'dialogo':
      await expect(page.locator(`[role="dialog"][aria-labelledby="${valor}"]`)).toBeVisible()
      break
    case 'busqueda':
      await expect(page.getByTestId('panel-busqueda')).toBeVisible()
      await expect(page.getByLabel('Buscar', { exact: true })).toBeFocused()
      break
    case 'pestana':
      await expect(page.getByRole('tab').nth(Number(valor) - 1)).toHaveAttribute('aria-selected', 'true')
      break
    case 'linea':
      await expect(filas(page).nth(Number(valor))).toHaveAttribute('data-seleccionado', 'true')
      break
    case 'items':
      await expect(filas(page)).toHaveCount(Number(valor))
      break
    case 'total':
      await expect(page.getByTestId('ticket-total')).toHaveText(valor)
      break
    case 'factura':
      // Lienzo 64be: el botón «Factura» salió de la barra; la marca del ticket es la señal.
      await expect(page.getByTestId('ticket-factura-marca')).toBeVisible()
      break
    case 'recibido':
      // T-CERO-03: con separador de miles; el «$» es la unidad del campo.
      await expect(page.locator('[data-campo="recibido"]')).toHaveValue(valor.replace(/\B(?=(\d{3})+(?!\d))/g, '.'))
      break
    case 'venta':
      await expect(page.getByRole('dialog')).toHaveCount(0)
      await expect(filas(page)).toHaveCount(0)
      break
    case 'impresora':
      await expect.poll(() => leerImpresoraFalsa().length, { timeout: 10_000 }).toBeGreaterThan(impresoraAntes)
      break
    case 'sin-dialogos':
      await expect(page.getByRole('dialog')).toHaveCount(0)
      break
    default:
      throw new Error(`observable desconocido: ${e.observable}`)
  }
  await expect(indicador(page)).toHaveText(TEXTO_MODO[e.modo])
}

test.beforeAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    await asegurarProducto(page, ALFAJOR)
  } finally {
    await page.close()
  }
})

for (const e of TABLA) {
  // RN-15 RF-27 F3 F7 "<accion> con <tecla>: su efecto visible y el foco vuelve a Código"
  test(`atajos: ${e.accion} (${e.tecla}) → ${e.accion === 'justo' ? 'agregar:1000' : e.observable}`, async ({ page }) => {
    await preparar(page, e.preparacion)
    // C marca el ticket para facturar y el backend exige un CUIT facturable con cuenta de cobro
    // (sin_cuit_facturable): se prepara uno y se da de baja al terminar.
    let cuenta: number | null = null
    if (e.accion === 'alternar_factura') {
      await prepararCuitFacturable(page)
      cuenta = await crearCuenta(page, { cuit: CUIT_FACTURABLE, nombre: `Carac atajos ${Date.now()}`, transferencia: true }, PIN_E2E)
    }
    try {
      await correr(page, e)
    } finally {
      if (cuenta !== null) await bajaCuenta(page, cuenta, PIN_E2E)
    }
  })
}

async function correr(page: Page, e: Entrada): Promise<void> {
  const impresoraAntes = leerImpresoraFalsa().length

  if (e.accion === 'justo') {
    // Propuesta 0142: J pasó de «Justo» a «Agregar» (la tabla conserva el observable viejo): anota el pago parcial.
    await page.locator('[data-campo="recibido"]').fill('1000')
    await page.waitForTimeout(150)
    await tecla(page, aPlaywright(e.tecla))
    await expect(pagoAnotado(page.getByRole('dialog', { name: TITULO_COBRO }), 'Efectivo')).toContainText('$1.000')
    await expect(page.getByTestId('cobro-total')).toHaveText('$500')
    await expect(indicador(page)).toHaveText(TEXTO_MODO[e.modo])
  } else {
    await tecla(page, aPlaywright(e.tecla))
    await afirmar(page, e, impresoraAntes)
  }

  // Cierre: lo que abrió un diálogo, la búsqueda o el cobro se cierra con Esc.
  if (e.preparacion === 'sin_turno') {
    await tecla(page, 'Escape')
    await expect(page.getByRole('dialog')).toHaveCount(0)
    await page.unroute('**/api/caja/turno')
    return
  }
  if (e.modo !== 'ESCANEO') {
    await tecla(page, 'Escape')
    await expect(page.getByRole('dialog')).toHaveCount(0)
    await expect(indicador(page)).toHaveText('Modo Escaneo')
  }
  await expect.poll(() => idEnFoco(page)).toBe('campo-codigo')

  // Lo que dejó un efecto en el ticket o en la espera se limpia.
  if (e.accion === 'enviar_espera') {
    await tecla(page, 'q')
    await esperarUltimoMarcado(page)
    await tecla(page, 'Enter')
    await expect(filas(page)).toHaveCount(1)
  }
  await limpiarTicketSiExiste(page)
}

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    await limpiarTicketSiExiste(page)
    const r = await page.request.get('/api/productos')
    if (r.status() === 200) {
      const prods = (await r.json()) as Array<{ id: number; nombre: string; activo: boolean }>
      for (const p of prods) {
        if (p.activo && p.nombre === ALFAJOR.nombre) await page.request.post(`/api/productos/${p.id}/baja`, { headers: { Origin: ORIGEN } })
      }
    }
  } finally {
    await page.close()
  }
})
