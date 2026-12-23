// Auditoría en vivo de pantallas, modales y consistencia visual (ADR 0028, RNF-10, GUIA-ALMACEN.md).
//
// Recorre las pantallas principales del POS y los modales clave de la caja contra el backend e2e real
// (adaptadores falsos), en 1366×768 (compacto y normal) y 1280×720 (compacto), verificando:
//   - cero errores de JS (pageerror / console.error) y cero respuestas HTTP >= 500;
//   - offline primero: cero pedidos de red fuera de 127.0.0.1;
//   - sin textos rotos (NaN, undefined, [object Object]);
//   - sin overflow horizontal de página ni botones/modales recortados fuera del viewport;
//   - sin solapamiento real entre controles interactivos (respetando contenedores con scroll);
//   - sin IDs duplicados, sin imágenes rotas ni controles sin nombre accesible;
//   - tipografía Inter cargada y sin backdrop-filter;
//   - invariantes de Caja (Total y Cobrar siempre visibles) y Gestión (barra lateral completa visible);
//   - objetivos táctiles mínimos en la Caja y sus modales.
//
// Los hallazgos detectados en la auditoría del 2026-12-20 quedan listados en DEUDA_EN_VIVO (trinquete):
// cualquier problema nuevo falla; al corregir uno de la lista, el test avisa para borrarlo.
import { expect, test, type Page } from '@playwright/test'
import {
  ORIGEN,
  PIN_E2E,
  PRODUCTO_JAMON,
  PRODUCTO_YERBA_PLAYADITO,
  asegurarCocaCola,
  asegurarProducto,
  emparejar,
  esperarConectada,
  esperarLetra,
  limpiarTicketSiExiste,
  tituloCaja,
} from './ayudas'

test.describe.configure({ mode: 'serial' })
test.use({ actionTimeout: 10_000, viewport: { width: 1366, height: 768 }, locale: 'es-AR' })

type Zona = 'caja' | 'gestion' | 'emparejar' | 'modal' | 'visor' | 'primer-uso'

interface HallazgoVivo {
  clave: string
  detalle: string
}

