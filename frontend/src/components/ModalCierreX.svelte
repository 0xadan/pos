<script lang="ts">
  // Cierre X (X; RF-20, supuesto 1, ADR 0019): movimientos y totales del turno
  // sin el efectivo esperado (arqueo ciego, maestro §10). Enter imprime lo mismo
  // que se ve (mismo «hasta»), Esc / Alt+V cierran sin imprimir. Modo MODAL (el
  // lector se ignora). Plan T-PC1-18, tanda 3. T-DIS-04 (relevamiento §20.1): el
  // marco del Z (980×660) con las tarjetas, sin «Debería haber».
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteCaja, type CierreX } from '../lib/cajaApi'
  import { api } from '../stores/sesion.svelte'
  import MarcoModal from './marco/MarcoModal.svelte'
  import ResumenCierre from './ResumenCierre.svelte'

  let {
    onImpreso,
    onEnviandoChange,
    onCerrar,
  }: {
    onImpreso: () => void
    onEnviandoChange?: (enviando: boolean) => void
    onCerrar: () => void
  } = $props()

  const caja = crearClienteCaja(api)
  const audio = crearAudioWeb()

  let dialogo: HTMLDivElement | undefined = $state()
  let visto = $state<CierreX | null>(null)
  let cargando = $state(true)
  let enviando = $state(false)
  let error = $state<string | null>(null)

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  async function cargar(): Promise<void> {
    cargando = true
    error = null
    try {
      visto = await caja.cierreX({ imprimir: false })
    } catch (e) {
      audio.error()
      error = mensajeError(e)
    } finally {
      cargando = false
    }
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    dialogo?.focus()
    void cargar()
    return () => {
      onEnviandoChange?.(false)
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  export async function confirmar(): Promise<void> {
    if (enviando || cargando) return
    if (visto === null) {
      await cargar()
      return
    }
    enviando = true
    onEnviandoChange?.(true)
    error = null
    try {
      await caja.cierreX({ imprimir: true, hasta: visto.hasta })
      onImpreso()
    } catch (e) {
      audio.error()
      error = mensajeError(e)
    } finally {
      enviando = false
      onEnviandoChange?.(false)
    }
  }
</script>

<MarcoModal
  titulo="Cómo va el turno"
  idTitulo="titulo-cierre-x"
  tamano="h-[41.25em] max-w-[61.25em]"
  bind:dialogo
  {onCerrar}
  cerrarDeshabilitado={enviando}
>
  {#if error}
    <p class="shrink-0 rounded-[0.75em] bg-error-fondo px-[1em] py-[0.75em] font-semibold text-error-texto" role="alert">{error}</p>
  {/if}
  {#if cargando}
    <p class="py-[1.5em] text-center text-[1.125em] text-tinta-2">Cargando…</p>
  {:else if visto}
    <ResumenCierre resumen={visto.resumen}>
      {#snippet entre()}
        <p class="nota-modal shrink-0">No cierra el turno.</p>
      {/snippet}
    </ResumenCierre>
  {/if}
  {#snippet pie()}
    <button type="button" class="boton-primario" tabindex="-1" disabled={enviando || cargando} onclick={() => void confirmar()}>
      {enviando ? 'Imprimiendo…' : visto === null && !cargando ? 'Reintentar' : 'Imprimir'}
    </button>
  {/snippet}
</MarcoModal>
