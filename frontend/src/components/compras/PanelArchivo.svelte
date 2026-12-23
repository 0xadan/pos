<script lang="ts">
  // «La foto» / «La lista»: lo que se mandó a leer, a la izquierda de la espera y de la revisión (Q-Boleta-leyendo,
  // Q-Boleta-revisar, Q-Lista-revisar). La imagen se muestra con su `data:` (la CSP no admite blob:); un PDF, o una
  // lectura sin archivo en esta PC, como una hoja con su nombre.
  import Panel from '../base/Panel.svelte'

  interface Props {
    titulo: string
    /** `data:` URL de la imagen; null = no hay vista. */
    imagen: string | null
    nombre: string
    detalle?: string
    class?: string
    testid?: string
  }
  let { titulo, imagen, nombre, detalle, class: clase = 'w-100 max-[1599px]:w-60 max-[1279px]:w-40', testid }: Props = $props()
  const RENGLONES = [60, 40, 85, 80, 78, 82, 70, 76, 50, 30]
</script>

<Panel {titulo} {testid} class="shrink-0 {clase}">
  <div class="flex min-h-0 flex-1 items-center justify-center overflow-hidden rounded-control border border-linea bg-fondo">
    {#if imagen !== null}
      <img class="size-full object-contain" src={imagen} alt="Foto de la boleta" data-testid="boleta-foto-vista" />
    {:else}
      <div class="flex h-[86%] w-[62%] min-w-0 flex-col gap-3 border border-apagado-borde bg-superficie px-3.5 py-4.5">
        <b class="truncate text-minimo text-tinta-suave">{nombre}</b>
        {#if detalle}<span class="text-minimo text-tinta-suave">{detalle}</span>{/if}
        {#each RENGLONES as ancho, i (i)}<span aria-hidden="true" class="h-1.5 shrink-0 rounded-[0.125rem] bg-apagado-borde" style="width: {ancho}%"></span>{/each}
      </div>
    {/if}
  </div>
</Panel>
