<script lang="ts">
  // Fila «Grupo de precio» de la ficha, a la derecha del precio (RF-93, bocetos 01, 02, 06 y 13). Sin grupo: «Sin grupo»
  // y «Sumar a un grupo». Con grupo: nombre, «N productos» y, para el Dueño, «Ver grupo» y «Sacar del grupo». El Cajero
  // (RN-21) ve solo el nombre y la cantidad: las rutas de grupos son del Dueño. En el alta, «Sacar del grupo» deshace la
  // elección y «Cambiar» abre la elección de nuevo.
  import { textoCantidad, type GrupoDeProducto } from '../../lib/grupoPrecio'
  import IconoGrupo from './IconoGrupo.svelte'

  interface Props {
    grupo: GrupoDeProducto | null
    /** Ficha del Cajero (RN-21): solo el nombre y la cantidad, sin botones. */
    soloLectura: boolean
    /** Alta con grupo elegido en el modal (aún no guardado): no hay «Ver grupo». */
    elegidoSinGuardar?: boolean
    /** Ocupado (guardando): apaga los botones. */
    ocupado?: boolean
    /** Ficha en el panel (lienzo 00f4): 56 de alto, sin el cuadrito del ícono. */
    panel?: boolean
    alSumar: () => void
    alVer: () => void
    alSacar: () => void
  }
  let { grupo, soloLectura, elegidoSinGuardar = false, ocupado = false, panel = false, alSumar, alVer, alSacar }: Props = $props()
</script>

<div class="flex min-w-0 flex-col" data-testid="grupo-precio-bloque">
<span class="etiqueta-campo">Grupo de precio</span>
<div class="flex {panel ? 'h-[2.75em] [&_.boton-fila]:!h-[2.125em]' : 'h-[4em]'} items-center gap-[0.5em] rounded-[0.75em] border border-borde bg-superficie pr-[0.375em] pl-[0.75em] leading-[normal]" data-testid="grupo-en-ficha">
  {#if panel}
    {#if grupo !== null}<span class="flex shrink-0 text-tinta-2"><IconoGrupo clase="size-[1.125em]" /></span>{/if}
  {:else}
    <span class="flex size-[2em] shrink-0 items-center justify-center rounded-[0.5em] bg-superficie-2 text-tinta-suave"><IconoGrupo clase="size-[1.125em]" /></span>
  {/if}
  {#if grupo === null}
    <span class="min-w-0 flex-1 whitespace-nowrap text-tinta-2" data-testid="grupo-nombre">Sin grupo</span>
    {#if !soloLectura}
      <button type="button" class="boton-fila shrink-0 whitespace-nowrap !px-[0.875em] !text-[0.9375em]" data-testid="grupo-sumar" disabled={ocupado} onclick={alSumar}>Sumar a un grupo<span class="sr-only"> de precio</span></button>
    {/if}
  {:else}
    <span class="min-w-0 flex-1 {panel ? 'flex items-baseline gap-[0.5em]' : ''}">
      <span class="{panel ? 'truncate' : 'block'} font-bold leading-[1.25]" data-testid="grupo-nombre">{grupo.nombre}</span>
      <span class="num {panel ? 'flex-none' : 'block'} whitespace-nowrap text-[0.875em] leading-[1.2857] text-tinta-2" data-testid="grupo-cantidad">{textoCantidad(grupo.cantidadProductos)}</span>
    </span>
    {#if !soloLectura}
      {#if !elegidoSinGuardar}
        <button type="button" class="boton-fila shrink-0 whitespace-nowrap !px-[0.625em]" data-testid="grupo-ver" disabled={ocupado} onclick={alVer}>Ver grupo</button>
      {/if}
      <button type="button" class="boton-fila shrink-0 whitespace-nowrap !px-[0.625em]" data-testid="grupo-sacar" disabled={ocupado} onclick={alSacar}>{#if panel}Sacar<span class="sr-only"> del grupo</span>{:else}Sacar del grupo{/if}</button>
    {/if}
  {/if}
</div>
</div>
