<script lang="ts">
  // «Mandar por WhatsApp» (lienzo 00f4, ProdPublicar; RF-14, RF-57, RF-73): ventana sobre Ofertas con el contenido de
  // PanelWhatsApp (las ofertas, la pieza, el texto y «Copiar imagen», «Copiar texto» y «Abrir WhatsApp Web»). Se abre
  // desde la barra de ofertas elegidas o desde la ficha de una oferta. Esc o ✕ la cierran sin salir de la pantalla.
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../lib/volver'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import PanelWhatsApp from './PanelWhatsApp.svelte'

  interface Props {
    /** Las ofertas que se elegieron para difundir (la primera arma la pieza). */
    ofertas: readonly number[]
    onCerrar: () => void
  }
  let { ofertas, onCerrar }: Props = $props()

  function alTeclear(ev: KeyboardEvent): void {
    if (teclaUsada(ev) || !esTeclaVolver(ev)) return
    usarTecla(ev)
    onCerrar()
  }
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoModal titulo="Mandar por WhatsApp" idTitulo="titulo-whatsapp" tamano="h-[43.75em] max-w-[68.75em]" claseCuerpo="flex min-h-0 flex-col px-[1.25em] py-[1em]" ariaCerrar="Cerrar" testid="modal-whatsapp" testidCerrar="modal-whatsapp-cerrar" {onCerrar}>
  <PanelWhatsApp ofertasPedidas={ofertas} />
</MarcoModal>
