<script lang="ts">
  // Los cuatro pasos del importador (F-Importar-*): hecho (verde con tilde), actual (azul) y por venir.
  import Icono from '../../base/Icono.svelte'

  let { paso, class: clase = '' }: { paso: number; class?: string } = $props()
  const NOMBRES = ['Archivo', 'Columnas', 'Revisar', 'Resumen']
</script>

<ol class="m-0 flex list-none flex-wrap items-center gap-2 p-0 {clase}" aria-label="Pasos">
  {#each NOMBRES as nombre, i (nombre)}
    {@const n = i + 1}
    <li class="flex items-center gap-2" aria-current={n === paso ? 'step' : undefined}>
      {#if i > 0}<span aria-hidden="true" class="h-px w-10 max-lg:w-4 {n <= paso ? 'bg-listo' : 'bg-linea'}"></span>{/if}
      <span
        class="flex size-6 shrink-0 items-center justify-center rounded-full text-minimo font-bold {n < paso
          ? 'bg-listo text-white'
          : n === paso
            ? 'bg-azul text-white'
            : 'border-[1.5px] border-borde-control text-tinta-suave'}"
      >
        {#if n < paso}<Icono nombre="listo" tamano={14} grosor={2.6} />{:else}{n}{/if}
      </span>
      <span class="text-control whitespace-nowrap {n === paso ? 'font-bold' : 'text-tinta-suave'}">{nombre}</span>
    </li>
  {/each}
</ol>
