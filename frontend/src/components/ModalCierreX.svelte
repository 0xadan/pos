<script lang="ts">
  // Cierre X (X; RF-20, supuesto 1, ADR 0019; lámina Z-Cierre-X): cómo va el turno sin el efectivo esperado (arqueo
  // ciego, maestro §10). Enter imprime lo mismo que se ve (mismo «hasta»), Esc / Alt+V cierran sin imprimir. Modo MODAL
  // (el lector se ignora).
  import { onMount } from 'svelte'
  import { mensajeError } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteCaja, type CierreX } from '../lib/cajaApi'
  import { textoDesdeApertura } from '../lib/modalesDinero'
  import { api } from '../stores/sesion.svelte'
  import Aviso from './base/Aviso.svelte'
  import ErrorCarga from './base/ErrorCarga.svelte'
  import Boton from './base/Boton.svelte'
  import Ventana from './base/Ventana.svelte'
  import ResumenCierre from './cierre/ResumenCierre.svelte'
  import Cargando from './base/Cargando.svelte'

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

<Ventana
  titulo="Cómo va el turno"
  tituloSufijo={visto ? `Cierre X · ${visto.resumen.operador} · ${textoDesdeApertura(visto.resumen.apertura, new Date())}` : 'Cierre X'}
  idTitulo="titulo-cierre-x"
  tamano="max-w-225"
  alinearPie="libre"
  bind:dialogo
  {onCerrar}
  cerrarDeshabilitado={enviando}
>
  {#if error && visto !== null}
    <Aviso tipo="error" texto={error} rol="alert" />
  {/if}
  {#if error && visto === null && !cargando}
    <ErrorCarga sinFoco mensaje={error} testid="cierre-x-error-carga" onReintentar={() => void cargar()} />
  {:else if cargando}
    <Cargando class="py-6 text-center text-panel" role="status" />
  {:else if visto}
    <ResumenCierre resumen={visto.resumen} />
  {/if}
  {#snippet pie()}
    {#if visto !== null}
      <Boton icono="impresora" sinFoco disabled={cargando} ocupado={enviando} data-testid="cierre-x-imprimir" onclick={() => void confirmar()}>
        {enviando ? 'Imprimiendo…' : 'Imprimir'}
      </Boton>
    {/if}
    <span class="flex-1"></span>
    <Boton sinFoco disabled={enviando} onclick={onCerrar}>Cerrar</Boton>
  {/snippet}
</Ventana>
