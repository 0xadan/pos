<script lang="ts">
  // Confirmación corta de una acción que no se deshace de un toque (guía §7 y §10): «Volver» a la izquierda, con el foco inicial
  // (data-foco-inicial; lo aplica base/Ventana), y el verbo a la derecha. Sin PIN: el que la usa lo pide aparte si hace falta.
  import Boton from './base/Boton.svelte'
  import Ventana from './base/Ventana.svelte'

  interface Props {
    titulo: string
    /** La frase fuerte del cuerpo («No se puede deshacer.»). */
    texto: string
    /** La aclaración de abajo, opcional. */
    detalle?: string
    verbo: string
    /** El verbo va en rojo (baja, borrado). */
    peligro?: boolean
    ocupado?: boolean
    alConfirmar: () => void
    alCerrar: () => void
    testid?: string
    /** 'encima' si se abre sobre otro modal. */
    capa?: 'normal' | 'encima'
  }
  let { titulo, texto, detalle, verbo, peligro = false, ocupado = false, alConfirmar, alCerrar, testid = 'modal-confirmar', capa = 'normal' }: Props = $props()

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key === 'Escape' && !ev.defaultPrevented) {
      ev.preventDefault()
      ev.stopPropagation()
      if (!ocupado) alCerrar()
    }
  }
</script>

<svelte:window onkeydown={alTeclear} />

<Ventana {titulo} onCerrar={alCerrar} cerrarDeshabilitado={ocupado} {capa} tamano="max-w-105" {testid} escCierra={false}>
  <p class="m-0 text-control font-bold">{texto}</p>
  {#if detalle}<p class="m-0 text-detalle text-tinta-suave">{detalle}</p>{/if}

  {#snippet pie()}
    <Boton disabled={ocupado} onclick={alCerrar} data-testid="{testid}-volver" data-foco-inicial>Volver</Boton>
    <Boton variante={peligro ? 'peligro-lleno' : 'principal'} disabled={ocupado} onclick={alConfirmar} data-testid="{testid}-confirmar">{verbo}</Boton>
  {/snippet}
</Ventana>
