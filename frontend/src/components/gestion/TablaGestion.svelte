<script lang="ts">
  // Tabla de gestión (guía §3.4; lienzo Productos, Clientes, CobrosRecibidos): contenedor blanco con borde, radio
  // 12, sin sombra, que ocupa el resto y desplaza adentro. Cabecera fija `bg-suave`, 12×18, 13/700 MAYÚSCULAS
  // tinta-2 (las columnas se miden en el tamaño de la fila, 16 px, así cabecera y filas alinean). Las filas son FilaGestion con LAS MISMAS `columnas`. Sin filas, `vacio` dentro del mismo contenedor
  // (la cabecera queda). `columnas` es una clase literal de Tailwind en em, escrita por el que llama para que
  // Tailwind la lea: p. ej. 'grid-cols-[9.375em_1fr_8.125em_8.125em_8.75em]' (150/1fr/130/130/140 px).
  import type { Snippet } from 'svelte'

  export interface Encabezado {
    texto: string
    alinear?: 'izquierda' | 'derecha' | 'centro'
  }

  interface Props {
    columnas: string
    encabezados: readonly Encabezado[]
    /** Nombre accesible de la tabla. */
    etiqueta: string
    children?: Snippet
    /** Estado vacío (EstadoVacio). Se muestra si `vacia`. */
    vacio?: Snippet
    vacia?: boolean
    testid?: string
    /** El contenedor ocupa el resto y desplaza adentro (por defecto); false: alto según el contenido. */
    llenar?: boolean
    /** Separación entre columnas, clase literal; por defecto 16 (`gap-[1em]`). Las filas usan la misma. */
    separacion?: string
    /** Medidas de ComisionesTarjeta: cabecera 10×14 (las filas, FilaGestion `compacta`, llevan 0×14). */
    compacta?: boolean
    /** Relleno de la lista de ofertas del Dueño (cabecera 12 18 12 8); va con `ajustada` en las filas. */
    ajustada?: boolean
  }
  let { columnas, encabezados, etiqueta, children, vacio, vacia = false, testid, llenar = true, separacion = 'gap-[1em]', compacta = false, ajustada = false }: Props = $props()

  const ALINEAR = { izquierda: 'text-left', derecha: 'text-right', centro: 'text-center' } as const
</script>

<div
  role="table"
  aria-label={etiqueta}
  data-testid={testid}
  class="{llenar ? 'min-h-0 flex-1' : ''} flex flex-col overflow-auto rounded-[0.75em] border border-borde bg-superficie"
>
  <div role="rowgroup" class="sticky top-0 z-[1]">
    <div
      role="row"
      class="g-tabla-cab grid {columnas} {separacion} border-b border-borde bg-suave {ajustada ? 'pl-[0.5em] pr-[1.125em] py-[0.75em]' : compacta ? 'px-[0.875em] py-[0.625em]' : 'px-[1.125em] py-[0.75em]'} leading-[normal]"
    >
      {#each encabezados as e, i (i)}
        <span role="columnheader" class="celda-gestion text-[0.8125em] font-bold tracking-[0.04em] text-tinta-2 uppercase {ALINEAR[e.alinear ?? 'izquierda']}"
          >{e.texto}</span
        >
      {/each}
    </div>
  </div>
  <div role="rowgroup" class="flex flex-1 flex-col">
    {#if vacia && vacio}
      {@render vacio()}
    {:else if children}
      {@render children()}
    {/if}
  </div>
</div>
