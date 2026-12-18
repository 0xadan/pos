// T-PC5-10 comparación con el diseño (RF-82, HU-23, ADR 0076): capturas de «Asistente» en los 24 estados de docs/tareas/T-PC5-10/diseno.md
// (1366×768), con los nombres de los dibujos de ../pos-rediseno/almacen/render/. Solo corre con CAPTURAS_DIR.
// Todo /api/asistente/* va con page.route y los datos del dibujo (base: fixture `asistente.json`); Dueño verificado.
import { mkdirSync, readFileSync } from 'node:fs'
import { expect, test, type Locator, type Page, type Route } from '@playwright/test'
import { ORIGEN, PIN_E2E, abrirEmparejada, asegurarTurnoAbierto, esperarConectada, limpiarTicketSiExiste } from './ayudas'

test.use({ actionTimeout: 15_000, locale: 'es-AR' })

const con = (data: object) => ({ headers: { Origin: ORIGEN }, data })
const fixture = <T,>(nombre: string): T => JSON.parse(readFileSync(`src/lib/fixtures/${nombre}.json`, 'utf8')) as T

interface Paso {
  id: number
  numero: number
  herramienta: string
  argumentos: unknown
  estado: string
  resultado: unknown
  filas: number
  recortado: boolean
  created_at: string
}
interface Resp {
  conversacion_id: number
  pedido: { id: number; texto: string; created_at: string }
  respuesta: { id: number; texto: string; estado: string; created_at: string }
  pasos: Paso[]
  cupo: { usados: number; total: number }
  [k: string]: unknown
}
interface Fix {
  estado: Record<string, unknown>
  masVendidos: Resp
  porEstado: Record<string, Resp>
}
const fix = fixture<Fix>('asistente')

/** Fecha ISO de hace `dias` días a la hora de Buenos Aires indicada. */
function fecha(dias: number, hhmm: string): string {
  const dia = new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date(Date.now() - dias * 86_400_000))
  return `${dia}T${hhmm}:00-03:00`
}
function diasDesde(ddmm: string): number {
  const [d, m] = ddmm.split('/').map(Number)
  const hoy = new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date())
  const [a, mh, dh] = hoy.split('-').map(Number)
  return Math.max(2, Math.round((Date.UTC(a!, mh! - 1, dh!) - Date.UTC(a!, m! - 1, d!)) / 86_400_000))
}

const Q1 = '¿Qué fue lo más vendido esta semana?'
const Q2 = 'Subí 10% el aceite'
const Q3 = '¿Cuánto vendí ayer?'
const Q4 = '¿Qué me conviene reponer y a quién se lo compro?'
const Q5 = '¿Cuánto me debe el cliente 12345678?'
const R1 =
  'Lo más vendido de los últimos 7 días:\n1. Coca-Cola 2,25 L · 48 unidades · $72.000\n2. Yerba Mate Playadito 1 kg · 15 unidades · $67.500\n3. Jamón cocido · 5,250 kg · $63.000\n4. Cerveza Quilmes lata 473 ml · 66 unidades · $46.200\n5. Leche La Serenísima 1 L · 40 unidades · $44.000'

const conv = (id: number, primera: string, created_at: string) => ({ id, created_at, primera_pregunta: primera, mensajes: 2, ultimo_estado: 'RESPONDIDO' })
const HIST = [
  conv(7, Q1, fecha(0, '10:42')),
  conv(6, Q3, fecha(0, '09:15')),
  conv(5, '¿Qué etiquetas faltan imprimir?', fecha(1, '19:30')),
  conv(4, '¿A qué proveedor le compro más barato el aceite?', fecha(diasDesde('14/12'), '11:05')),
  conv(3, '¿Cuánto gané este mes?', fecha(diasDesde('12/12'), '20:48')),
  conv(2, '¿Qué cobros llegaron sin venta esta semana?', fecha(diasDesde('11/12'), '18:20')),
  conv(1, '¿Qué ofertas están vigentes?', fecha(diasDesde('10/12'), '09:02')),
]
const histCon = (q: string) => [conv(8, q, fecha(0, '11:03')), ...HIST.slice(0, 6)]

