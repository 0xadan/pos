<script lang="ts">
  // Vista de caja (decisión 11 de T-PC1-09; git mv de Inicio.svelte). Sin
  // turno dice «Sin turno abierto» y ofrece F (tecla o botón); el modal no se
  // abre solo (C5). Con turno muestra fondo, apertura, quién abrió y en qué
  // caja. Si otra pantalla ya abrió (409), lo avisa y pasa al resumen. La
  // venta llega en T-PC1-10. Enlaces a las pantallas de prueba de T-PC1-08.
  // F4 ronda 1: el aviso se cierra con Esc o tocándolo; si no se pudo leer el
  // turno, Enter o F reintentan; con la apertura en vuelo el modal no se cierra.
  import { onMount } from 'svelte'
  import IndicadorConexion from '../components/IndicadorConexion.svelte'
  import ModalFondoFijo from '../components/ModalFondoFijo.svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { formatearPantalla, parsearCentavos } from '../lib/dinero'
  import { accionCaja } from '../teclado/caja'
  import { conexion } from '../stores/conexion.svelte'
  import { sesion } from '../stores/sesion.svelte'
  import { turno } from '../stores/turno.svelte'

  const TXT_ILEGIBLE = 'Ingresá un importe válido'

  const fechaHora = new Intl.DateTimeFormat('es-AR', {
    timeZone: 'America/Argentina/Buenos_Aires',
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })

  let modalAbierto = $state(false)
  let texto = $state('')
  let errorModal: string | null = $state(null)
  let aviso: string | null = $state(null)

  onMount(() => {
    void turno.cargar()
  })

  function abrirModal(): void {
    texto = ''
    errorModal = null
    aviso = null
    modalAbierto = true
  }

  function cerrarModal(): void {
    if (turno.estado.enviando) return
    modalAbierto = false
    errorModal = null
  }

  async function confirmar(): Promise<void> {
    if (turno.estado.enviando) return
    const centavos = parsearCentavos(texto)
    if (centavos === null) {
      errorModal = TXT_ILEGIBLE
      return
    }
    errorModal = null
    try {
      await turno.abrir(centavos)
      modalAbierto = false
    } catch (e) {
      if (e instanceof ErrorApi && e.codigo === 'turno_abierto') {
        aviso = e.message
        modalAbierto = false
      } else if (e instanceof ErrorApi) {
        errorModal = e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
      } else {
        errorModal = MENSAJE_GENERICO
      }
    }
  }

  function alTeclear(ev: KeyboardEvent): void {
    const accion = accionCaja(ev, {
      turno: turno.estado.carga,
      modalAbierto,
      enviando: turno.estado.enviando,
      aviso: aviso !== null,
    })
    if (accion === 'ninguna') return
    ev.preventDefault()
    if (accion === 'abrir_modal') abrirModal()
    else if (accion === 'cancelar') cerrarModal()
    else if (accion === 'reintentar') void turno.cargar()
    else if (accion === 'cerrar_aviso') aviso = null
    else void confirmar()
  }
</script>

<svelte:window onkeydown={alTeclear} />

<header class="flex items-center justify-between bg-white px-6 py-3 shadow">
  <span class="text-lg font-semibold">{sesion.dispositivo?.nombre ?? ''}</span>
  <IndicadorConexion estado={conexion.estado} />
</header>
<section class="mx-auto mt-16 max-w-xl text-center">
  <h1 class="text-3xl font-bold">Caja</h1>

  {#if aviso}
    <div class="mt-6" role="alert">
      <button
        type="button"
        class="w-full rounded-lg bg-amber-50 px-4 py-3 text-lg font-medium text-amber-800"
        tabindex="-1"
        onclick={() => (aviso = null)}
      >
        {aviso} <span class="text-base font-normal text-amber-700">Cerrar (Esc)</span>
      </button>
    </div>
  {/if}

  {#if turno.estado.carga === 'abierto' && turno.estado.turno}
    {@const t = turno.estado.turno}
    <dl class="mt-8 grid grid-cols-2 gap-x-6 gap-y-3 rounded-xl bg-white p-6 text-left text-lg shadow" data-testid="resumen-turno">
      <dt class="text-slate-600">Fondo fijo</dt>
      <dd class="text-right text-2xl font-bold">{formatearPantalla(t.fondoFijoCentavos)}</dd>
      <dt class="text-slate-600">Apertura</dt>
      <dd class="text-right">{fechaHora.format(new Date(t.apertura))}</dd>
      <dt class="text-slate-600">Abrió</dt>
      <dd class="text-right">{t.usuario.nombre}</dd>
      <dt class="text-slate-600">Pantalla</dt>
      <dd class="text-right">{t.dispositivo.nombre}</dd>
    </dl>
    <p class="mt-6 text-slate-600">La venta llega en la próxima versión.</p>
  {:else if turno.estado.carga === 'sin_turno'}
    <p class="mt-8 text-2xl">Sin turno abierto</p>
    <button
      type="button"
      class="mt-6 rounded-lg bg-slate-900 px-6 py-4 text-xl font-semibold text-white"
      tabindex="-1"
      onclick={abrirModal}
    >
      Abrir turno (F)
    </button>
  {:else if turno.estado.carga === 'error'}
    <p class="mt-8 text-xl text-red-700">No se pudo saber si la caja está abierta.</p>
    <button type="button" class="mt-4 rounded-lg px-4 py-3 text-lg underline" tabindex="-1" onclick={() => void turno.cargar()}>
      Reintentar (Enter)
    </button>
  {:else}
    <p class="mt-8 text-lg text-slate-600">Cargando…</p>
  {/if}

  <nav class="mt-10 flex justify-center gap-6 text-slate-600">
    <a class="underline" href="#/prueba-ram" tabindex="-1">Prueba de memoria</a>
    <a class="underline" href="#/prueba-teclas" tabindex="-1">Prueba de teclas</a>
  </nav>
</section>

{#if modalAbierto}
  <ModalFondoFijo
    bind:texto
    error={errorModal}
    enviando={turno.estado.enviando}
    onConfirmar={() => void confirmar()}
    onCancelar={cerrarModal}
    onEditar={() => (errorModal = null)}
  />
{/if}
