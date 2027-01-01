// Ayudas de Playwright (make test-e2e). El backend lo levanta el webServer de
// playwright.config.ts con e2e/servidor.sh: binario con -tags e2e, datos en
// una carpeta temporal, 127.0.0.1:7171 y `pos-server e2e-semilla` con
// POS_E2E_PIN = PIN_E2E. Las specs comparten ese backend: reemparejar
// invalida la cookie de los otros contextos, por eso el config tiene que
// correr con workers: 1 (sin fullyParallel). T-PC1-08 (a).
//
// Desde T-PC1-09 (decisión 11): el inicio es la vista de caja
// (views/CajaPC.svelte, git mv de Inicio.svelte) con el título «Caja», con o
// sin turno abierto. Solo caja-apertura.spec.ts abre turno (corre primero por
// orden alfabético y en modo serial); las demás specs ven la caja con o sin
// turno según el orden, por eso esperan el título y no un texto de estado.
//
// Textos y roles que asumen las specs (plan T-PC1-08 a, "Frontend"):
//   Emparejar.svelte: campo con etiqueta "PIN" (type=password, inputmode=numeric)
//                     y botón "Emparejar"; el error muestra el mensaje del backend.
//   CajaPC.svelte:    título (heading) "Caja" (T-PC1-09).
//   IndicadorConexion: sin texto cuando anda bien (T-DIS-02); "Sin conexión con el sistema" cuando falla.
//
// Desde T-PC1-11 (RN-15, plan "Plan de pruebas", convención Playwright): la
// caja distingue el lector por velocidad (ráfaga a menos de
// lector_umbral_ms = 50 ms terminada en Enter, ≥ 4 caracteres). Las specs
// simulan el lector con escanearConLector (5 ms entre teclas + Enter) y a la
// persona con teclearHumano (120 ms entre teclas) o fill(); escribir de un
// tirón 4 o más caracteres + Enter sería una lectura.
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { expect, type CDPSession, type Locator, type Page } from '@playwright/test'

export const PIN_E2E = process.env.POS_E2E_PIN ?? '7391'
// Puerto del backend e2e: 7171, o el que fija e2e/paralelo.sh para cada parte
// (POS_E2E_PUERTO), que corre con su propio backend y su carpeta temporal.
export const PUERTO_E2E = Number(process.env.POS_E2E_PUERTO ?? 7171)
export const ORIGEN = `http://127.0.0.1:${PUERTO_E2E}`
export const ORIGEN_WS = `ws://127.0.0.1:${PUERTO_E2E}`

export const TXT_SIN_CONEXION = 'Sin conexión con el sistema'
// T-DIS-05 tanda 3: textos del lienzo de la caja (aviso de código inexistente, estado vacío, búsqueda).
/** «No encontramos el código N.» (C-Errores). */
export const TXT_CODIGO_INEXISTENTE = (codigo: string): string => `No encontramos el código ${codigo}.`
/** Cualquier «No encontramos el código N.» (para las specs que no conocen el código). */
export const RE_CODIGO_INEXISTENTE = /No encontramos el código \d+\./
export const BOTON_CREAR_PRODUCTO = 'Crear producto'
export const BOTON_CERRAR_AVISO = 'Cerrar aviso'
export const BOTON_BUSCAR = 'Buscar'
export const BOTON_REIMPRIMIR = 'Reimprimir'
export const TXT_ESCANEA_EMPEZAR = 'Escaneá un producto para empezar la próxima venta'
export const TXT_PLACEHOLDER_CODIGO = 'Escaneá o escribí un código'

/**
 * Espera la conexión en vivo: el indicador no dice nada cuando anda bien (T-DIS-02, decisión 4), así
 * que se espera el atributo `data-estado="conectado"` del indicador (condición positiva). `sin-internet`
 * también vale: solo se muestra con el sistema conectado y depende de la red de la PC que corre las pruebas.
 */
/**
 * Abre «Ventas» con Alt+T. Recién recargada, la caja no atiende esa tecla hasta saber si hay turno (teclado/caja.ts):
 * se repite hasta que la ventana abre, en vez de perder la tecla cuando la PC va lenta.
 */
export async function abrirVentasConTecla(page: Page): Promise<Locator> {
  const modal = page.getByRole('dialog', { name: 'Ventas' })
  await expect(async () => {
    if (!(await modal.isVisible())) await page.keyboard.press('Alt+t')
    await expect(modal).toBeVisible({ timeout: 1_500 })
  }).toPass({ timeout: 15_000 })
  return modal
}

export async function esperarConectada(page: Page): Promise<void> {
  await expect(page.locator('[data-testid="indicador-conexion"]').first()).toHaveAttribute('data-estado', /^(conectado|sin-internet)$/)
}

/**
 * Toca `nombre` en el menú lateral, que está siempre a la vista (también en la caja). Acepta los textos de antes
 * («Cobros recibidos», «Facturas pendientes»); «Conciliación» es una pestaña de «Cobros». El enlace puede traer el
 * contador pegado.
 */
export async function irAGestion(page: Page, nombre: string): Promise<void> {
  const barra = barraGestion(page)
  await expect(barra).toBeVisible()
  const alias: Record<string, string> = { 'Cobros recibidos': 'Cobros', 'Facturas pendientes': 'Facturas', Conciliación: 'Cobros' }
  const enlace = barra.getByRole('link', { name: new RegExp(`^${alias[nombre] ?? nombre}`) })
  await enlace.click()
  await expect(enlace).toHaveAttribute('aria-current', 'page')
  if (nombre === 'Conciliación') await page.getByTestId('pestana-conciliacion').click()
}

/**
 * El recordatorio de recategorización (RF-70) lo decide el backend con la fecha real (enero, julio y los primeros días
 * de febrero y agosto) y, con el Dueño, ocupa la banda de la caja delante de los avisos que esperan otras specs. Acá se
 * le quita solo ese campo a `GET /api/fiscal/tope`; el resto de la respuesta pasa como viene. Lo prueba fiscal-tope.spec.ts.
 */
export async function sinRecordatorioTope(page: Page): Promise<void> {
  await page.route('**/api/fiscal/tope', async (ruta) => {
    try {
      const respuesta = await ruta.fetch()
      if (!respuesta.ok()) return await ruta.fulfill({ response: respuesta })
      const cuerpo = (await respuesta.json()) as Record<string, unknown>
      await ruta.fulfill({ response: respuesta, json: { ...cuerpo, recordatorio: null } })
    } catch {
      // Sin backend o con la página cerrándose: igual que un pedido que no llega.
      await ruta.abort().catch(() => {})
    }
  })
}

/** Título de la vista de caja (con o sin turno abierto). T-PC1-09. */
export function tituloCaja(page: Page): Locator {
  return page.getByRole('heading', { name: 'Caja', exact: true })
}

export interface OpcionesEmparejar {
  /**
   * T-PC4-04: por defecto `GET /api/salud/avisos` responde `{avisos: []}`, porque la semilla trae un certificado que
   * vence en 29 días y todo backend e2e tendría el aviso `CERTIFICADO_POR_VENCER` (ensucia el Z y la banda de las demás
   * specs). Con `saludReal: true` no se intercepta: es el backend real el que contesta.
   */
  saludReal?: boolean
  /**
   * ADR 0133: emparejar deja al Dueño verificado. Por defecto las specs arrancan como al prender la PC, con el
   * Dueño sin verificar (así se ve qué pide el PIN y qué no): se sale antes de que la pantalla lea quién opera.
   * Con `verificado: true` queda como lo deja emparejar.
   */
  verificado?: boolean
}

export async function emparejar(page: Page, pin = PIN_E2E, opciones: OpcionesEmparejar = {}): Promise<void> {
  if (!opciones.saludReal) await page.route('**/api/salud/avisos', (ruta) => ruta.fulfill({ json: { avisos: [] } }))
  if (!opciones.verificado) await salirAlLeerElOperador(page)
  await page.getByLabel('PIN').fill(pin)
  await page.getByRole('button', { name: 'Emparejar' }).click()
}

