<script lang="ts">
  // «Hoy» (#/hoy; I-Hoy, I-Hoy-bloque-sin-cargar): lo primero que ve el Dueño (el Cajero no la ve, RN-21). Arriba, cuatro
  // números del día; abajo, lo que hay que resolver y tener en cuenta, cómo viene la semana, lo más vendido, los pagos
  // y qué reponer. Solo lee, salvo «Ya lo saqué» y «No facturé nada afuera». Cada bloque carga por su cuenta: si uno falla lo dice, ofrece probar de nuevo y los demás
  // siguen.
  import { onMount, tick } from 'svelte'
  import AvisoLector from '../components/AvisoLector.svelte'
  import ModalCierreX from '../components/ModalCierreX.svelte'
  import ModalAvisos from '../components/salud/ModalAvisos.svelte'
  import { crearAudioWeb } from '../lib/audio'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'
  import { conexion } from '../stores/conexion.svelte'
  import Aviso from '../components/base/Aviso.svelte'
  import Boton from '../components/base/Boton.svelte'
  import EncabezadoPantalla from '../components/base/EncabezadoPantalla.svelte'
  import Icono from '../components/base/Icono.svelte'
  import Panel from '../components/base/Panel.svelte'
  import Tarjeta from '../components/control/Tarjeta.svelte'
  import { MARCO_TABLA, TABLA, TD, TH, TR } from '../components/control/tabla'
  import { ErrorApi, mensajeError } from '../lib/api'
  import type { AvisoPago } from '../lib/agendaApi'
  import { ALTOS_BARRA, ANCHOS_BARRA, pasoBarra } from '../lib/barras'
  import { crearClienteCaja } from '../lib/cajaApi'
  import { crearClienteClientesApi } from '../lib/clientesApi'
  import { crearClienteCarteles, type AvisoCartel } from '../lib/cartelesApi'
  import PinEnVentana from '../components/base/PinEnVentana.svelte'
  import Ventana from '../components/base/Ventana.svelte'
  import { contarCobrosPendientes } from '../lib/cobrosRecibidos'
  import { formatearPantalla } from '../lib/dinero'
  import { hoyLocal } from '../lib/fecha'
  import { devolverFoco } from '../lib/foco'
  import { hrefGestion } from '../lib/gestion'
  import {
    accionDeAviso,
    avisosDeCartel,
    avisosDeSalidas,
    partirAvisoHoy,
    cierraLosDomingos,
    cobradoSinEfectivo,
    cuitSinAfuera,
    comoVieneLaSemana,
    esPuestaEnMarcha,
    textoPuestaEnMarcha,
    textoTeDeben,
    tonoRenglonHoy,
    fechaLarga,
    masVendidos,
    pagosDeLaSemana,
    paraReponer,
    productosSinCosto,
    type FilaPago,
  } from '../lib/hoyVista'
  import { periodoAnterior, variacionConDecimal } from '../lib/informeVentasVista'
  import { crearClienteInformes, type InformeVentas } from '../lib/informesApi'
  import { restarDias } from '../lib/periodo'
  import { crearClienteRentabilidad } from '../lib/rentabilidadApi'
  import { crearClienteReposicion } from '../lib/reposicionApi'
  import { crearClienteSalud, type Aviso as AvisoSalud } from '../lib/saludApi'
  import { partirAviso } from '../lib/saludVista'
  import { crearClienteProductos, type Producto } from '../lib/productosApi'
  import { avisoVence } from '../lib/vencimiento'
  import { resumenVencen } from '../lib/hoyVencen'
  import { resumenTerminan } from '../lib/hoyTerminan'
  import type { Oferta, SalidaOferta } from '../lib/ofertasApi'
  import { clienteOfertas } from '../stores/ofertasAlertas.svelte'
  import { precargarOferta } from '../stores/ofertaPrecargada'
  import { irA } from '../stores/ruta.svelte'
  import Estado from '../components/base/Estado.svelte'
  import ErrorCarga from '../components/base/ErrorCarga.svelte'
  import EstadoVacio from '../components/base/EstadoVacio.svelte'
  import { cuitConGuiones } from '../lib/conciliacionVista'
  import { crearClienteTope } from '../lib/topeApi'
  import VentanaConPin from '../components/cobros/VentanaConPin.svelte'
  import { cobrosRecibidos } from '../stores/cobrosRecibidos.svelte'
  import { clienteAgenda, pagosAvisos } from '../stores/pagosAvisos.svelte'
  import { operador } from '../stores/operador.svelte'
  import { stockGlobal } from '../stores/stockGlobal.svelte'
  import { api } from '../stores/sesion.svelte'
  import { turno } from '../stores/turno.svelte'
  import { horaAR } from '../lib/fechaAR'

  const hoy = hoyLocal()
  const informes = crearClienteInformes(api)
  const clienteCarteles = crearClienteCarteles(api, globalThis.fetch.bind(globalThis))
  const unDia = { desde: hoy, hasta: hoy }
  const previo = periodoAnterior(unDia)

  /** Cada bloque que puede fallar y volver a pedirse solo. */
  type Bloque = 'dia' | 'comparacion' | 'ganancia' | 'avisos' | 'carteles' | 'semana' | 'reponer' | 'pagos' | 'vencen' | 'terminan' | 'salidas' | 'deudas'
  let errores = $state<Partial<Record<Bloque, string>>>({})

  let hoyInforme = $state<InformeVentas | null>(null)
  let anterior = $state<InformeVentas | null>(null)
  let sinCosto = $state<number | null>(null)
  let gananciaCentavos = $state<number | null>(null)
  let cajonCentavos = $state<number | null>(null)
  // «Efectivo en el cajón» no se pide solo: cada consulta queda auditada (EFECTIVO_ESPERADO_VISTO). Se pide al tocar
  // «Ver» y se recuerda mientras dure la pantalla.
  let pidiendoCajon = $state(false)
  let errorCajon = $state<string | null>(null)
  let pidePin = $state(false)
  let pin = $state('')
  let errorPin = $state<string | null>(null)
  let campoPin: HTMLInputElement | undefined = $state()
  let sinTurnoAlPedir = $state(false)
  const sinTurno = $derived(sinTurnoAlPedir || turno.estado.carga === 'sin_turno')
  // «Ver el turno» abre «Cómo va el turno» acá mismo, sin pasar por la caja.
  let verTurno = $state(false)
  let cierreX = $state<ReturnType<typeof ModalCierreX>>()
  // El Enter de una lectura no llega: el lector lo corta antes (RN-15). Sobre un botón, Enter es su clic.
  function alTeclearTurno(ev: KeyboardEvent): void {
    if (!verTurno || ev.key !== 'Enter' || ev.repeat || ev.defaultPrevented || ev.target instanceof HTMLButtonElement) return
    ev.preventDefault()
    void cierreX?.confirmar()
  }
  let semana = $state<InformeVentas | null>(null)
  let avisos = $state<AvisoSalud[] | null>(null)
  let avisosPago = $state<AvisoPago[]>([])
  let carteles = $state<AvisoCartel[] | null>(null)
  let sacando = $state(false)
  let errorCartel = $state<string | null>(null)
  let reponer = $state<ReturnType<typeof paraReponer> | null>(null)
  let pagos = $state<FilaPago[] | null>(null)
  /** Vencidos o que vencen en 7 días, del que vence primero al último (RF-36, propuesta 0143). */
  let vencen = $state.raw<Producto[]>([])
  let verVencen = $state(false)
  /** «Te deben $… · N clientes»; null si nadie debe o todavía no llegó. */
  let teDeben = $state<string | null>(null)
  let verSistema = $state(false)
  /** Las activas: se avisa de las que terminan hoy o mañana (propuesta 0146). */
  let ofertas = $state.raw<Oferta[]>([])
  /** Los que salieron solos de una oferta por categoría (RN-31). */
  let salidas = $state.raw<SalidaOferta[]>([])
  let actualizado = $state('')

  const comparacion = $derived(hoyInforme && anterior ? variacionConDecimal(hoyInforme.ventasCentavos, anterior.ventasCentavos) : null)
  const digital = $derived(hoyInforme ? cobradoSinEfectivo(hoyInforme) : null)
  const sinDomingos = $derived(semana ? cierraLosDomingos(semana.dias, restarDias(hoy, 13), hoy) : false)
  const barras = $derived(semana ? comoVieneLaSemana(semana.dias, hoy, sinDomingos) : [])
  const vendidos = $derived(hoyInforme ? masVendidos(hoyInforme, 8) : [])
  const mayorVendido = $derived(vendidos[0]?.montoCentavos ?? 0)
  const cobrosPorRevisar = $derived(contarCobrosPendientes(cobrosRecibidos.estado.cobros, cobrosRecibidos.estado.cuentas))
  // «$12.500 y $4.300, sin venta.»: los montos de los que hay que revisar.
  const montosPorRevisar = $derived.by(() => {
    const montos = cobrosRecibidos.estado.cobros
      .filter((c) => contarCobrosPendientes([c], cobrosRecibidos.estado.cuentas) === 1)
      .map((c) => formatearPantalla(c.montoCentavos))
    if (montos.length === 0 || montos.length > 3) return 'Sin venta.'
    const ultimo = montos.pop()
    return `${montos.length > 0 ? `${montos.join(', ')} y ` : ''}${ultimo}, sin venta.`
  })

  interface Renglon {
    clave: string
    titulo: string
    detalle: string
    accion: { rotulo: string; href: string } | null
    testid: string
    /** El CUIT que se puede marcar con «No facturé nada afuera». */
    cuitSinAfuera?: string | null
    /** «Ya lo saqué»: de qué ofertas es el cartel (RF-16). */
    cartel?: { boton: string; ofertaIds: number[] }
    /** Un botón que hace algo en esta pantalla. */
    boton?: { rotulo: string; testid: string; onclick: () => void }
    /** Otro color que el del panel. */
    tono?: 'atencion'
    /** Sin triángulo: no es un problema. */
    sinIcono?: boolean
    /** El título puede partir en dos renglones: el ícono va con el primero. */
    iconoArriba?: boolean
  }

  // El orden de la lámina; lo que no está dibujado va al final.
  const ORDEN = ['FACTURA_RECHAZADA', 'cobros', 'PAGO_PROVEEDOR_VENCIDO', 'salidas', 'TOPE_ANUAL_ALTO', 'vencen', 'terminan', 'reponer', 'DEUDA_VENCIDA', 'BACKUP_NO_SUBIDO']
  const orden = (r: Renglon): number => {
    const i = ORDEN.findIndex((c) => r.clave.startsWith(c))
    return i < 0 ? ORDEN.length : i
  }

  // Lo de la puesta en marcha va junto en un renglón (propuesta 0160).
  const enMarcha = $derived((avisos ?? []).filter(esPuestaEnMarcha).length)
  const partidos = $derived((avisos ?? []).filter((a) => !esPuestaEnMarcha(a)).map(partirAvisoHoy))
  const resolver = $derived.by((): Renglon[] => {
    const lista: Renglon[] = partidos
      .filter((p) => p.grupo === 'resolver')
      .map((p, i) => ({ clave: `${p.aviso.codigo}-${i}`, titulo: p.titulo, detalle: p.detalle, accion: accionDeAviso(p.aviso.codigo, p.aviso.datos), testid: 'hoy-aviso', tono: tonoRenglonHoy(p.aviso.codigo) }))
    avisosPago
      .filter((a) => a.codigo === 'PAGO_PROVEEDOR_VENCIDO')
      .forEach((a, i) => {
        const p = partirAviso({ ...a, datos: {} })
        // La lámina no aclara dónde está: el botón ya lo dice.
        p.detalle = p.detalle.replace(' Está en la agenda de pagos.', '')
        lista.push({ clave: `${a.codigo}-agenda-${i}`, titulo: p.titulo, detalle: p.detalle, accion: accionDeAviso(a.codigo), testid: 'hoy-aviso' })
      })
    if (cobrosPorRevisar > 0) {
      lista.push({
        clave: 'cobros',
        titulo: `${cobrosPorRevisar} ${cobrosPorRevisar === 1 ? 'cobro de Mercado Pago' : 'cobros de Mercado Pago'} para revisar.`,
        detalle: montosPorRevisar,
        accion: { rotulo: 'Ir a Cobros', href: hrefGestion('cobros-recibidos') },
        testid: 'hoy-aviso',
      })
    }
    // Los carteles van al final: después de la plata y las facturas (propuesta 0134).
    lista.push(...avisosDeCartel(carteles ?? [], hoy).map(({ clave, titulo, detalle, boton, ofertaIds }) => ({ clave, titulo, detalle, accion: null, testid: 'hoy-aviso-cartel', cartel: { boton, ofertaIds } })))
    return lista.sort((a, b) => orden(a) - orden(b))
  })
  const enCuenta = $derived.by((): Renglon[] => {
    const lista: Renglon[] = partidos
      .filter((p) => p.grupo === 'tener-en-cuenta')
      .map((p, i) => ({ clave: `${p.aviso.codigo}-${i}`, titulo: p.titulo, detalle: p.detalle, accion: accionDeAviso(p.aviso.codigo, p.aviso.datos), testid: 'hoy-aviso-info', cuitSinAfuera: cuitSinAfuera(p.aviso) }))
    for (const s of avisosDeSalidas(salidas)) {
      lista.push({ clave: s.clave, titulo: s.titulo, detalle: s.detalle, accion: { rotulo: s.boton, href: hrefGestion('ofertas', s.ofertaId) }, testid: 'hoy-aviso-salidas', iconoArriba: true })
    }
    if (reponer && reponer.total > 0) {
      lista.push({
        clave: 'reponer',
        titulo: `${reponer.total} ${reponer.total === 1 ? 'producto para reponer.' : 'productos para reponer.'}`,
        detalle: reponer.principal ? `${reponer.principal.cantidad} ${reponer.principal.cantidad === 1 ? 'es' : 'son'} de ${reponer.principal.nombre}.` : '',
        accion: { rotulo: 'Ir a Reposición', href: hrefGestion('compras', 'reposicion') },
        testid: 'hoy-aviso-reponer',
      })
    }
    const t = resumenTerminan(ofertas, new Date())
    if (t !== null) {
      lista.push({
        clave: 'terminan',
        titulo: t.titulo,
        detalle: t.detalle,
        accion: t.unica !== null ? { rotulo: 'Ver la oferta', href: hrefGestion('ofertas', t.unica) } : { rotulo: 'Ver ofertas', href: hrefGestion('ofertas') },
        testid: 'hoy-aviso-terminan',
      })
    }
    const v = resumenVencen(vencen, hoy)
    if (v !== null) {
      lista.push({
        clave: 'vencen',
        titulo: v.titulo,
        detalle: v.detalle,
        accion: null,
        testid: 'hoy-aviso-vencen',
        boton: v.unico !== null ? { rotulo: 'Armar oferta', testid: 'hoy-armar-oferta', onclick: () => armarOferta(v.unico!) } : { rotulo: v.conOferta ? 'Armar oferta' : 'Ver cuáles', testid: 'hoy-ver-vencen', onclick: () => (verVencen = true) },
      })
    }
    if (enMarcha > 0) {
      lista.push({
        clave: 'puesta',
        titulo: textoPuestaEnMarcha(enMarcha),
        detalle: '',
        accion: null,
        testid: 'hoy-aviso-puesta',
        sinIcono: true,
        boton: { rotulo: 'Ver', testid: 'hoy-ver-puesta', onclick: () => (verSistema = true) },
      })
    }
    return lista.sort((a, b) => orden(a) - orden(b))
  })

  function armarOferta(p: Producto): void {
    if (p.venceEl === null) return
    precargarOferta({ productoId: p.id, hasta: p.venceEl })
    irA(hrefGestion('ofertas', 'nueva'))
  }

  // Cada bloque lleva su número: la respuesta de un pedido viejo (antes de reconectar o de «Actualizar») se descarta.
  const tandas: Partial<Record<Bloque, number>> = {}
  let enVuelo = $state(0)
  let viva = true

  function pedir<T>(bloque: Bloque, promesa: () => Promise<T>, alOk: (r: T) => void, alError?: (e: unknown) => void): void {
    const mia = (tandas[bloque] = (tandas[bloque] ?? 0) + 1)
    delete errores[bloque]
    enVuelo++
    const vigente = (): boolean => viva && tandas[bloque] === mia
    promesa().then(
      (r) => {
        enVuelo--
        if (vigente()) alOk(r)
      },
      (e) => {
        enVuelo--
        if (!vigente()) return
        if (alError) alError(e)
        else errores[bloque] = mensajeError(e)
      },
    )
  }

  const PEDIDOS: Record<Bloque, () => void> = {
    dia: () => pedir('dia', () => informes.ventas(unDia), (r) => (hoyInforme = r)),
    comparacion: () => pedir('comparacion', () => informes.ventas(previo), (r) => (anterior = r)),
    ganancia: () =>
      pedir(
        'ganancia',
        () => crearClienteRentabilidad(api).rentabilidad(unDia),
        (r) => {
          gananciaCentavos = r.totales.netaCentavos
          sinCosto = productosSinCosto(r.productos)
        },
      ),
    avisos: () => {
      pedir('avisos', () => crearClienteSalud(api).avisos(), (r) => (avisos = r))
      void pagosAvisos.cargar().then(() => (avisosPago = [...pagosAvisos.avisos]), () => {})
    },
    carteles: () => pedir('carteles', () => clienteCarteles.colgados(), (r) => (carteles = r)),
    semana: () => pedir('semana', () => informes.ventas({ desde: restarDias(hoy, 13), hasta: hoy }), (r) => (semana = r)),
    reponer: () => pedir('reponer', () => crearClienteReposicion(api).reposicion({ dias: 7 }), (r) => (reponer = paraReponer(r))),
    vencen: () =>
      pedir('vencen', () => crearClienteProductos(api).listar({ revisar: 'por_vencer' }), (r) => (vencen = r.filter((p) => p.activo && p.venceEl !== null).sort((a, b) => a.venceEl!.localeCompare(b.venceEl!)))),
    terminan: () => pedir('terminan', () => clienteOfertas.listar('ACTIVA'), (r) => (ofertas = r)),
    salidas: () => pedir('salidas', () => clienteOfertas.salidas(), (r) => (salidas = r)),
    deudas: () => pedir('deudas', () => crearClienteClientesApi(api).listar({}), (r) => (teDeben = textoTeDeben(r))),
    pagos: () => pedir('pagos', () => clienteAgenda.pagos({ estado: 'PENDIENTE' }), (r) => (pagos = pagosDeLaSemana(r))),
  }

  /** «Ya lo saqué»: sin PIN; la respuesta trae los avisos que quedan. */
  function sacarCartel(ofertaIds: number[], boton: HTMLElement): void {
    if (sacando) return
    const lugar = document.activeElement === boton ? botonesDeCartel().indexOf(boton) : -1
    sacando = true
    errorCartel = null
    pedir(
      'carteles',
      () => clienteCarteles.sacados(ofertaIds).finally(() => (sacando = false)),
      (r) => {
        carteles = r
        void focoTrasSacar(lugar)
      },
      (e) => {
        errorCartel = mensajeError(e)
        void focoTrasSacar(lugar)
      },
    )
  }

  const botonesDeCartel = (): HTMLElement[] => [...document.querySelectorAll<HTMLElement>('[data-testid="hoy-cartel-sacado"]')]

  /** El botón se apaga al guardar y pierde el foco: vuelve a ese lugar de la lista (el mismo si falló, el que sigue si se fue) o a «Actualizar». */
  async function focoTrasSacar(lugar: number): Promise<void> {
    await tick()
    if (lugar < 0 || document.activeElement !== document.body) return
    const quedan = botonesDeCartel()
    await devolverFoco(quedan[Math.min(lugar, quedan.length - 1)] ?? document.querySelector<HTMLElement>('[data-testid="hoy-actualizar"]'))
  }

  let nadaAfuera = $state<string | null>(null)
  let errorNadaAfuera = $state<string | null>(null)

  function abrirNadaAfuera(cuit: string): void {
    errorNadaAfuera = null
    nadaAfuera = cuit
  }

  function terminarNadaAfuera(r: { hecho: boolean; error?: unknown }): void {
    nadaAfuera = null
    if (r.hecho) PEDIDOS.avisos()
    else if (r.error) errorNadaAfuera = mensajeError(r.error)
  }

  function verCajon(): void {
    errorCajon = null
    if (operador.duenoVerificado) {
      void pedirCajon('')
      return
    }
    pin = ''
    errorPin = null
    pidePin = true
  }

  async function pedirCajon(conPin: string): Promise<void> {
    if (pidiendoCajon) return
    pidiendoCajon = true
    errorPin = null
    try {
      cajonCentavos = await crearClienteCaja(api).efectivoEnCajon(conPin)
      pidePin = false
    } catch (e) {
      pin = ''
      // Sin turno abierto no es una falla.
      if (e instanceof ErrorApi && e.estado === 409) {
        sinTurnoAlPedir = true
        pidePin = false
      } else if (pidePin) {
        errorPin = mensajeError(e)
        campoPin?.focus()
      } else errorCajon = mensajeError(e)
    } finally {
      pidiendoCajon = false
    }
  }

  function confirmarPin(): void {
    if (pin.length < 4) {
      errorPin = 'Ingresá el PIN del Dueño.'
      campoPin?.focus()
    } else void pedirCajon(pin)
  }


  function cargar(): void {
    actualizado = horaAR(new Date())
    for (const p of Object.values(PEDIDOS)) p()
    sinTurnoAlPedir = false
    errorCajon = null
    errorCartel = null
    void turno.cargar()
    void cobrosRecibidos.cargar()
    void stockGlobal.cargar()
  }

  // El lector se ignora con sonido de error (RN-15): la ráfaga no queda en el campo del PIN y su Enter no lo envía
  // (auditoría 2026-12-26, F-011: cada lectura contaba como un PIN malo).
  const audio = crearAudioWeb()
  let avisoLector = $state<{ texto: string; marca: number } | null>(null)
  let marcaAviso = 0

  onMount(() => {
    viva = true
    cargar()
    if (teclado.estado.config === null) void teclado.cargar()
    const quitarLector = instalarLector<null>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      contexto: () => null,
      alLeer: () => {
        audio.error()
        avisoLector = { texto: 'En esta pantalla no se puede escanear.', marca: ++marcaAviso }
      },
    })
    return () => {
      viva = false
      quitarLector()
    }
  })

  // Al volver la conexión se lee todo de nuevo (como Cobros recibidos).
  let conexionPrevia = conexion.estado
  $effect(() => {
    const e = conexion.estado
    if (e === 'conectado' && conexionPrevia !== 'conectado') cargar()
    conexionPrevia = e
  })
