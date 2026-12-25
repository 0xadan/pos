<script lang="ts">
  // «Fondo quitado» (RF-56): la foto de antes y la de después, lado a lado. «Listo», ✕ y Esc cierran;
  // «Volver a la anterior» deja la foto con fondo.
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Ventana from '../base/Ventana.svelte'

  interface Props {
    antes: string
    despues: string
    volviendo?: boolean
    error?: string | null
    onVolver: () => void
    onCerrar: () => void
  }
  let { antes, despues, volviendo = false, error = null, onVolver, onCerrar }: Props = $props()
</script>

<Ventana titulo="Fondo quitado" idTitulo="titulo-antes-despues" {onCerrar} tamano="h-140 max-w-190" testid="modal-antes-despues" claseCuerpo="grid min-h-0 grid-cols-2 gap-4 p-4">
  <div class="flex min-h-0 min-w-0 flex-col gap-1">
    <span class="text-minimo font-semibold text-tinta-suave">Antes</span>
    <img class="min-h-0 w-full flex-1 rounded-control object-cover" src={antes} alt="Foto con fondo" draggable="false" data-testid="foto-antes" />
  </div>
  <div class="flex min-h-0 min-w-0 flex-col gap-1">
    <span class="text-minimo font-semibold text-tinta-suave">Después</span>
    <img class="min-h-0 w-full flex-1 rounded-control border border-linea bg-superficie object-contain" src={despues} alt="Foto sin fondo" draggable="false" data-testid="foto-despues" />
  </div>
  {#if error !== null}<div class="col-span-2"><Aviso tipo="error" titulo={error} testid="foto-volver-error" /></div>{/if}
  {#snippet pie()}
    <Boton tamano="codigo" data-testid="foto-volver-anterior" disabled={volviendo} onclick={onVolver}>Volver a la anterior</Boton>
    <Boton variante="principal" tamano="codigo" data-foco-inicial onclick={onCerrar}>Listo</Boton>
  {/snippet}
</Ventana>