/**
 * Deja al Dueño sin verificar, como al prender la PC (ADR 0133: el primer PIN bueno lo deja verificado hasta salir).
 * Para la prueba que, después de un PIN bueno, quiere ver otra vez la ventana del PIN. La pantalla no se entera
 * hasta su próximo pedido: manda `pin: ""`, el backend contesta `pin_requerido` y recién ahí muestra la ventana.
 * Ojo en Configuración: la huella de las llaves es distinta para el Dueño verificado y el que no. Si la pantalla ya
 * cargó la configuración, guardar después de esto da 409 «La configuración cambió» en vez de pedir el PIN: recargar.
 */
export async function duenoSinVerificar(page: Page): Promise<void> {
  const r = await page.request.post('/api/operador/salir', { headers: { Origin: ORIGEN } })
  expect(r.ok(), `salir: ${r.status()}`).toBeTruthy()
}

/**
 * Antes de la primera lectura de `GET /api/operador` (la que hace la pantalla apenas empareja) pide «salir»: el
 * Dueño queda sin verificar y la pantalla ya lo lee así. Una sola vez por llamada: lo que la spec verifique después
 * con el PIN se conserva, también al recargar.
 */
async function salirAlLeerElOperador(page: Page): Promise<void> {
  let hecho = false
  await page.route('**/api/operador', async (ruta) => {
    if (!hecho && ruta.request().method() === 'GET') {
      hecho = true
      await page.request.post('/api/operador/salir', { headers: { Origin: ORIGEN } })
    }
    await ruta.fallback()
  })
}

/** Abre la interfaz sin sesión, empareja y espera la caja conectada. */
export async function abrirEmparejada(page: Page, opciones: OpcionesEmparejar = {}): Promise<void> {
  await page.goto('/')
  await expect(page.getByRole('button', { name: 'Emparejar' })).toBeVisible()
  await emparejar(page, PIN_E2E, opciones)
  await expect(tituloCaja(page)).toBeVisible()
  await esperarConectada(page)
  await esperarLetra(page)
}

/**
 * Espera a que Inter termine de cargar (T-DIS-07): las medidas de las specs no dependen de que el cambio
 * de letra (swap) llegue a mitad de la prueba.
 */
export async function esperarLetra(page: Page): Promise<void> {
  await page.evaluate(async () => {
    await document.fonts.load('400 16px Inter')
    await document.fonts.ready
  })
}

/** Milisegundos entre teclas del lector simulado (muy por debajo de 50 ms). */
export const MS_LECTOR = 5
/** Milisegundos entre teclas de una persona (muy por encima de 50 ms). */
export const MS_HUMANO = 120

/**
 * Simula una lectura del lector: `codigo` a 5 ms por tecla y Enter enseguida,
 * sobre el elemento que tenga el foco. Devuelve performance.now() justo antes
 * del Enter (para medir RNF-01 desde el Enter). RN-15. T-PC1-11.
 */
export async function escanearConLector(page: Page, codigo: string): Promise<number> {
  const cdp = await sesionCdp(page)
  // Cada tecla lleva su hora (`timestamp`, la que la página ve en `event.timeStamp`): entre teclas pasan siempre
  // MS_LECTOR, como en el lector real. Con `keyboard.type` la hora era la de llegada de cada pedido de Playwright y
  // con la máquina cargada un hueco de 50 ms partía la lectura (RN-15): se leía solo el final del código.
  let hora = Date.now()
  const tecla = async (key: string, text: string, extra: { code?: string; windowsVirtualKeyCode?: number } = {}) => {
    hora += MS_LECTOR
    const comun = { key, ...extra, timestamp: hora / 1000 }
    await cdp.send('Input.dispatchKeyEvent', { type: 'keyDown', text, unmodifiedText: text, ...comun })
    await cdp.send('Input.dispatchKeyEvent', { type: 'keyUp', ...comun })
  }
  for (const c of codigo) {
    const code = /\d/.test(c) ? `Digit${c}` : /[a-z]/i.test(c) ? `Key${c.toUpperCase()}` : undefined
    await tecla(c, c, code ? { code, windowsVirtualKeyCode: c.toUpperCase().charCodeAt(0) } : {})
    await page.waitForTimeout(MS_LECTOR)
  }
  const t = performance.now()
  await tecla('Enter', '\r', { code: 'Enter', windowsVirtualKeyCode: 13 })
  // La próxima tecla de la spec no puede quedar «antes» que este Enter.
  await page.waitForTimeout(Math.max(0, hora - Date.now()) + 1)
  return t
}

const sesionesCdp = new WeakMap<Page, Promise<CDPSession>>()

function sesionCdp(page: Page): Promise<CDPSession> {
  let s = sesionesCdp.get(page)
  if (s === undefined) sesionesCdp.set(page, (s = page.context().newCDPSession(page)))
  return s
}

/** Escribe `texto` en `loc` como una persona (120 ms entre teclas). T-PC1-11. */
export async function teclearHumano(loc: Locator, texto: string): Promise<void> {
  await loc.pressSequentially(texto, { delay: MS_HUMANO })
}

/**
 * Cuenta los tonos de error (RF-31): audio.error() usa osciladores
 * 'sawtooth'. Llamar antes de page.goto. Lee el total con tonosError(page).
 * T-PC1-11.
 */
export async function contarTonosError(page: Page): Promise<void> {
  await page.addInitScript(() => {
    const w = window as unknown as { __tonosError: number }
    w.__tonosError = 0
    const original = OscillatorNode.prototype.start
    OscillatorNode.prototype.start = function (this: OscillatorNode, ...args: [number?]) {
      if (this.type === 'sawtooth') w.__tonosError++
      return original.apply(this, args)
    }
  })
}

export async function tonosError(page: Page): Promise<number> {
  return page.evaluate(() => (window as unknown as { __tonosError?: number }).__tonosError ?? 0)
}

/**
 * Cuenta los tonos de aviso positivo (RF-80, CP-51): audio.ok() usa
 * osciladores 'sine'. Llamar antes de page.goto. Lee el total con tonosOk(page).
 */
export async function contarTonosOk(page: Page): Promise<void> {
  await page.addInitScript(() => {
    const w = window as unknown as { __tonosOk: number }
    w.__tonosOk = 0
    const original = OscillatorNode.prototype.start
    OscillatorNode.prototype.start = function (this: OscillatorNode, ...args: [number?]) {
      if (this.type === 'sine') w.__tonosOk++
      return original.apply(this, args)
    }
  })
}

export async function tonosOk(page: Page): Promise<number> {
  return page.evaluate(() => (window as unknown as { __tonosOk?: number }).__tonosOk ?? 0)
}

// --- Datos de caja compartidos por las specs de caja (T-PC1-10, movidos acá en T-PC1-11) ---

export const EAN_COCA = '7790895000997'

/** Abre el turno por API si no hay (con $20.000) y espera el resumen. T-PC1-10. */
export async function asegurarTurnoAbierto(page: Page): Promise<void> {
  const res = await page.request.get('/api/caja/turno')
  expect(res.status()).toBe(200)
  const data = (await res.json()) as { turno: null | { id: number } }
  if (data.turno === null) {
    const ap = await page.request.post('/api/caja/turno/apertura', {
      headers: { Origin: ORIGEN },
      data: { fondo_fijo_centavos: 2_000_000 },
    })
    expect(ap.status()).toBe(201)
    await page.reload()
    await expect(tituloCaja(page)).toBeVisible()
    await esperarConectada(page)
  }
  await expect(page.getByTestId('resumen-turno')).toBeVisible()
}

