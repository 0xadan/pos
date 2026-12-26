<script lang="ts">
  // Rubro como cuadrado de color con letra. Solo en el ticket, los productos rápidos y las listas de productos.
  import { etiquetaDeRubro } from './rubro'

  interface Props {
    rubro: string
    /** Lado en px de lámina: 16 (ficha), 18 (listas, rápidos) o 20 (ticket). */
    tamano?: 16 | 18 | 20
    class?: string
  }
  let { rubro, tamano = 20, class: clase = '' }: Props = $props()
  const e = $derived(etiquetaDeRubro(rubro))
  const LADO = { 16: 'size-4', 18: 'size-4.5', 20: 'size-5' }
</script>

<span role="img" aria-label={rubro} title={rubro} class="inline-flex shrink-0 items-center justify-center rounded-etiqueta text-minimo font-extrabold text-white {LADO[tamano]} {e.fondo} {clase}"
  >{e.letra}</span
>