async function auditarPantalla(page: Page, pantalla: string, perfil: string, zona: Zona): Promise<HallazgoVivo[]> {
  await page.evaluate(async () => {
    await document.fonts.ready
  })
  await page.waitForTimeout(200)

  return page.evaluate(
    ({ pantallaNombre, perfilNombre, zonaActual }) => {
      const hallazgos: Array<{ clave: string; detalle: string }> = []
      const vw = window.innerWidth
      const vh = window.innerHeight

      const push = (categoria: string, detalle: string) => {
        hallazgos.push({ clave: `${pantallaNombre} [${perfilNombre}] :: ${categoria}`, detalle })
      }

      const esSrOnly = (el: Element): boolean => {
        const r = el.getBoundingClientRect()
        if (r.width <= 1.5 && r.height <= 1.5) return true
        const cs = getComputedStyle(el)
        return cs.clip === 'rect(0px, 0px, 0px, 0px)' || cs.clipPath === 'inset(50%)'
      }

      const esVisible = (el: Element): boolean => {
        const cs = getComputedStyle(el)
        if (cs.display === 'none' || cs.visibility === 'hidden' || parseFloat(cs.opacity) === 0) return false
        const r = el.getBoundingClientRect()
        return r.width > 0.5 && r.height > 0.5 && !esSrOnly(el)
      }

      /** Recorta el rectángulo de un elemento contra sus ancestros con overflow que recortan (auto/scroll/hidden/clip). */
      const rectVisible = (el: Element): { left: number; top: number; right: number; bottom: number } | null => {
        const r = el.getBoundingClientRect()
        let left = r.left
        let top = r.top
        let right = r.right
        let bottom = r.bottom
        let cur = el.parentElement
        while (cur && cur !== document.body && cur !== document.documentElement) {
          const cs = getComputedStyle(cur)
          const recortaX = ['hidden', 'auto', 'scroll', 'clip'].includes(cs.overflowX)
          const recortaY = ['hidden', 'auto', 'scroll', 'clip'].includes(cs.overflowY)
          if (recortaX || recortaY) {
            const cr = cur.getBoundingClientRect()
            if (recortaX) {
              left = Math.max(left, cr.left)
              right = Math.min(right, cr.right)
            }
            if (recortaY) {
              top = Math.max(top, cr.top)
              bottom = Math.min(bottom, cr.bottom)
            }
          }
          cur = cur.parentElement
        }
        if (right - left <= 1 || bottom - top <= 1) return null
        return { left, top, right, bottom }
      }

      const descEl = (el: Element): string => {
        const tag = el.tagName.toLowerCase()
        const tid = el.getAttribute('data-testid')
        const id = el.id
        const txt = (el.textContent ?? '').replace(/\s+/g, ' ').trim().slice(0, 32)
        return `<${tag}${tid ? `[data-testid="${tid}"]` : id ? `#${id}` : ''}> "${txt}"`
      }

      // 1. Overflow horizontal del documento
      if (document.documentElement.scrollWidth > vw + 2) {
        push('overflow_horizontal', `scrollWidth=${document.documentElement.scrollWidth}px > vw=${vw}px`)
      }

      // 2. IDs duplicados en el DOM
      const ids = new Map<string, number>()
      for (const el of document.querySelectorAll('[id]')) {
        if (el.id) ids.set(el.id, (ids.get(el.id) ?? 0) + 1)
      }
      for (const [id, n] of ids) {
        if (n > 1) push('id_duplicado', `#${id} repetido ${n} veces`)
      }

      // 3. Textos rotos visibles
      const bodyText = document.body.innerText || ''
      const roto = bodyText.match(/\b(?:NaN|undefined|\[object Object\])\b/)
      if (roto) {
        const i = roto.index ?? 0
        push('texto_roto', bodyText.slice(Math.max(0, i - 25), i + 35).replace(/\s+/g, ' '))
      }

      // 4. Tipografía Inter cargada (en toda pantalla con .caja o MarcoGestion)
      if (zonaActual !== 'emparejar') {
        let interOk = false
        for (const f of document.fonts) {
          if (f.family.replace(/['"]/g, '') === 'Inter' && f.status === 'loaded') interOk = true
        }
        if (!interOk) push('fuente_inter', 'Inter no cargada en document.fonts')
      }

      // 5. Modales dentro del viewport
      for (const d of [...document.querySelectorAll('[role="dialog"]')].filter(esVisible)) {
        const r = d.getBoundingClientRect()
        if (r.top < -2 || r.left < -2 || r.right > vw + 2 || r.bottom > vh + 2) {
          push('modal_recortado', `${descEl(d)} (${Math.round(r.left)},${Math.round(r.top)} → ${Math.round(r.right)}×${Math.round(r.bottom)} en ${vw}×${vh})`)
        }
      }

      // 6. Imágenes rotas o sin alt
      for (const img of document.querySelectorAll('img')) {
        if (!esVisible(img)) continue
        if (!img.hasAttribute('alt')) push('img_sin_alt', img.src.slice(0, 60))
        if (img.complete && img.naturalWidth === 0) push('img_rota', img.src.slice(0, 60))
      }

      // 7. Sin backdrop-filter y sin botones/títulos recortados
      const recortes: string[] = []
      for (const el of document.querySelectorAll('*')) {
        if (!esVisible(el)) continue
        const tag = el.tagName.toLowerCase()
        if (tag === 'svg' || tag === 'path' || tag === 'circle' || tag === 'rect' || tag === 'line') continue
        const cs = getComputedStyle(el)
        if (cs.backdropFilter && cs.backdropFilter !== 'none') {
          push('backdrop_blur', `${descEl(el)} (${cs.backdropFilter})`)
        }
        if (['button', 'h1', 'h2', 'h3', 'a'].includes(tag)) {
          const rv = rectVisible(el)
          if (!rv) continue
          if (el.scrollWidth > el.clientWidth + 3 && cs.overflowX !== 'auto' && cs.overflowX !== 'scroll' && cs.textOverflow !== 'ellipsis') {
            recortes.push(`${descEl(el)} scrollW=${el.scrollWidth} > clientW=${el.clientWidth}`)
          }
          if (rv.right > vw + 2 || rv.left < -2) {
            recortes.push(`${descEl(el)} fuera de ancho (${Math.round(rv.left)}..${Math.round(rv.right)} en ${vw})`)
          }
        }
      }
      if (recortes.length > 0) push('recorte_texto', recortes.slice(0, 4).join(' | '))

      // 8. Controles interactivos: nombre accesible, tamaño táctil en Caja/Modales y solapamiento real
      const controles = [...document.querySelectorAll('button, a, input, select, textarea')].filter(esVisible)
      const sinNombre: string[] = []
      const chicos: string[] = []
      const rects: Array<{ el: Element; r: { left: number; top: number; right: number; bottom: number } }> = []

      for (const el of controles) {
        const tag = el.tagName.toLowerCase()
        const rv = rectVisible(el)
        if (!rv) continue

        if (tag === 'button' || tag === 'a') {
          const aria = el.getAttribute('aria-label') || el.getAttribute('aria-labelledby') || el.getAttribute('title')
          const txt = (el.textContent ?? '').replace(/\s+/g, ' ').trim()
          if (!aria && !txt) sinNombre.push(descEl(el))
          if (tag === 'a' && (!el.getAttribute('href') || el.getAttribute('href') === '#')) {
            push('enlace_sin_href', descEl(el))
          }
          const cs = getComputedStyle(el)
          const esEnLinea = tag === 'a' && cs.display === 'inline'
          const r = el.getBoundingClientRect()
          if (!esEnLinea && (zonaActual === 'caja' || zonaActual === 'modal') && (r.height < 40 || r.width < 28)) {
            chicos.push(`${descEl(el)} (${Math.round(r.width)}×${Math.round(r.height)}px)`)
          }
          if (!esEnLinea && rv.right - rv.left > 10 && rv.bottom - rv.top > 10) {
            rects.push({ el, r: rv })
          }
        } else {
          const inp = el as HTMLInputElement
          if (inp.type === 'hidden') continue
          const tieneNombre = (inp.labels && inp.labels.length > 0) || !!el.getAttribute('aria-label') || !!el.getAttribute('aria-labelledby')
          if (!tieneNombre) sinNombre.push(descEl(el))
        }
      }
      if (sinNombre.length > 0) push('sin_nombre_accesible', sinNombre.slice(0, 4).join(' | '))
      if (chicos.length > 0) push('objetivo_tactil', chicos.slice(0, 5).join(' | '))

      const solapes: string[] = []
      for (let i = 0; i < rects.length; i++) {
        for (let j = i + 1; j < rects.length; j++) {
          const a = rects[i]
          const b = rects[j]
          if (a.el.contains(b.el) || b.el.contains(a.el)) continue
          if (a.el.closest('[role="dialog"]') !== b.el.closest('[role="dialog"]')) continue
          const ox = Math.min(a.r.right, b.r.right) - Math.max(a.r.left, b.r.left)
          const oy = Math.min(a.r.bottom, b.r.bottom) - Math.max(a.r.top, b.r.top)
          if (ox > 4 && oy > 4) {
            solapes.push(`${descEl(a.el)} ∩ ${descEl(b.el)} (${Math.round(ox)}×${Math.round(oy)}px)`)
          }
        }
      }
      if (solapes.length > 0) push('solapamiento', solapes.slice(0, 3).join(' | '))

      // 9. Invariantes de Caja: Total y Cobrar siempre visibles dentro del viewport
      if (zonaActual === 'caja') {
        for (const tid of ['boton-cobrar', 'ticket-total']) {
          const el = document.querySelector(`[data-testid="${tid}"]`)
          if (el && esVisible(el)) {
            const r = el.getBoundingClientRect()
            if (r.bottom > vh + 2 || r.right > vw + 2) {
              push('caja_fuera_viewport', `${tid} bottom=${Math.round(r.bottom)} > vh=${vh}`)
            }
          }
        }
      }

      // 10. Invariantes de Gestión: barra lateral completa visible
      if (zonaActual === 'gestion') {
        const navConf = document.querySelector('[data-testid="nav-gestion-configuracion"]')
        if (navConf && esVisible(navConf)) {
          const r = navConf.getBoundingClientRect()
          if (r.bottom > vh + 2) push('nav_cortada', `Configuración bottom=${Math.round(r.bottom)} > vh=${vh}`)
        }
      }

      return hallazgos
    },
    { pantallaNombre: pantalla, perfilNombre: perfil, zonaActual: zona },
  )
}

test('auditoría en vivo: pantallas principales, modales de caja y resoluciones (1366×768 y 1280×720)', async ({ page }) => {
  const erroresCriticos: string[] = []
  const hallazgos: HallazgoVivo[] = []
  let pantallaActual = 'Emparejar'

  page.on('pageerror', (err) => erroresCriticos.push(`[${pantallaActual}] pageerror: ${err.message}`))
  page.on('console', (msg) => {
    if (msg.type() === 'error') {
      // Asistente sin Dueño verificado devuelve 403 esperado al pedir estado (deuda conocida de UX).
      if (pantallaActual === 'Asistente' && msg.text().includes('403')) return
      erroresCriticos.push(`[${pantallaActual}] console.error: ${msg.text()}`)
    }
  })
  page.on('response', (resp) => {
    const url = resp.url()
    if (!url.startsWith(ORIGEN) && !url.startsWith('data:') && !url.startsWith('blob:')) {
      erroresCriticos.push(`[${pantallaActual}] pedido externo (viola offline): ${url}`)
      return
    }
    if (resp.status() >= 500) {
      erroresCriticos.push(`[${pantallaActual}] HTTP ${resp.status()} ${url}`)
    }
  })

  // 1) Emparejar (antes de iniciar sesión)
  await page.route('**/api/salud/avisos', (r) => r.fulfill({ json: { avisos: [] } }))
  await page.goto('/')
  await expect(page.getByRole('button', { name: 'Emparejar' })).toBeVisible()
  hallazgos.push(...(await auditarPantalla(page, 'Emparejar', '1366x768', 'emparejar')))

  // Emparejar e inicializar datos mínimos
  await emparejar(page, PIN_E2E)
  await expect(tituloCaja(page)).toBeVisible()
  await esperarConectada(page)
  await esperarLetra(page)
  await page.evaluate(() => localStorage.setItem('pos.primerUso', '1'))

  const turnoRes = (await (await page.request.get('/api/caja/turno')).json()) as { turno: unknown }
  if (!turnoRes.turno) {
    const ap = await page.request.post('/api/caja/turno/apertura', { headers: { Origin: ORIGEN }, data: { fondo_fijo_centavos: 2_000_000 } })
    expect(ap.status()).toBe(201)
  }

  await asegurarCocaCola(page)
  await asegurarProducto(page, PRODUCTO_YERBA_PLAYADITO)
  await asegurarProducto(page, PRODUCTO_JAMON)
  await limpiarTicketSiExiste(page)
  await page.request.post('/api/caja/ticket/escanear', {
    headers: { Origin: ORIGEN },
    data: { codigo: '7790895000997', origen: 'teclado', multiplicador: 2, importe_centavos: null },
  })
  await page.request.post('/api/caja/ticket/escanear', {
    headers: { Origin: ORIGEN },
    data: { codigo: '7793704000928', origen: 'teclado', multiplicador: 1, importe_centavos: null },
  })

  // 2) Caja PC en 1366×768 (compacto y normal) y 1280×720 (compacto)
  for (const [perfil, vp, densidad] of [
    ['1366x768-compacto', { width: 1366, height: 768 }, 'compacto'],
    ['1280x720-compacto', { width: 1280, height: 720 }, 'compacto'],
    ['1366x768-normal', { width: 1366, height: 768 }, 'normal'],
  ] as const) {
    pantallaActual = `CajaPC (${perfil})`
    await page.setViewportSize(vp)
    await page.evaluate((d) => localStorage.setItem('pos.densidad', d), densidad)
    await page.goto('/#/')
    await page.reload()
    await expect(page.getByTestId('ticket-total')).toBeVisible()
    hallazgos.push(...(await auditarPantalla(page, 'CajaPC', perfil, 'caja')))
  }

  // 3) Modales principales de la Caja en 1366×768 y 1280×720
  await page.setViewportSize({ width: 1366, height: 768 })
  await page.evaluate(() => localStorage.setItem('pos.densidad', 'compacto'))
  await page.goto('/#/')
  await page.reload()
  await expect(page.getByTestId('ticket-total')).toBeVisible()

  const modales: Array<{ nombre: string; abrir: () => Promise<void> }> = [
    {
      nombre: 'ModalCobro',
      abrir: async () => {
        await page.getByTestId('boton-cobrar').click()
      },
    },
    {
      nombre: 'ModalAyuda',
      abrir: async () => {
        await page.getByLabel('Código').focus()
        await page.keyboard.press('h')
      },
    },
    {
      nombre: 'ModalAsignarCliente',
      abrir: async () => {
        await page.getByLabel('Código').focus()
        await page.keyboard.press('w')
      },
    },
    {
      nombre: 'ModalConsultarVentas',
      abrir: async () => {
        await page.getByLabel('Código').focus()
        await page.keyboard.press('Alt+t')
      },
    },
    {
      nombre: 'ModalInformeVentas',
      abrir: async () => {
        await page.getByLabel('Código').focus()
        await page.keyboard.press('Alt+z')
      },
    },
    {
      nombre: 'ModalDeclaracion',
      abrir: async () => {
        await page.getByLabel('Código').focus()
        await page.keyboard.press('F2')
      },
    },
  ]

  for (const m of modales) {
    pantallaActual = m.nombre
    await m.abrir()
    await expect(page.getByRole('dialog').first()).toBeVisible()
    hallazgos.push(...(await auditarPantalla(page, m.nombre, '1366x768-compacto', 'modal')))
    await page.setViewportSize({ width: 1280, height: 720 })
    hallazgos.push(...(await auditarPantalla(page, m.nombre, '1280x720-compacto', 'modal')))
    await page.setViewportSize({ width: 1366, height: 768 })
    await page.keyboard.press('Escape')
    await expect(page.getByRole('dialog')).toHaveCount(0)
  }

  // 4) Visor del cliente y Primer uso
  pantallaActual = 'VisorCliente'
  await page.goto('/#/visor-cliente')
  hallazgos.push(...(await auditarPantalla(page, 'VisorCliente', '1366x768', 'visor')))

  pantallaActual = 'PrimerUso'
  await page.goto('/#/primer-uso/1')
  hallazgos.push(...(await auditarPantalla(page, 'PrimerUso', '1366x768', 'primer-uso')))

  // 5) Pantallas principales de Gestión en 1366×768 y 1280×720 (compacto)
  const rutasGestion: Array<{ nombre: string; hash: string }> = [
    { nombre: 'Hoy', hash: '#/hoy' },
    { nombre: 'Productos', hash: '#/productos' },
    { nombre: 'Productos - Grupos', hash: '#/productos/grupos' },
    { nombre: 'Clientes', hash: '#/clientes' },
    { nombre: 'Ofertas', hash: '#/ofertas' },
    { nombre: 'Ofertas - Difundir', hash: '#/ofertas/difundir' },
    { nombre: 'Etiquetas', hash: '#/etiquetas' },
    { nombre: 'Compras', hash: '#/compras' },
    { nombre: 'Compras - Nueva', hash: '#/compras/nueva' },
    { nombre: 'Cobros recibidos', hash: '#/cobros-recibidos' },
    { nombre: 'Facturas pendientes', hash: '#/facturacion-pendiente' },
    { nombre: 'Conciliación', hash: '#/conciliacion' },
    { nombre: 'Informes - Ventas', hash: '#/informes/ventas' },
    { nombre: 'Informes - Auditoría', hash: '#/informes/control/auditoria' },
    { nombre: 'Asistente', hash: '#/asistente' },
    { nombre: 'Config - Local y equipos', hash: '#/configuracion/comercio' },
    { nombre: 'Config - Caja y teclas', hash: '#/configuracion/caja-y-teclas' },
    { nombre: 'Config - Facturación', hash: '#/configuracion/facturacion' },
  ]

  for (const [perfil, vp] of [
    ['1366x768-compacto', { width: 1366, height: 768 }],
    ['1280x720-compacto', { width: 1280, height: 720 }],
  ] as const) {
    await page.setViewportSize(vp)
    await page.evaluate(() => localStorage.setItem('pos.densidad', 'compacto'))
    for (const r of rutasGestion) {
      pantallaActual = r.nombre
      await page.goto(`/${r.hash}`)
      hallazgos.push(...(await auditarPantalla(page, r.nombre, perfil, 'gestion')))
    }
  }

  // Dejar el ticket limpio para las specs que corran después en la misma corrida e2e
  await limpiarTicketSiExiste(page)

  expect(erroresCriticos, `Errores de consola/red detectados:\n${erroresCriticos.join('\n')}`).toEqual([])

  // Deuda conocida de la auditoría en vivo del 2026-12-20:
  // En ModalInformeVentas a 1280×720, los 4 botones de vista miden 38px de alto (< 40px mínimo de Caja).
  const DEUDA_EN_VIVO = ['ModalInformeVentas [1280x720-compacto] :: objetivo_tactil']
  const claves = hallazgos.map((h) => h.clave)
  expect(claves, `Hallazgos en vivo inesperados:\n${hallazgos.map((h) => `${h.clave} → ${h.detalle}`).join('\n')}`).toEqual(DEUDA_EN_VIVO)
})
