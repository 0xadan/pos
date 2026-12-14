<script lang="ts">
  // Facturación pendiente (#/facturacion-pendiente; T-PC3-08, 7.4, RN-19, RN-21, ADR 0028): comprobantes sin CAE,
  // rechazados, trabados o vencidos, eventos en espera o con error y ventas sin factura por falta de receptor.
  // Reenviar, Descartar y Destrabar con PIN del Dueño. Sin atajos propios; el lector se ignora (RN-15).
  import { onMount } from 'svelte'
  import AvisoLector from '../components/AvisoLector.svelte'
  import ModalPIN from '../components/configuracion/ModalPIN.svelte'
  import AvisoGestion from '../components/gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../components/gestion/CabeceraGestion.svelte'
  import EstadoVacio from '../components/gestion/EstadoVacio.svelte'
  import TarjetaPendiente from '../components/pendientes/TarjetaPendiente.svelte'
  import type { MotivoPin } from '../lib/pinGestion'
  import ModalConflictoArca from '../components/pendientes/ModalConflictoArca.svelte'
  import ModalMotivoPendiente from '../components/pendientes/ModalMotivoPendiente.svelte'
  import ModalReceptorReenvio from '../components/pendientes/ModalReceptorReenvio.svelte'
  import { ErrorApi, MENSAJE_GENERICO } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import {
    AVISO_PUNTO_VENTA,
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

  const datos = $derived(facturacionPendiente.estado.datos)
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

  function fechaHora(iso: string): string {
    const d = new Date(iso)
    return Number.isNaN(d.getTime()) ? iso : formatoFechaHora.format(d).replace(', ', ' ')
  }

  function comenzar(accion: AccionPendiente, c: ComprobantePendiente): void {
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

  async function ejecutarPin(pin: string): Promise<void> {
    const f = flujo
    if (f === null) return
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
  }

  function alTerminarPin(r: { hecho: boolean; error?: unknown }): void {
    const f = flujo
    if (f === null) return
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
    reenviar: 'Reenviar',
    descartar: 'Descartar comprobante',
    destrabar: 'Destrabar serie',
  }
  const DETALLE_MOTIVO: Record<AccionPendiente, string> = {
    reenviar: '',
    descartar: 'El comprobante no se vuelve a enviar y queda como descartado.',
    destrabar: 'Se consulta a ARCA si ya tiene este número y se decide qué hacer.',
  }
  // Para qué es el PIN (lienzo PIN, relevamiento 12.2).
  const MOTIVO_PIN: Record<AccionPendiente, MotivoPin> = {
    reenviar: { para: 'Para reenviar', que: 'la factura a ARCA' },
    descartar: { para: 'Para descartar', que: 'el comprobante' },
    destrabar: { para: 'Para destrabar', que: 'la serie' },
  }
  const MOTIVO_LEER_RECEPTOR: MotivoPin = { para: 'Para ver', que: 'los datos del cliente' }
</script>

<CabeceraGestion titulo="Facturación pendiente">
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
<p class="nota-gestion m-0 shrink-0" data-testid="aviso-pv">{DESCRIPCION_PENDIENTES} {AVISO_PUNTO_VENTA}</p>

{#if aviso}
  <AvisoGestion tono={aviso.error ? 'error' : 'exito'} texto={aviso.texto} testid="aviso-pendientes" onCerrar={() => (aviso = null)} />
{/if}
{#if facturacionPendiente.estado.error}
  <AvisoGestion
    tono="error"
    texto={datos === null ? 'No se pudo cargar. Revisá la conexión y tocá Actualizar.' : facturacionPendiente.estado.error}
  />
{/if}

{#if datos === null && facturacionPendiente.estado.cargando}
  <div class="flex min-h-0 flex-1 flex-col rounded-[0.75em] border border-borde bg-superficie">
    <EstadoVacio texto="Cargando…" />
  </div>
{:else if vacio}
  <div class="flex min-h-0 flex-1 flex-col rounded-[0.75em] border border-borde bg-superficie">
    <EstadoVacio
      icono="check"
      texto="No hay nada pendiente."
      ayuda="Todas las ventas cobradas con medio digital tienen su factura."
      testid="pendientes-vacio"
    />
  </div>
{:else if datos}
  <div class="flex min-h-0 flex-1 flex-col gap-[0.625em] overflow-y-auto" data-testid="lista-pendientes">
    {#if datos.comprobantes.length > 0}
      {@render grupo('Comprobantes', '')}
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
            datos={datosComprobante(c)}
            detalleAbierto={abierto}
            testid="comprobante-pendiente-{c.id}"
          >
            {#snippet acciones()}
              {#if puedeReintentar(c) && clientePendientes.reintentar !== undefined}
                <button
                  type="button"
                  class="boton-gestion"
                  disabled={reintentando !== null}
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
                <button type="button" class="boton-gestion-primario" data-testid="{a}-{c.id}" onclick={() => comenzar(a, c)}>
                  {a === 'reenviar' ? textoReenviar(c) : 'Destrabar · PIN'}
                </button>
              {/each}
            {/snippet}
            {#snippet detalle()}
              <div id="detalle-pendiente-{c.id}" class="flex flex-col items-start gap-[0.625em]">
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
                  <button type="button" class="boton-fila-peligro" data-testid="descartar-{c.id}" onclick={() => comenzar('descartar', c)}>
                    Descartar · PIN
                  </button>
                {/if}
              </div>
            {/snippet}
          </TarjetaPendiente>
        {/each}
      </ul>
    {/if}

    {#if datos.eventos.length > 0}
      {@render grupo('Eventos de facturación', '')}
      <ul class="m-0 flex list-none flex-col gap-[0.625em] p-0" data-testid="lista-eventos">
        {#each datos.eventos as e (e.id)}
          {@const p = presentarEvento(e)}
          <TarjetaPendiente
            estado={p.estado}
            simbolo={p.simbolo}
            titulo={p.titulo}
            tonoFrase="neutro"
            frase="{e.ventaId !== null ? `Venta ${e.ventaId} · ` : ''}Intentos: {e.intentos} · {antiguedad(e.creado, ahora)}"
            testid="evento-pendiente-{e.id}"
          />
        {/each}
      </ul>
    {/if}

    {#if datos.omitidos.length > 0}
      {@render grupo('Ventas sin factura', 'No se les hizo la factura porque faltaba el cliente.')}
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

{#snippet grupo(titulo: string, aclaracion: string)}
  <h2 class="m-0 mt-[0.4615em] flex shrink-0 items-baseline gap-[0.9231em] text-[0.8125em] leading-[normal] font-bold tracking-[0.05em] text-tinta-2 uppercase">
    {titulo}
    {#if aclaracion}<span class="text-[1.0769em] font-normal tracking-normal normal-case">{aclaracion}</span>{/if}
  </h2>
{/snippet}

{#if avisoLector}
  <AvisoLector texto={avisoLector.texto} marca={avisoLector.marca} onCerrar={() => (avisoLector = null)} />
{/if}

{#if consultando}
  <div class="fixed inset-0 z-30 flex items-center justify-center bg-velo" role="status" data-testid="consultando-arca">
    <p class="m-0 rounded-modal bg-superficie px-[2em] py-[1.5em] text-center leading-[normal] shadow-modal">
      <span class="block text-[1.375em] font-bold">Consultando a ARCA…</span>
      <span class="nota-gestion mt-[0.25em] block">Puede tardar unos segundos.</span>
    </p>
  </div>
{/if}

{#if flujo}
  {#if flujo.paso === 'pin-leer' || flujo.paso === 'pin'}
    <ModalPIN
      accion={ejecutarPin}
      alTerminar={alTerminarPin}
      motivo={flujo.paso === 'pin-leer' ? MOTIVO_LEER_RECEPTOR : flujo.confirmar ? { para: 'Para liberar', que: 'el número' } : MOTIVO_PIN[flujo.accion]}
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
      titulo={flujo.confirmar ? 'Liberar el número' : TITULO_MOTIVO[flujo.accion]}
      detalle={flujo.confirmar ? 'Se vuelve a consultar a ARCA y, si sigue distinto, se libera el número.' : DETALLE_MOTIVO[flujo.accion]}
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
