<script lang="ts">
  // Facturas (#/facturacion-pendiente; T-PC3-08 y T-CERO-08, láminas I-Facturas-*; 7.4, RN-19, RN-21, ADR 0028, 0045,
  // 0085): comprobantes sin terminar con su detalle al lado, y las ventas que todavía no tienen factura. Reenviar,
  // Descartar y Destrabar con PIN del Dueño. Sin atajos propios; el lector se ignora (RN-15).
  import { onMount, tick } from 'svelte'
  import { cobroPedido as idDeRuta } from '../lib/cobrosRecibidosVista'
  import { irA, ruta } from '../stores/ruta.svelte'
  import { esTeclaVolver, usarTecla } from '../teclado/volver'
  import AvisoLector from '../components/AvisoLector.svelte'
  import ModalPIN from '../components/configuracion/ModalPIN.svelte'
  import Aviso from '../components/base/Aviso.svelte'
  import Boton from '../components/base/Boton.svelte'
  import EncabezadoPantalla from '../components/base/EncabezadoPantalla.svelte'
  import Estado from '../components/base/Estado.svelte'
  import EstadoVacio from '../components/base/EstadoVacio.svelte'
  import Icono from '../components/base/Icono.svelte'
  import Panel from '../components/base/Panel.svelte'
  import Pestanas from '../components/base/Pestanas.svelte'
  import Tabla from '../components/base/Tabla.svelte'
  import type { ColumnaTabla } from '../components/base/tabla'
  import ElegirTransferencia from '../components/pendientes/ElegirTransferencia.svelte'
  import ModalConflictoArca from '../components/pendientes/ModalConflictoArca.svelte'
  import ModalMotivoPendiente from '../components/pendientes/ModalMotivoPendiente.svelte'
  import ModalReceptorReenvio from '../components/pendientes/ModalReceptorReenvio.svelte'
  import { ErrorApi, MENSAJE_GENERICO } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { formatearPantalla } from '../lib/dinero'
  import {
    accionDeFila,
    accionesVisibles,
    AVISO_REENVIA_DUENO,
    avisoSinInternet,
    reenviaSoloElDueno,
    cuandoFue,
    datosParaCopiar,
    diaCorto,
    textoReceptor,
    nombreTipoCbte,
    numeroDeVenta,
    origenSinFactura,
    numeroComprobante,
    porQueSeHizo,
    porQueSinFactura,
    puedeEditarReceptor,
    puedeReintentar,
    quePasa,
    resumenComprobante,
    textoReenviar,
    textoResultadoDestrabe,
    textoResultadoReintento,
    tituloVentasEsperando,
    type QuePasa,
  } from '../lib/pendientes'
  import {
    ErrorConflictoArca,
    type CobroSinFactura,
    type ComprobantePendiente,
    type ConflictoArca,
    type ReceptorCompleto,
  } from '../lib/pendientesApi'
  import { hoyLocal } from '../lib/fecha'
  import { esHoyAR } from '../lib/fechaAR'
  import { internet, observarInternet } from '../lib/enLinea.svelte'
  import ErrorCarga from '../components/base/ErrorCarga.svelte'
  import { pedir as pedirConsulta } from '../stores/consultaPedida.svelte'
  import { avisos, conexion } from '../stores/conexion.svelte'
  import { clientePendientes, facturacionPendiente } from '../stores/facturacionPendiente.svelte'
  import { api } from '../stores/sesion.svelte'
  import { operador } from '../stores/operador.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'
  import Cargando from '../components/base/Cargando.svelte'

  type Flujo =
    | { paso: 'pin-leer'; c: ComprobantePendiente }
    | { paso: 'receptor'; c: ComprobantePendiente; receptor: ReceptorCompleto | null }
    | { paso: 'motivo'; c: ComprobantePendiente; accion: 'descartar' | 'destrabar' }
    | { paso: 'conflicto'; c: ComprobantePendiente; conflicto: ConflictoArca; motivo: string }

  /** Una venta sin factura: un evento del outbox o una omitida por falta de receptor. */
  interface SinFactura extends CobroSinFactura {
    clave: string
    testid: string
    ventaId: number | null
    /** Solo en el pedido de factura de un cobro recibido sin venta. */
    cobroRecibidoId?: number | null
    creado: string
    porQue: QuePasa
    /** «Ir a Configuración» en vez de «Ver la venta». */
    configurar: boolean
  }

  const audio = crearAudioWeb()
  const AVISO_PLAZO = 'A los 5 días sin salir se vence y traba la serie.'

  // Operando un Cajero no se ofrece «Corregir y reenviar»: es solo del Dueño (ADR 0045, enmienda de 2026-12-26).
  const cajero = $derived(operador.estado.rol === 'CAJERO')
  let flujo = $state<Flujo | null>(null)
  let enviando = $state(false)
  let aviso = $state<{ texto: string; error: boolean } | null>(null)
  let avisoLector = $state<{ texto: string; marca: number } | null>(null)
  let marcaAviso = 0
  let ahora = $state(new Date())
  let elegida = $state<number | null>(null)
  let reintentando = $state<number | null>(null)
  let ancho = $state(1920)
  // Receptor leído con el PIN, hasta que se abre la ventana de corregir.
  let leido: ReceptorCompleto | null = null
  const ocupado = $derived(flujo !== null || reintentando !== null)

  const datos = $derived(facturacionPendiente.estado.datos)
  const comprobantes = $derived(datos?.comprobantes ?? [])
  const sinFactura = $derived<SinFactura[]>([
    ...(datos?.eventos ?? []).map((e) => ({
      ...e,
      clave: `e${e.id}`,
      testid: `evento-pendiente-${e.id}`,
      porQue: porQueSinFactura(e.motivo),
      configurar: e.motivo === 'SIN_PUNTO_VENTA' && !cajero, // el Cajero no entra a Configuración
    })),
    ...(datos?.omitidos ?? []).map((o) => ({
      ...o,
      clave: `o${o.eventoId}`,
      testid: `omitido-${o.eventoId}`,
      porQue: porQueSinFactura('OMITIDA'),
      configurar: false,
    })),
    ...(datos?.descartados ?? []).map((d) => ({
      ...d,
      clave: `d${d.comprobanteId}`,
      testid: `descartado-${d.comprobanteId}`,
      porQue: { tono: 'apagado' as const, icono: 'prohibido' as const, texto: `Se descartó el ${diaCorto(d.descartado)} · «${d.motivo}»` },
      configurar: false,
    })),
  ])
  // Las descartadas no esperan nada: el Dueño ya decidió no hacerlas (propuesta 0151).
  const esperan = $derived(tituloVentasEsperando((datos?.eventos.length ?? 0) + (datos?.omitidos.length ?? 0)))
  type Vista = 'facturas' | 'sin'
  let vista = $state<Vista>('facturas')
  const pestanas = $derived<{ id: Vista; nombre: string; testid: string }[]>([
    { id: 'facturas', nombre: comprobantes.length > 0 ? `Pendientes · ${comprobantes.length}` : 'Pendientes', testid: 'pestana-facturas' },
    { id: 'sin', nombre: sinFactura.length > 0 ? `Ventas sin factura · ${sinFactura.length}` : 'Ventas sin factura', testid: 'pestana-sin' },
  ])
  const actual = $derived(comprobantes.find((c) => c.id === elegida) ?? comprobantes[0] ?? null)
  const masViejo = $derived(comprobantes.reduce((m, c) => (m === '' || c.creado < m ? c.creado : m), ''))
  // Lo que el worker reintenta solo: las que esperan a ARCA y los pedidos en espera.
  const esperanSolas = $derived(comprobantes.filter((c) => puedeReintentar(c)).length + (datos?.eventos.filter((e) => e.motivo === 'EN_ESPERA').length ?? 0))
  const textoSinInternet = $derived(internet.enLinea ? null : avisoSinInternet(comprobantes.length + (datos?.eventos.length ?? 0), esperanSolas))
  // «Trabada» y «vencida» frenan su serie (ADR 0039 y 0045); las demás no.
  const trabaSerie = $derived(actual !== null && (actual.motivo === 'SERIE_TRABADA' || actual.motivo === 'VENCIDO'))

  // Nombre del negocio de cada CUIT; si no se puede leer, se muestra el CUIT.
  let negocios = $state<Record<string, string>>({})
  const negocio = (cuit: string): string => negocios[cuit] || `CUIT ${cuit}`

  $effect(() => {
    void facturacionPendiente.estado.datos
    ahora = new Date()
  })

  onMount(() => {
    if (teclado.estado.config === null) void teclado.cargar()
    void api
      .pedir<{ cuits?: Array<{ cuit: string; razon_social?: string }> }>('GET', '/api/fiscal/cuits')
      .then((r) => (negocios = Object.fromEntries((r.cuits ?? []).map((c) => [c.cuit, c.razon_social ?? '']))))
      .catch(() => {})
    const parar = facturacionPendiente.observar()
    const dejarDeMirarLaRed = observarInternet()
    const quitarLector = instalarLector<null>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      contexto: () => null,
      alLeer: () => {
        audio.error()
        avisoLector = { texto: 'En esta pantalla no se puede escanear.', marca: ++marcaAviso }
      },
    })
    return () => {
      parar()
      dejarDeMirarLaRed()
      quitarLector()
    }
  })

  let conexionPrevia = conexion.estado
  $effect(() => {
    const e = conexion.estado
    if (e === 'conectado' && conexionPrevia !== 'conectado') void facturacionPendiente.cargar()
    conexionPrevia = e
  })

  let avisoPrevio = avisos.configuracion
  $effect(() => {
    if (avisos.configuracion === avisoPrevio) return
    avisoPrevio = avisos.configuracion
    void facturacionPendiente.cargar()
  })

  // `#/facturacion-pendiente/<id>` («Resolver» de Cobros recibidos): elige esa factura y muestra su detalle. No ejecuta nada.
  const pedida = $derived(idDeRuta(ruta.partes))
  let ubicada = $state<number | null>(null)
  $effect(() => {
    const id = pedida
    if (id === null || ubicada === id || !datos?.comprobantes.some((c) => c.id === id)) return
    ubicada = id
    vista = 'facturas'
    elegida = id
    void tick().then(() => document.querySelector(`[data-testid="comprobante-pendiente-${id}"]`)?.scrollIntoView({ block: 'center' }))
  })
  const pedidaAusente = $derived(
    pedida !== null && ubicada !== pedida && datos !== null && !facturacionPendiente.estado.cargando && facturacionPendiente.estado.error === null,
  )

  function terminar(texto: string | null, error = false): void {
    flujo = null
    enviando = false
    if (texto !== null) aviso = { texto, error }
    void facturacionPendiente.cargar()
  }

  /** El detalle de la venta es el de «Consultar ventas» de la caja (Alt+T). */
  function verVenta(s: SinFactura): void {
    pedirConsulta({ ventaId: s.ventaId, dia: hoyLocal(new Date(s.creado)) })
    irA('#/')
  }

  /** La nota de crédito sale de la venta (U-086): «Consultar ventas» de la caja, sin ninguna elegida. */
  function buscarVenta(): void {
    pedirConsulta({ ventaId: null, dia: null })
    irA('#/')
  }

  function textoError(e: unknown): string {
    return e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
  }

  function alFallar(e: unknown): void {
    audio.error()
    terminar(textoError(e), true)
  }

  function reenviar(c: ComprobantePendiente): void {
    if (ocupado) return
    aviso = null
    flujo = puedeEditarReceptor(c) ? { paso: 'pin-leer', c } : { paso: 'receptor', c, receptor: null }
  }

  function pedirMotivo(accion: 'descartar' | 'destrabar', c: ComprobantePendiente): void {
    if (ocupado) return
    aviso = null
    flujo = { paso: 'motivo', accion, c }
  }

  let resultado = ''
  let motivoEnviado = ''

  async function destrabar(c: ComprobantePendiente, pin: string, motivo: string, confirmar: boolean, numeroArca?: number): Promise<void> {
    motivoEnviado = motivo
    const r = await clientePendientes.destrabar(c.id, pin, motivo, confirmar, numeroArca)
    resultado = textoResultadoDestrabe(r.resultado)
  }

  function alTerminarMotivo(r: { hecho: boolean; error?: unknown }): void {
    const f = flujo
    if (f === null || (f.paso !== 'motivo' && f.paso !== 'conflicto')) return
    if (r.hecho) terminar(f.paso === 'motivo' && f.accion === 'descartar' ? 'Quedó descartado.' : resultado)
    else if (r.error instanceof ErrorConflictoArca) flujo = { paso: 'conflicto', c: f.c, conflicto: r.error.conflicto, motivo: motivoEnviado }
    else alFallar(r.error)
  }

  // Mientras se consulta a ARCA, Esc (o Alt+V) no saca de la pantalla ni cierra nada.
  function alTeclearCaptura(ev: KeyboardEvent): void {
    if (enviando && esTeclaVolver(ev)) {
      usarTecla(ev)
      ev.stopPropagation()
    }
  }

  // «Reintentar ahora» (API T-DIS-06 §3): sin PIN, solo adelanta el reintento automático. Un 409 trae su mensaje.
  async function reintentar(c: ComprobantePendiente): Promise<void> {
    const pedir = clientePendientes.reintentar
    if (reintentando !== null || pedir === undefined) return
    reintentando = c.id
    aviso = null
    try {
      aviso = { texto: textoResultadoReintento(await pedir(c.id)), error: false }
    } catch (e) {
      audio.error()
      aviso = { texto: textoError(e), error: true }
    } finally {
      reintentando = null
      void facturacionPendiente.cargar()
    }
  }

  async function copiar(c: ComprobantePendiente): Promise<void> {
    try {
      await navigator.clipboard.writeText(datosParaCopiar(c, negocio(c.cuit)))
      aviso = { texto: 'Datos copiados.', error: false }
    } catch {
      aviso = { texto: 'No se pudieron copiar los datos.', error: true }
    }
  }

  // Columnas (px de lámina). En pantallas angostas se va «Negocio» (queda en el detalle) y «Medio».
  const angosta = $derived(ancho < 1200)
  const columnas = $derived<ColumnaTabla[]>([
    { id: 'tipo', titulo: 'Comprobante', ancho: 140 },
    { id: 'porque', titulo: 'Por qué se hizo' },
    ...(angosta ? [] : [{ id: 'negocio', titulo: 'Negocio', ancho: 210 }]),
    { id: 'importe', titulo: 'Importe', ancho: 100, derecha: true },
    { id: 'pasa', titulo: 'Qué pasa', ancho: angosta ? 180 : 310 },
    { id: 'accion', titulo: 'Acción', ancho: 170, tituloOculto: true },
  ])
  const columnasSin = $derived<ColumnaTabla[]>([
    { id: 'venta', titulo: 'Venta', ancho: 180 },
    // El ancho que sobra es del medio (lleva el nombre de la cuenta que cobró); angosto, del motivo.
    ...(angosta ? [] : [{ id: 'medio', titulo: 'Medio' }]),
    { id: 'importe', titulo: 'Importe', ancho: 100, derecha: true },
    { id: 'porque', titulo: 'Por qué no tiene factura', ancho: angosta ? undefined : 320 },
    { id: 'accion', titulo: 'Acción', ancho: 150, derecha: true, tituloOculto: true },
  ])