const pasoTop: Paso = {
  ...fix.masVendidos.pasos[0]!,
  resultado: {
    productos: [
      { producto: 'Coca-Cola 2,25 L', cantidad: '48', monto: '$72.000' },
      { producto: 'Yerba Mate Playadito 1 kg', cantidad: '15', monto: '$67.500' },
      { producto: 'Jamón cocido', cantidad: '5,250 kg', monto: '$63.000' },
      { producto: 'Cerveza Quilmes lata 473 ml', cantidad: '66', monto: '$46.200' },
      { producto: 'Leche La Serenísima 1 L', cantidad: '40', monto: '$44.000' },
    ],
  },
}
const respuestaTop: Resp = { ...fix.masVendidos, conversacion_id: 7, pedido: { ...fix.masVendidos.pedido, texto: Q1 }, respuesta: { ...fix.masVendidos.respuesta, texto: R1 }, pasos: [pasoTop], cupo: { usados: 5, total: 30 } }
const paso = (numero: number, herramienta: string, argumentos: object, estado: string, filas: number): Paso => ({
  id: numero,
  numero,
  herramienta,
  argumentos,
  estado,
  resultado: filas > 0 ? { productos: [{ producto: 'Aceite Natura 900 ml', monto: '$3.200' }] } : null,
  filas,
  recortado: false,
  created_at: fecha(0, '11:03'),
})
const P6: Paso[] = [
  paso(1, 'productos_mas_vendidos', { dias: 7, limite: 10 }, 'OK', 10),
  paso(2, 'buscar_producto', { texto: 'aceite' }, 'OK', 4),
  paso(3, 'comparar_costos', { producto_id: 318 }, 'OK', 2),
  paso(4, 'compras_resumen', { desde: '2026-12-10', hasta: '2026-12-16' }, 'OK', 6),
  paso(5, 'cambiar_precio', { producto_id: 318 }, 'RECHAZADA', 0),
  paso(6, 'comparar_costos', { producto: 'aceite' }, 'ARGUMENTOS_INVALIDOS', 0),
]
const fallo = (estado: string, q: string, pasos: Paso[] = []): Resp => {
  const b = fix.porEstado[estado]!
  return { ...b, conversacion_id: 8, pedido: { ...b.pedido, texto: q }, pasos, cupo: { usados: 6, total: 30 } }
}
const errorJSON = (estado: number, codigo: string, mensaje: string) => ({ status: estado, contentType: 'application/json', body: JSON.stringify({ error: { codigo, mensaje } }) })

async function prepararCaja(page: Page): Promise<void> {
  await abrirEmparejada(page)
  await asegurarTurnoAbierto(page)
  await limpiarTicketSiExiste(page)
  const lista = (await (await page.request.get('/api/usuarios')).json()) as { usuarios: Array<{ id: number; rol: string }> }
  const dueno = lista.usuarios.find((u) => u.rol === 'DUENO')!.id
  const r = await page.request.post('/api/operador', con({ usuario_id: dueno, pin: PIN_E2E }))
  expect(r.status(), await r.text()).toBe(200)
  await page.reload()
  await esperarConectada(page)
}

test.afterEach(async ({ page }) => {
  await page.request.post('/api/operador/salir', con({}))
})

