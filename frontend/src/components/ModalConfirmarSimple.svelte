<script lang="ts">
  // Confirmación corta de una acción que no se deshace de un toque (guía §7 y §10): «Volver» a la izquierda, con el foco inicial
  // (data-foco-inicial; lo aplica MarcoModal), y el verbo a la derecha. Sin PIN: el que la usa lo pide aparte si hace falta.
  import MarcoModal from './marco/MarcoModal.svelte'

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

<MarcoModal {titulo} onCerrar={alCerrar} cerrarDeshabilitado={ocupado} {capa} tamano="h-[28.75em] max-w-[40em]" ariaCerrar="Cerrar" {testid} alinearPie="libre">
  <div class="text-[1.25em] font-bold">{texto}</div>
  {#if detalle}<div class="text-tinta-suave">{detalle}</div>{/if}

  {#snippet pie()}
    <button type="button" class="boton-secundario" data-foco-inicial data-testid="{testid}-volver" disabled={ocupado} onclick={alCerrar}>Volver</button>
    <span class="flex-1"></span>
    <button type="button" class={peligro ? 'boton-peligro' : 'boton-primario'} data-testid="{testid}-confirmar" disabled={ocupado} onclick={alConfirmar}>{verbo}</button>
  {/snippet}
</MarcoModal>