/** Abre el menú «Más» de la barra del ticket y elige una opción por su id (T-DIS-02): 'sena', 'envase', 'devolver-sena-envase', 'recargo', 'descuento', 'cancelar-ticket'. */
export async function abrirMas(page: Page, id: 'sena' | 'envase' | 'devolver-sena-envase' | 'recargo' | 'descuento' | 'cancelar-ticket'): Promise<void> {
  // «Descuento o recargo» es un botón de la barra; «Seña o envase» y «Cancelar» van en «Más».
  if (id === 'recargo' || id === 'descuento') {
    await page.getByTestId('boton-ajuste').click()
    await page.getByRole('dialog').getByRole('tab', { name: id === 'recargo' ? 'Recargo' : 'Descuento' }).click()
    return
  }
  await page.getByTestId('boton-mas').click()
  await page.getByTestId('menu-mas').getByTestId(`menu-item-${id === 'cancelar-ticket' ? id : 'sena-envase'}`).click()
  // Sin selector de tipo (C-Sena-o-envase): lo decide lo escrito en «Qué es».
  if (id === 'envase') await page.getByRole('dialog').getByLabel(LABEL_DESCRIPCION_OPCIONAL).fill('Envase')
  if (id === 'devolver-sena-envase') await page.getByRole('dialog').getByRole('tab', { name: 'La devolvés' }).click()
}

/** Alterna la marca de factura con el botón «Pedir factura» del total (la tecla C sigue). */
export async function alternarFacturaConMenu(page: Page): Promise<void> {
  await page.getByTestId('boton-factura').click()
}

/** La fila del último ítem agregado (fondo amarillo, `data-ultimo`). T-DIS-02. */
export const filaUltimo = (page: Page): Locator => page.locator('[data-testid="ticket-item"][data-ultimo="true"]')

/** Vacía el ticket en curso con Supr por API. T-PC1-10. */
export async function limpiarTicketSiExiste(page: Page): Promise<void> {
  for (;;) {
    const r = await page.request.get('/api/caja/ticket')
    if (r.status() !== 200) return
    const data = (await r.json()) as {
      venta: null | { items: Array<{ id: number }>; facturar_manual?: boolean }
    }
    if (!data.venta) return
    if (data.venta.items.length === 0) {
      // La venta vaciada conserva la marca de factura (C): se apaga para que no la herede el próximo ticket.
      if (data.venta.facturar_manual) {
        await page.request.put('/api/caja/ticket/factura', { headers: { Origin: ORIGEN }, data: { facturar: false } })
      }
      return
    }
    const item = data.venta.items[0]
    const s = await page.request.post(`/api/caja/ticket/items/${item.id}/supr`, {
      headers: { Origin: ORIGEN },
    })
    expect(s.status()).toBe(200)
  }
}

/** Da de alta «Coca-Cola 2.25L» ($1.500, EAN_COCA) si no existe. T-PC1-10. */
/**
 * RF-13, CP-74: dar de alta un producto deja su etiqueta pendiente («Producto nuevo»).
 * Las pruebas que cuentan lo que suma la cola parten de una cola sin la del producto,
 * así que la descartan.
 */
export async function descartarEtiquetasPendientesDe(page: Page, nombre: string): Promise<void> {
  const r = await page.request.get('/api/etiquetas?estado=PENDIENTE')
  expect(r.status()).toBe(200)
  for (const e of ((await r.json()) as Array<{ id: number; nombre: string }>).filter((x) => x.nombre === nombre)) {
    const d = await page.request.post(`/api/etiquetas/${e.id}/descartar`, { headers: { Origin: ORIGEN } })
    expect(d.status()).toBe(204)
  }
}

export async function asegurarCocaCola(page: Page): Promise<void> {
  const catsRes = await page.request.get('/api/categorias')
  expect(catsRes.status()).toBe(200)
  const cats = (await catsRes.json()) as Array<{ id: number; nombre: string }>
  const general = cats.find((c) => c.nombre === 'General') ?? cats[0]

  const prodsRes = await page.request.get('/api/productos')
  expect(prodsRes.status()).toBe(200)
  const prods = (await prodsRes.json()) as Array<{ id: number; nombre: string }>
  const existente = prods.find((p) => p.nombre === 'Coca-Cola 2.25L')
  if (existente) return

  const creado = await page.request.post('/api/productos', {
    headers: { Origin: ORIGEN },
    data: {
      referencia: null,
      nombre: 'Coca-Cola 2.25L',
      marca: null,
      categoria_id: general.id,
      proveedor_id: null,
      tipo: 'NORMAL',
      codigo_generico: null,
      plu: null,
      costo_centavos: 95_000,
      precio_venta_centavos: 150_000,
      precio_kg_centavos: null,
      margen_estimado_pb: null,
    },
  })
  expect(creado.status()).toBe(201)
  const prod = (await creado.json()) as { id: number }
  const cod = await page.request.post(`/api/productos/${prod.id}/codigos`, {
    headers: { Origin: ORIGEN },
    data: {
      codigo: EAN_COCA,
      unidades_por_pack: 1,
      precio_pack_centavos: null,
    },
  })
  expect([201, 409]).toContain(cod.status())
}

// --- Productos de prueba con marca, referencia, códigos y packs (T-PC1-13) ---
//
// RF-01 (búsqueda A/M/B), RF-30 (consultor V), RF-34 (pack), RF-63 (pesable),
// CP-25 (M + "Rexona" muestra resultados). asegurarProducto da de alta por la
// API del catálogo un producto si no hay uno activo con ese nombre (o, si es
// PESABLE, con ese PLU) y le agrega los códigos que falten (409 = ya estaba).
// Devuelve el id. Plan T-PC1-13 ("Datos"). T-PC1-13.

export interface CodigoE2E {
  codigo: string
  /** 1 = unidad (por defecto); > 1 = pack. */
  unidadesPorPack?: number
  precioPackCentavos?: number | null
}

export interface ProductoE2E {
  nombre: string
  marca?: string | null
  referencia?: string | null
  /** NORMAL por defecto. */
  tipo?: 'NORMAL' | 'PESABLE'
  /** Nombre de la categoría (por defecto «General»). */
  categoria?: string
  /** Precio de venta (NORMAL). */
  precioCentavos?: number
  /** Precio por kilo (PESABLE). */
  precioKgCentavos?: number
  /** PLU 100–399 (PESABLE). */
  plu?: number | null
  codigos?: CodigoE2E[]
}

interface ProductoListadoE2E {
  id: number
  nombre: string
  plu: number | null
  activo: boolean
}

export async function asegurarProducto(page: Page, p: ProductoE2E): Promise<number> {
  const tipo = p.tipo ?? 'NORMAL'
  const prodsRes = await page.request.get(`/api/productos?tipo=${tipo}`)
  expect(prodsRes.status()).toBe(200)
  const prods = (await prodsRes.json()) as ProductoListadoE2E[]
  const existente = prods.find((x) => x.activo && (tipo === 'PESABLE' ? x.plu === p.plu : x.nombre === p.nombre))
  let id = existente?.id
  if (id === undefined) {
    const catsRes = await page.request.get('/api/categorias')
    expect(catsRes.status()).toBe(200)
    const cats = (await catsRes.json()) as Array<{ id: number; nombre: string }>
    const cat = cats.find((c) => c.nombre === (p.categoria ?? 'General'))
    if (!cat) throw new Error(`categoría no encontrada: ${p.categoria ?? 'General'}`)
    const precio = tipo === 'PESABLE' ? (p.precioKgCentavos ?? 0) : (p.precioCentavos ?? 0)
    const creado = await page.request.post('/api/productos', {
      headers: { Origin: ORIGEN },
      data: {
        referencia: p.referencia ?? null,
        nombre: p.nombre,
        marca: p.marca ?? null,
        categoria_id: cat.id,
        proveedor_id: null,
        tipo,
        codigo_generico: null,
        plu: tipo === 'PESABLE' ? (p.plu ?? null) : null,
        costo_centavos: Math.floor(precio / 2),
        precio_venta_centavos: tipo === 'NORMAL' ? precio : null,
        precio_kg_centavos: tipo === 'PESABLE' ? precio : null,
        margen_estimado_pb: null,
      },
    })
    expect(creado.status(), await creado.text()).toBe(201)
    id = ((await creado.json()) as { id: number }).id
  }
  for (const c of p.codigos ?? []) {
    const r = await page.request.post(`/api/productos/${id}/codigos`, {
      headers: { Origin: ORIGEN },
      data: {
        codigo: c.codigo,
        unidades_por_pack: c.unidadesPorPack ?? 1,
        precio_pack_centavos: c.precioPackCentavos ?? null,
      },
    })
    expect([201, 409]).toContain(r.status())
  }
  return id
}