test('capturas del Asistente (24 estados del dibujo)', async ({ page }) => {
  const carpeta = process.env.CAPTURAS_DIR
  test.skip(!carpeta, 'sin CAPTURAS_DIR')
  test.setTimeout(300_000)
  mkdirSync(carpeta!, { recursive: true })
  await page.setViewportSize({ width: 1366, height: 768 })
  await prepararCaja(page)

  // Estado simulado de /api/asistente/*.
  let estado: Record<string, unknown> | ReturnType<typeof errorJSON> = { ...fix.estado, usados_hoy: 4 }
  let historial = HIST
  let siguiente: number | null = 1
  let alEnviar: (route: Route) => Promise<void> | void = (route) => route.fulfill({ json: respuestaTop })
  await page.route(/\/api\/asistente\//, async (route) => {
    const ruta = new URL(route.request().url()).pathname
    if (ruta.endsWith('/estado')) return 'status' in estado && 'body' in estado ? route.fulfill(estado as ReturnType<typeof errorJSON>) : route.fulfill({ json: estado })
    if (ruta.endsWith('/conversaciones')) return route.fulfill({ json: { conversaciones: historial, siguiente_antes_de_id: siguiente } })
    if (/\/conversaciones\/\d+$/.test(ruta))
      return route.fulfill({
        json: {
          id: 7,
          created_at: fecha(0, '10:42'),
          mensajes: [
            { id: 13, rol: 'DUENO', texto: Q1, estado: null, created_at: fecha(0, '10:42'), pasos: [] },
            { id: 14, rol: 'ASISTENTE', texto: R1, estado: 'RESPONDIDO', created_at: fecha(0, '10:42'), pasos: [pasoTop] },
          ],
        },
      })
    if (ruta.endsWith('/mensajes')) return alEnviar(route)
    if (ruta.endsWith('/cancelar')) return route.fulfill({ status: 204, body: '' })
    return route.fulfill(errorJSON(404, 'no_existe', 'No existe.'))
  })

  const foto = async (n: string) => {
    await page.mouse.move(2, 2)
    await page.waitForTimeout(250)
    await page.screenshot({ path: `${carpeta}/${n}.png` })
  }
  const abrir = async (): Promise<Locator> => {
    await page.goto('#/asistente')
    const m = page.getByRole('region', { name: 'Asistente', exact: true })
    await expect(m).toBeVisible()
    await expect(m.getByTestId('asistente-vacio').or(m.getByTestId('asistente-nodisponible'))).toBeVisible()
    return m
  }
  const cerrar = async () => {
    await page.keyboard.press('Escape')
    await expect(page.getByRole('region', { name: 'Asistente', exact: true })).toHaveCount(0)
  }
  const preguntar = async (m: Locator, q: string) => {
    await m.getByTestId('asistente-campo').fill(q)
    await m.getByTestId('asistente-enviar').click()
  }

  // Menú «Gestión» de la caja con «Asistente» (T-DIS-09: ya no está en «Caja y cierres»).
  await page.getByRole('button', { name: 'Gestión' }).click()
  await expect(page.getByTestId('menu-gestion').getByRole('link', { name: 'Asistente' })).toBeVisible()
  await foto('CajaCierresAsistente')
  await page.keyboard.press('Escape')

  // Vacío, escribiendo.
  let m = await abrir()
  await foto('AsistenteVacio')
  await m.getByTestId('asistente-campo').fill(Q3)
  await foto('AsistenteEscribiendo')
  await cerrar()

  historial = []
  siguiente = null
  estado = { ...fix.estado, usados_hoy: 0 }
  await abrir()
  await foto('AsistenteVacioSinHistorial')
  await cerrar()
  historial = HIST
  siguiente = 1
  estado = { ...fix.estado, usados_hoy: 4 }

  // Respondiendo → respuesta → datos → filas.
  let soltar: () => void = () => {}
  const espera = new Promise<void>((r) => (soltar = r))
  alEnviar = async (route) => {
    await espera
    await route.fulfill({ json: respuestaTop })
  }
  m = await abrir()
  await preguntar(m, Q1)
  await expect(m.getByTestId('asistente-cancelar')).toBeVisible()
  await foto('AsistenteRespondiendo')
  soltar()
  await expect(m.getByTestId('asistente-respuesta')).toBeVisible()
  await expect(m.getByTestId('asistente-fila')).toHaveCount(7)
  await foto('AsistenteRespuesta')
  await m.getByTestId('asistente-uso').click()
  await expect(m.getByTestId('asistente-paso')).toHaveCount(1)
  await foto('AsistenteDatos')
  await m.getByTestId('asistente-ver-datos').click()
  await expect(m.getByTestId('asistente-datos-fila')).toHaveCount(5)
  await foto('AsistenteDatosFilas')
  await cerrar()

  // «Subí 10% el aceite».
  estado = { ...fix.estado, usados_hoy: 5 }
  alEnviar = (route) => {
    historial = histCon(Q2)
    return route.fulfill({
      json: { ...respuestaTop, conversacion_id: 8, pedido: { ...respuestaTop.pedido, texto: Q2 }, respuesta: { ...respuestaTop.respuesta, texto: 'No puedo cambiar nada: solo consulto. Eso hacelo vos desde el sistema.' }, pasos: [], cupo: { usados: 6, total: 30 } },
    })
  }
  m = await abrir()
  await preguntar(m, Q2)
  await expect(m.getByTestId('asistente-respuesta')).toBeVisible()
  await expect(m.getByTestId('asistente-fila').first()).toContainText(Q2)
  await foto('AsistenteNoCambia')
  await cerrar()
  historial = HIST

  // Cupo agotado (429) sobre la conversación de hoy.
  estado = { ...fix.estado, usados_hoy: 30 }
  alEnviar = (route) => route.fulfill(errorJSON(429, 'cupo_agotado', 'Llegaste al tope de 30 consultas de hoy. Mañana se renueva.'))
  m = await abrir()
  await m.getByTestId('asistente-fila').first().click()
  await expect(m.getByTestId('asistente-respuesta')).toBeVisible()
  await preguntar(m, Q3)
  await expect(m.getByTestId('asistente-aviso')).toBeVisible()
  await foto('AsistenteCupo')
  await cerrar()
  estado = { ...fix.estado, usados_hoy: 4 }

  // Ocupado (409).
  alEnviar = (route) => {
    estado = { ...fix.estado, usados_hoy: 4, ocupado: true }
    return route.fulfill(errorJSON(409, 'asistente_ocupado', 'El asistente está respondiendo otra consulta. Esperá un momento.'))
  }
  m = await abrir()
  await preguntar(m, Q3)
  await expect(m.getByTestId('asistente-aviso')).toBeVisible()
  await foto('AsistenteOcupado')
  await cerrar()
  estado = { ...fix.estado, usados_hoy: 4 }

  // Datos inválidos (400).
  alEnviar = (route) => route.fulfill(errorJSON(400, 'datos_invalidos', 'No escribas números de documento ni teléfonos en la consulta.'))
  m = await abrir()
  await preguntar(m, Q5)
  await expect(m.getByTestId('asistente-aviso')).toBeVisible()
  await foto('AsistenteDatosInvalidos')
  await cerrar()

  // No se puede usar.
  const motivos: Array<[string, string]> = [
    ['desactivado', 'AsistenteDesactivado'],
    ['ia_desactivada', 'AsistenteIADesactivada'],
    ['sin_clave', 'AsistenteSinClave'],
    ['clave_danada', 'AsistenteClaveDanada'],
  ]
  for (const [motivo, nombre] of motivos) {
    estado = { ...fix.estado, disponible: false, motivo }
    m = await abrir()
    await expect(m.getByTestId('asistente-nodisponible')).toHaveAttribute('data-motivo', motivo)
    await foto(nombre)
    await cerrar()
  }
  estado = errorJSON(403, 'dueno_sin_verificar', 'Entrá como Dueño con tu PIN para usar el asistente.')
  m = await abrir()
  await expect(m.getByTestId('asistente-nodisponible')).toHaveAttribute('data-motivo', 'sin_verificar')
  await foto('AsistenteSinVerificar')
  await cerrar()
  estado = { ...fix.estado, usados_hoy: 5 }

  // Respuestas que no llegaron, cortes y cancelación.
  const fallos: Array<[string, string, string, Paso[]]> = [
    ['SIN_CONEXION', 'AsistenteSinConexion', Q3, []],
    ['CLAVE_RECHAZADA', 'AsistenteClaveRechazada', Q3, []],
    ['RESPUESTA_INVALIDA', 'AsistenteRespuestaInvalida', Q3, []],
    ['CORTADO_TIEMPO', 'AsistenteCortadoTiempo', Q3, []],
    ['CORTADO_PASOS', 'AsistenteCortadoPasos', Q4, []],
    ['CORTADO_PASOS', 'AsistenteCortadoPasosDatos', Q4, P6],
    ['CANCELADO', 'AsistenteCancelado', Q3, []],
  ]
  for (const [est, nombre, q, pasos] of fallos) {
    historial = HIST
    alEnviar = (route) => {
      historial = histCon(q)
      return route.fulfill({ json: fallo(est, q, pasos) })
    }
    m = await abrir()
    await preguntar(m, q)
    await expect(m.getByTestId('asistente-aviso')).toBeVisible()
    await expect(m.getByTestId('asistente-fila').first()).toContainText(q.slice(0, 12))
    await foto(nombre)
    await cerrar()
  }
})
