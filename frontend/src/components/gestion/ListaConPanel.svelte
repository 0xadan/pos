<script lang="ts">
  // «Lista a la izquierda + panel con la ficha a la derecha» (lienzo 00f4; Productos, Grupos de precio, Rubros y
  // Ofertas; lo reusan las demás pantallas de Gestión). Dos columnas dentro del `main` de gestión: la lista de ancho
  // fijo y el panel, que se llevan el alto que queda y se desplazan cada uno por su cuenta.
  //
  // Props:
  //   lista     Snippet con la columna izquierda (buscador, filtros y `FilaPanel`s dentro de un `<nav>`).
  //   panel     Snippet con la ficha de la derecha (un `PanelFicha` o una pantalla vacía).
  //   ancho     'normal' (440 px, listas de Productos, Grupos y Rubros), 'angosto' (400 px, Ofertas) o
  //             'estrecho' (320 px, lienzo 64be: Ofertas con una oferta abierta para editar; el simulador gana lugar).
  //   testid    data-testid del contenedor.
  import type { Snippet } from 'svelte'

  interface Props {
    lista: Snippet
    panel: Snippet
    ancho?: 'normal' | 'angosto' | 'estrecho'
    testid?: string
  }
  let { lista, panel, ancho = 'normal', testid }: Props = $props()
</script>

<div
  class="grid min-h-0 flex-1 gap-[1em] {ancho === 'estrecho' ? 'grid-cols-[20em_minmax(0,1fr)]' : ancho === 'angosto' ? 'grid-cols-[25em_minmax(0,1fr)]' : 'grid-cols-[27.5em_minmax(0,1fr)]'}"
  data-testid={testid}
>
  <div class="flex min-h-0 min-w-0 flex-col gap-[0.625em]" data-testid="lista-columna">{@render lista()}</div>
  <div class="grid min-h-0 min-w-0 grid-cols-[minmax(0,1fr)] grid-rows-[minmax(0,1fr)]" data-testid="panel-columna">{@render panel()}</div>
</div>