/** CP-25: «Rexona Desodorante Aerosol», marca Rexona, ref. 9110, $3.200. */
export const PRODUCTO_REXONA: ProductoE2E = {
  nombre: 'Rexona Desodorante Aerosol',
  marca: 'Rexona',
  referencia: '9110',
  precioCentavos: 320_000,
  codigos: [{ codigo: '7791293000011' }],
}
/** Orden alfabético sin acentos: Mañanita < Mate Playadito < Rosamonte. */
export const PRODUCTO_YERBA_MANANITA: ProductoE2E = {
  nombre: 'Yerba Mañanita 500 g',
  referencia: '9103',
  precioCentavos: 230_000,
  codigos: [{ codigo: '7790387015324' }],
}
export const PRODUCTO_YERBA_PLAYADITO: ProductoE2E = {
  nombre: 'Yerba Mate Playadito 1 kg',
  marca: 'Playadito',
  referencia: '9101',
  precioCentavos: 450_000,
  codigos: [{ codigo: '7793704000928' }],
}
export const PRODUCTO_YERBA_ROSAMONTE: ProductoE2E = {
  nombre: 'Yerba Rosamonte 500 g',
  marca: 'Rosamonte',
  referencia: '9102',
  precioCentavos: 280_000,
  codigos: [{ codigo: '7790411001507' }],
}
/** RF-34: unidad $1.000 (EAN_CERVEZA) y pack x6 a $5.000 (EAN_CERVEZA_PACK). */
export const EAN_CERVEZA = '7792799000011'
export const EAN_CERVEZA_PACK = '7792799000028'
export const PRODUCTO_CERVEZA: ProductoE2E = {
  nombre: 'Cerveza Quilmes lata 473',
  referencia: '4730',
  precioCentavos: 100_000,
  codigos: [{ codigo: EAN_CERVEZA }, { codigo: EAN_CERVEZA_PACK, unidadesPorPack: 6, precioPackCentavos: 500_000 }],
}
/** HU-02: PLU 101 Jamón cocido $12.000/kg en Fiambrería (darlo de baja al terminar: caja-ticket lo quiere libre). */
export const PRODUCTO_JAMON: ProductoE2E = {
  nombre: 'Jamón cocido',
  tipo: 'PESABLE',
  categoria: 'Fiambrería',
  plu: 101,
  precioKgCentavos: 1_200_000,
}

// --- Impresora falsa (T-PC1-17) ---
//
// RF-39 RF-47 CP-04: el backend e2e corre con POS_IMPRESORA=falso y escribe los
// bytes ESC/POS en <POS_DIR_DATOS>/impresora-falsa.bin (se crea en el primer
// envío y se agrega). POS_E2E_TMP la fija playwright.config.ts y servidor.sh
// la usa como carpeta temporal.

export function rutaImpresoraFalsa(): string {
  const tmp = process.env.POS_E2E_TMP
  if (!tmp) throw new Error('POS_E2E_TMP no está definida (la fija playwright.config.ts)')
  return join(tmp, 'pos-e2e-datos', 'impresora-falsa.bin')
}

/** Bytes impresos hasta ahora (vacío si todavía no se imprimió nada). */
export function leerImpresoraFalsa(): Buffer {
  try {
    return readFileSync(rutaImpresoraFalsa())
  } catch (e) {
    if ((e as NodeJS.ErrnoException).code === 'ENOENT') return Buffer.alloc(0)
    throw e
  }
}

/** CUIT sembrado por e2e-semilla con certificado vigente: único que emite contra el WSFE falso. */
export const CUIT_FACTURABLE = '20300000011'

/**
 * Deja un CUIT listo para facturar (domicilio, inicio, IIBB, punto de venta 3, categoría C).
 * Sin punto de venta una venta con pago digital no se puede devolver (409 falta_punto_venta).
 */
export async function prepararCuitFacturable(page: Page, cuit: string = CUIT_FACTURABLE): Promise<void> {
  const g = await page.request.put(`/api/fiscal/cuits/${cuit}`, {
    headers: { Origin: ORIGEN },
    data: { domicilio: 'Belgrano 123, Rosario', inicio_actividades: '2019-03-01', iibb: '901-123456-7', punto_venta: 3, categoria: 'C', pin: PIN_E2E },
  })
  if (g.status() !== 200) throw new Error(`No se pudo preparar el CUIT ${cuit}: ${g.status()} ${await g.text()}`)
}

/** Espera por API a que la venta tenga `cantidad` facturas (tipo 11) con CAE. */
export async function esperarFacturasConCae(page: Page, ventaId: number, cantidad: number): Promise<void> {
  await expect
    .poll(
      async () => {
        const r = await page.request.get(`/api/fiscal/comprobantes?venta_id=${ventaId}`)
        if (r.status() !== 200) return -1
        const j = (await r.json()) as Array<{ tipo_cbte: number; cae: string | null }>
        return j.filter((c) => c.tipo_cbte === 11 && c.cae).length
      },
      { timeout: 20_000 },
    )
    .toBe(cantidad)
}

// --- Cobro (T-DIS-03, tanda 1): los atajos pasan a <kbd> ocultos y el nombre accesible deja de llevarlos ---

/** Botones del pie del cobro por testid (el nombre accesible ya no lleva «(Enter)», «(Esc)» ni «(P)»). */
export const TESTID_CONFIRMAR_COBRO = 'boton-confirmar-cobro'
export const TESTID_CERRAR_COBRO = 'marco-cobro-cerrar'
/** Nombre de «Cancelar» y de «Confirmar e imprimir» sin atajo (RegExp: el <kbd> oculto no cuenta). */
export const NOMBRE_CANCELAR_COBRO = /^Cancelar\b/
/** Casilla «Imprimir el ticket» del pie del cobro (RF-47). */
export const NOMBRE_IMPRIMIR = 'Imprimir el ticket'
/** Lo que se ve cubre solo una parte: queda anotado y el resto va con el medio tocado (cobro en una sola pantalla). */
export async function pagarRestoCon(modal: Locator, medio: 'efectivo' | 'transferencia' | 'qr' | 'tarjeta' | 'fiado'): Promise<void> {
  await modal.getByTestId(`medio-${medio}`).click()
  await expect(modal.getByTestId(`medio-${medio}`)).toHaveAttribute('aria-pressed', 'true')
}
/** Un pago del renglón de pagos: «Efectivo $500» o «QR $1.000 Cobrado». */
export const pagoAnotado = (modal: Locator, nombre: string): Locator => modal.getByTestId('cobro-parte').filter({ hasText: nombre })

// T-DIS-05, tanda 1: textos y pasos del cobro que las tandas siguientes van a cambiar, en un solo lugar.
/** Nombre accesible del diálogo de cobro («Cobrar el ticket» y su sufijo; anclado para no confundirlo con otros «Cobrar…»). */
export const TITULO_COBRO = /^Cobrar( el ticket\b.*)?$/
/** Campo «Recibió» del cobro (el del cobro de cuenta sigue siendo «Efectivo recibido»: tanda 6). */
export const LABEL_RECIBIDO = 'Recibió'
export type MedioCobro = 'EFECTIVO' | 'TRANSFERENCIA' | 'QR' | 'TARJETA' | 'FIADO'
const TECLA_MEDIO: Record<MedioCobro, string> = { EFECTIVO: 'Alt+1', TRANSFERENCIA: 'Alt+2', QR: 'Alt+3', TARJETA: 'Alt+4', FIADO: 'Alt+5' }
/**
 * Elige el medio en el cobro abierto con Alt+1…Alt+5 (T-DIS-05, decisión 13: los dígitos solos siempre
 * escriben el monto; el medio se cambia con Alt+N, ↑/↓ o tocándolo).
 */
