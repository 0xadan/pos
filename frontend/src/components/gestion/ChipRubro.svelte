<script lang="ts">
  // Rubro de una fila de lista (dibujo Almacén, Productos): píldora con el tinte del rubro y un cuadradito de su
  // color; el nombre siempre acompaña al color (guía §1). Un rubro sin color propio usa el neutro.
  import { clasesRubro } from '../../lib/rubros'

  let { nombre }: { nombre: string } = $props()
  const c = $derived(clasesRubro(nombre))
</script>

{#if nombre}
  <span class="inline-flex max-w-full items-center gap-[0.5em] rounded-full px-[0.8em] py-[0.3em] text-[0.9375em] leading-[normal] font-semibold {c.tinte}">
    <span aria-hidden="true" class="size-[0.625em] shrink-0 rounded-[0.1875em] {c.punto}"></span><span class="truncate">{nombre}</span>
  </span>
{/if}
