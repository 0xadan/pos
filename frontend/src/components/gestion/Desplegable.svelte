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
    /** Alto: 52 (gestión), 48 o 44 (dentro de modales, bocetos ModalConexionMP y Cuenta). */
    alto?: 52 | 48 | 44
    /** Recuadro de 56 y texto 20 de los modales de la caja (boceto CompraNuevoProducto); ignora `alto`. */
    modal?: boolean
    /** Campo en error (borde rojo, `aria-invalid`). */
    invalido?: boolean
  }
  let { valor = $bindable(), id, etiqueta, children, deshabilitado = false, testid, onchange, alto = 52, modal = false, invalido = false }: Props = $props()

  const ALTO: Record<52 | 48 | 44, string> = { 52: '', 48: 'h-[2.8235em]', 44: 'h-[2.5882em]' }
</script>

<div class="relative min-w-0">
  <select
    {id}
    bind:value={valor}
    aria-label={etiqueta}
    disabled={deshabilitado}
    aria-invalid={invalido ? 'true' : undefined}
    data-testid={testid}
    class={modal ? 'campo-chico h-[2.8em] appearance-none pr-[2.9em]' : `campo-gestion appearance-none pr-[2.4706em] ${ALTO[alto]}`}
    onchange={() => onchange?.(valor)}
  >
    {@render children()}
  </select>
  <svg
    class="pointer-events-none absolute top-1/2 {modal ? 'right-[1.125em]' : 'right-[0.875em]'} size-[1.25em] -translate-y-1/2 text-tinta-2"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="2"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"><path d="m6 9 6 6 6-6"></path></svg
  >
</div>