export async function elegirMedio(page: Page, medio: MedioCobro): Promise<void> {
  await page.keyboard.press(TECLA_MEDIO[medio])
}
/** Elige la cuenta de cobro de un panel del cobro: «Cambiar la cuenta», la opción y «Usar …» (T-CERO-03). */
export async function elegirCuenta(panel: Locator, id: number | string): Promise<void> {
  const cuenta = panel.locator('[data-testid="cobro-cuenta"]')
  await expect(cuenta).toBeVisible()
  const abrir = cuenta.locator('[data-campo="cuenta"]')
  if ((await abrir.count()) > 0) {
    const page = panel.page()
    await abrir.click()
    await page.locator(`input[data-opcion="${id}"]`).check()
    await page.getByTestId('cuenta-usar').click()
  }
  // Una cuenta que no factura algún rubro cambia el panel por el paso del aviso (K-Rubro).
  const marcada = cuenta.and(panel.page().locator(`[data-cuenta="${id}"]`))
  await expect(marcada.or(panel.page().getByTestId('aviso-rubro')).first()).toBeVisible()
}

/** Id de la cuenta elegida en un panel del cobro; '' si no hay. */
export async function cuentaElegida(panel: Locator): Promise<string> {
  return (await panel.locator('[data-testid="cobro-cuenta"]:visible').first().getAttribute('data-cuenta')) ?? ''
}
// T-DIS-05, tanda 6 (cobro de cuenta Alt+W como el lienzo): textos y pasos del cobro de cuenta.
/** La ventana del cobro de cuenta (el título lleva el nombre del cliente, así que se busca por testid). */
export const dialogoCobroCC = (page: Page): Locator => page.getByTestId('ventana-cobro-cc')
/** Campo del monto. */
export const LABEL_PAGA_AHORA = 'Cuánto paga'
/** Campo del efectivo que entrega el cliente. */
export const LABEL_RECIBIDO_CC = 'Recibió'
/** Botón principal del pie: el nombre accesible es «Cobrar $X» (antes «Cobrar deuda»). */
export const TESTID_COBRAR_CC = 'cobro-cc-confirmar'
export const NOMBRE_COBRAR_CC = /^Cobrar \$/
export type MedioCC = 'EFECTIVO' | 'TRANSFERENCIA' | 'QR' | 'TARJETA'

/** Elige el cliente en el buscador; con uno ya elegido, lo abre con «Cambiar cliente». */
export async function elegirClienteCC(modal: Locator, id: number | string): Promise<void> {
  const buscador = modal.getByTestId('cc-buscador')
  const cambiar = modal.getByTestId('cc-cambiar')
  await expect(buscador.or(cambiar).first()).toBeVisible()
  if (!(await buscador.isVisible())) await cambiar.click()
  await modal.getByTestId(`cc-deudor-${id}`).click()
}

/** Elige el medio («Con qué paga»). */
export async function elegirMedioCC(modal: Locator, medio: MedioCC): Promise<void> {
  await modal.getByTestId(`cc-medio-${medio}`).click()
}

/** Elige la cuenta que recibe. */
export async function elegirCuentaCC(modal: Locator, id: number | string): Promise<void> {
  await modal.getByTestId('cc-cuenta').selectOption(String(id))
}

// --- T-DIS-04 (modales de la caja como el lienzo). Definidas TODAS en la tanda 0: los carriles A–D solo las leen. ---
// Los modales pierden «Cancelar (Esc)» y el «(Enter)» de los botones: se cierran con la ✕ del marco común
// (components/marco/MarcoModal.svelte) y el nombre accesible es el texto del lienzo.

/** ✕ del marco común (el cobro conserva «Cerrar» y su testid `marco-cobro-cerrar`). */
export const NOMBRE_CERRAR_MODAL = 'Volver a la caja'
export const TESTID_CERRAR_MODAL = 'marco-modal-cerrar'
/** Ventanas de la caja del diseño desde cero (base/Ventana): la ✕ se llama «Cerrar». */
export const TESTID_CERRAR_VENTANA = 'ventana-cerrar'

// Ventanita del PIN del Dueño (decisión 3; lienzo PIN): G, descuento, devolución y devolución de seña/envase.
export const TITULO_VENTANA_PIN = 'PIN del Dueño'
/** Campo real (invisible, con foco) de la ventanita: lo usan `fill` y el teclado físico. */
export const LABEL_PIN = 'PIN del Dueño'
export const NOMBRE_ACEPTAR_PIN = 'Aceptar'
export const TESTID_VENTANA_PIN = 'ventana-pin'
/** Renglones «para qué es» de la ventanita (decisión 9). */
export const PIN_PARA_CAJON = { para: 'Para', que: 'abrir el cajón' }
export const PIN_PARA_DESCUENTO = { para: 'Para hacer un', que: 'descuento al ticket' }
export const PIN_PARA_SENA = { para: 'Para devolver', que: 'la seña' }
export const PIN_PARA_ENVASE = { para: 'Para devolver', que: 'el envase' }
/** T-PC4-02: en las ventanas de la CAJA la acción es el título de la ventana (dibujos PinDueno*). */
export const LINEA_PIN_CAJON = 'Abrir el cajón'
export const LINEA_PIN_DESCUENTO = 'Descuento al ticket'
export const LINEA_PIN_SENA = 'Devolver la seña'
export const LINEA_PIN_ENVASE = 'Devolver el envase'
/** «Para devolver» / «$4.500» (Devolución; el importe sale del modal). */
export const PIN_PARA_DEVOLUCION = { para: 'Para devolver' }

/** La ventanita abierta: en la caja el título es la acción («Abrir el cajón»); en Gestión, «PIN del Dueño». */
export function ventanaPin(page: Page): Locator {
  return page.getByTestId(TESTID_VENTANA_PIN)
}

/**
 * Escribe el PIN en la ventanita y lo acepta. `como`: 'teclado' (fill + Enter, que llega por la caja como en
 * el uso real) o 'pantalla' (fill + clic en «Aceptar»; el lienzo «desde cero» no tiene teclado en pantalla). No
 * espera que se cierre: con un PIN incorrecto la ventanita queda abierta con el error (role="alert").
 */
export async function ingresarPin(page: Page, pin: string = PIN_E2E, como: 'teclado' | 'pantalla' = 'teclado'): Promise<Locator> {
  const v = ventanaPin(page)
  await expect(v).toBeVisible()
  const campo = v.getByLabel(LABEL_PIN)
  await expect(campo).toBeFocused()
  await campo.fill(pin)
  if (como === 'teclado') await page.keyboard.press('Enter')
  else await v.getByRole('button', { name: NOMBRE_ACEPTAR_PIN, exact: true }).click()
  return v
}

// Carril A — venta en curso.
/** Pesable: el título es el nombre del producto (sin PLU). */
export const TITULO_PESABLE = (nombre: string): string => nombre
export const PESTANAS_PESABLE = ['Por peso', 'Por importe'] as const
export const LABEL_GRAMOS = 'Gramos'
export const ATAJOS_PESO = ['100 g', '250 g', '500 g', '1 kg'] as const
/** Genérico: «Fiambres Importe libre»; el multiplicador va en el campo «Cantidad». */
export const TITULO_GENERICO = (nombre: string): string => `${nombre} Importe libre`
export const ATAJOS_IMPORTE = ['$500', '$1.000', '$2.000'] as const
export const BOTON_AGREGAR = 'Agregar al ticket'
export const TITULO_PRODUCTO_NUEVO = 'Producto nuevo'
export const BOTON_CREAR_Y_AGREGAR = 'Crear y agregar al ticket'
export const LABEL_NOMBRE = 'Nombre'
export const LABEL_PRECIO = 'Precio'
export const ETIQUETA_RUBRO = 'Rubro'
export const TITULO_CLIENTE = 'Cliente de la venta'
export const PLACEHOLDER_BUSCAR_CLIENTE = 'Buscá por nombre o teléfono'
export const BOTON_NUEVO_CLIENTE = 'Crear y asignar'
export const BOTON_VENDER_SIN_CLIENTE = 'Vender sin cliente'
/** «Asignar a María Gómez». */
export const NOMBRE_ASIGNAR_A = /^Asignar a /
export const TITULO_ESPERA = 'Tickets en espera'
export const BOTON_RETOMAR = 'Retomar'
/** Con el ticket vacío, la lista cargó y el último guardado quedó marcado: antes, Enter no hace nada (CP-98). */
export async function esperarUltimoMarcado(page: Page): Promise<void> {
  await expect(page.getByTestId('modal-espera').getByTestId('espera-fila').last()).toHaveAttribute('aria-selected', 'true')
}
export const BOTON_GUARDAR_EN_ESPERA = 'Guardar este ticket en espera'
export const TITULO_CANCELAR_TICKET = 'Cancelar el ticket'
export const BOTON_CANCELAR_TICKET = 'Cancelar el ticket'
export const ETIQUETA_POR_QUE = '¿Por qué?'
export const MOTIVOS_CANCELAR = ['El cliente no lo lleva', 'Error de carga', 'Otro'] as const

