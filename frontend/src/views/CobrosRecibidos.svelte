<script lang="ts">
  // Pantalla completa de cobros recibidos sin venta (#/cobros-recibidos; I-Cobros-recibidos, I-Sin-conexion-MP,
  // I-Facturar-o-no-es-venta, I-Nota-de-credito-y-pausa; RF-80, RF-81, RN-23, RN-15, RNF-03, RNF-04). El lector se
  // ignora con sonido de error. El detalle es el tipo de cobro y la operación, nunca el nombre de quien paga
  // (RNF-03, CP-51). «Pausar» es el mismo PUT por cuenta que Configuración (ADR 0047: pausar no factura nada).
  import { onMount, tick } from 'svelte'
  import { ruta } from '../stores/ruta.svelte'
  import AvisoLector from '../components/AvisoLector.svelte'
  import Aviso from '../components/base/Aviso.svelte'
  import Boton from '../components/base/Boton.svelte'
  import Buscador from '../components/base/Buscador.svelte'
  import EncabezadoPantalla from '../components/base/EncabezadoPantalla.svelte'
  import Estado from '../components/base/Estado.svelte'
  import EstadoVacio from '../components/base/EstadoVacio.svelte'
  import ErrorCarga from '../components/base/ErrorCarga.svelte'
  import FilaBotones from '../components/base/FilaBotones.svelte'
  import ListaElegir from '../components/base/ListaElegir.svelte'
  import Panel from '../components/base/Panel.svelte'
  import Ventana from '../components/base/Ventana.svelte'
  import FacturarCobro from '../components/cobros/FacturarCobro.svelte'
  import NoEsVentaConPin from '../components/cobros/NoEsVentaConPin.svelte'
  import ResumenCobro from '../components/cobros/ResumenCobro.svelte'
  import TablaCobros from '../components/cobros/TablaCobros.svelte'
  import VentanaConPin from '../components/cobros/VentanaConPin.svelte'
  import PestanasCobros from '../components/marco/PestanasCobros.svelte'
  import { ErrorApi, MENSAJE_GENERICO } from '../lib/api'
  import {
    accionesCobro,
    crearClienteCobrosFacturacion,
    importeAFacturar,
    pideElPin,
    leerTopeConsumidorFinal,
  } from '../lib/cobrosFacturacion'
  import { crearAudioWeb } from '../lib/audio'
  import { cuitConGuiones } from '../lib/conciliacionVista'
  import { esErrorDePin } from '../lib/ventanaPin'
  import {
    cobroComoFactura,
    type CobroRecibido,
    hayCuentaSinConexion,
    ultimaConsultaVisible,
  } from '../lib/cobrosRecibidos'
  import {
    accionFacturacionGlobal,
    avisoSinRubro,
    avisoNcCobro,
    categoriaCobro,
    cobroPedido,
    cuandoCobro,
    cuandoEnFrase,
    deLaCuenta,
    diaBA,
    filtrarCobrosVista,
    detalleCobro,
    numeroFactura,
    sumarMontos,
    opcionesFiltroEstado,
    textoCambioParcial,
    type AccionFacturacionGlobal,
    type FiltroEstadoVista,
    type PeriodoVista,
  } from '../lib/cobrosRecibidosVista'
  import { crearClienteCuentas, type CuentaCobro } from '../lib/cuentasApi'
  import { formatearPantalla } from '../lib/dinero'
  import { devolverFoco } from '../lib/foco'
  import { cobrosAlCierre } from '../stores/cobrosAlCierre'
  import { cobrosRecibidos } from '../stores/cobrosRecibidos.svelte'
  import { facturacionPendiente } from '../stores/facturacionPendiente.svelte'
  import { avisos, conexion } from '../stores/conexion.svelte'
  import { operador } from '../stores/operador.svelte'
  import { api } from '../stores/sesion.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'
  import { horaDeInstante } from '../lib/fechaAR'

  const AVISO_LECTOR = 'En esta pantalla no se puede escanear.'

  const audio = crearAudioWeb()

  const facturacion = crearClienteCobrosFacturacion(api)
  let ncPara = $state<number | null>(null)
  let motivoNc = $state('')
  let facturarPara = $state<CobroRecibido | null>(null)
  let noEsVentaPara = $state<CobroRecibido | null>(null)
  let pinNoEsVenta = $state<{ cobro: CobroRecibido; motivo: string } | null>(null)
  let pausa = $state<AccionFacturacionGlobal | null>(null)
  let topeCentavos = $state<number | null>(null)
  let leyoTope = $state(false)
  onMount(() => {
    void leerTopeConsumidorFinal(api).then((t) => {
      topeCentavos = t
      leyoTope = true
    })
  })
  // Un solo aviso de acción vigente (éxito o error): se reemplaza con la acción siguiente y se limpia al cambiar de filtro.
  let aviso = $state<{ tono: 'exito' | 'error'; texto: string } | null>(null)
  // `corriendo`: una acción directa en vuelo. `ocupado` suma las ventanitas de PIN abiertas (modo directo: no se ve nada).
  let corriendo = $state(false)
  const ocupado = $derived(corriendo || facturarPara !== null || pinNoEsVenta !== null || ncPara !== null || pausa !== null)
  // Facturar deja la factura «en trámite» hasta que llega el CAE: no hay evento, se vuelve a preguntar un rato.
  let tandaTramite = $state(0)
  const TRAMITE_CADA_MS = 3_000
  const TRAMITE_TOPE_MS = 30_000

  function avisarHecho(texto: string): void {
    aviso = { tono: 'exito', texto }
  }
  function avisarError(texto: string): void {
    audio.error()
    aviso = { tono: 'error', texto }
  }
  function refrescarTodo(): void {
    tandaTramite++
    void cobrosRecibidos.cargar()
    void facturacionPendiente.cargar()
  }

  function rubroDeCuenta(id: number): number | null {
    return cobrosRecibidos.estado.cuentas.find((x) => x.cuentaCobroId === id)?.rubroId ?? null
  }

  async function ejecutar(accion: () => Promise<void>, hecho: string): Promise<void> {
    if (ocupado) return
    corriendo = true
    aviso = null
    try {
      await accion()
      avisarHecho(hecho)
      tandaTramite++
      await Promise.all([cobrosRecibidos.cargar(), facturacionPendiente.cargar()])
    } catch (e) {
      avisarError(e instanceof ErrorApi ? e.message : MENSAJE_GENERICO)
    } finally {
      corriendo = false
    }
  }

  // Primero sin PIN: solo lo pide el backend si el cobro hace esperar a un pago (ADR 0084).
  async function noEsVenta(c: CobroRecibido): Promise<void> {
    if (ocupado) return
    corriendo = true
    aviso = null
    try {
      await facturacion.noEsVenta(c.id)
      noEsVentaHecho()
    } catch (e) {
      const motivo = pideElPin(e)
      if (motivo === null) avisarError(e instanceof ErrorApi ? e.message : MENSAJE_GENERICO)
      else {
        await operador.alPinRequerido()
        pinNoEsVenta = { cobro: c, motivo }
      }
    } finally {
      corriendo = false
    }
  }

  function noEsVentaHecho(): void {
    avisarHecho('Marcado como «No es venta».')
    tandaTramite++
    void Promise.all([cobrosRecibidos.cargar(), facturacionPendiente.cargar()])
  }

  // «Facturar» pide el PIN del Dueño: el Cajero no lo ve (ADR 0111).
  const sinFacturar = $derived(operador.estado.rol === 'CAJERO')

  let origenFacturar: HTMLElement | null = null
  function pedirFacturar(c: CobroRecibido, origen: HTMLElement): void {
    aviso = null
    origenFacturar = origen
    facturarPara = c
  }

  async function facturar(id: number, pin: string, confirmar: boolean): Promise<void> {
    await facturacion.facturar(id, pin, confirmar)
    cobrosRecibidos.seguirFactura(id)
  }

  let filtroCuentaTexto = $state('')
  let filtroEstado = $state<FiltroEstadoVista>('todos')
  let periodo = $state<PeriodoVista>('recientes')
  let busqueda = $state('')
  // `#/cobros-recibidos/<id>` (HU-12): todos los estados y todas las cuentas, y la fila del cobro resaltada.
  // Solo marca y desplaza; no ejecuta ninguna acción. Si no está entre los cargados se pide la lista más larga
  // que admite el backend (no hay pedido por id) y, si tampoco aparece, se avisa.
  const pedido = $derived(cobroPedido(ruta.partes))
  $effect(() => {
    if (pedido === null) return
    filtroEstado = 'todos'
    filtroCuentaTexto = ''
    periodo = 'todo'
    busqueda = ''
  })
  $effect(() => {
    if (pedido === null || !cobrosRecibidos.estado.cobros.some((c) => c.id === pedido)) return
    void filas
    void tick().then(() => document.querySelector('[data-elegida="true"]')?.scrollIntoView({ block: 'center' }))
  })
  const hayPedidoCargado = $derived(pedido !== null && cobrosRecibidos.estado.cobros.some((c) => c.id === pedido))
  $effect(() => {
    if (pedido === null || hayPedidoCargado) return
    const e = cobrosRecibidos.estado
    if (!e.cargado || e.cargando || e.ampliado) return
    void cobrosRecibidos.ampliar()
  })
  const pedidoAusente = $derived(
    pedido !== null &&
      !hayPedidoCargado &&
      cobrosRecibidos.estado.cargado &&
      !cobrosRecibidos.estado.cargando &&
      cobrosRecibidos.estado.ampliado,
  )
  // Mientras haya una factura en trámite se vuelve a leer la lista cada 3 s, hasta 30 s por tanda.
  const hayTramite = $derived(cobrosRecibidos.estado.cobros.some((c) => c.comprobante?.estado === 'PendienteCAE'))
  let huboTramite = false
  $effect(() => {
    void tandaTramite
    if (!hayTramite) {
      if (huboTramite) void facturacionPendiente.cargar()
      huboTramite = false
      return
    }
    huboTramite = true
    const desde = Date.now()
    const t = setInterval(() => {
      if (Date.now() - desde >= TRAMITE_TOPE_MS) {
        clearInterval(t)
        return
      }
      if (!cobrosRecibidos.estado.cargando) void cobrosRecibidos.cargar()
    }, TRAMITE_CADA_MS)
    return () => clearInterval(t)
  })

  // «Actualizado hace…» se refresca solo cada 5 s.
  let ahora = $state(new Date())
  $effect(() => {
    void cobrosRecibidos.estado.cobros
    ahora = new Date()
    const t = setInterval(() => (ahora = new Date()), 5_000)
    return () => clearInterval(t)
  })
  let avisoLector = $state<{ texto: string; marca: number } | null>(null)
  let marcaAviso = 0

  const cuentasMonitoreadas = $derived(cobrosRecibidos.estado.cuentas.filter((c) => c.verCobros))
  const cuentasMonitoreadasIds = $derived(cuentasMonitoreadas.map((c) => c.cuentaCobroId))
  const filtroCuentaId = $derived.by(() => {
    if (filtroCuentaTexto === '') return null
    const id = Number(filtroCuentaTexto)
    return cuentasMonitoreadas.some((c) => c.cuentaCobroId === id) ? id : null
  })

  const vista = $derived({ cuentas: cuentasMonitoreadasIds, cuenta: filtroCuentaId })
  const filas = $derived(filtrarCobrosVista(cobrosRecibidos.estado.cobros, { ...vista, estado: filtroEstado, busqueda, periodo, ahora }))
  const propios = $derived(cobrosRecibidos.estado.cobros.filter((c) => deLaCuenta(c, vista)))
  const deHoy = $derived(propios.filter((c) => diaBA(c.fechaPago) === diaBA(ahora.toISOString())))
  const paraRevisar = $derived(propios.filter((c) => categoriaCobro(c) === 'revisar'))
  const elegida = $derived(pedido ?? filas.find((c) => categoriaCobro(c) === 'revisar')?.id ?? null)
  const accionesDe = (c: CobroRecibido) => {
    const a = accionesCobro(cobroComoFactura(c), { rubroId: rubroDeCuenta(c.cuentaCobroId) }, topeCentavos)
    return sinFacturar ? { ...a, facturar: false, aviso: null, freno: null } : a
  }
  // Lo que frena a una cuenta entera se dice una sola vez, arriba, y no en cada renglón.
  const frenados = $derived(filas.map((c) => ({ id: c.cuentaCobroId, nombre: c.cuentaNombre, freno: accionesDe(c).freno })))
  const sinRubro = $derived(avisoSinRubro(frenados.filter((f) => f.freno === 'sin_rubro')))
  const sinTope = $derived(frenados.some((f) => f.freno === 'sin_tope'))

  // «Pausar / Reanudar la facturación · PIN» (8.3): un PIN, el mismo PUT por cuenta que Configuración.
  const cuentasApi = crearClienteCuentas(api)
  let cuentasCobro = $state<CuentaCobro[]>([])
  const accionGlobal = $derived(
    accionFacturacionGlobal(
      cuentasCobro.map((c) => ({
        id: c.id,
        activo: c.activo,
        verCobros: c.verCobros,
        rubroId: c.rubroId ?? null,
        facturarAutomatico: c.facturarAutomatico ?? false,
        facturarDesde: c.facturarDesde ?? null,
        pausada: c.pausada ?? false,
        nombre: c.nombre,
      })),
    ),
  )

  async function leerCuentas(): Promise<void> {
    try {
      cuentasCobro = await cuentasApi.listar()
    } catch {
      // Sin la lista no se ofrece pausar; el resto de la pantalla sigue.
    }
  }

  /** Falló una cuenta después de cambiar otras: el aviso dice cuántas quedaron y cuáles no (revisión F4). */
  class CambioParcial extends Error {}

  async function cambiarFacturacion(a: AccionFacturacionGlobal, pin: string): Promise<void> {
    const hechas: string[] = []
    for (const [i, c] of a.cuentas.entries()) {
      try {
        await facturacion.configurarFacturacion(c.id, { activo: a.accion === 'reanudar', rubroId: c.rubroId, pin })
      } catch (e) {
        // Error de PIN o ninguna cambiada: lo maneja la ventanita o la pantalla como siempre.
        if (hechas.length === 0 || (e instanceof ErrorApi && esErrorDePin(e.codigo))) throw e
        const faltan = a.cuentas.slice(i).map((x) => x.nombre ?? `Cuenta ${x.id}`)
        throw new CambioParcial(textoCambioParcial(a.accion, hechas, faltan, e instanceof ErrorApi ? e.message : MENSAJE_GENERICO))
      }
      hechas.push(c.nombre ?? `Cuenta ${c.id}`)
    }
  }

  // Los que saldrían facturados si se cierra ahora (ADR 0114): se vuelve a preguntar cuando cambian la lista o las cuentas.
  let alCierre = $state<number[]>([])
  $effect(() => cobrosAlCierre.seguir((ids) => (alCierre = ids)))
  $effect(() => {
    void cobrosRecibidos.estado.cobros
    void cuentasCobro
    cobrosAlCierre.pedir()
  })

  const sinConexion = $derived(hayCuentaSinConexion(cuentasMonitoreadas, filtroCuentaId))
  const tokenRechazado = $derived(
    cuentasMonitoreadas.some(
      (c) => (filtroCuentaId === null || c.cuentaCobroId === filtroCuentaId) && c.estadoConsulta === 'TOKEN_RECHAZADO',
    ),
  )
  const ultima = $derived(ultimaConsultaVisible(cuentasMonitoreadas, filtroCuentaId))
  const haceCuanto = $derived.by(() => {
    if (ultima === null) return ''
    const s = Math.max(0, Math.floor((ahora.getTime() - Date.parse(ultima)) / 1000))
    if (Number.isNaN(s)) return ''
    if (s < 60) return `Actualizado hace ${s} ${s === 1 ? 'segundo' : 'segundos'}`
    const m = Math.floor(s / 60)
    if (m < 60) return `Actualizado hace ${m} ${m === 1 ? 'minuto' : 'minutos'}`
    return `Actualizado ${cuandoCobro(ultima, ahora)}`
  })

  /** Todavía no hubo una lectura buena: un «$0» o un «Apagada» sería un dato que no se sabe. */
  const sinDatos = $derived(!cobrosRecibidos.estado.cargado)

  // Tarjeta «Facturación automática»: las cuentas que se consultan y tienen rubro.
  const estadoAutomatico = $derived(accionGlobal === null ? 'Apagada' : accionGlobal.accion === 'pausar' ? 'Activa' : 'Pausada')
  const cuentasAutomaticas = $derived(
    accionGlobal === null ? '' : accionGlobal.cuentas.length === 1 ? ` · ${accionGlobal.cuentas[0]?.nombre ?? ''}` : ` · ${accionGlobal.cuentas.length} cuentas`,
  )
  const nombreCuenta = (id: number): string => cuentasCobro.find((c) => c.id === id)?.nombre ?? ''
  const cuitDeCuenta = (id: number): string => cuentasCobro.find((c) => c.id === id)?.cuit ?? ''
  onMount(() => {
    if (teclado.estado.config === null) void teclado.cargar()
    void cobrosRecibidos.cargar()
    void leerCuentas()
    return instalarLector<null>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      contexto: () => null,
      alLeer: () => {
        audio.error()
        avisoLector = { texto: AVISO_LECTOR, marca: ++marcaAviso }
      },
    })
  })

  let conexionPrevia = conexion.estado
  $effect(() => {
    const e = conexion.estado
    if (e === 'conectado' && conexionPrevia !== 'conectado') {
      void cobrosRecibidos.cargar()
    }
    conexionPrevia = e
  })

  let avisoPrevio = avisos.configuracion
  $effect(() => {
    if (avisos.configuracion === avisoPrevio) return
    avisoPrevio = avisos.configuracion
    void cobrosRecibidos.cargar()
    void leerCuentas()
  })
