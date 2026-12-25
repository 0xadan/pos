<script lang="ts">
  // «Se acabó» (RF-18, RF-30; láminas 0129-1 a -3): anota el producto para el pedido o, ya anotado, dice cuándo y ofrece
  // «Quitar». No agrega nada al ticket ni toma el foco (RN-15). No va en los genéricos de precio libre. T-NUE-136.
  import { textoAnotado, type Anotado } from '../lib/faltantesApi'
  import { faltantes } from '../stores/faltantes.svelte'
  import Boton from './base/Boton.svelte'
  import Estado from './base/Estado.svelte'

  interface Props {
    productoId: number
    nombre: string
    anotado: Anotado | null
    /** Alto de los botones: `renglon` en la búsqueda, `normal` en el pie de una ventana. */
    tamano?: 'renglon' | 'normal'
    class?: string
  }
  let { productoId, nombre, anotado, tamano = 'renglon', class: clase = '' }: Props = $props()

  /** El segundo toque de un doble clic no deshace lo del primero. */
  function tocar(ev: MouseEvent, hacer: (id: number, nombre: string) => Promise<void>): void {
    if (ev.detail <= 1) void hacer(productoId, nombre)
  }
</script>

<!-- El renglón no se entera de ningún toque de acá, tampoco sobre «Anotado hoy»: no agrega nada al ticket. -->
<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
<span class="flex shrink-0 items-center gap-0.5 {clase}" onclick={(ev) => ev.stopPropagation()}>
  {#if anotado}
    <Estado tono="listo" texto={textoAnotado(anotado.anotadoEn)} testid="se-acabo-anotado" />
    <Boton variante="fantasma" {tamano} sinFoco class="px-2!" aria-label="Quitar lo anotado de {nombre}" data-testid="se-acabo-quitar" onclick={(ev) => tocar(ev, faltantes.quitar)}>Quitar</Boton>
  {:else}
    <Boton {tamano} sinFoco class="px-3!" aria-label="Se acabó {nombre}" data-testid="se-acabo" onclick={(ev) => tocar(ev, faltantes.anotar)}>Se acabó</Boton>
  {/if}
</span>
