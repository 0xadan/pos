<script lang="ts">
  // El recuadro punteado de «Subir un modelo» (lámina P-Modelo-subir): nombre y tamaño del archivo elegido, arrastrar
  // otro o «Elegir archivo». Solo entrega el archivo: la revisión es del que lo usa.
  import Boton from '../base/Boton.svelte'

  interface Props {
    archivo: File | null
    /** data-testid del `<input type="file">` y del botón. */
    testidEntrada: string
    testidElegir: string
    testidNombre: string
    etiquetaEntrada: string
    onArchivo: (f: File) => void
    botonElegir?: HTMLElement
  }
  let { archivo, testidEntrada, testidElegir, testidNombre, etiquetaEntrada, onArchivo, botonElegir = $bindable() }: Props = $props()

  let selector = $state<HTMLInputElement>()
  let encima = $state(false)
  const peso = (n: number): string => (n < 1024 ? `${n} B` : `${Math.round(n / 1024)} KB`)
</script>

<input
  bind:this={selector}
  type="file"
  accept=".svg,image/svg+xml"
  class="sr-only"
  tabindex="-1"
  aria-label={etiquetaEntrada}
  data-testid={testidEntrada}
  onchange={(ev) => {
    const f = ev.currentTarget.files?.[0]
    ev.currentTarget.value = ''
    if (f !== undefined) onArchivo(f)
  }}
/>
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div
  class="flex shrink-0 flex-col items-center gap-1 rounded-control border border-dashed border-borde-control p-3.5 text-center text-control text-tinta-suave {encima ? 'bg-azul-muy-claro' : ''}"
  ondragover={(ev) => {
    ev.preventDefault()
    encima = true
  }}
  ondragleave={() => (encima = false)}
  ondrop={(ev) => {
    ev.preventDefault()
    encima = false
    const f = ev.dataTransfer?.files?.[0]
    if (f !== undefined) onArchivo(f)
  }}
>
  <span class="max-w-full truncate" data-testid={testidNombre}>
    {#if archivo === null}Un archivo SVG de 576 de ancho, en blanco y negro{:else}<b class="text-tinta">{archivo.name}</b> · {peso(archivo.size)}{/if}
  </span>
  <span class="flex flex-wrap items-center justify-center gap-1.5">
    {archivo === null ? 'Arrastralo acá o' : 'Arrastrá otro archivo o'}
    <Boton bind:elemento={botonElegir} tamano="renglon" data-testid={testidElegir} onclick={() => selector?.click()}>Elegir archivo</Boton>
  </span>
</div>
