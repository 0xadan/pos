// T-DIS-01 Tanda 0 (caracterización, F1/F7): las 20 banderas de modal de CajaPC.svelte
// en 1c8e6bc, vistas desde la pantalla. Por cada modal que se alcanza por teclado o clic
// (todos menos `reabriendo` y `esperaQR`, que cubren cobro-qr*.spec.ts): abre, el
// indicador pasa a MODAL, una lectura del lector se trata según su tipo (RN-15) y Esc
// cierra devolviendo el foco a Código (RNF-16). La tabla es src/lib/testdata/modalesCaja.json.
// RN-15 ADR-0013 RNF-16 F1 F7 @PC-1 HU-01 T-DIS-01. Solo lectura de la pantalla: no
// confirma nada salvo el cobro en efectivo del último caso.
import { expect, test, type Page } from '@playwright/test'
import {
  EAN_COCA,
  descartarEtiquetasPendientesDe,
  ORIGEN,
  abrirEmparejada,
  abrirMas,
  asegurarProducto,
  contarTonosError,
  escanearConLector,
  limpiarTicketSiExiste,
  teclearHumano,
  tonosError, TITULO_COBRO, BOTON_CREAR_PRODUCTO, RE_CODIGO_INEXISTENTE} from './ayudas'
import {
  AVISO_COBRO,
  AVISO_MODAL,
  cajaLista,
  idEnFoco,
  OSC_POR_SONIDO,
  leerTabla,
  pausaHumana,
  simularSinTurno,
  tecla,
  ticketConCoca,
} from './caracterizacion-ayudas'

test.describe.configure({ mode: 'serial' })

interface Fila {
  bandera: string
  abre: string | null
  dialogo: string | null
  modalAbierto: boolean
  sinConsultor: boolean
  tipoModal: 'campo_codigo' | 'consultor' | 'pesable' | 'cobro' | 'ignorar'
  alLeer: number
  cancelar: number | null
  confirmar: number | null
}

const TABLA = leerTabla<{ filas: Fila[] }>('modalesCaja.json').filas
const ALCANZABLES = TABLA.filter((f) => f.abre !== null && f.bandera !== 'esperaQR' && f.bandera !== 'reabriendo' && f.bandera !== 'etiquetas' && f.bandera !== 'cobrosRecibidos')
// La columna de cobros recibidos ya no es un modal (lienzo C-Cobros-recibidos): su prueba va al final. La bandera
// `cobrosRecibidos` es la pregunta de antes de facturar (e2e/caja-diseno-ticket.spec.ts).
// T-DIS-18: Alt+E ya no abre un modal sino la pantalla #/etiquetas; esa fila la cubre e2e/etiquetas-y-carteles.spec.ts.

const EAN_INEXISTENTE = '7799999000999'
const PLU_CARAC = 391

const indicador = (page: Page) => page.getByTestId('indicador-modo')

/** Abre el modal de la fila. Cada tecla va después de una pausa de persona. */
const ABRIR: Record<string, (page: Page) => Promise<void>> = {
  fondo: async (page) => tecla(page, 'f'),
  generico: async (page) => {
    await pausaHumana(page)
    await teclearHumano(page.getByLabel('Código'), '02')
    await page.keyboard.press('Enter')
  },
  pesable: async (page) => {
    await pausaHumana(page)
    await teclearHumano(page.getByLabel('Código'), String(PLU_CARAC))
    await page.keyboard.press('Enter')
  },
  rapido: async (page) => {
    await escanearConLector(page, EAN_INEXISTENTE)
    await expect(page.getByText(RE_CODIGO_INEXISTENTE)).toBeVisible()
    await page.getByRole('button', { name: BOTON_CREAR_PRODUCTO, exact: true }).click()
  },
  ayuda: async (page) => tecla(page, 'h'),
  consultor: async (page) => tecla(page, 'v'),
  espera: async (page) => tecla(page, 'q'),
  cliente: async (page) => tecla(page, 'w'),
  cobroCC: async (page) => tecla(page, 'Alt+w'),
  cobro: async (page) => tecla(page, ' '),
  cancelar: async (page) => tecla(page, 'F11'),
  caja: async (page) => tecla(page, 'r'),
  ajuste: async (page) => tecla(page, 'e'),
  pin: async (page) => tecla(page, 'g'),
  consultarVentas: async (page) => tecla(page, 'Alt+t'),
  senaEnvase: async (page) => {
    await pausaHumana(page)
    await abrirMas(page, 'sena')
  },
  informe: async (page) => tecla(page, 'Alt+z'),
  etiquetas: async (page) => tecla(page, 'Alt+e'),
}