// Carril B — dinero y PIN.
export const TITULO_AJUSTE = 'Descuento o recargo'
export const PESTANAS_AJUSTE = ['Descuento', 'Recargo'] as const
export const MODOS_AJUSTE = ['%', '$'] as const
/** Ajuste por ítem (desvío declarado: solo con una línea elegida). */
export const ALCANCES_AJUSTE = ['Todo el ticket', 'Solo'] as const
export const LABEL_CUANTO = 'Cuánto'
export const BOTON_APLICAR_DESCUENTO = 'Aplicar el descuento'
export const BOTON_APLICAR_RECARGO = 'Aplicar el recargo'
/** Retiro (R) e ingreso (Alt+I) son dos ventanas (T-CERO-04). */
export const TITULO_MOVIMIENTO = /Retiro de efectivo|Ingreso de efectivo/
export const LABEL_IMPORTE = 'Importe'
export const ETIQUETA_MOTIVO = 'Motivo'
export const MOTIVOS_RETIRO = ['Pago de un servicio', 'Cambio', 'Otro'] as const
export const MOTIVOS_INGRESO = ['Cambio', 'Aporte del Dueño', 'Otro'] as const
export const NOMBRE_RETIRAR = /^Registrar el retiro$/
export const NOMBRE_INGRESAR = /^Registrar el ingreso$/
export const TITULO_PAGO_PROVEEDOR = 'Pago a proveedor'
export const BOTON_NUEVO_PROVEEDOR = 'Proveedor nuevo'
export const BOTON_CAMBIAR = 'Cambiar'
export const LABEL_FACTURA_PROVEEDOR = 'N.º de factura o remito (opcional)'
export const NOMBRE_PAGAR = /^Registrar el pago$/
export const TITULO_ABRIR_TURNO = /^Abrir turno/ // el nombre suma quién abre
export const LABEL_FONDO_FIJO = 'Efectivo inicial'
export const ATAJOS_FONDO = ['$10.000', '$20.000', '$30.000'] as const
/** «Abrir turno» (botón del modal de fondo fijo; lienzo 00f4). */
export const NOMBRE_ABRIR_TURNO_CON = /^Abrir turno$/
export const TITULO_SENA_ENVASE = 'Seña o envase'
export const PESTANAS_SENA_ENVASE = ['Recibís la plata', 'La devolvés'] as const
export const LABEL_CANTIDAD = 'Cantidad'
export const LABEL_DESCRIPCION_OPCIONAL = 'Qué es'
/** El botón principal de «Recibís la plata». */
export const NOMBRE_AGREGAR_SENA_ENVASE = 'Agregar al ticket'
/** «Devolver $2.000 · PIN» (Seña/Envase y Devolución). */
export const NOMBRE_DEVOLVER_CON_PIN = /^Devolver \$.* · PIN$/

// Carril C — cierres e informe.
export const TITULO_DECLARACION = /contar el efectivo/i // F2 y Z, paso 1 («Cierre Z · paso 1 de 2»)
export const BOTON_DECLARAR = 'Declarar'
export const BOTON_SEGUIR = 'Seguir'
/** F2, paso 2: resultado después de declarar. */
export const TITULO_ARQUEO = 'Resultado del conteo'
/** Frase del backup que usan las specs que la cargan por API (el Cierre Z ya no la pide, T-PC6-14). */
export const FRASE_BACKUP_E2E = 'frase-backup-e2e'
/** Filas del conteo por billete (lienzo + $5.000, $200 y $100, decisión 7). */
export const DENOMINACIONES = ['$20.000', '$10.000', '$2.000', '$1.000', '$500', '$200', '$100', 'Monedas'] as const
export const TITULO_CIERRE_Z = /^Cerrar el turno|^Turno cerrado/ // el mismo diálogo, antes y después de cerrar
export const BOTON_CERRAR_TURNO = 'Cerrar el turno'
export const BOTON_SOLO_IMPRIMIR_X = 'Imprimir sin cerrar'
export const TITULO_CIERRE_X = 'Cómo va el turno'
export const BOTON_IMPRIMIR = 'Imprimir'
export const TITULO_REIMPRIMIR_CIERRE = 'Cierres anteriores'
export const TITULO_INFORME = 'Informe de ventas'
export const PESTANAS_INFORME = ['Por día', 'Por medio', 'Por producto', 'Por rubro'] as const
export const BOTON_DESCARGAR_CSV = 'Descargar planilla'
/** Píldoras de período del Informe y de Ventas (components/marco/PildorasPeriodo; decisión 8). */
export const PILDORAS_PERIODO = ['Hoy', 'Ayer', 'Esta semana'] as const
export const BOTON_OTRO_RANGO = 'Otro rango'
/** Elige «Otro rango» y escribe Desde / Hasta (AAAA-MM-DD). `id` = el de PildorasPeriodo ('informe' o 'ventas'). */
export async function elegirOtroRango(modal: Locator, id: string, desde: string, hasta: string): Promise<void> {
  const desdeCampo = modal.locator(`#${id}-desde`)
  if (!(await desdeCampo.isVisible())) {
    // En las pantallas de Informes el período es una lista; en las ventanas, el botón «Otro rango».
    const lista = modal.getByTestId(`${id}-periodo`)
    if (await lista.count()) await lista.selectOption('otro')
    else await modal.getByTestId(`${id}-otro-rango`).click()
  }
  await desdeCampo.fill(desde)
  await modal.locator(`#${id}-hasta`).fill(hasta)
}

// Carril D — consultas y ayuda.
export const TITULO_VENTAS = 'Ventas'
export const PLACEHOLDER_BUSCAR_VENTA = 'Número o importe'
export const BOTON_REIMPRIMIR_TICKET_FACTURA = 'Reimprimir el ticket'
export const BOTON_DESHACER_VENTA = 'Deshacer esta venta…'
/** «Devolver productos de la venta 86». */
export const TITULO_DEVOLUCION = (numero: number): string => `Devolver productos de la venta ${numero}`
export const MOTIVOS_DEVOLUCION = ['Vencido o en mal estado', 'Se equivocó', 'Otro'] as const
export const TITULO_CONSULTOR = 'Consultar precio'
export const LABEL_CODIGO_O_NOMBRE = 'Código o nombre'
export const TITULO_ETIQUETAS = 'Etiquetas'
export const BOTON_QUITAR_DE_LA_LISTA = 'Quitar de la lista'
/** «Imprimir 3 etiquetas» / «Imprimir 1 etiqueta». */
export const NOMBRE_IMPRIMIR_ETIQUETAS = /^Imprimir \d+ etiquetas?$/
export const TITULO_AYUDA = 'Teclas'
export const TEMAS_AYUDA = ['Vender', 'Ticket', 'Caja y turno', 'Al cobrar', 'Ir a'] as const

