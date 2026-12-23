<script lang="ts">
  // Renglón «… pide el PIN del Dueño.» de las ventanas de usuarios (lámina H-Usuario-nuevo-y-PIN). Si queda vacío y hace
  // falta, se abre la ventana del PIN de siempre. El lector no escribe acá: lo deshace el detector de la vista (RN-15).
  import CampoPin from '../base/CampoPin.svelte'
  import Icono from '../base/Icono.svelte'

  let { texto, value = $bindable(''), error = '' }: { texto: string; value?: string; error?: string } = $props()
</script>

<div class="flex items-center gap-2.5 rounded-control border border-linea bg-fondo px-2.5 py-2">
  <Icono nombre="candado" tamano={17} class="text-tinta-suave" />
  <span class="min-w-0 flex-1 text-detalle text-tinta-suave">{texto}</span>
  <CampoPin etiqueta="PIN del Dueño" bind:value />
</div>
{#if error}
  <p class="m-0 flex items-center gap-1 text-detalle font-semibold text-error" role="alert"><Icono nombre="atencion" tamano={14} />{error}</p>
{/if}