async function etiquetasPendientes(page: Page): Promise<Array<{ id: number }>> {
  const r = await page.request.get('/api/etiquetas?estado=PENDIENTE')
  expect(r.status()).toBe(200)
  return (await r.json()) as Array<{ id: number }>
}

test.beforeAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    await asegurarProducto(page, {
      nombre: 'Fiambre carac T-DIS-01',
      tipo: 'PESABLE',
      categoria: 'Fiambrería',
      plu: PLU_CARAC,
      precioKgCentavos: 1_000_000,
    })
  } finally {
    await page.close()
  }
})

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  try {
    await abrirEmparejada(page)
    await limpiarTicketSiExiste(page)
    const r = await page.request.get('/api/productos?tipo=PESABLE')
    if (r.status() === 200) {
      const prods = (await r.json()) as Array<{ id: number; plu: number | null; activo: boolean }>
      for (const p of prods) {
        if (p.activo && p.plu === PLU_CARAC) {
          await page.request.post(`/api/productos/${p.id}/baja`, { headers: { Origin: ORIGEN } })
        }
      }
    }
  } finally {
    await page.close()
  }
})

for (const fila of ALCANZABLES) {
  // RN-15 ADR-0013 F1 F7 "<bandera>: abre, ignora o enruta la lectura, Esc cierra y el foco vuelve a Código"
  test(`modales: ${fila.bandera} (${fila.abre}) abre, trata la lectura como ${fila.tipoModal} y Esc devuelve el foco a Código`, async ({ page }) => {
    const sinTurno = fila.bandera === 'fondo'
    if (sinTurno) {
      await contarTonosError(page)
      await abrirEmparejada(page)
      await simularSinTurno(page)
    } else {
      await cajaLista(page)
      await ticketConCoca(page)
    }
    if (fila.bandera === 'etiquetas') await descartarEtiquetasPendientesDe(page, 'Coca-Cola 2.25L') // la del alta
    const colaAntes = fila.bandera === 'etiquetas' ? (await etiquetasPendientes(page)).length : 0

    await ABRIR[fila.bandera](page)
    const dialogo = page.locator(`[role="dialog"][aria-labelledby="${fila.dialogo}"]`)
    await expect(dialogo).toBeVisible()
    await expect(indicador(page)).toHaveText(/Lector en pausa|Ventana abierta/)

    // (b) una lectura del lector
    // La pausa de persona separa la tecla que abrió el modal de la ráfaga (ADR 0013: el contexto
    // se fija con la primera tecla de la ráfaga).
    await pausaHumana(page)
    const tonosAntes = await tonosError(page)
    await escanearConLector(page, EAN_COCA)
    if (fila.tipoModal === 'ignorar' || fila.tipoModal === 'pesable' || fila.tipoModal === 'cobro') {
      await expect(page.getByTestId('aviso-lector')).toHaveText(fila.tipoModal === 'cobro' ? AVISO_COBRO : AVISO_MODAL)
      await expect.poll(() => tonosError(page)).toBe(tonosAntes + OSC_POR_SONIDO)
    } else {
      // campo_codigo (rapido, etiquetas) y consultor: se llena su campo, sin aviso ni tono de error.
      await expect(page.getByTestId('aviso-lector')).toHaveCount(0)
      expect(await tonosError(page)).toBe(tonosAntes)
      if (fila.bandera === 'rapido') await expect(dialogo.getByLabel('Código')).toHaveValue(EAN_COCA)
      if (fila.bandera === 'consultor') await expect(dialogo.getByLabel('Código')).toHaveValue(EAN_COCA)
      if (fila.bandera === 'etiquetas') {
        await expect.poll(async () => (await etiquetasPendientes(page)).length).toBe(colaAntes + 1)
      }
    }
    if (!sinTurno) {
      await expect(page.getByTestId('ticket-item')).toHaveCount(1)
      await expect(page.getByTestId('ticket-total')).toHaveText('$1.500')
    }
    await expect(dialogo).toBeVisible()

    // etiquetas: se descarta lo que agregó la lectura para no dejar la cola distinta.
    if (fila.bandera === 'etiquetas') {
      const despues = await etiquetasPendientes(page)
      for (const e of despues.slice(colaAntes)) {
        const d = await page.request.post(`/api/etiquetas/${e.id}/descartar`, { headers: { Origin: ORIGEN } })
        expect(d.status()).toBeLessThan(300)
      }
    }

    // (c) Esc cierra y devuelve el foco a Código (sin turno no hay campo Código: solo se afirma el cierre)
    await tecla(page, 'Escape')
    await expect(dialogo).toHaveCount(0)
    await expect(indicador(page)).toHaveText('Modo Escaneo')
    if (!sinTurno) await expect.poll(() => idEnFoco(page)).toBe('campo-codigo')
    if (sinTurno) await page.unroute('**/api/caja/turno')
  })
}

