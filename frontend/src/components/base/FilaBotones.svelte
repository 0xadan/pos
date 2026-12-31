<script lang="ts" generics="T extends string">
  // Elegir una entre pocas, a la vista (S2). `unida`: botones pegados (Efectivo / Transferencia…); `pildoras`: filtros
  // redondos (Todos / Pesables…); `sueltas`: botones separados. `role="radiogroup"` por defecto; con
  // `semantica="pestanas"` es `tablist`/`tab` (cuando cambia lo que se ve abajo dentro de una ventana). Las flechas
  // mueven la elección cuando el grupo toma el foco; con `flechas`, ← → también desde un campo (teclado/flechas).
  import { elegirConFlecha, moverEnFila } from '../../teclado/flechas'
  import Icono from './Icono.svelte'
  import type { NombreIcono } from './iconos'

  interface Props {
    opciones: readonly { id: T; nombre: string; icono?: NombreIcono; atajo?: string; deshabilitado?: boolean }[]
    elegido: T | null
    onElegir: (id: T) => void
    /** Nombre accesible del grupo. */
    etiqueta: string
    variante?: 'unida' | 'pildoras' | 'sueltas'
    semantica?: 'radio' | 'pestanas'
    /** Reparte el ancho entre las opciones. */
    estirar?: boolean
    /** Al lado de un `Campo`: los botones unidos toman su alto (34) en lugar de 36. */
    altoCampo?: boolean
    deshabilitado?: boolean
    /** data-testid del grupo; cada opción lleva `{testid}-{id}`. */
    testid?: string
    /** No toman el foco (caja y ventanas donde el cursor sigue en un campo). */
    sinFoco?: boolean
    /** El cursor sigue en un campo: ← → eligen igual, con el campo vacío o el cursor en la punta. Una fila por ventana. */
    flechas?: boolean
    /** Con `sinFoco`, igual se llega con Tab (y ahí las flechas la mueven); el mouse no saca el cursor del campo. */
    conTab?: boolean
    /** El mismo `tabindex` para todas en lugar de un solo Tab por grupo. */
    tabFijo?: 0 | -1
    class?: string
  }
  let {
    opciones,
    elegido,
    onElegir,
    etiqueta,
    variante = 'unida',
    semantica = 'radio',
    estirar = false,
    altoCampo = false,
    deshabilitado = false,
    testid,
    sinFoco = false,
    flechas = false,
    conTab = false,
    tabFijo,
    class: clase = '',
  }: Props = $props()

  const FORMA = {
    unida: '-ml-px h-9 border px-3 text-control first:ml-0',
    pildoras: 'h-6.5 rounded-full border px-2.25 text-detalle',
    sueltas: 'h-9 rounded-control border px-3 text-control',
  }
  const CONTENEDOR = { unida: 'flex', pildoras: 'flex flex-wrap gap-1', sueltas: 'flex flex-wrap gap-2' }

  // Un solo Tab para todo el grupo: la elegida (o la primera).
  const enfocable = $derived(elegido !== null && opciones.some((o) => o.id === elegido) ? elegido : opciones[0]?.id)

  let grupo = $state<HTMLDivElement>()
</script>

<svelte:window onkeydown={flechas ? (ev) => elegirConFlecha(ev, grupo) : undefined} />

<div
  bind:this={grupo}
  class="min-w-0 {CONTENEDOR[variante]} {clase}"
  role={semantica === 'radio' ? 'radiogroup' : 'tablist'}
  aria-label={etiqueta}
  data-testid={testid}
  onkeydown={moverEnFila}
>
  {#each opciones as o (o.id)}
    {@const si = o.id === elegido}
    <button
      type="button"
      role={semantica === 'radio' ? 'radio' : 'tab'}
      aria-checked={semantica === 'radio' ? si : undefined}
      aria-selected={semantica === 'radio' ? undefined : si}
      tabindex={tabFijo ?? ((sinFoco && !conTab) || o.id !== enfocable ? -1 : 0)}
      disabled={deshabilitado || o.deshabilitado}
      data-testid={testid ? `${testid}-${o.id}` : undefined}
      class="relative inline-flex cursor-pointer items-center justify-center gap-1.5 font-semibold whitespace-nowrap disabled:cursor-default disabled:opacity-45 {FORMA[variante]} {altoCampo ? 'h-8.5!' : ''} {estirar
        ? 'flex-1'
        : ''} {si ? 'kbd-clara z-1 border-azul bg-azul text-white' : 'border-borde-control bg-superficie text-tinta enabled:hover:bg-azul-muy-claro'}"
      onmousedown={(ev) => {
        if (sinFoco) ev.preventDefault()
      }}
      onclick={() => onElegir(o.id)}
    >
      {#if o.icono}<Icono nombre={o.icono} />{/if}{o.nombre}{#if o.atajo}<kbd class="tecla-alt">{o.atajo}</kbd>{/if}
    </button>
  {/each}
</div>
