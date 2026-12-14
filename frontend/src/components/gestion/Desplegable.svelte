<script lang="ts">
  // Desplegable de gestión (guía §7, «Desplegable»; bocetos T-DIS-06): el campo de 52 (`.campo-gestion`) sin la
  // flecha nativa y, a la derecha, un chevron de trazo de 20 px tinta-2. Para listas variables (categoría, CUIT,
  // cuenta); 2 o 3 valores fijos van con Chips. Las opciones van como `<option>` en `children`.
  import type { Snippet } from 'svelte'

  interface Props {
    valor: string
    id?: string
    /** Nombre accesible si no hay CampoGestion alrededor. */
    etiqueta?: string
    children: Snippet
    deshabilitado?: boolean
    testid?: string
    onchange?: (valor: string) => void
  }
  let { valor = $bindable(), id, etiqueta, children, deshabilitado = false, testid, onchange }: Props = $props()
</script>

<div class="relative min-w-0">
  <select
    {id}
    bind:value={valor}
    aria-label={etiqueta}
    disabled={deshabilitado}
    data-testid={testid}
    class="campo-gestion appearance-none pr-[2.4706em]"
    onchange={() => onchange?.(valor)}
  >
    {@render children()}
  </select>
  <svg
    class="pointer-events-none absolute top-1/2 right-[0.875em] size-[1.25em] -translate-y-1/2 text-tinta-2"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="2"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"><path d="m6 9 6 6 6-6"></path></svg
  >
</div>