// RN-15 (lienzo C-Cobros-recibidos): con los cobros al costado no hay pausa: el lector suma al ticket y Esc cierra.
test('cobros recibidos al costado: el lector sigue en Escaneo y Esc devuelve los productos', async ({ page }) => {
  await cajaLista(page)
  await ticketConCoca(page)
  const ahora = new Date().toISOString()
  await page.route(/\/api\/cobros-recibidos(\?.*)?$/, (r) =>
    r.request().method() !== 'GET'
      ? r.continue()
      : r.fulfill({
          json: {
            cobros: [],
            cuentas: [
              {
                cuenta_cobro_id: 7003, cuenta_nombre: 'MP Modales', ver_cobros: true, sonido_cobros: false,
                ultima_consulta_en: ahora, ultimo_intento_en: ahora, estado_consulta: 'OK',
              },
            ],
          },
        }),
  )
  await page.reload()
  await expect(page.getByTestId('ticket-item')).toHaveCount(1)
  await pausaHumana(page)
  await page.getByTestId('boton-cobros-recibidos').click()
  const columna = page.getByTestId('ventana-cobros-recibidos')
  await expect(columna).toBeVisible()
  await expect(indicador(page)).toHaveText('Modo Escaneo')
  await expect(page.getByTestId('boton-consultar-precio')).toBeEnabled()
  await expect.poll(() => idEnFoco(page)).toBe('campo-codigo')

  await pausaHumana(page)
  await escanearConLector(page, EAN_COCA)
  await expect(page.getByTestId('ticket-total')).toHaveText('$3.000')
  await expect(columna).toBeVisible()

  await tecla(page, 'Escape')
  await expect(columna).toHaveCount(0)
  await expect.poll(() => idEnFoco(page)).toBe('campo-codigo')
})

// F1: Enter en la ayuda la cierra; en fondo y genérico con el campo vacío el diálogo sigue visible.
test('modales: Enter cierra la ayuda y no cierra fondo ni genérico con el campo vacío', async ({ page }) => {
  await cajaLista(page)
  await tecla(page, 'h')
  const ayuda = page.locator('[role="dialog"][aria-labelledby="titulo-ayuda"]')
  await expect(ayuda).toBeVisible()
  await tecla(page, 'Enter')
  await expect(ayuda).toHaveCount(0)
  await expect(indicador(page)).toHaveText('Modo Escaneo')

  await ABRIR.generico(page)
  const generico = page.locator('[role="dialog"][aria-labelledby="titulo-generico-importe"]')
  await expect(generico).toBeVisible()
  await tecla(page, 'Enter')
  await expect(generico.getByLabel('Importe')).toHaveValue('')
  await expect(generico).toBeVisible()
  await tecla(page, 'Escape')
  await expect(generico).toHaveCount(0)

  await page.route('**/api/caja/turno', (r) => r.fulfill({ status: 200, contentType: 'application/json', body: '{"turno":null}' }))
  await page.reload()
  await expect(page.getByText('La caja está cerrada')).toBeVisible()
  await tecla(page, 'f')
  const fondo = page.locator('[role="dialog"][aria-labelledby="titulo-fondo-fijo"]')
  await expect(fondo).toBeVisible()
  await tecla(page, 'Enter')
  await expect(fondo).toBeVisible()
  await tecla(page, 'Escape')
  await expect(fondo).toHaveCount(0)
  await page.unroute('**/api/caja/turno')
})

// F7 RNF-16: el foco vuelve a Código tras cobrar en efectivo (Espacio, J, Enter) y tras Esc en Búsqueda (A, Esc).
test('modales: el foco vuelve a Código tras cobrar en efectivo y tras Esc en Búsqueda', async ({ page }) => {
  await cajaLista(page)
  await ticketConCoca(page)
  const cobro = page.getByRole('dialog', { name: TITULO_COBRO })
  await tecla(page, ' ')
  await expect(cobro).toBeVisible()
  // Con lo recibido vacío, J («Agregar») no anota nada y Enter cobra justo (propuestas 0141 y 0142).
  await tecla(page, 'j')
  await expect(cobro.getByTestId('cobro-vuelto')).toHaveText('Enter: pagó justo')
  await tecla(page, 'Enter')
  await expect(cobro).toHaveCount(0)
  await expect(page.getByTestId('ticket-item')).toHaveCount(0)
  await expect.poll(() => idEnFoco(page)).toBe('campo-codigo')

  await tecla(page, 'a')
  await expect(indicador(page)).toHaveText('Modo Búsqueda')
  await tecla(page, 'Escape')
  await expect(indicador(page)).toHaveText('Modo Escaneo')
  await expect.poll(() => idEnFoco(page)).toBe('campo-codigo')
})
