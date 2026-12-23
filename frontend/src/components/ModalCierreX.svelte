<script lang="ts">
  // Cierre X (X; RF-20, supuesto 1, ADR 0019; lámina Z-Cierre-X): cómo va el turno sin el efectivo esperado (arqueo
  // ciego, maestro §10). Enter imprime lo mismo que se ve (mismo «hasta»), Esc / Alt+V cierran sin imprimir. Modo MODAL
  // (el lector se ignora).
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteCaja, type CierreX } from '../lib/cajaApi'
  import { api } from '../stores/sesion.svelte'
  import Aviso from './base/Aviso.svelte'
  import Boton from './base/Boton.svelte'
  import Ventana from './base/Ventana.svelte'
  import ResumenCierre from './cierre/ResumenCierre.svelte'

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
  const hora = new Intl.DateTimeFormat('es-AR', { timeZone: 'America/Argentina/Buenos_Aires', hour: '2-digit', minute: '2-digit', hour12: false })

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

<Ventana
  titulo="Cómo va el turno"
  tituloSufijo={visto ? `Cierre X · ${visto.resumen.operador} · desde las ${hora.format(new Date(visto.resumen.apertura))}` : 'Cierre X'}
  idTitulo="titulo-cierre-x"
  tamano="max-w-225"
  alinearPie="libre"
  bind:dialogo
  {onCerrar}
  cerrarDeshabilitado={enviando}
>
  {#if error}
    <Aviso tipo="error" texto={error} rol="alert" />
  {/if}
  {#if cargando}
    <p class="m-0 py-6 text-center text-panel text-tinta-suave" role="status">Cargando…</p>
  {:else if visto}
    <ResumenCierre resumen={visto.resumen}>
      {#snippet derecha()}
        <p class="m-0 text-detalle text-tinta-suave">Acá no se muestra cuánto efectivo debería haber ni la diferencia: eso sale al contar y cerrar. No cierra el turno.</p>
      {/snippet}
    </ResumenCierre>
  {/if}
  {#snippet pie()}
    <Boton icono="impresora" sinFoco disabled={enviando || cargando} data-testid="cierre-x-imprimir" onclick={() => void confirmar()}>
      {enviando ? 'Imprimiendo…' : visto === null && !cargando ? 'Reintentar' : 'Imprimir'}
    </Boton>
    <span class="flex-1"></span>
    <Boton variante="principal" sinFoco disabled={enviando} onclick={onCerrar}>Cerrar</Boton>
  {/snippet}
</Ventana>