// --- T-DIS-06 (pantallas de gestión como el lienzo). Definidas TODAS en la tanda 0: los carriles A–D solo las leen. ---
// Marco común (T-CERO-01): menú lateral «Principal» (components/base/MenuLateral) con «Caja» y las secciones
// (enlaces con data-testid `nav-gestion-<id>` y aviso `contador-nav-<id>`), encabezado con h1 y, en Configuración,
// la sub-navegación «Secciones» (una sección por vez, en la ruta #/configuracion/<id>). El PIN de gestión es la
// ventanita de la caja (ver `ventanaPin` e `ingresarPin` más arriba; Enter acepta, Esc cancela).

/** Primer enlace del menú lateral. Para tocarlo usar `TESTID_VOLVER_A_LA_CAJA` o `volverALaCaja`. */
export const NOMBRE_VOLVER_A_LA_CAJA = 'Caja'
export const TESTID_VOLVER_A_LA_CAJA = 'volver-a-la-caja'
/** Pie del menú con el Dueño sin nombre propio. */
export const TEXTO_SESION_GESTION = 'Dueño'

export type PantallaGestionE2E = 'hoy' | 'productos' | 'ofertas' | 'etiquetas' | 'clientes' | 'compras' | 'cobros-recibidos' | 'facturacion-pendiente' | 'conciliacion' | 'informes' | 'asistente' | 'configuracion'

/** Las secciones del menú (sin «Caja»), en orden: texto del menú y ruta. «Conciliación» es una pestaña de Cobros. */
export const PANTALLAS_GESTION: ReadonlyArray<{ id: Exclude<PantallaGestionE2E, 'conciliacion'>; texto: string; ruta: string }> = [
  { id: 'hoy', texto: 'Hoy', ruta: '#/hoy' }, // solo el Dueño
  { id: 'productos', texto: 'Productos', ruta: '#/productos' },
  { id: 'ofertas', texto: 'Ofertas', ruta: '#/ofertas' },
  { id: 'etiquetas', texto: 'Etiquetas', ruta: '#/etiquetas' },
  { id: 'clientes', texto: 'Clientes', ruta: '#/clientes' },
  { id: 'compras', texto: 'Compras', ruta: '#/compras' },
  { id: 'cobros-recibidos', texto: 'Cobros', ruta: '#/cobros-recibidos' },
  { id: 'facturacion-pendiente', texto: 'Facturas', ruta: '#/facturacion-pendiente' },
  { id: 'informes', texto: 'Informes', ruta: '#/informes' },
  { id: 'asistente', texto: 'Asistente', ruta: '#/asistente' },
  { id: 'configuracion', texto: 'Configuración', ruta: '#/configuracion' },
]

/** Subrutas que reemplazan las pestañas (relevamiento c.3). Los carriles agregan la ficha `#/productos/<id>`, etc. */
export const RUTA_GESTION = {
  productos: '#/productos',
  productosAumento: '#/productos/aumento',
  productosCategorias: '#/productos/categorias',
  etiquetas: '#/etiquetas',
  productosNuevo: '#/productos/nuevo',
  producto: (id: number | string): string => `#/productos/${id}`,
  ofertas: '#/ofertas',
  ofertasNueva: '#/ofertas/nueva',
  oferta: (id: number | string): string => `#/ofertas/${id}`,
  clientes: '#/clientes',
  cliente: (id: number | string): string => `#/clientes/${id}`,
  compras: '#/compras',
  comprasNueva: '#/compras/nueva',
  comprasProveedores: '#/compras/proveedores',
  compra: (id: number | string): string => `#/compras/${id}`,
  cobrosRecibidos: '#/cobros-recibidos',
  facturacionPendiente: '#/facturacion-pendiente',
  configuracion: (seccion: SeccionConfiguracionE2E = 'comercio'): string => `#/configuracion/${seccion}`,
} as const

export type SeccionConfiguracionE2E =
  | 'comercio'
  | 'impresora'
  | 'impresion'
  | 'balanza'
  | 'caja-y-teclas'
  | 'genericos'
  | 'fiado'
  | 'precios-y-stock'
  | 'cuentas-de-cobro'
  | 'cobros-recibidos'
  | 'facturacion'
  | 'tope-anual'
  | 'pin'
  | 'usuarios'
  | 'dispositivos'
  | 'backup'
  | 'asistente-e-ia'
  | 'diagnostico'

/**
 * Las 17 secciones de Configuración (T-DIS-10: cuatro grupos, «Opciones» repartida), en el orden del menú; «Usuarios» solo la ve el Dueño verificado.
 * `region`: nombre accesible de la región que muestra HOY esa sección. Las llaves de «Caja y teclas» y «Cuentas de cobro» van en tarjetas
 * (`flags-caja`, `flags-cobros`) dentro de esas secciones.
 */
export const SECCIONES_CONFIGURACION: ReadonlyArray<{ id: SeccionConfiguracionE2E; texto: string; region: string; madre?: SeccionConfiguracionE2E; enlace?: string; en?: SeccionConfiguracionE2E; boton?: string }> = [
  // Nueve secciones. Comercio, Impresora, Impresión y Balanza son una sola, «Local y equipos» (id `comercio`);
  // las tres últimas siguen como alias (`en`) para las pruebas que las nombran: abren esa misma sección.
  { id: 'comercio', texto: 'Local y equipos', region: 'Local y equipos' },
  { id: 'impresora', texto: 'Impresora', region: 'Local y equipos', en: 'comercio' },
  { id: 'impresion', texto: 'Impresión', region: 'Local y equipos', en: 'comercio' },
  { id: 'balanza', texto: 'Balanza', region: 'Local y equipos', en: 'comercio' },
  { id: 'caja-y-teclas', texto: 'Caja y teclas', region: 'Atajos' },
  { id: 'genericos', texto: 'Genéricos', region: 'Genéricos' },
  { id: 'fiado', texto: 'Fiado, precios y stock', region: 'Fiado, precios y stock' },
  { id: 'precios-y-stock', texto: 'Precios y stock', region: 'Fiado, precios y stock', en: 'fiado' },
  { id: 'cuentas-de-cobro', texto: 'Cuentas de cobro', region: 'Cuentas de cobro' },
  // Lienzo 00f4: 14 secciones en el menú; estas tres son pantallas secundarias que se abren desde su sección (`madre`, por el `enlace`).
  // Las opciones de Mercado Pago (cobro con QR, Point y cobros recibidos) se muestran dentro de «Cuentas de cobro».
  { id: 'cobros-recibidos', texto: 'Cobros recibidos', region: 'Cuentas de cobro', en: 'cuentas-de-cobro', boton: 'ir-cobros-recibidos' },
  { id: 'facturacion', texto: 'Facturación y tope', region: 'Facturación y tope' },
  { id: 'tope-anual', texto: 'Tope anual', region: 'Facturación y tope', en: 'facturacion' },
  { id: 'pin', texto: 'PIN del Dueño', region: 'PIN del Dueño', madre: 'usuarios', enlace: 'usuario-cambiar-pin-dueno' },
  { id: 'usuarios', texto: 'Usuarios y PIN', region: 'Usuarios' },
  { id: 'dispositivos', texto: 'Dispositivos', region: 'Dispositivos' },
  { id: 'backup', texto: 'Copias de seguridad', region: 'Copias de seguridad' },
  { id: 'asistente-e-ia', texto: 'Asistente e IA', region: 'Asistente e IA' },
  { id: 'diagnostico', texto: 'Diagnóstico', region: 'Diagnóstico' },
]

/** Menú lateral (está en la caja y en gestión). */
export function barraGestion(page: Page): Locator {
  return page.getByRole('navigation', { name: 'Principal', exact: true })
}

/** Va a una pantalla de gestión tocando la barra lateral (hay que estar ya en gestión). */
export async function irAPantallaGestion(page: Page, id: PantallaGestionE2E): Promise<void> {
  await page.getByTestId(`nav-gestion-${id}`).click()
  await expect(page.getByTestId(`nav-gestion-${id}`)).toHaveAttribute('aria-current', 'page')
}

/** «Volver a la caja» de la barra lateral; espera el título de la caja. */
export async function volverALaCaja(page: Page): Promise<void> {
  await page.getByTestId(TESTID_VOLVER_A_LA_CAJA).click()
  await expect(tituloCaja(page)).toBeVisible()
}

