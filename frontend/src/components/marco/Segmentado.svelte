<script lang="ts" generics="T extends string">
  // Segmentado del lienzo (T-DIS-04 tanda 0): pestañas a todo el ancho (Recargo / Descuento, Retiro / Ingreso,
  // Por peso / Por importe, vistas del Informe). Fondo #ECEAE4, padding 4, radio 12; pestaña 48 px, radio 9, 17 px;
  // la elegida blanca 700 con sombra, el resto transparente 600. No toma el foco: el cursor sigue en el campo.
  interface Props {
    opciones: readonly { id: T; nombre: string }[]
    elegido: T
    onElegir: (id: T) => void
    /** Nombre accesible del grupo. */
    etiqueta: string
    testid?: string
    deshabilitado?: boolean
    /** Pestaña de 44 px (en vez de 48), como el «Por hoja» del cartel. */
    compacto?: boolean
    /** Ficha de producto (T-DIS-23): 52 de alto en total, letra de 14, un solo renglón. */
    ficha?: boolean
  }
  let { opciones, elegido, onElegir, etiqueta, testid, deshabilitado = false, compacto = false, ficha = false }: Props = $props()

  const CLASE_ELEGIDA = 'bg-white font-bold text-tinta shadow-[0_1px_2px_rgb(27_29_31/0.15)]'
  const CLASE_LIBRE = 'bg-transparent font-semibold text-tinta-suave hover:bg-white/60'
</script>

<div
  class="grid shrink-0 {ficha ? 'auto-cols-[minmax(max-content,1fr)]' : 'auto-cols-fr'} grid-flow-col rounded-[0.75em] bg-superficie-2 p-[0.25em] {ficha ? 'h-[3.25em]' : ''}"
  role="tablist"
  aria-label={etiqueta}
  data-testid={testid}
>
  {#each opciones as o (o.id)}
    <button
      type="button"
      role="tab"
      tabindex="-1"
      aria-selected={o.id === elegido}
      disabled={deshabilitado}
      data-testid={testid ? `${testid}-${o.id}` : undefined}
      class="{ficha ? 'h-full whitespace-nowrap rounded-[0.6429em] px-[0.5em] text-[0.875em]' : `${compacto ? 'h-[2.5882em]' : 'h-[2.8235em]'} rounded-[0.5294em] text-[1.0625em]`} disabled:opacity-60 {o.id === elegido ? CLASE_ELEGIDA : CLASE_LIBRE}"
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => onElegir(o.id)}>{o.nombre}</button
    >
  {/each}
</div>
