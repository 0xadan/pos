<script lang="ts">
  // Estado de la consulta del código en el alta (RF-12; P-Producto-nuevo): buscando, qué se completó y de qué fuente, el
  // aviso y, si el código ya es de un producto, «Abrirlo».
  import Aviso from '../base/Aviso.svelte'
  import type { IndicadorFuente } from '../../lib/ean'

  interface Props {
    consultando: boolean
    fuentes: IndicadorFuente[]
    aviso: string | null
    existenteId: number | null
    alAbrir: (id: number) => void
  }
  let { consultando, fuentes, aviso, existenteId, alAbrir }: Props = $props()

  const completados = $derived.by(() => {
    const n = fuentes.map((f) => f.etiqueta.toLowerCase())
    return n.length <= 1 ? (n[0] ?? '') : `${n.slice(0, -1).join(', ')} y ${n[n.length - 1]}`
  })
</script>

{#if consultando}<Aviso tipo="info" titulo="Buscando los datos del código…" />{/if}
{#if fuentes.length > 0}
  <Aviso tipo="info" titulo="Encontramos este código." testid="ean-fuentes">
    <span class="text-tinta-suave" data-testid="ean-revisar">Completamos {completados}. Revisalos.</span>
    <!-- De qué fuente salió cada campo: la lámina no lo muestra; queda para el lector de pantalla. -->
    <span class="sr-only">
      {#each fuentes as f (f.campo)}<span class="mr-2" data-testid={`ean-fuente-${f.campo}`}>{f.etiqueta} · {f.fuente}</span>{/each}
    </span>
  </Aviso>
{/if}
{#if aviso}<Aviso tipo="atencion" titulo={aviso} />{/if}
{#if existenteId !== null}
  <Aviso tipo="atencion" titulo="Ese código ya es de un producto." accion={{ texto: 'Abrirlo', onclick: () => existenteId !== null && alAbrir(existenteId) }} />
{/if}