</script>

<svelte:window onkeydowncapture={alTeclearCaptura} bind:innerWidth={ancho} />

{#snippet barra()}
  <Pestanas
    {pestanas}
    elegida={vista}
    etiqueta="Qué ver"
    testid="pestanas-pendientes"
    onElegir={(v) => {
      vista = v
      aviso = null
    }}
  />
{/snippet}
{#snippet actualizar()}
  <Boton tamano="encabezado" data-testid="facturas-ventas" onclick={buscarVenta}>Buscar una venta</Boton>
  <Boton tamano="encabezado" disabled={facturacionPendiente.estado.cargando} data-testid="actualizar-pendientes" onclick={() => void facturacionPendiente.cargar()}>
    {facturacionPendiente.estado.cargando ? 'Actualizando…' : 'Actualizar'}
  </Boton>
{/snippet}
<EncabezadoPantalla titulo="Facturas" pestanas={barra} acciones={actualizar} class="-mx-3 -mt-3" />

{#if aviso}
  <div data-tono={aviso.error ? 'error' : 'exito'} data-testid="aviso-pendientes">
    <Aviso tipo={aviso.error ? 'error' : 'listo'} titulo={aviso.texto} rol={aviso.error ? 'alert' : 'status'} onCerrar={() => (aviso = null)} />
  </div>
{/if}
{#if facturacionPendiente.estado.error}
  <ErrorCarga
    mensaje="No se pudieron leer las facturas."
    texto={datos === null ? undefined : 'Se muestra lo último que se supo.'}
    testid="facturas-error"
    ocupado={facturacionPendiente.estado.cargando}
    onReintentar={() => void facturacionPendiente.cargar()}
  />
{/if}
{#if textoSinInternet}
  <Aviso tipo="atencion" titulo={textoSinInternet} testid="facturas-sin-internet" />
{/if}
{#if pedidaAusente}
  <Aviso tipo="atencion" titulo="Esa factura ya no está pendiente." testid="aviso-factura-ausente" />
{/if}

<!-- Pide una decisión: va en las dos pestañas, nunca detrás de un botón. -->
{#snippet aElegir()}
  {#if datos?.eventos.some((e) => e.motivo === 'ELEGIR_TRANSFERENCIA')}
    <ElegirTransferencia
      marca={datos}
      fechaHora={(iso) => cuandoFue(iso, ahora)}
      alElegir={(texto) => {
        aviso = { texto, error: false }
        void facturacionPendiente.cargar()
      }}
    />
  {/if}
{/snippet}

{#snippet panelSinFactura(crece: boolean)}
  <!-- Sin título: la pestaña ya dice qué es y cuántas. -->
  <Panel etiqueta="Ventas sin factura" class={crece ? 'flex-1' : 'max-h-[45%] shrink-0'} claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
    {@render aElegir()}
    <p class="m-0 text-detalle text-tinta-suave">Solo las que tenían que llevar factura y no la tienen. El efectivo y el fiado no la llevan si no la pedís.</p>
    <Tabla columnas={columnasSin} filas={sinFactura} clave={(s) => s.clave} testidFila={(s) => s.testid} etiqueta="Ventas sin factura" testid="lista-omitidos" altoFila={40} class="shrink-0">
      {#snippet celda(s, col)}
        <div class="flex h-9.5 items-center {col.derecha ? 'justify-end' : ''} {col.id === 'importe' ? 'pr-0.5 font-bold' : ''}">
          {#if col.id === 'venta'}
            <span class="truncate">{origenSinFactura(s)} · {cuandoFue(s.creado, ahora)}</span>
          {:else if col.id === 'medio'}
            <span class="truncate">{[s.medio, s.cuentaNombre].filter(Boolean).join(' · ') || '—'}</span>
          {:else if col.id === 'importe'}
            {s.montoCentavos === undefined ? '—' : formatearPantalla(s.montoCentavos)}
          {:else if col.id === 'porque'}
            <Estado tono={s.porQue.tono} icono={s.porQue.icono} texto={s.porQue.texto} />
          {:else if s.configurar}
            <Boton tamano="chico" href="#/configuracion/facturacion">Ir a Configuración</Boton>
          {:else if s.ventaId !== null}
            <Boton tamano="chico" data-testid="ver-venta-{s.ventaId}" onclick={() => verVenta(s)}>Ver la venta</Boton>
          {/if}
        </div>
      {/snippet}
      {#snippet vacio()}<EstadoVacio titulo="No hay ventas sin factura." testid="pestana-vacia" />{/snippet}
    </Tabla>
  </Panel>
{/snippet}

{#if datos === null}
  {#if facturacionPendiente.estado.cargando}<Cargando class="text-control" role="status" />{/if}
{:else}
  <div class="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto" data-testid="lista-pendientes">
    {#if vista === 'sin'}
      {@render panelSinFactura(true)}
    {:else if comprobantes.length === 0}
      {@render aElegir()}
      <Panel titulo="Comprobantes sin terminar" class="min-h-60 flex-1" claseCuerpo="flex p-3">
        <div class="flex flex-1 flex-col items-center justify-center gap-2 text-center text-tinta-suave" data-testid="pendientes-vacio">
          {#if esperan}
            <Icono nombre="atencion" tamano={34} class="text-atencion" />
            <b class="text-panel text-tinta">{esperan.titulo}</b>
            <Boton data-testid="ver-sin-factura" onclick={() => (vista = 'sin')}>{esperan.boton}</Boton>
          {:else}
            <Icono nombre="listo" tamano={34} />
            <b class="text-panel text-tinta">Todas las facturas salieron.</b>
          {/if}
          <span class="max-w-95 text-control">Última revisión: {cuandoFue(ahora.toISOString(), ahora)}.</span>
        </div>
      </Panel>
    {:else}
      {@render aElegir()}
      <Panel titulo="Comprobantes sin terminar" class="shrink-0" claseCuerpo="flex flex-col gap-2.5 p-3">
        <!-- La cantidad ya la dice la pestaña (propuesta 0161, punto 28). -->
        <!-- El plazo de 5 días (ADR 0045) se dice siempre: en ámbar cuando ya hay algo de antes de hoy. -->
        {#if esHoyAR(new Date(masViejo), ahora)}
          <p class="m-0 text-detalle text-tinta-suave" data-testid="plazo-facturas">{AVISO_PLAZO}</p>
        {:else}
          <Aviso tipo="atencion" titulo={comprobantes.length === 1 ? `Es del ${diaCorto(masViejo, ahora)}.` : `El más viejo es del ${diaCorto(masViejo, ahora)}.`} texto={AVISO_PLAZO} testid="plazo-facturas" />
        {/if}
        <Tabla
          {columnas}
          filas={comprobantes}
          clave={(c) => c.id}
          elegida={actual?.id ?? null}
          onElegir={(c) => (elegida = c.id)}
          testidFila={(c) => `comprobante-pendiente-${c.id}`}
          etiqueta="Facturas pendientes"
          testid="lista-comprobantes"
          altoFila={40}
          class="max-h-90"
        >
          {#snippet celda(c, col)}
            <div class="flex h-9.5 items-center {col.derecha ? 'justify-end' : ''} {col.id === 'importe' ? 'pr-0.5 font-bold' : ''}">
              {#if col.id === 'tipo'}
                <b class="truncate">{nombreTipoCbte(c.tipoCbte)}</b>
              {:else if col.id === 'porque'}
                <span class="truncate" title={porQueSeHizo(c, ahora)}>{porQueSeHizo(c, ahora)}</span>
              {:else if col.id === 'negocio'}
                <span class="truncate">{negocio(c.cuit)} · Punto de venta {c.puntoVenta}</span>
              {:else if col.id === 'importe'}
                {formatearPantalla(c.montoCentavos)}
              {:else if col.id === 'pasa'}
                {@const q = quePasa(c)}
                <span class="flex min-w-0" title={q.texto}><Estado tono={q.tono} icono={q.icono} texto={q.texto} testid="motivo-{c.id}" /></span>
              {:else}
                {@const a = accionDeFila(c, cajero)}
                {#if a === 'reenviar'}
                  <!-- «Corregir y reenviar» va solo en el detalle (propuesta 0161, punto 28). -->
                  {#if !puedeEditarReceptor(c)}
                    <Boton tamano="chico" disabled={ocupado} data-testid="reenviar-{c.id}" onclick={() => reenviar(c)}>{textoReenviar(c)}</Boton>
                  {/if}
                {:else if a === 'reintentar'}
                  <Boton tamano="chico" disabled={ocupado} data-testid="reintentar-{c.id}" onclick={() => void reintentar(c)}>
                    {reintentando === c.id ? 'Reintentando…' : 'Reintentar ahora'}
                  </Boton>
                {:else if a === 'destrabar'}
                  <Boton tamano="chico" disabled={ocupado} data-testid="destrabar-{c.id}" onclick={() => pedirMotivo('destrabar', c)}>Destrabar</Boton>
                {:else}
                  <Boton tamano="chico" data-testid="ver-detalle-{c.id}" onclick={() => (elegida = c.esperaAId ?? c.id)}>Ver por qué</Boton>
                {/if}
              {/if}
            </div>
          {/snippet}
        </Tabla>
      </Panel>
      {#if actual}
        {@const c = actual}
        {@const visibles = accionesVisibles(c, cajero)}
        {@const primaria = accionDeFila(c, cajero)}
        {@const q = quePasa(c)}
        <Panel
          titulo="{c.ventaId !== null ? `Venta ${numeroDeVenta(c.ventaId)}` : nombreTipoCbte(c.tipoCbte)} · {c.motivo === 'RECHAZADO' ? 'rechazada' : q.texto.split(':')[0].toLowerCase()}"
          class="shrink-0"
          testid="detalle-pendiente-{c.id}"
        >
          <dl class="m-0 overflow-hidden rounded-control border border-linea text-control" data-testid="datos-{c.id}">
            {#snippet dato(rotulo: string, valor: string)}
              <div class="flex min-h-7.5 items-center justify-between gap-3 border-b border-linea-renglon px-3 last:border-b-0">
                <dt class="shrink-0">{rotulo}</dt>
                <dd class="m-0 min-w-0 text-right font-bold">{valor}</dd>
              </div>
            {/snippet}
            {@render dato('Comprobante', `${nombreTipoCbte(c.tipoCbte)} · ${c.numero === null ? 'todavía sin número' : `número reservado ${numeroComprobante(c.puntoVenta, c.numero)}`}`)}
            {#if angosta}{@render dato('Negocio', `${negocio(c.cuit)} · Punto de venta ${c.puntoVenta}`)}{/if}
            {@render dato('Cliente', textoReceptor(c.receptor))}
            {#if c.rechazo.length > 0}
              <div class="flex min-h-7.5 items-center justify-between gap-3 border-b border-linea-renglon px-3 last:border-b-0">
                <dt class="shrink-0">Lo que dijo ARCA</dt>
                <dd class="m-0 min-w-0 text-right font-bold" data-testid="rechazo-{c.id}">
                  {#each c.rechazo as r, i (i)}<span class="block">«{r.mensaje}»</span>{/each}
                </dd>
              </div>
            {/if}
            <!-- Sin intentos anotados no se escribe «0» (una rechazada tuvo al menos uno): queda cuándo se pidió. -->
            {@render dato(c.intentos > 0 ? 'Intentos' : 'Se pidió', c.intentos > 0 ? `${c.intentos} · ${cuandoFue(c.creado, ahora)}` : cuandoFue(c.creado, ahora))}
          </dl>
          {#if trabaSerie}
            <Aviso tipo="info" titulo="Hasta resolverla, las facturas siguientes de {negocio(c.cuit)} · Punto de venta {c.puntoVenta} esperan." texto="Las ventas se siguen cobrando normal." />
          {/if}
          <div class="flex flex-wrap items-center gap-2.5">
            {#if visibles.includes('descartar')}
              <Boton variante="peligro" disabled={ocupado} data-testid="descartar-{c.id}" onclick={() => pedirMotivo('descartar', c)}>Descartar la factura</Boton>
            {/if}
            <span class="flex-1"></span>
            <Boton data-testid="copiar-{c.id}" onclick={() => void copiar(c)}>Copiar los datos</Boton>
            {#if visibles.includes('destrabar')}
              <Boton
                variante={primaria === 'destrabar' ? 'principal' : 'secundario'}
                disabled={ocupado}
                data-testid={primaria === 'destrabar' ? `detalle-destrabar-${c.id}` : `destrabar-${c.id}`}
                onclick={() => pedirMotivo('destrabar', c)}>Destrabar</Boton
              >
            {/if}
            {#if puedeReintentar(c) && clientePendientes.reintentar !== undefined}
              <Boton
                variante="principal"
                disabled={ocupado}
                data-testid={primaria === 'reintentar' ? `detalle-reintentar-${c.id}` : `reintentar-${c.id}`}
                onclick={() => void reintentar(c)}>Reintentar ahora</Boton
              >
            {/if}
            {#if visibles.includes('reenviar')}
              <Boton variante="principal" disabled={ocupado} data-testid="detalle-reenviar-{c.id}" onclick={() => reenviar(c)}>{textoReenviar(c)}</Boton>
            {/if}
          </div>
          {#if reenviaSoloElDueno(c, cajero)}
            <p class="m-0 text-control" data-testid="reenvia-dueno-{c.id}">{AVISO_REENVIA_DUENO}</p>
          {/if}
        </Panel>
      {/if}
    {/if}
  </div>
{/if}

{#if avisoLector}
  <AvisoLector texto={avisoLector.texto} marca={avisoLector.marca} onCerrar={() => (avisoLector = null)} />
{/if}

{#if flujo?.paso === 'pin-leer'}
  {@const f = flujo}
  <ModalPIN
    accion={async (pin) => {
      const receptor = await clientePendientes.leerReceptor(f.c.id, pin)
      if (flujo === f) leido = receptor
    }}
    alTerminar={(r) => {
      if (flujo !== f) return
      if (r.hecho) flujo = { paso: 'receptor', c: f.c, receptor: leido }
      else if (r.error !== undefined) alFallar(r.error)
      else flujo = null
    }}
    motivo={{ para: 'Para ver', que: 'los datos del cliente' }}
  />
{:else if flujo?.paso === 'receptor'}
  {@const f = flujo}
  <ModalReceptorReenvio
    inicial={f.receptor}
    editable={puedeEditarReceptor(f.c)}
    tipo={nombreTipoCbte(f.c.tipoCbte)}
    monto={formatearPantalla(f.c.montoCentavos)}
    contexto={[f.c.ventaId !== null ? `venta ${numeroDeVenta(f.c.ventaId)}` : '', negocio(f.c.cuit)].filter(Boolean).join(' · ')}
    rechazo={f.c.rechazo[0]?.mensaje ?? ''}
    enviar={async (pin, receptor, motivo) => {
      await clientePendientes.reenviar(f.c.id, pin, receptor, motivo)
      resultado = 'Se reenvió a ARCA.'
    }}
    alTerminar={(r) => (r.hecho ? terminar(resultado) : alFallar(r.error))}
    alCancelar={() => (flujo = null)}
    onEnviando={(v) => (enviando = v)}
  />
{:else if flujo?.paso === 'motivo'}
  {@const f = flujo}
  <ModalMotivoPendiente
    accion={f.accion}
    detenida={f.accion === 'destrabar' && f.c.motivo === 'DETENIDA'}
    resumen={resumenComprobante(f.c)}
    enviar={(pin, motivo, numeroArca) =>
      f.accion === 'descartar' ? clientePendientes.descartar(f.c.id, pin, motivo) : destrabar(f.c, pin, motivo, false, numeroArca)}
    alTerminar={alTerminarMotivo}
    alCancelar={() => (flujo = null)}
    onEnviando={(v) => (enviando = v)}
  />
{:else if flujo?.paso === 'conflicto'}
  {@const f = flujo}
  <ModalConflictoArca
    conflicto={f.conflicto}
    puntoVenta={f.c.puntoVenta}
    negocio={negocio(f.c.cuit)}
    motivoInicial={f.motivo}
    enviar={(pin, motivo, numeroArca) => destrabar(f.c, pin, motivo, numeroArca === undefined, numeroArca)}
    alCopiar={() => void copiar(f.c)}
    alTerminar={alTerminarMotivo}
    alCancelar={() => terminar(null)}
    onEnviando={(v) => (enviando = v)}
  />
{/if}
