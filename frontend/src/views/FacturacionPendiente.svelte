<script lang="ts">
  // Facturación pendiente (#/facturacion-pendiente; T-PC3-08, 7.4, RN-19, RN-21, ADR 0028): comprobantes sin CAE,
  // rechazados, trabados o vencidos, eventos en espera o con error y ventas sin factura por falta de receptor.
  // Reenviar, Descartar y Destrabar con PIN del Dueño. Sin atajos propios; el lector se ignora (RN-15).
  import { onMount, tick } from 'svelte'
  import { cobroPedido as idDeRuta } from '../lib/cobrosRecibidosVista'
  import { ruta } from '../stores/ruta.svelte'
  import { esTeclaVolver, usarTecla } from '../lib/volver'
  import AvisoLector from '../components/AvisoLector.svelte'
  import Candado from '../components/configuracion/Candado.svelte'
  import ModalPIN from '../components/configuracion/ModalPIN.svelte'
  import AvisoGestion from '../components/gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../components/gestion/CabeceraGestion.svelte'
  import EstadoVacio from '../components/gestion/EstadoVacio.svelte'
  import ElegirTransferencia from '../components/pendientes/ElegirTransferencia.svelte'
  import TarjetaPendiente from '../components/pendientes/TarjetaPendiente.svelte'
  import type { MotivoPin } from '../lib/pinGestion'
  import ModalConflictoArca from '../components/pendientes/ModalConflictoArca.svelte'
  import ModalMotivoPendiente from '../components/pendientes/ModalMotivoPendiente.svelte'
  import ModalReceptorReenvio from '../components/pendientes/ModalReceptorReenvio.svelte'
  import { ErrorApi, MENSAJE_GENERICO } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import {
    DESCRIPCION_PENDIENTES,
    accionesVisibles,
    antiguedad,
    datosComprobante,
    presentarComprobante,
    presentarEvento,
    puedeEditarReceptor,
    puedeReintentar,
    resumenComprobante,
    textoReenviar,
    textoResultadoDestrabe,
    textoResultadoReintento,
    tieneDetalle,
  } from '../lib/pendientes'
  import {
    ErrorConflictoArca,
    type AccionPendiente,
    type ComprobantePendiente,
    type ConflictoArca,
    type ReceptorCompleto,
  } from '../lib/pendientesApi'
  import { avisos, conexion } from '../stores/conexion.svelte'
  import { clientePendientes, facturacionPendiente } from '../stores/facturacionPendiente.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'

  type Paso = 'pin-leer' | 'receptor' | 'motivo' | 'pin' | 'conflicto'
  interface Flujo {
    accion: AccionPendiente
    c: ComprobantePendiente
    paso: Paso
    receptor: ReceptorCompleto | null
    motivo: string
    conflicto: ConflictoArca | null
    confirmar: boolean
  }

  const audio = crearAudioWeb()
  const formatoFechaHora = new Intl.DateTimeFormat('es-AR', {
    timeZone: 'America/Argentina/Buenos_Aires',
    day: '2-digit',
    month: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  })

  let flujo = $state<Flujo | null>(null)
  let consultando = $state(false)
  let aviso = $state<{ texto: string; error: boolean } | null>(null)
  let avisoLector = $state<{ texto: string; marca: number } | null>(null)
  let marcaAviso = 0
  let ahora = $state(new Date())
  let abiertos = $state<number[]>([])
  let reintentando = $state<number | null>(null)
  // Hay un pedido con PIN en vuelo (leer el receptor, reenviar, descartar o destrabar): no se arranca otro.
  let enPedido = $state(false)
  const ocupado = $derived(enPedido || consultando || flujo !== null || reintentando !== null)

  const datos = $derived(facturacionPendiente.estado.datos)
  type Vista = 'facturas' | 'avisos' | 'sin'
  let vista = $state<Vista>('facturas')
  const pestanas = $derived<{ id: Vista; nombre: string; cuenta: number }[]>([
    { id: 'facturas', nombre: 'Facturas', cuenta: datos?.comprobantes.length ?? 0 },
    { id: 'avisos', nombre: 'Avisos', cuenta: datos?.eventos.length ?? 0 },
    { id: 'sin', nombre: 'Ventas sin factura', cuenta: datos?.omitidos.length ?? 0 },
  ])
  const vacio = $derived(datos !== null && datos.comprobantes.length + datos.eventos.length + datos.omitidos.length === 0)

  $effect(() => {
    void facturacionPendiente.estado.datos
    ahora = new Date()
  })

  onMount(() => {
    if (teclado.estado.config === null) void teclado.cargar()
    const parar = facturacionPendiente.observar()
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

  // `#/facturacion-pendiente/<id>` («Resolver» de Cobros recibidos): abre esa factura con su detalle y la marca. No ejecuta nada.
  const pedida = $derived(idDeRuta(ruta.partes))
  let ubicada = $state<number | null>(null)
  $effect(() => {
    const id = pedida
    if (id === null || ubicada === id || !datos?.comprobantes.some((c) => c.id === id)) return
    ubicada = id
    vista = 'facturas'
    if (!abiertos.includes(id)) abiertos = [...abiertos, id]
    void tick().then(() => document.querySelector('[data-elegida="true"]')?.scrollIntoView({ block: 'center' }))
  })
  const pedidaAusente = $derived(
    pedida !== null && ubicada !== pedida && datos !== null && !facturacionPendiente.estado.cargando && facturacionPendiente.estado.error === null,
  )

  function fechaHora(iso: string): string {
    const d = new Date(iso)
    return Number.isNaN(d.getTime()) ? iso : formatoFechaHora.format(d).replace(', ', ' ')
  }

  function comenzar(accion: AccionPendiente, c: ComprobantePendiente): void {
    if (ocupado) return
    aviso = null
    let paso: Paso
    if (accion === 'reenviar') paso = puedeEditarReceptor(c) ? 'pin-leer' : 'pin'
    else paso = 'motivo'
    flujo = { accion, c, paso, receptor: null, motivo: '', conflicto: null, confirmar: false }
  }

  function terminar(texto: string | null, error = false): void {
    flujo = null
    consultando = false
    if (texto !== null) aviso = { texto, error }
    void facturacionPendiente.cargar()
  }

  function textoError(e: unknown): string {
    return e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
  }

  // `f` es el flujo que lanzó el pedido (se captura en el cierre del modal): si el actual cambió, no se mezclan.
  async function ejecutarPin(f: Flujo, pin: string): Promise<void> {
    if (flujo !== f) return
    enPedido = true
    try {
      if (f.paso === 'pin-leer') {
        f.receptor = await clientePendientes.leerReceptor(f.c.id, pin)
        return
      }
      if (f.accion === 'reenviar') await clientePendientes.reenviar(f.c.id, pin, f.receptor)
      else if (f.accion === 'descartar') await clientePendientes.descartar(f.c.id, pin, f.motivo)
      else {
        consultando = true
        try {
          const r = await clientePendientes.destrabar(f.c.id, pin, f.motivo, f.confirmar)
          aviso = { texto: textoResultadoDestrabe(r.resultado), error: false }
        } finally {
          consultando = false
        }
      }
    } finally {
      enPedido = false
    }
  }

  function alTerminarPin(f: Flujo, r: { hecho: boolean; error?: unknown }): void {
    if (flujo !== f) return
    if (r.hecho) {
      if (f.paso === 'pin-leer') {
        f.paso = 'receptor'
        return
      }
      if (f.accion === 'reenviar') terminar('Se reenvió a ARCA.')
      else if (f.accion === 'descartar') terminar('Quedó descartado.')
      else terminar(aviso?.texto ?? 'Listo.')
      return
    }
    if (r.error instanceof ErrorConflictoArca) {
      f.conflicto = r.error.conflicto
      f.confirmar = false
      f.paso = 'conflicto'
      return
    }
    if (r.error !== undefined) {
      audio.error()
      terminar(textoError(r.error), true)
      return
    }
    // Canceló el PIN: se vuelve a cerrar todo (el motivo y el receptor no se guardan).
    flujo = null
  }

  // Mientras se consulta a ARCA, Esc (o Alt+V) no saca de la pantalla ni cierra nada.
  function alTeclearCaptura(ev: KeyboardEvent): void {
    if (consultando && esTeclaVolver(ev)) {
      usarTecla(ev)
      ev.stopPropagation()
    }
  }

  function alternarDetalle(id: number): void {
    abiertos = abiertos.includes(id) ? abiertos.filter((x) => x !== id) : [...abiertos, id]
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

  function fechaLimite(iso: string): string {
    return iso.split('-').reverse().join('/')
  }

  function liberarNumero(): void {
    if (flujo === null) return
    flujo.confirmar = true
    flujo.paso = 'motivo'
  }

  const TITULO_MOTIVO: Record<AccionPendiente, string> = {
    reenviar: 'Corregir y volver a mandar',
    descartar: 'Descartar comprobante',
    destrabar: 'Destrabar la factura',
  }
  const DETALLE_MOTIVO: Record<AccionPendiente, string> = {
    reenviar: '',
    descartar: 'El comprobante no se vuelve a enviar y queda como descartado.',
    destrabar: 'Le preguntamos a ARCA si ya la tiene y te mostramos qué hacer.',
  }
  // Para qué es el PIN (lienzo PIN, relevamiento 12.2).
  const MOTIVO_PIN: Record<AccionPendiente, MotivoPin> = {
    reenviar: { para: 'Para reenviar', que: 'la factura a ARCA' },
    descartar: { para: 'Para descartar', que: 'el comprobante' },
    destrabar: { para: 'Para destrabar', que: 'la serie' },
  }
  const MOTIVO_LEER_RECEPTOR: MotivoPin = { para: 'Para ver', que: 'los datos del cliente' }
</script>

<svelte:window onkeydowncapture={alTeclearCaptura} />

<CabeceraGestion titulo="Facturas pendientes" ayuda={DESCRIPCION_PENDIENTES}>
  {#snippet acciones()}
    <button
      type="button"
      class="boton-gestion"
      disabled={facturacionPendiente.estado.cargando}
      data-testid="actualizar-pendientes"
      onclick={() => void facturacionPendiente.cargar()}
    >
      {facturacionPendiente.estado.cargando ? 'Actualizando…' : 'Actualizar'}
    </button>
  {/snippet}
</CabeceraGestion>
{#if datos !== null && !vacio}
  <div class="flex shrink-0 gap-[0.25em] rounded-[0.75em] bg-superficie-2 p-[0.25em]" role="tablist" aria-label="Qué ver" data-testid="pestanas-pendientes">
    {#each pestanas as t (t.id)}
      <button
        type="button"
        role="tab"
        aria-selected={vista === t.id}
        data-testid="pestana-{t.id}"
        class="flex h-[2.75em] min-w-0 flex-1 items-center justify-center gap-[0.5em] rounded-[0.5625em] text-[1em] whitespace-nowrap text-tinta {vista === t.id ? 'bg-white font-bold shadow-[0_1px_2px_rgb(27_29_31/0.15)]' : 'bg-transparent font-semibold hover:bg-white/60'}"
        onclick={() => {
          vista = t.id
          aviso = null
        }}
      >
        {t.nombre}
        <span class="rounded-full bg-aviso-fondo px-[0.6154em] py-[0.0769em] text-[0.8125em] font-bold text-aviso-texto tabular-nums" data-testid="cuenta-{t.id}">{t.cuenta}</span>
      </button>
    {/each}
  </div>
{/if}

{#if aviso}
  <AvisoGestion tono={aviso.error ? 'error' : 'exito'} texto={aviso.texto} testid="aviso-pendientes" onCerrar={() => (aviso = null)} />
{/if}
{#if facturacionPendiente.estado.error}
  <AvisoGestion
    tono="error"
    texto={datos === null ? 'No se pudo cargar. Revisá la conexión y tocá Actualizar.' : facturacionPendiente.estado.error}
  />
{/if}

{#if pedidaAusente}
  <AvisoGestion tono="aviso" texto="Esa factura ya no está pendiente." testid="aviso-factura-ausente" />
{/if}

{#if datos === null && facturacionPendiente.estado.cargando}
  <EstadoVacio texto="Cargando…" tarjeta />
{:else if vacio}
  <EstadoVacio
    icono="tilde"
    tarjeta
    texto="No hay nada pendiente."
    ayuda="Todas las ventas cobradas con medio digital tienen su factura."
    testid="pendientes-vacio"
  />
{:else if datos}
  <div class="flex min-h-0 flex-1 flex-col gap-[0.625em] overflow-y-auto" data-testid="lista-pendientes">
    {#if (pestanas.find((t) => t.id === vista)?.cuenta ?? 0) === 0}
      <EstadoVacio icono="tilde" tarjeta texto="No hay nada en esta lista." testid="pestana-vacia" />
    {/if}
    {#if vista === 'facturas' && datos.comprobantes.length > 0}
      <ul class="m-0 flex list-none flex-col gap-[0.625em] p-0" data-testid="lista-comprobantes">
        {#each datos.comprobantes as c (c.id)}
          {@const p = presentarComprobante(c, ahora)}
          {@const abierto = abiertos.includes(c.id)}
          {@const visibles = accionesVisibles(c)}
          <TarjetaPendiente
            estado={p.estado}
            simbolo={p.simbolo}
            titulo={p.titulo}
            frase={p.frase}
            testidFrase="motivo-{c.id}"
            detalleAbierto={abierto}
            testid="comprobante-pendiente-{c.id}"
            elegida={c.id === pedida}
          >
            {#snippet acciones()}
              {#if puedeReintentar(c) && clientePendientes.reintentar !== undefined}
                <button
                  type="button"
                  class="boton-gestion"
                  disabled={ocupado}
                  data-testid="reintentar-{c.id}"
                  onclick={() => void reintentar(c)}
                >
                  {reintentando === c.id ? 'Reintentando…' : 'Reintentar ahora'}
                </button>
              {/if}
              {#if tieneDetalle(c)}
                <button
                  type="button"
                  class="boton-gestion"
                  aria-expanded={abierto}
                  aria-controls="detalle-pendiente-{c.id}"
                  data-testid="ver-detalle-{c.id}"
                  onclick={() => alternarDetalle(c.id)}
                >
                  {abierto ? 'Ocultar detalle' : 'Ver detalle'}
                </button>
              {/if}
              {#each visibles.filter((a) => a !== 'descartar') as a (a)}
                <button
                  type="button"
                  class="boton-gestion-primario inline-flex items-center gap-[0.5em]"
                  aria-label="{a === 'reenviar' ? textoReenviar(c) : 'Destrabar'} · PIN"
                  data-testid="{a}-{c.id}"
                  disabled={ocupado}
                  onclick={() => comenzar(a, c)}
                >
                  <Candado />{a === 'reenviar' ? textoReenviar(c) : 'Destrabar'}
                </button>
              {/each}
            {/snippet}
            {#snippet detalle()}
              <div id="detalle-pendiente-{c.id}" class="flex flex-col items-start gap-[0.625em]">
                <p class="m-0 text-[0.875em] text-tinta-2 tabular-nums" data-testid="datos-{c.id}">{datosComprobante(c)}</p>
                {#if c.rechazo.length > 0}
                  <ul
                    class="m-0 w-full list-none rounded-[0.5714em] bg-error-fondo px-[0.8571em] py-[0.5714em] text-[0.875em] text-error-texto"
                    data-testid="rechazo-{c.id}"
                  >
                    {#each c.rechazo as r, i (i)}
                      <li>ARCA dice ({r.codigo}): {r.mensaje}</li>
                    {/each}
                  </ul>
                {/if}
                {#if c.limiteFecha}<p class="m-0 text-[0.875em] text-tinta-2">Fecha límite: {fechaLimite(c.limiteFecha)}</p>{/if}
                {#if visibles.includes('descartar')}
                  <button
                    type="button"
                    class="boton-fila-peligro inline-flex items-center gap-[0.5em]"
                    aria-label="Descartar · PIN"
                    data-testid="descartar-{c.id}"
                    disabled={ocupado}
                    onclick={() => comenzar('descartar', c)}
                  >
                    <Candado />Descartar
                  </button>
                {/if}
              </div>
            {/snippet}
          </TarjetaPendiente>
        {/each}
      </ul>
    {/if}

    {#if vista === 'avisos' && datos.eventos.some((e) => e.motivo === 'ELEGIR_TRANSFERENCIA')}
      <ElegirTransferencia
        marca={datos}
        {fechaHora}
        alElegir={(texto) => {
          aviso = { texto, error: false }
          void facturacionPendiente.cargar()
        }}
      />
    {/if}

    {#if vista === 'avisos' && datos.eventos.length > 0}
      <ul class="m-0 flex list-none flex-col gap-[0.625em] p-0" data-testid="lista-eventos">
        {#each datos.eventos as e (e.id)}
          {@const p = presentarEvento(e)}
          <TarjetaPendiente
            estado={p.estado}
            simbolo={p.simbolo}
            titulo={e.motivo === 'SIN_PUNTO_VENTA' ? `${e.ventaId !== null ? `Venta ${e.ventaId}` : 'Venta'}: falta un dato para facturar` : p.titulo}
            tonoFrase="neutro"
            frase={e.motivo === 'SIN_PUNTO_VENTA'
              ? `Hay que cargar el punto de venta de ese CUIT en Configuración · ${antiguedad(e.creado, ahora)}`
              : `${e.ventaId !== null ? `Venta ${e.ventaId} · ` : ''}Intentos: ${e.intentos} · ${antiguedad(e.creado, ahora)}`}
            testid="evento-pendiente-{e.id}"
          />
        {/each}
      </ul>
    {/if}

    {#if vista === 'sin' && datos.omitidos.length > 0}
      <ul class="m-0 flex list-none flex-col gap-[0.625em] p-0" data-testid="lista-omitidos">
        {#each datos.omitidos as o (o.eventoId)}
          <TarjetaPendiente
            estado="aviso"
            simbolo="!"
            titulo="{o.ventaId !== null ? `Venta ${o.ventaId}` : 'Venta'} sin factura por falta de cliente"
            tonoFrase="neutro"
            frase="{fechaHora(o.creado)} · {antiguedad(o.creado, ahora)}"
            testid="omitido-{o.eventoId}"
          />
        {/each}
      </ul>
    {/if}
  </div>
{/if}


{#if avisoLector}
  <AvisoLector texto={avisoLector.texto} marca={avisoLector.marca} onCerrar={() => (avisoLector = null)} />
{/if}

{#if consultando}
  <div
    class="fixed inset-0 z-30 flex items-center justify-center bg-velo"
    role="dialog"
    aria-modal="true"
    aria-label="Consultando a ARCA"
    data-testid="consultando-arca"
  >
    <p class="m-0 rounded-modal bg-superficie px-[2em] py-[1.5em] text-center leading-[normal] shadow-modal">
      <span class="block text-[1.375em] font-bold">Consultando a ARCA…</span>
      <span class="nota-gestion mt-[0.25em] block">Puede tardar unos segundos.</span>
    </p>
  </div>
{/if}

{#if flujo}
  {#if flujo.paso === 'pin-leer' || flujo.paso === 'pin'}
    {@const f = flujo}
    <ModalPIN
      accion={(pin) => ejecutarPin(f, pin)}
      alTerminar={(r) => alTerminarPin(f, r)}
      confirmar={f.paso === 'pin' && f.accion === 'reenviar' && !puedeEditarReceptor(f.c)
        ? {
            titulo: '¿Reenviar la nota de crédito?',
            texto: `Se manda de nuevo a ARCA: ${resumenComprobante(f.c)}.`,
            boton: 'Reenviar nota de crédito',
          }
        : undefined}
      motivo={flujo.paso === 'pin-leer' ? MOTIVO_LEER_RECEPTOR : flujo.confirmar ? { para: 'Para destrabar', que: 'la factura' } : MOTIVO_PIN[flujo.accion]}
    />
  {:else if flujo.paso === 'receptor'}
    <ModalReceptorReenvio
      inicial={flujo.receptor}
      editable={puedeEditarReceptor(flujo.c)}
      resumen={resumenComprobante(flujo.c)}
      alSeguir={(r) => {
        if (flujo) {
          flujo.receptor = r
          flujo.paso = 'pin'
        }
      }}
      alCancelar={() => (flujo = null)}
    />
  {:else if flujo.paso === 'motivo'}
    <ModalMotivoPendiente
      titulo={flujo.confirmar ? 'Destrabar la factura' : TITULO_MOTIVO[flujo.accion]}
      detalle={flujo.confirmar ? 'Se vuelve a consultar a ARCA y, si sigue siendo otra, se libera el número para poder mandarla de nuevo o descartarla.' : DETALLE_MOTIVO[flujo.accion]}
      motivoInicial={flujo.motivo}
      peligro={flujo.confirmar || flujo.accion === 'descartar'}
      alSeguir={(m) => {
        if (flujo) {
          flujo.motivo = m
          flujo.paso = 'pin'
        }
      }}
      alCancelar={() => (flujo = null)}
    />
  {:else if flujo.paso === 'conflicto' && flujo.conflicto}
    <ModalConflictoArca conflicto={flujo.conflicto} alLiberar={liberarNumero} alCancelar={() => terminar(null)} />
  {/if}
{/if}