</script>

{#snippet falla(que: string, testid: string, bloques: readonly Bloque[])}
  <ErrorCarga mensaje="No se pudo cargar {que}." texto="El resto de la pantalla anda igual." {testid} onReintentar={() => bloques.forEach((b) => PEDIDOS[b]())} />
{/snippet}

{#snippet chico(texto: string, testid: string, bloque: Bloque)}
  <ErrorCarga mensaje={texto} {testid} onReintentar={() => PEDIDOS[bloque]()} />
{/snippet}

{#snippet renglones(lista: Renglon[], tono: 'error' | 'atencion')}
  {#each lista as a (a.clave)}
    <div class="flex shrink-0 items-center gap-2.5 border-b border-linea-renglon py-1.5" data-testid={a.testid}>
      <div class="flex min-w-0 flex-1 flex-col">
        <span class="flex {a.iconoArriba ? 'items-start' : 'items-center'} gap-1.25 text-control font-semibold {a.sinIcono ? 'text-tinta' : (a.tono ?? tono) === 'error' ? 'text-error' : 'text-atencion'}">
          {#if !a.sinIcono}<Icono nombre="atencion" tamano={14} class="shrink-0 {a.iconoArriba ? 'mt-0.75' : ''}" />{/if}<b class="font-semibold">{a.titulo}</b>
        </span>
        {#if a.detalle}<span class="pl-4.75 text-control text-tinta-suave">{a.detalle}</span>{/if}
      </div>
      <div class="flex shrink-0 flex-col gap-1.5">
        {#if a.accion}<Boton tamano="encabezado" href={a.accion.href}>{a.accion.rotulo}</Boton>{/if}
        {#if a.boton}<Boton tamano="encabezado" data-testid={a.boton.testid} onclick={a.boton.onclick}>{a.boton.rotulo}</Boton>{/if}
        {#if a.cuitSinAfuera}
          <Boton tamano="encabezado" data-testid="hoy-nada-afuera" onclick={() => abrirNadaAfuera(a.cuitSinAfuera!)}>No facturé nada afuera</Boton>
        {/if}
        {#if a.cartel}
          {@const { boton, ofertaIds } = a.cartel}
          <Boton tamano="encabezado" disabled={sacando} data-testid="hoy-cartel-sacado" onclick={(ev: MouseEvent) => sacarCartel(ofertaIds, ev.currentTarget as HTMLElement)}>{boton}</Boton>
        {/if}
      </div>
    </div>
  {/each}
{/snippet}

<EncabezadoPantalla titulo="Hoy" class="-mx-3 -mt-3">
  {#snippet acciones()}
    <span class="text-texto text-tinta-suave" data-testid="hoy-fecha">{fechaLarga(hoy)}{actualizado ? ` · actualizado ${actualizado}` : ''}</span>
    <Boton tamano="encabezado" disabled={enVuelo > 0} data-testid="hoy-actualizar" onclick={cargar}>{enVuelo > 0 ? 'Actualizando…' : 'Actualizar'}</Boton>
  {/snippet}
</EncabezadoPantalla>

<div class="grid shrink-0 grid-cols-2 gap-3 xl:grid-cols-4" data-testid="hoy-dia">
  <Tarjeta
    rotulo={hoyInforme ? `Vendido hoy · ${hoyInforme.tickets} ${hoyInforme.tickets === 1 ? 'venta' : 'ventas'}` : 'Vendido hoy'}
    valor={hoyInforme ? formatearPantalla(hoyInforme.ventasCentavos) : '—'}
    testid="hoy-vendido"
    testidValor="hoy-vendido-cifra"
  >
    {#snippet debajo()}
      {#if errores.dia}
        {@render chico(errores.dia, 'hoy-vendido-error', 'dia')}
      {:else if errores.comparacion}
        {@render chico('No se pudo cargar la comparación.', 'hoy-comparacion-error', 'comparacion')}
      {:else if comparacion}
        <span class="inline-flex items-center gap-1 text-detalle font-semibold {comparacion.sube ? 'text-listo' : 'text-atencion'}" data-testid="hoy-comparacion">
          <Icono nombre={comparacion.sube ? 'listo' : 'atencion'} tamano={13} />{comparacion.texto} que {previo.nombre}
        </span>
      {/if}
    {/snippet}
  </Tarjeta>
  <Tarjeta
    rotulo="Ganancia de hoy"
    valor={gananciaCentavos === null ? '—' : `${sinCosto ? '≈ ' : ''}${formatearPantalla(gananciaCentavos)}`}
    testid="hoy-ganancia"
    testidValor="hoy-ganancia-cifra"
  >
    {#if sinCosto}
      <span class="inline-flex items-center gap-1 text-detalle font-semibold text-atencion" title="{sinCosto} {sinCosto === 1 ? 'producto sin costo' : 'productos sin costo'}">
        <Icono nombre="atencion" tamano={13} />estimada
      </span>
    {/if}
    {#snippet debajo()}
      {#if errores.ganancia}{@render chico(errores.ganancia, 'hoy-ganancia-error', 'ganancia')}{/if}
    {/snippet}
  </Tarjeta>
  <Tarjeta rotulo="Cobrado sin efectivo" valor={digital ? formatearPantalla(digital.centavos) : '—'} testid="hoy-digital" testidValor="hoy-digital-cifra">
    {#if digital && digital.porcentaje !== null}
      <span class="text-detalle font-semibold text-tinta-suave" data-testid="hoy-digital-cobros">{digital.cobros === null ? '' : `${digital.cobros} ${digital.cobros === 1 ? 'cobro' : 'cobros'} · `}{digital.porcentaje} %</span>
    {/if}
  </Tarjeta>
  <Tarjeta rotulo="Efectivo en el cajón" valor={cajonCentavos !== null ? formatearPantalla(cajonCentavos) : sinTurno ? '—' : ''} testid="hoy-cajon" testidValor="hoy-cajon-cifra">
    {#if cajonCentavos === null && !sinTurno}
      <Boton tamano="chico" disabled={pidiendoCajon} data-testid="hoy-cajon-ver" onclick={verCajon}>{pidiendoCajon ? 'Buscando…' : 'Ver cuánto hay'}</Boton>
    {/if}
    {#snippet debajo()}
      {#if errorCajon}
        <span class="flex items-center gap-1.5 text-detalle font-semibold text-error" role="alert" data-testid="hoy-cajon-error">
          <Icono nombre="atencion" tamano={13} />{errorCajon}
        </span>
      {:else if sinTurno}
        <span class="text-detalle text-tinta-suave">Sin turno abierto.</span>
      {/if}
      {#if errores.deudas}
        {@render chico('No se pudo cargar lo que te deben.', 'hoy-te-deben-error', 'deudas')}
      {:else if teDeben}
        <a class="mt-1 block text-detalle font-semibold text-azul underline" href={hrefGestion('clientes', 'deudores')} title={teDeben} data-testid="hoy-te-deben">{teDeben}</a>
      {/if}
    {/snippet}
    {#snippet accion()}
      <!-- Sin turno abierto no hay nada que mostrar: lleva a la caja, a abrirlo. -->
      <Boton tamano="encabezado" data-testid="hoy-turno" href={sinTurno ? '#/' : undefined} onclick={sinTurno ? undefined : () => (verTurno = true)}>Ver el turno</Boton>
    {/snippet}
  </Tarjeta>
</div>

<svelte:window onkeydown={alTeclearTurno} />

{#if verTurno}
  <ModalCierreX bind:this={cierreX} onImpreso={() => (verTurno = false)} onCerrar={() => (verTurno = false)} />
{/if}

{#if pidePin}
  <Ventana titulo="Efectivo en el cajón" onCerrar={() => (pidePin = false)} testid="ventana-hoy-cajon">
    <PinEnVentana bind:value={pin} bind:elemento={campoPin} error={errorPin} disabled={pidiendoCajon} onEnter={confirmarPin} />
    {#snippet pie()}
      <Boton onclick={() => (pidePin = false)}>Volver</Boton>
      <Boton variante="principal" disabled={pidiendoCajon} data-testid="hoy-cajon-confirmar" onclick={confirmarPin}>Ver</Boton>
    {/snippet}
  </Ventana>
{/if}

{#if verSistema}
  <ModalAvisos
    avisos={avisos ?? []}
    onCerrar={() => (verSistema = false)}
    onNadaAfuera={(cuit) => {
      verSistema = false
      abrirNadaAfuera(cuit)
    }}
  />
{/if}

{#if verVencen}
  <Ventana titulo="Productos por vencer" onCerrar={() => (verVencen = false)} testid="ventana-vencen" tamano="max-w-150">
    <div class="flex max-h-[60vh] flex-col overflow-y-auto">
      {#each vencen as p (p.id)}
        {@const v = avisoVence(p.venceEl, hoy)}
        <div class="flex min-h-11 shrink-0 items-center gap-3 border-b border-linea-renglon text-control last:border-b-0" data-testid="vencen-fila">
          <a class="min-w-0 flex-1 truncate font-semibold text-tinta no-underline hover:underline" href={hrefGestion('productos', p.id)} title={p.nombre}>{p.nombre}</a>
          {#if v}<Estado tono={v.vencido ? 'error' : 'atencion'} texto={v.texto} />{/if}
          <span class="flex w-29 shrink-0 justify-end">
            {#if v && !v.vencido && p.tipo !== 'PRECIO_LIBRE'}<Boton tamano="renglon" data-testid="vencen-armar-oferta" aria-label="Armar oferta de {p.nombre}" onclick={() => armarOferta(p)}>Armar oferta</Boton>{/if}
          </span>
        </div>
      {/each}
    </div>
  </Ventana>
{/if}

{#if nadaAfuera}
  {@const cuit = nadaAfuera}
  <VentanaConPin
    titulo="No facturé nada afuera"
    verbo="Confirmar"
    motivo="Guardar esto pide el PIN del Dueño."
    tamano="max-w-110"
    testid="ventana-nada-afuera"
    accion={(pin) => crearClienteTope(api).marcarSinExterno(cuit, pin)}
    alTerminar={terminarNadaAfuera}
  >
    <p class="m-0 text-control">El tope anual del CUIT {cuitConGuiones(cuit)} va a contar solo lo que factures con este sistema. Si después encontrás algo, lo cargás en Facturación y tope.</p>
  </VentanaConPin>
{/if}

<div class="grid min-h-0 flex-1 grid-cols-1 gap-3 overflow-y-auto lg:grid-cols-2 xl:grid-cols-[minmax(0,1.15fr)_minmax(0,1fr)_23.75rem] xl:overflow-visible">
  <div class="flex flex-col gap-3 xl:min-h-0 xl:overflow-y-auto" data-testid="hoy-avisos">
    <Panel titulo="Hay que resolver{resolver.length > 0 ? ` · ${resolver.length}` : ''}" class="shrink-0" claseCuerpo="flex flex-col px-3 py-2">
      {#if errorCartel}<Aviso tipo="error" rol="alert" titulo={errorCartel} testid="hoy-cartel-error" />{/if}
      {#if errores.avisos || errores.carteles || errores.salidas}
        {@render falla('los avisos', 'hoy-avisos-error', (['avisos', 'carteles', 'salidas'] as const).filter((b) => errores[b]))}
      {:else if avisos !== null && carteles !== null && resolver.length === 0}
        <p class="m-0 flex items-center gap-1.5 py-1.5 font-semibold text-listo" data-testid="hoy-nada-que-resolver"><Icono nombre="listo" tamano={16} />No hay nada para resolver.</p>
      {/if}
      {@render renglones(resolver, 'error')}
    </Panel>
    {#if enCuenta.length > 0}
      <Panel titulo="Para tener en cuenta{enCuenta.length > 0 ? ` · ${enCuenta.length}` : ''}" class="shrink-0 xl:min-h-0 xl:flex-1 xl:shrink" claseCuerpo="flex flex-col overflow-y-auto px-3 py-2">
        {#if errorNadaAfuera}<Aviso tipo="error" rol="alert" titulo={errorNadaAfuera} testid="hoy-nada-afuera-error" />{/if}
        {@render renglones(enCuenta, 'atencion')}
      </Panel>
    {/if}
  </div>

  <div class="flex flex-col gap-3 xl:min-h-0">
    <Panel titulo="Cómo viene la semana" class="shrink-0" testid="hoy-semana" claseCuerpo="flex flex-col gap-2.5 p-3">
      {#if errores.semana}
        {@render falla('la semana', 'hoy-semana-error', ['semana'])}
      {:else}
        <div role="img" aria-label="Vendido en los últimos días: {barras.map((b) => `${b.rotulo} ${b.monto}`).join(', ')}" class="flex h-37.5 items-stretch gap-3.5 border-b border-linea px-1.5">
          {#each barras as b (b.fecha)}
            <div class="flex min-w-0 flex-1 flex-col items-center justify-end gap-0.75" data-testid="hoy-semana-dia">
              <div class="flex h-24 w-full items-end justify-center">
                <div class="relative w-full max-w-11.5 rounded-t-[0.1875rem] {b.paso === 0 ? 'h-0.75' : ALTOS_BARRA[b.paso]} {b.hoy ? 'bg-azul' : 'bg-[#A9BBD6]'}">
                  <span class="absolute -right-1.5 bottom-full -left-1.5 pb-0.75 text-center text-minimo leading-tight font-bold">{b.monto}</span>
                </div>
              </div>
              <span class="text-minimo text-tinta-suave">{b.rotulo}</span>
            </div>
          {/each}
        </div>
        <p class="m-0 text-detalle text-tinta-suave">Los últimos días abiertos.{sinDomingos ? ' El domingo no abrís.' : ''}</p>
      {/if}
    </Panel>
    <Panel titulo="Lo más vendido hoy" class="min-h-48 flex-1" testid="hoy-mas-vendido" claseCuerpo="flex flex-col overflow-y-auto px-3 py-2">
      {#if errores.dia}
        {@render falla('lo más vendido', 'hoy-mas-vendido-error', ['dia'])}
      {:else if hoyInforme && vendidos.length === 0}
        <EstadoVacio titulo="Todavía no hay ventas hoy." />
      {/if}
      {#each vendidos as v, i (v.nombre + i)}
        <div class="flex min-h-10 shrink-0 items-center gap-3 border-b border-linea-renglon text-texto" data-testid="hoy-vendido-fila">
          <span class="min-w-0 basis-2/5 truncate" title="{v.nombre} · {v.cantidad}">{v.nombre}</span>
          <span class="h-2.5 min-w-0 flex-1 overflow-hidden rounded-[0.1875rem] bg-fondo">
            <span class="block h-full bg-azul {ANCHOS_BARRA[pasoBarra(v.montoCentavos, mayorVendido)]}"></span>
          </span>
          <b class="min-w-22.5 shrink-0 text-right">{formatearPantalla(v.montoCentavos)}</b>
        </div>
      {/each}
    </Panel>
  </div>

  <div class="flex flex-col gap-3 lg:col-span-2 xl:col-span-1 xl:min-h-0 xl:overflow-y-auto">
    <Panel titulo="Pagos de esta semana" class="shrink-0" testid="hoy-pagos" claseCuerpo="flex flex-col items-start gap-2.5 p-3">
      {#if errores.pagos}
        {@render falla('los pagos', 'hoy-pagos-error', ['pagos'])}
      {:else if pagos !== null && pagos.length === 0}
        <EstadoVacio titulo="No hay pagos para esta semana." testid="hoy-pagos-vacio" class="self-stretch" />
      {:else if pagos !== null}
        <div class="{MARCO_TABLA} w-full">
          <table class={TABLA} aria-label="Pagos de esta semana">
            <thead class="sobre-azul">
              <tr>
                <th scope="col" class="{TH} w-33">Vence</th>
                <th scope="col" class={TH}>A quién</th>
                <!-- Con millones, la columna se ensancha para no cortar el importe. -->
                <th scope="col" class="{TH} {pagos.some((p) => p.montoCentavos >= 100_000_000) ? 'w-34' : 'w-28'} text-right">Importe</th>
              </tr>
            </thead>
            <tbody>
              {#each pagos as p (p.id)}
                <tr class={TR} data-testid="hoy-pago-fila">
                  <td class={TD}>
                    {#if p.estado === 'normal'}{p.cuando}{:else}
                      <span class="inline-flex items-center gap-1 text-control font-semibold {p.estado === 'vencido' ? 'text-error' : 'text-atencion'}"><Icono nombre="atencion" tamano={13} />{p.cuando}</span>
                    {/if}
                  </td>
                  <td class={TD} title={p.proveedor}>{p.proveedor}</td>
                  <td class="{TD} text-right font-bold">{formatearPantalla(p.montoCentavos)}</td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      {/if}
      <Boton tamano="encabezado" href={hrefGestion('compras', 'reposicion', 'agenda')}>Ver la agenda</Boton>
    </Panel>
    <!-- Con el control de stock apagado no hay cuánto queda: el panel no va (propuesta 0160, punto 5). -->
    {#if stockGlobal.activo}
    <Panel titulo="Para reponer" class="shrink-0" testid="hoy-reponer" claseCuerpo="flex flex-col items-start gap-2.5 p-3">
      {#if errores.reponer}
        {@render falla('lo que hay que reponer', 'hoy-reponer-error', ['reponer'])}
      {:else if reponer !== null && reponer.filas.length === 0}
        <EstadoVacio titulo="No hay nada para reponer." testid="hoy-reponer-vacio" class="self-stretch" />
      {:else if reponer !== null}
        <div class="{MARCO_TABLA} w-full">
          <table class={TABLA} aria-label="Para reponer">
            <thead class="sobre-azul">
              <tr>
                <th scope="col" class={TH}>Producto</th>
                <th scope="col" class="{TH} w-28 text-right">Quedan</th>
              </tr>
            </thead>
            <tbody>
              {#each reponer.filas as f (f.productoId)}
                <tr class={TR} data-testid="hoy-reponer-fila">
                  <td class={TD} title="{f.nombre} · {f.proveedor}">{f.nombre}</td>
                  <td class="{TD} text-right">
                    {#if f.bajo}
                      <span class="inline-flex items-center gap-1 text-control font-semibold text-error"><Icono nombre="atencion" tamano={13} />{f.cantidad}</span>
                    {:else}{f.cantidad}{/if}
                  </td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      {/if}
      <Boton tamano="encabezado" href={hrefGestion('compras', 'reposicion')}>
        {reponer && reponer.total > 1 ? `Ver los ${reponer.total} para reponer` : 'Ir a Reposición'}
      </Boton>
    </Panel>
    {/if}
  </div>
</div>

{#if avisoLector}
  {#key avisoLector.marca}
    <AvisoLector texto={avisoLector.texto} marca={avisoLector.marca} onCerrar={() => (avisoLector = null)} />
  {/key}
{/if}
