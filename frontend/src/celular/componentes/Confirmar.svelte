<script lang="ts">
  // Antes de guardar o imprimir, qué va a pasar (RF-99). «Volver» es la forma de arrepentirse.
  import type { Snippet } from 'svelte'
  import type { NombreIcono } from '../iconos'
  import { sinToqueTemprano } from '../lib/toqueTemprano'
  import Icono from './Icono.svelte'
  import PantallaSimple from './PantallaSimple.svelte'

  let {
    titulo,
    franja,
    pregunta,
    sobre = undefined,
    boton,
    peligro = false,
    ocupado = false,
    confirmar,
    volver = undefined,
    children = undefined,
  }: {
    titulo: string
    franja: 'conectado' | 'sin_red'
    pregunta: string
    /** De qué producto (u oferta, o pedido) se habla. */
    sobre?: string
    boton: { texto: string; icono: NombreIcono }
    peligro?: boolean
    ocupado?: boolean
    confirmar: () => void
    volver?: () => void
    children?: Snippet
  } = $props()
</script>

<PantallaSimple {titulo} {franja} {volver}>
  <h2 class="pregunta">{pregunta}</h2>
  {#if sobre}<p class="sobre">{sobre}</p>{/if}
  {@render children?.()}
  {#snippet accion()}
    <!-- El segundo toque de un doble toque no confirma. -->
    <button type="button" class="btn principal ancho {peligro ? 'peligro' : 'lleno'}" disabled={ocupado} use:sinToqueTemprano onclick={confirmar}>
      {#if ocupado}<span class="gira"></span>Guardando…{:else}<Icono nombre={boton.icono} />{boton.texto}{/if}
    </button>
  {/snippet}
</PantallaSimple>
