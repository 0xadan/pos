<script lang="ts">
  // Estado de la consulta del código en el alta (RF-12; P-Producto-nuevo): buscando, el aviso y, si el código ya es de un
  // producto, «Abrirlo». Si encontró datos no dice nada: los campos se ven completos (la fuente, en FuentesEAN).
  import Aviso from '../base/Aviso.svelte'

  interface Props {
    consultando: boolean
    aviso: string | null
    existenteId: number | null
    alAbrir: (id: number) => void
  }
  let { consultando, aviso, existenteId, alAbrir }: Props = $props()
</script>

{#if consultando}<Aviso tipo="info" titulo="Buscando los datos del código…" />{/if}
{#if aviso}<Aviso tipo="atencion" titulo={aviso} />{/if}
{#if existenteId !== null}
  <Aviso tipo="atencion" titulo="Ese código ya es de un producto." accion={{ texto: 'Abrirlo', onclick: () => existenteId !== null && alAbrir(existenteId) }} />
{/if}
