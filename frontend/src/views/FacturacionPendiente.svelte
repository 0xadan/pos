<script lang="ts">
  // Facturación pendiente (#/facturacion-pendiente; T-PC3-08, 7.4, RN-19, RN-21, ADR 0028): comprobantes sin CAE,
  // rechazados, trabados o vencidos, eventos en espera o con error y ventas sin factura por falta de receptor.
  // Reenviar, Descartar y Destrabar con PIN del Dueño. Sin atajos propios; el lector se ignora (RN-15).
  import { onMount } from 'svelte'
  import AvisoLector from '../components/AvisoLector.svelte'
  import ModalPIN from '../components/configuracion/ModalPIN.svelte'
  import type { MotivoPin } from '../lib/pinGestion'
  import ModalConflictoArca from '../components/pendientes/ModalConflictoArca.svelte'
  import ModalMotivoPendiente from '../components/pendientes/ModalMotivoPendiente.svelte'
  import ModalReceptorReenvio from '../components/pendientes/ModalReceptorReenvio.svelte'
  import { ErrorApi, MENSAJE_GENERICO } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { formatearPantalla } from '../lib/dinero'
  import {
    AVISO_PUNTO_VENTA,
    accionesVisibles,
    antiguedad,
    nombreTipoCbte,
    numeroComprobante,
    puedeEditarReceptor,
    textoEvento,
    textoMotivo,
    textoResultadoDestrabe,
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
  const BOTON = 'min-h-11 rounded-lg px-4 py-2 font-semibold'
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
    return Number.isNaN(d.getTime()) ? iso : formatoFechaHora.format(d)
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
  const TEXTO_ACCION: Record<AccionPendiente, string> = { reenviar: 'Reenviar', descartar: 'Descartar', destrabar: 'Destrabar' }
  // Para qué es el PIN (lienzo PIN, relevamiento 12.2).
  const MOTIVO_PIN: Record<AccionPendiente, MotivoPin> = {
    reenviar: { para: 'Para reenviar', que: 'la factura a ARCA' },
    descartar: { para: 'Para descartar', que: 'el comprobante' },
    destrabar: { para: 'Para destrabar', que: 'la serie' },
  }
  const MOTIVO_LEER_RECEPTOR: MotivoPin = { para: 'Para ver', que: 'los datos del cliente' }
</script>

<section class="pb-[1.5em]">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <h1 class="text-3xl font-bold text-slate-900">Facturación pendiente</h1>
    <button
      type="button"
      class="{BOTON} bg-slate-900 text-white hover:bg-slate-800 disabled:opacity-60"
      disabled={facturacionPendiente.estado.cargando}
      data-testid="actualizar-pendientes"
      onclick={() => void facturacionPendiente.cargar()}
    >
      {facturacionPendiente.estado.cargando ? 'Actualizando…' : 'Actualizar'}
    </button>
  </div>
  <p class="mt-2 text-slate-600" data-testid="aviso-pv">{AVISO_PUNTO_VENTA}</p>

  {#if aviso}
    <p
      class="mt-4 rounded-xl px-4 py-3 font-medium {aviso.error ? 'bg-red-50 text-red-700' : 'bg-green-50 text-green-800'}"
      role={aviso.error ? 'alert' : 'status'}
      data-testid="aviso-pendientes"
    >
      {aviso.texto}
    </p>
  {/if}
  {#if facturacionPendiente.estado.error}
    <p class="mt-4 rounded-xl bg-red-50 px-4 py-3 font-medium text-red-700" role="alert">
      {datos === null ? 'No se pudo cargar. Revisá la conexión y tocá Actualizar.' : facturacionPendiente.estado.error}
    </p>
  {/if}

  {#if datos === null && facturacionPendiente.estado.cargando}
    <p class="mt-8 text-center text-slate-500">Cargando…</p>
  {:else if vacio}
    <p class="mt-8 rounded-xl bg-white px-4 py-8 text-center text-lg text-slate-600 shadow" data-testid="pendientes-vacio">No hay nada pendiente.</p>
  {/if}

  {#if datos && datos.comprobantes.length > 0}
    <h2 class="mt-8 text-xl font-bold text-slate-900">Comprobantes</h2>
    <ul class="mt-3 space-y-3" data-testid="lista-comprobantes">
      {#each datos.comprobantes as c (c.id)}
        <li class="rounded-xl bg-white p-4 shadow {c.alerta ? 'border-l-4 border-red-500' : ''}" data-testid="comprobante-pendiente-{c.id}">
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div>
              <p class="text-lg font-bold text-slate-900">
                {nombreTipoCbte(c.tipoCbte)} {numeroComprobante(c.puntoVenta, c.numero)} · {formatearPantalla(c.montoCentavos)}
              </p>
              <p class="font-semibold {c.motivo === 'RECHAZADO' || c.motivo === 'VENCIDO' ? 'text-red-700' : 'text-amber-800'}" data-testid="motivo-{c.id}">
                {textoMotivo(c.motivo)}
              </p>
              <p class="mt-1 text-sm text-slate-600">
                CUIT {c.cuit} · Punto de venta {c.puntoVenta}{#if c.ventaId !== null} · Venta {c.ventaId}{/if} · {antiguedad(c.creado, ahora)}
                · Intentos: {c.intentos}
              </p>
              <p class="text-sm text-slate-600">
                Cliente: {c.receptor.docTipo === 80 ? 'CUIT' : c.receptor.docTipo === 86 ? 'CUIL' : 'DNI'} {c.receptor.docNroEnmascarado}
              </p>
              {#if c.limiteFecha}<p class="text-sm text-slate-600">Fecha límite: {c.limiteFecha.split('-').reverse().join('/')}</p>{/if}
            </div>
            <div class="flex flex-wrap gap-2">
              {#each accionesVisibles(c) as a (a)}
                <button
                  type="button"
                  class="{BOTON} {a === 'descartar' ? 'border border-red-300 text-red-800 hover:bg-red-50' : 'bg-slate-900 text-white hover:bg-slate-800'}"
                  data-testid="{a}-{c.id}"
                  onclick={() => comenzar(a, c)}
                >
                  {TEXTO_ACCION[a]}
                </button>
              {/each}
            </div>
          </div>
          {#if c.rechazo.length > 0}
            <ul class="mt-3 rounded-lg bg-red-50 px-3 py-2 text-sm text-red-900" data-testid="rechazo-{c.id}">
              {#each c.rechazo as r, i (i)}
                <li>ARCA dice ({r.codigo}): {r.mensaje}</li>
              {/each}
            </ul>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}

  {#if datos && datos.eventos.length > 0}
    <h2 class="mt-8 text-xl font-bold text-slate-900">Eventos de facturación</h2>
    <ul class="mt-3 space-y-3" data-testid="lista-eventos">
      {#each datos.eventos as e (e.id)}
        <li class="rounded-xl bg-white p-4 shadow {e.alerta ? 'border-l-4 border-red-500' : ''}" data-testid="evento-pendiente-{e.id}">
          <p class="font-bold text-slate-900">{textoEvento(e.motivo)}</p>
          <p class="text-sm text-slate-600">
            {#if e.ventaId !== null}Venta {e.ventaId} · {/if}Intentos: {e.intentos} · {antiguedad(e.creado, ahora)}
          </p>
        </li>
      {/each}
    </ul>
  {/if}

  {#if datos && datos.omitidos.length > 0}
    <h2 class="mt-8 text-xl font-bold text-slate-900">Ventas sin factura</h2>
    <p class="text-sm text-slate-600">No se les hizo la factura porque faltaba el cliente.</p>
    <ul class="mt-3 space-y-3" data-testid="lista-omitidos">
      {#each datos.omitidos as o (o.eventoId)}
        <li class="rounded-xl bg-white p-4 shadow {o.alerta ? 'border-l-4 border-red-500' : ''}" data-testid="omitido-{o.eventoId}">
          <p class="font-bold text-slate-900">{o.ventaId !== null ? `Venta ${o.ventaId}` : 'Venta'} sin factura por falta de cliente</p>
          <p class="text-sm text-slate-600">{fechaHora(o.creado)} · {antiguedad(o.creado, ahora)}</p>
        </li>
      {/each}
    </ul>
  {/if}
</section>

{#if avisoLector}
  <AvisoLector texto={avisoLector.texto} marca={avisoLector.marca} onCerrar={() => (avisoLector = null)} />
{/if}

{#if consultando}
  <div class="fixed inset-0 z-30 flex items-center justify-center bg-slate-900/50" role="status" data-testid="consultando-arca">
    <p class="rounded-xl bg-white px-8 py-6 text-center shadow-xl">
      <span class="block text-2xl font-bold">Consultando a ARCA…</span>
      <span class="mt-1 block text-base font-normal text-slate-600">Puede tardar unos segundos.</span>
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
      textoBoton="Seguir"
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