</script>

<EncabezadoPantalla titulo="Cobros" class="-mx-3 -mt-3">
  {#snippet pestanas()}<PestanasCobros elegida="cobros-recibidos" />{/snippet}
  {#snippet acciones()}
    {#if haceCuanto && !sinConexion}<span class="text-control text-tinta-suave max-[1100px]:hidden">{haceCuanto}</span>{/if}
    <Boton tamano="encabezado" disabled={cobrosRecibidos.estado.actualizando || ocupado} onclick={() => void cobrosRecibidos.actualizar()}>
      {cobrosRecibidos.estado.actualizando ? 'Actualizando…' : 'Actualizar'}
    </Boton>
  {/snippet}
</EncabezadoPantalla>

<div class="flex shrink-0 gap-3 leading-[1.35]">
  <div class="min-w-0 flex-1 rounded-bloque border border-linea bg-superficie px-3.5 py-2.25" data-testid="tarjeta-entro-hoy">
    <div class="truncate text-detalle font-bold text-tinta-suave">Entró hoy a Mercado Pago · {sinDatos ? '—' : `${deHoy.length} ${deHoy.length === 1 ? 'cobro' : 'cobros'}`}</div>
    <div class="text-cifra font-black tracking-[-0.02em] whitespace-nowrap">{sinDatos ? '—' : formatearPantalla(sumarMontos(deHoy))}</div>
  </div>
  <div class="min-w-0 flex-1 rounded-bloque border border-linea bg-superficie px-3.5 py-2.25" data-testid="tarjeta-para-revisar">
    <div class="truncate text-detalle font-bold text-tinta-suave">Para revisar</div>
    <div class="flex flex-wrap items-baseline gap-x-2">
      <span class="text-cifra font-black tracking-[-0.02em]">{sinDatos ? '—' : paraRevisar.length}</span>
      {#if paraRevisar.length > 0}<Estado tono="error" texto={formatearPantalla(sumarMontos(paraRevisar))} />{/if}
    </div>
    {#if paraRevisar.length > 0}
      <div class="text-detalle text-tinta-suave" data-testid="para-revisar-detalle">
        {paraRevisar.length === 1 ? 'Entró a Mercado Pago y no coincide' : 'Entraron a Mercado Pago y no coinciden'} con ninguna venta.
      </div>
    {/if}
  </div>
  <div class="flex min-w-0 flex-1 items-center gap-2.5 rounded-bloque border border-linea bg-superficie px-3.5 py-2.25" data-testid="tarjeta-facturacion">
    <div class="min-w-0 flex-1">
      <div class="text-detalle font-bold text-tinta-suave">Facturación automática{cuentasAutomaticas}</div>
      <div class="text-pantalla font-black tracking-[-0.02em]">{sinDatos ? '—' : estadoAutomatico}</div>
    </div>
    {#if accionGlobal}
      {@const a = accionGlobal}
      <Boton
        tamano="chico"
        icono="candado"
        aria-label="{a.accion === 'pausar' ? 'Pausar la facturación' : 'Reanudar la facturación'} · PIN"
        data-testid="boton-pausar-facturacion"
        disabled={ocupado}
        onclick={() => (pausa = a)}>{a.accion === 'pausar' ? 'Pausar' : 'Reanudar'}</Boton
      >
    {/if}
  </div>
</div>

<Panel etiqueta="Cobros recibidos" class="min-h-80 flex-1" claseCuerpo="flex flex-col gap-2.5 p-3">
  {#if aviso}
    <Aviso
      tipo={aviso.tono === 'error' ? 'error' : 'listo'}
      titulo={aviso.texto}
      rol={aviso.tono === 'error' ? 'alert' : 'status'}
      testid={aviso.tono === 'error' ? 'error-accion-cobro' : 'aviso-cobros'}
      onCerrar={() => (aviso = null)}
    />
  {/if}
  {#if pedidoAusente}
    <Aviso tipo="atencion" titulo="Ese cobro es anterior a los que se muestran acá." testid="aviso-cobro-anterior" />
  {/if}
  {#if cobrosRecibidos.estado.error}
    <ErrorCarga
      mensaje="No se pudieron leer los cobros."
      texto={sinDatos ? undefined : 'Se muestra lo último que se supo.'}
      testid="cobros-error-carga"
      ocupado={cobrosRecibidos.estado.cargando || cobrosRecibidos.estado.actualizando}
      onReintentar={() => void cobrosRecibidos.cargar()}
    />
  {/if}
  {#if tokenRechazado}
    <Aviso tipo="error" titulo="Mercado Pago rechazó la conexión de una cuenta." texto={sinFacturar ? 'Avisale al Dueño.' : undefined} accion={sinFacturar ? undefined : { texto: 'Ir a Configuración', href: '#/configuracion/cuentas-de-cobro' }} rol="alert" />
  {/if}
  {#if sinRubro}
    <Aviso
      tipo="atencion"
      titulo={sinRubro.titulo}
      texto={sinFacturar ? 'Sin eso, sus cobros no se pueden facturar. Avisale al Dueño.' : 'Sin eso, sus cobros no se pueden facturar.'}
      testid="cobro-aviso-rubro"
      accion={sinFacturar ? undefined : { texto: 'Ir a Cuentas de cobro', href: sinRubro.href }}
    />
  {/if}
  {#if sinTope && leyoTope}
    <Aviso tipo="atencion" titulo="No pudimos leer el tope de facturación." texto="Por ahora no se factura a mano." testid="cobro-aviso-tope" />
  {/if}
  {#if sinConexion}
    <Aviso
      tipo="sin-internet"
      titulo="Sin conexión con Mercado Pago."
      texto="{ultima ? `Se muestra lo último que se supo, de las ${horaDeInstante(ultima)}.` : 'Todavía no hubo consultas.'} Se actualiza solo cuando vuelva."
      testid="aviso-cobros-offline"
    />
  {/if}

  <div class="flex shrink-0 flex-wrap items-center gap-2">
    <Buscador etiqueta="Buscar por nombre o importe" bind:value={busqueda} class="min-w-48 flex-1" />
    <FilaBotones
      variante="pildoras"
      etiqueta="Estado"
      testid="filtro-estado-cobros"
      opciones={opcionesFiltroEstado()}
      elegido={filtroEstado}
      onElegir={(id) => {
        filtroEstado = id
        aviso = null
      }}
    />
    <ListaElegir
      etiqueta="Cuenta"
      data-testid="filtro-cuenta-cobros"
      class="w-45"
      bind:value={filtroCuentaTexto}
      opciones={[{ id: '', nombre: 'Todas las cuentas' }, ...cuentasMonitoreadas.map((c) => ({ id: String(c.cuentaCobroId), nombre: c.cuentaNombre }))]}
      onchange={() => (aviso = null)}
    />
    <ListaElegir
      etiqueta="Período"
      data-testid="filtro-periodo-cobros"
      class="w-35"
      bind:value={periodo}
      opciones={[
        { id: 'recientes', nombre: 'Hoy y ayer' },
        { id: 'semana', nombre: 'Últimos 7 días' },
        { id: 'todo', nombre: 'Todo' },
      ]}
    />
  </div>

  {#if filas.length === 0 && !(sinDatos && cobrosRecibidos.estado.error)}
    {#if cobrosRecibidos.estado.cargando || sinDatos}
      <EstadoVacio titulo="Cargando cobros recibidos…" icono="reloj" />
    {:else if cobrosRecibidos.estado.cobros.length === 0 && cuentasMonitoreadas.length === 0}
      <!-- El backend lista solo las cuentas de Mercado Pago con «Ver los cobros»: sin ninguna no va a entrar nada. -->
      <EstadoVacio titulo="Ninguna cuenta de Mercado Pago muestra sus cobros." texto="Conectala o prendé «Ver los cobros» en Configuración." icono="transferencia" testid="cobros-vacio">
        {#snippet accion()}<Boton href="#/configuracion/cuentas-de-cobro" data-testid="cobros-ir-configuracion">Ir a Configuración</Boton>{/snippet}
      </EstadoVacio>
    {:else if cobrosRecibidos.estado.cobros.length === 0}
      <EstadoVacio titulo="Todavía no entró ningún cobro." texto="Cuando entre plata a una cuenta sin pasar por la caja, aparece acá." icono="transferencia" testid="cobros-vacio" />
    {:else}
      <EstadoVacio titulo="Ningún cobro coincide con el filtro." texto="Probá con otro estado, otra cuenta u otro período." icono="buscar" testid="cobros-vacio" />
    {/if}
  {:else if filas.length > 0}
    <TablaCobros
      cobros={filas}
      {ahora}
      {accionesDe}
      {elegida}
      pedida={pedido}
      pedidas={cobrosRecibidos.estado.pedidas}
      resaltados={cobrosRecibidos.estado.resaltados}
      {alCierre}
      {ocupado}
      onFacturar={pedirFacturar}
      onNoEsVenta={(c) => (noEsVentaPara = c)}
      onVolverARevisar={(id) => void ejecutar(() => facturacion.volverARevisar(id), 'Vuelve a revisar.')}
      onNotaCredito={(id) => (ncPara = id)}
    />
  {/if}

</Panel>

{#if avisoLector}
  {#key avisoLector.marca}
    <AvisoLector texto={avisoLector.texto} marca={avisoLector.marca} onCerrar={() => (avisoLector = null)} />
  {/key}
{/if}

{#if facturarPara !== null}
  {@const c = facturarPara}
  {@const monto = formatearPantalla(importeAFacturar(c))}
  {@const cuit = cuitDeCuenta(c.cuentaCobroId)}
  <FacturarCobro
    cobro={c}
    titulo="¿Facturar este cobro?"
    filas={[['Cobro', `${detalleCobro(c)} · ${cuandoEnFrase(c.fechaPago, ahora)}`], ['Cuenta', c.cuentaNombre], ['Importe', monto]]}
    aviso="Sale una Factura C a Consumidor Final por {monto},"
    avisoResto="con el CUIT de {c.cuentaNombre}{cuit ? ` (${cuitConGuiones(cuit)})` : ''}."
    detalle="Una vez pedida no se puede deshacer; si fue un error, se hace una nota de crédito."
    verbo="Facturar {monto}"
    facturar={(pin, confirmar) => facturar(c.id, pin, confirmar)}
    leerDudas={() => facturacion.leerDudas(c.id)}
    alTerminar={(r) => {
      facturarPara = null
      if (!r.hecho) void devolverFoco(origenFacturar)
      if (r.hecho) {
        avisarHecho('Factura pedida.')
        tandaTramite++
        void Promise.all([cobrosRecibidos.cargar(), facturacionPendiente.cargar()])
      } else if (r.error) avisarError(r.error instanceof ErrorApi ? r.error.message : MENSAJE_GENERICO)
    }}
  />
{/if}

{#if noEsVentaPara !== null}
  {@const c = noEsVentaPara}
  <Ventana titulo="No es una venta" onCerrar={() => (noEsVentaPara = null)} tamano="max-w-87.5" testid="modal-no-es-venta">
    <span class="text-control">{detalleCobro(c)} · <b>{formatearPantalla(c.montoCentavos)}</b></span>
    <p class="m-0 text-detalle text-tinta-suave">No se factura y deja de aparecer en «Para revisar». Se puede volver a revisar.</p>
    {#snippet pie()}
      <Boton data-foco-inicial data-testid="modal-no-es-venta-volver" onclick={() => (noEsVentaPara = null)}>Volver</Boton>
      <Boton
        variante="principal"
        data-testid="modal-no-es-venta-confirmar"
        onclick={() => {
          // `c` sale de noEsVentaPara: se guarda antes de cerrar la ventana.
          const cobro = c
          noEsVentaPara = null
          void noEsVenta(cobro)
        }}>Marcar que no es venta</Boton
      >
    {/snippet}
  </Ventana>
{/if}

{#if pinNoEsVenta !== null}
  {@const p = pinNoEsVenta}
  <NoEsVentaConPin
    cobro={p.cobro}
    motivo={p.motivo}
    accion={(pin) => facturacion.noEsVenta(p.cobro.id, pin)}
    alTerminar={(r) => {
      pinNoEsVenta = null
      if (r.hecho) noEsVentaHecho()
      else if (r.error) avisarError(r.error instanceof ErrorApi ? r.error.message : MENSAJE_GENERICO)
    }}
  />
{/if}

{#if ncPara !== null}
  {@const id = ncPara}
  {@const c = cobrosRecibidos.estado.cobros.find((x) => x.id === id) ?? null}
  {@const cbte = c?.comprobante ?? null}
  {@const avisoNc = c ? avisoNcCobro(c) : null}
  <VentanaConPin
    titulo="Hacer la nota de crédito"
    verbo="Hacer la nota de crédito"
    variante="peligro"
    motivo="La nota de crédito de un cobro pide el PIN del Dueño."
    testid="modal-nc-cobro"
    accion={(pin) => facturacion.notaCredito(id, { pin, motivo: motivoNc })}
    alTerminar={(r) => {
      ncPara = null
      motivoNc = ''
      if (r.hecho) {
        avisarHecho('Nota de crédito pedida.')
        refrescarTodo()
      } else if (r.error) avisarError(r.error instanceof ErrorApi ? r.error.message : MENSAJE_GENERICO)
    }}
  >
    {#if c}
      <ResumenCobro
        filas={[
          ['Factura', `${numeroFactura(cbte)} · ${cuandoEnFrase(c.fechaPago, ahora)}`],
          ['Cobro', detalleCobro(c)],
          ['Importe', formatearPantalla(cbte?.montoCentavos ?? c.montoCentavos)],
        ]}
      />
    {/if}
    {#if avisoNc}<Aviso tipo={avisoNc.tipo} titulo={avisoNc.titulo} texto={avisoNc.texto} testid="nc-cobro-aviso-refacturar" />{/if}
    {#snippet antes()}
      <label class="flex shrink-0 flex-col gap-0.75 text-minimo font-semibold text-tinta-suave">
        Motivo
        <input
          bind:value={motivoNc}
          maxlength="200"
          autocomplete="off"
          class="h-8.5 rounded-control border border-borde-control bg-superficie px-2.5 text-texto font-medium text-tinta"
          data-testid="nc-motivo"
        />
      </label>
    {/snippet}
    {#snippet despues()}
      <p class="m-0 text-detalle text-tinta-suave">Anula la factura por el total. No devuelve la plata: eso se hace en Mercado Pago.</p>
    {/snippet}
  </VentanaConPin>
{/if}

{#if pausa !== null}
  {@const p = pausa}
  {@const n = p.cuentas.length}
  {@const nombres = p.cuentas.map((x) => x.nombre ?? nombreCuenta(x.id)).join(', ')}
  {@const pausar = p.accion === 'pausar'}
  <VentanaConPin
    titulo={pausar ? 'Pausar la facturación automática' : 'Reanudar la facturación automática'}
    verbo={pausar ? 'Pausar' : 'Reanudar'}
    icono="candado"
    motivo="Pausar y reanudar piden el PIN del Dueño."
    tamano="max-w-110"
    testid="modal-pausa"
    accion={(pin) => cambiarFacturacion(p, pin)}
    alTerminar={(r) => {
      // {@const} es derivado: se lee antes de cerrar la ventana.
      const hecha = p.accion
      pausa = null
      if (r.hecho) avisarHecho(hecha === 'pausar' ? 'Facturación pausada.' : 'Facturación reanudada.')
      else if (r.error) avisarError(r.error instanceof ErrorApi || r.error instanceof CambioParcial ? r.error.message : MENSAJE_GENERICO)
      if (r.hecho || r.error) {
        void leerCuentas()
        refrescarTodo()
      }
    }}
  >
    {#if pausar}
      <span class="text-control">Mientras esté en pausa, los cobros sin venta <b>no se facturan</b> y quedan esperando.</span>
    {:else}
      <span class="text-control">Los cobros sin venta <b>vuelven a facturarse con el cierre de caja</b>. Lo que entró en la pausa queda para facturar a mano.</span>
    {/if}
    <p class="m-0 text-detalle text-tinta-suave">{n === 1 ? 'La pausa es por cuenta: esta es la de ' : `Son ${n} cuentas: `}<b>{nombres}</b>.</p>
  </VentanaConPin>
{/if}
