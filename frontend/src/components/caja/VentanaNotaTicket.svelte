<script lang="ts">
  // Nota en el ticket (N3, desde «Más»): sale al pie del ticket impreso. Sin lámina propia. En la caja Enter y Esc
  // los resuelve teclado/caja.ts, que llama a `confirmar` y a cerrar.
  import { MAX_NOTA_TICKET } from '../../lib/ventaExtraApi'
  import Boton from '../base/Boton.svelte'
  import Ventana from '../base/Ventana.svelte'

  let {
    notaActual = '',
    onGuardar,
    onCerrar,
  }: {
    notaActual?: string
    onGuardar: (nota: string) => Promise<void>
    onCerrar: () => void
  } = $props()

  // svelte-ignore state_referenced_locally
  let texto = $state(notaActual)
  let guardando = $state(false)
  let error = $state<string | null>(null)

  export async function confirmar(): Promise<void> {
    if (guardando) return
    guardando = true
    error = null
    try {
      await onGuardar(texto.trim())
      onCerrar()
    } catch (e) {
      error = e instanceof Error ? e.message : 'No se pudo guardar la nota.'
    } finally {
      guardando = false
    }
  }
</script>

<Ventana titulo="Nota en el ticket" {onCerrar} testid="ventana-nota-ticket">
  <label class="flex flex-col gap-1 text-control font-semibold">
    Sale impresa al pie del ticket
    <input
      type="text"
      maxlength={MAX_NOTA_TICKET}
      bind:value={texto}
      data-foco-inicial
      autocomplete="off"
      class="h-10 rounded-control border border-borde-control bg-superficie px-2.5 text-texto font-medium"
    />
  </label>
  <p class="m-0 text-detalle text-tinta-suave">{texto.length} de {MAX_NOTA_TICKET} letras. Vacía, se borra.</p>
  {#if error}<p class="m-0 text-control font-semibold text-error" role="alert">{error}</p>{/if}
  {#snippet pie()}
    <Boton onclick={onCerrar}>Cancelar</Boton>
    <Boton variante="principal" disabled={guardando} onclick={() => void confirmar()}>Guardar nota</Boton>
  {/snippet}
</Ventana>
