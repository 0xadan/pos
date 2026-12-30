<script lang="ts" generics="T extends string | number">
  import Icono from '../base/Icono.svelte'
  // Paso del cobro con radios en tarjetas (lienzo K-Negocio y K-Rubro): el elegido con fondo, barra azul a la
  // izquierda y «Sugerida» como palabra. Radios nativos: las flechas cambian solas.
  interface Opcion {
    id: T
    nombre: string
    detalle?: string
    aviso?: string
    sugerida?: boolean
    testid?: string
  }
  interface Props {
    opciones: readonly Opcion[]
    elegido: T | null
    onElegir: (id: T) => void
    /** Nombre accesible del grupo. */
    etiqueta: string
    /** Las tarjetas una al lado de la otra (dos opciones cortas). */
    horizontal?: boolean
  }
  const { opciones, elegido, onElegir, etiqueta, horizontal = false }: Props = $props()
  const grupo = $props.id()
</script>

<div role="radiogroup" aria-label={etiqueta} class={horizontal ? 'flex gap-2 [&>label]:min-w-0 [&>label]:flex-1' : 'flex flex-col gap-1.5'}>
  {#each opciones as o (o.id)}
    {@const si = o.id === elegido}
    <label
      class="flex min-h-12.5 cursor-pointer items-center gap-2.5 rounded-control border px-3 py-1.5 has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-azul {si
        ? 'border-azul bg-azul-claro shadow-[inset_4px_0_0_var(--color-azul)]'
        : 'border-borde-control bg-superficie hover:bg-azul-muy-claro'}"
    >
      <input
        type="radio"
        name={grupo}
        value={o.id}
        data-opcion={o.id}
        data-testid={o.testid}
        checked={si}
        onchange={() => onElegir(o.id)}
        class="sin-aro m-0 size-4 shrink-0 cursor-pointer appearance-none rounded-full border-[1.5px] border-borde-control bg-superficie checked:border-[5px] checked:border-azul"
      />
      <span class="min-w-0 flex-1">
        <b class="block leading-[1.25]">{o.nombre}</b>
        {#if o.detalle}<span class="block text-detalle text-tinta-suave">{o.detalle}</span>{/if}
        {#if o.aviso}<span class="mt-0.5 flex items-center gap-1.5 text-control font-bold text-atencion"><Icono nombre="atencion" tamano={15} />{o.aviso}</span>{/if}
      </span>
      {#if o.sugerida}
        <span class="shrink-0 rounded-etiqueta border border-azul bg-superficie px-1.5 text-minimo font-bold text-azul">Sugerida</span>
      {/if}
    </label>
  {/each}
</div>
