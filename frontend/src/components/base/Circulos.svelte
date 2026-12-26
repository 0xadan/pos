<script lang="ts" generics="T extends string | number">
  // Una entre varias, con detalle (S2): radios nativos con el dibujo del sistema.
  interface Props {
    opciones: readonly { id: T; nombre: string; detalle?: string; deshabilitado?: boolean }[]
    elegido: T | null
    onElegir: (id: T) => void
    /** Título del grupo (`legend`). */
    rotulo: string
    rotuloOculto?: boolean
    horizontal?: boolean
    deshabilitado?: boolean
    testid?: string
    class?: string
  }
  let { opciones, elegido, onElegir, rotulo, rotuloOculto = false, horizontal = false, deshabilitado = false, testid, class: clase = '' }: Props = $props()
  const grupo = $props.id()
</script>

<fieldset class="m-0 min-w-0 border-0 p-0 {clase}" data-testid={testid} disabled={deshabilitado}>
  <legend class={rotuloOculto ? 'sr-only' : 'mb-0.5 p-0 text-minimo font-semibold text-tinta-suave'}>{rotulo}</legend>
  <div class={horizontal ? 'flex flex-wrap gap-x-5.5 gap-y-1' : 'flex flex-col'}>
    {#each opciones as o (o.id)}
      <label class="flex min-h-7.5 cursor-pointer items-center gap-2 text-control has-disabled:cursor-default has-disabled:opacity-45">
        <input
          type="radio"
          name={grupo}
          value={o.id}
          checked={o.id === elegido}
          disabled={o.deshabilitado}
          data-testid={testid ? `${testid}-${o.id}` : undefined}
          onchange={() => onElegir(o.id)}
          class="m-0 size-4 shrink-0 cursor-pointer appearance-none rounded-full border-[1.5px] border-borde-control bg-superficie checked:border-[5px] checked:border-azul"
        />
        <span class="min-w-0">{o.nombre}</span>
        {#if o.detalle}<span class="text-detalle text-tinta-suave">{o.detalle}</span>{/if}
      </label>
    {/each}
  </div>
</fieldset>
