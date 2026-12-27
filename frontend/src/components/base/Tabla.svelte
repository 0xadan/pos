<script lang="ts" generics="F, K extends string | number">
  // Tabla del sistema (S3): encabezado azul que ordena al tocarlo, números a la derecha, selección múltiple con casilla,
  // renglón elegido con fondo y barra azul de 4 px, y foco de teclado aparte (anillo por dentro). Flechas entre filas,
  // Enter elige, Espacio marca. El encabezado queda fijo si la tabla se desplaza (darle alto con `class`).
  import type { Snippet } from 'svelte'
  import { casillaTodas } from '../../lib/tablaCasillas'
  import Casilla from './Casilla.svelte'
  import Icono from './Icono.svelte'
  import type { ColumnaTabla, OrdenTabla } from './tabla'

  interface Props {
    columnas: readonly ColumnaTabla[]
    filas: readonly F[]
    clave: (fila: F) => K
    /** Contenido de una celda. */
    celda: Snippet<[F, ColumnaTabla]>
    /** Nombre accesible de la tabla. */
    etiqueta: string
    orden?: OrdenTabla | null
    onOrdenar?: (columna: string) => void
    /** Fila elegida (la que se ve en la ficha). */
    elegida?: K | null
    onElegir?: (fila: F) => void
    /** Con `onSeleccionar` hay columna de casillas. */
    seleccion?: ReadonlySet<K>
    onSeleccionar?: (clave: K, marcada: boolean) => void
    onSeleccionarTodas?: (marcar: boolean) => void
    /** Cuántas filas se pueden marcar, si no son todas (una etiqueta sin precio no se marca). */
    marcables?: number
    /** Nombre de la fila para la casilla («Elegir Coca-Cola»). */
    nombreFila?: (fila: F) => string
    /** Sin filas. */
    vacio?: Snippet
    /** data-testid de la tabla; las filas usan `testidFila`. */
    testid?: string
    testidFila?: (fila: F) => string
    /** Alto del renglón en px de lámina (36 por defecto; las láminas usan 34, 38, 40, 42, 44 o 50 según la tabla). */
    altoFila?: number
    class?: string
  }
  let {
    columnas,
    filas,
    clave,
    celda,
    etiqueta,
    orden = null,
    onOrdenar,
    elegida = null,
    onElegir,
    seleccion,
    onSeleccionar,
    onSeleccionarTodas,
    marcables,
    nombreFila,
    vacio,
    testid,
    testidFila,
    altoFila = 36,
    class: clase = '',
  }: Props = $props()

  const conCasillas = $derived(onSeleccionar !== undefined)
  const marcadas = $derived(filas.filter((f) => seleccion?.has(clave(f))).length)
  const todas = $derived(casillaTodas(marcadas, marcables ?? filas.length))
  // Un solo Tab para las filas: la elegida (o la primera).
  const enfocable = $derived(filas.some((f) => clave(f) === elegida) ? elegida : filas.length > 0 ? clave(filas[0]) : null)

  function alTeclearFila(ev: KeyboardEvent & { currentTarget: HTMLTableRowElement }, fila: F): void {
    if (ev.target !== ev.currentTarget) return
    if (ev.key === 'ArrowDown' || ev.key === 'ArrowUp') {
      const otra = ev.key === 'ArrowDown' ? ev.currentTarget.nextElementSibling : ev.currentTarget.previousElementSibling
      if (!(otra instanceof HTMLElement)) return
      ev.preventDefault()
      otra.focus()
    } else if (ev.key === 'Enter' && onElegir) {
      ev.preventDefault()
      onElegir(fila)
    } else if (ev.key === ' ') {
      ev.preventDefault()
      if (onSeleccionar) onSeleccionar(clave(fila), !seleccion?.has(clave(fila)))
      else onElegir?.(fila)
    }
  }
</script>

<div class="min-h-0 overflow-auto rounded-control border border-linea bg-superficie {clase}">
  <table class="w-full table-fixed border-collapse text-texto" style:--alto-fila="{altoFila / 16}rem" aria-label={etiqueta} data-testid={testid}>
    <thead class="sobre-azul">
      <tr class="h-6.5">
        {#if conCasillas}
          <th scope="col" class="sticky top-0 z-1 w-10 bg-azul pl-3 text-left">
            {#if onSeleccionarTodas}
              <Casilla
                etiqueta="Elegir todas"
                checked={todas.checked}
                indeterminate={todas.indeterminate}
                disabled={todas.disabled}
                onchange={onSeleccionarTodas}
              />
            {/if}
          </th>
        {/if}
        {#each columnas as c (c.id)}
          <th
            scope="col"
            class="sticky top-0 z-1 truncate bg-azul px-1.25 text-minimo font-bold text-white first:pl-3 last:pr-3 {c.derecha ? 'text-right' : 'text-left'}"
            style:width={c.ancho ? `${(c.ancho + 10) / 16}rem` : null}
            aria-sort={orden?.columna === c.id ? (orden.descendente ? 'descending' : 'ascending') : undefined}
          >
            {#if c.ordenable && onOrdenar}
              <button type="button" class="inline-flex max-w-full cursor-pointer items-center gap-0.75 border-0 bg-transparent p-0 font-bold text-white" onclick={() => onOrdenar(c.id)}>
                <span class="truncate">{c.titulo}</span>
                {#if orden?.columna === c.id}<Icono nombre="abajo" tamano={12} class={orden.descendente ? 'rotate-180' : ''} />{/if}
              </button>
            {:else}
              <span class={c.tituloOculto ? 'sr-only' : ''}>{c.titulo}</span>
            {/if}
          </th>
        {/each}
      </tr>
    </thead>
    <tbody>
      {#each filas as fila (clave(fila))}
        {@const k = clave(fila)}
        {@const activa = k === elegida}
        <tr
          class="fila-tabla h-(--alto-fila) border-b border-linea-renglon {activa ? 'bg-azul-claro font-bold' : onElegir || conCasillas ? 'hover:bg-azul-muy-claro' : ''} {onElegir ? 'cursor-pointer' : ''}"
          data-testid={testidFila?.(fila)}
          tabindex={onElegir || conCasillas ? (k === enfocable ? 0 : -1) : undefined}
          aria-selected={onElegir ? activa : undefined}
          onclick={() => onElegir?.(fila)}
          onkeydown={(ev) => alTeclearFila(ev, fila)}
        >
          {#if conCasillas}
            <td class="pl-3 {activa ? 'shadow-[inset_4px_0_0_var(--color-azul)]' : ''}" onclick={(ev) => ev.stopPropagation()}>
              <Casilla etiqueta="Elegir {nombreFila?.(fila) ?? k}" checked={seleccion?.has(k) ?? false} onchange={(m) => onSeleccionar?.(k, m)} />
            </td>
          {/if}
          {#each columnas as c, i (c.id)}
            <td
              class="truncate px-1.25 first:pl-3 last:pr-3 {c.derecha ? 'text-right' : ''} {activa && !conCasillas && i === 0 ? 'shadow-[inset_4px_0_0_var(--color-azul)]' : ''}"
            >
              {@render celda(fila, c)}
            </td>
          {/each}
        </tr>
      {/each}
    </tbody>
  </table>
  {#if filas.length === 0 && vacio}<div class="p-3">{@render vacio()}</div>{/if}
</div>