/** Sub-navegación de Configuración. */
export function seccionesConfiguracion(page: Page): Locator {
  return page.getByRole('navigation', { name: 'Secciones', exact: true })
}

/** Elige una sección de Configuración (por id o por texto del menú) y espera que se vea. */
export async function irASeccionConfiguracion(page: Page, seccion: SeccionConfiguracionE2E | string): Promise<void> {
  const s = SECCIONES_CONFIGURACION.find((x) => x.id === seccion || x.texto === seccion)
  if (!s) throw new Error(`Sección de Configuración desconocida: ${seccion}`)
  const destino = s.en ?? s.id
  const menu = s.madre ?? destino
  await page.getByTestId(`secciones-configuracion-${menu}`).click()
  await expect(page.getByTestId(`secciones-configuracion-${menu}`)).toHaveAttribute('aria-current', 'page')
  await expect(page.getByTestId('seccion-configuracion')).toHaveAttribute('data-seccion', menu)
  if (s.enlace) await page.getByTestId(s.enlace).click()
  await expect(page.getByTestId('seccion-configuracion')).toHaveAttribute('data-seccion', destino)
  if (s.boton) await page.getByTestId(s.boton).click()
}

/** Sección de Configuración que muestra la región de hoy (`region` de SECCIONES_CONFIGURACION). */
export function seccionDeRegion(region: string): SeccionConfiguracionE2E {
  const s = SECCIONES_CONFIGURACION.find((x) => x.region === region)
  if (!s) throw new Error(`Región de Configuración desconocida: ${region}`)
  return s.id
}

/** Desde el menú lateral: Configuración y, si se pide, una sección. */
export async function irAConfiguracion(page: Page, seccion?: SeccionConfiguracionE2E | string): Promise<void> {
  await irAGestion(page, 'Configuración')
  await expect(page.getByRole('heading', { name: 'Configuración', exact: true, level: 1 })).toBeVisible()
  if (seccion !== undefined) await irASeccionConfiguracion(page, seccion)
}

/**
 * PIN del Dueño en gestión: la misma ventanita que la caja. Escribe el PIN y acepta (Enter por defecto o el
 * teclado en pantalla). No espera que se cierre (con PIN incorrecto queda abierta con role="alert").
 */
export async function confirmarPinGestion(page: Page, pin: string = PIN_E2E, como: 'teclado' | 'pantalla' = 'teclado'): Promise<Locator> {
  return ingresarPin(page, pin, como)
}

/** Cierra la ventanita del PIN sin enviar (✕). */
export async function cancelarPinGestion(page: Page): Promise<void> {
  await ventanaPin(page).getByTestId('ventana-pin-cerrar').click()
  await expect(ventanaPin(page)).toHaveCount(0)
}

/** T-DIS-07 (D8): rótulo del botón de cobros recibidos en la caja (la ventana y Gestión conservan «Cobros recibidos»). */
export const TXT_BOTON_COBROS = 'Cobros recibidos'

/**
 * T-PC4-04: el Cierre Z ya no cierra el modal solo: queda en «Turno cerrado» hasta «Listo» (RF-20, RF-58).
 * Espera ese estado y toca «Listo»; el modal se va y la caja recarga el turno.
 */
export async function terminarZ(z: Locator): Promise<void> {
  await expect(z.getByTestId('cierre-cerrado')).toBeVisible()
  await z.getByRole('button', { name: 'Listo', exact: true }).click()
  await expect(z).toHaveCount(0)
}

// --- Turno por API (T-PC4-08: compartido con caja-cierre.spec.ts y notas-turno.spec.ts) ---

export async function turnoAbiertoId(page: Page): Promise<number | null> {
  const r = await page.request.get('/api/caja/turno')
  expect(r.status()).toBe(200)
  const data = (await r.json()) as { turno: null | { id: number } }
  return data.turno?.id ?? null
}

/** Cierra por API el turno abierto (si hay) con el contado igual al esperado. */
export async function cerrarTurnoPorAPI(page: Page): Promise<void> {
  if ((await turnoAbiertoId(page)) === null) return
  const pv = await page.request.post('/api/caja/turno/cierre-z/previa', {
    headers: { Origin: ORIGEN },
    data: { contado_efectivo_centavos: 0 },
  })
  expect(pv.status(), await pv.text()).toBe(200)
  const esperado = ((await pv.json()) as { esperado_efectivo_centavos: number }).esperado_efectivo_centavos
  const z = await page.request.post('/api/caja/turno/cierre-z', {
    headers: { Origin: ORIGEN },
    data: { contado_efectivo_centavos: Math.max(esperado, 0), esperado_visto_centavos: esperado },
  })
  expect(z.status(), await z.text()).toBe(200)
}

/**
 * T-PC6-14: fija el `backup` que devuelve el Cierre Z sin tocar lo demás: el Z se hace de verdad en el backend y solo se
 * reemplaza ese campo en la respuesta. Así la pantalla no depende de si otra spec dejó la frase cargada en el backend
 * compartido, ni hace falta un adaptador que falle a pedido. `null` = sin campo `backup`.
 */
export async function fijarBackupZ(page: Page, backup: { estado: string; texto: string } | null): Promise<void> {
  await page.route('**/api/caja/turno/cierre-z', async (route) => {
    if (route.request().method() !== 'POST') return route.fallback()
    const respuesta = await route.fetch()
    if (respuesta.status() !== 200) return route.fulfill({ response: respuesta })
    const cuerpo = (await respuesta.json()) as Record<string, unknown>
    if (backup === null) delete cuerpo.backup
    else cuerpo.backup = { ...backup, frase_ignorada: false }
    return route.fulfill({ response: respuesta, json: cuerpo })
  })
}

/** Botón del pie del Cierre Z: desde T-PC6-14 es la única forma de cerrar (Enter no cierra). */
export async function cerrarTurnoZ(z: Locator): Promise<void> {
  await z.getByRole('button', { name: BOTON_CERRAR_TURNO }).click()
}

/**
 * En la suite de a una (CI), un cobro QR de una spec anterior puede quedar «sin confirmar» y su aviso llega por
 * WebSocket en medio de otra spec: tiene prioridad sobre la banda de salud y la tapa. Lo descarta con «Entendido».
 */
export async function descartarAvisoQRAjeno(page: Page): Promise<void> {
  await page.addLocatorHandler(page.getByRole('alert').filter({ hasText: 'No pudimos confirmar el cobro QR' }), async (aviso) => {
    await aviso.getByRole('button', { name: 'Entendido' }).click()
  })
}

/**
 * T-NUE-95: dos usuarios activos no pueden tener el mismo PIN. Las specs comparten el backend y usan siempre el mismo
 * PIN de cajero: antes de crear uno, se dan de baja los que hayan quedado.
 */
export async function bajarCajeros(page: Page): Promise<void> {
  const r = await page.request.get('/api/usuarios')
  const { usuarios } = (await r.json()) as { usuarios: Array<{ id: number; rol: string }> }
  for (const u of usuarios.filter((x) => x.rol === 'CAJERO')) {
    await page.request.post(`/api/usuarios/${u.id}/baja`, { headers: { Origin: ORIGEN }, data: { pin: PIN_E2E } })
  }
}

/** Lo que debería haber en efectivo, por la previa del Z (solo el Dueño; ya no hay GET del efectivo esperado). */
export async function esperadoDelTurno(page: Page): Promise<{ esperado_efectivo_centavos: number; turno_id: number }> {
  const t = (await (await page.request.get('/api/caja/turno')).json()) as { turno: { id: number } }
  const r = await page.request.post('/api/caja/turno/cierre-z/previa', { headers: { Origin: ORIGEN }, data: { contado_efectivo_centavos: 0 } })
  expect(r.status(), await r.text()).toBe(200)
  const { esperado_efectivo_centavos } = (await r.json()) as { esperado_efectivo_centavos: number }
  return { esperado_efectivo_centavos, turno_id: t.turno.id }
}
