<script lang="ts">
  // «Hay cambios sin guardar» (P-Salir-sin-guardar): aparece al querer salir de una ficha con cambios (otra fila, otra
  // pantalla, Esc). Si la ficha sabe contar sus cambios, se listan (antes → después) y se puede «Guardar y salir». El foco
  // arranca en «Seguir editando», la salida que no pierde nada; Esc también se queda.
  import { untrack } from 'svelte'
  import { irA } from '../../stores/ruta.svelte'
  import { detalleSinGuardar, quedarse, salirSinGuardar } from '../../stores/sinGuardar.svelte'
  import Boton from '../base/Boton.svelte'
  import Ventana from '../base/Ventana.svelte'

  const detalle = untrack(() => detalleSinGuardar())
  let guardando = $state(false)

  /** «el precio, la marca y la fecha de vencimiento», con los nombres en negrita. */
  const partes = $derived(detalle?.cambios.map((c, i, l) => ({ ...c.enFrase, antes: i === 0 ? '' : i === l.length - 1 ? ' y ' : ', ' })) ?? [])

  function salir(): void {
    const destino = salirSinGuardar()
    if (destino !== null) irA(destino)
  }

  async function guardarYSalir(): Promise<void> {
    if (detalle === null || guardando) return
    guardando = true
    // Si no se pudo (o falta confirmar), se queda en la ficha, que muestra por qué.
    if (await detalle.guardar()) salir()
    else quedarse()
    guardando = false
  }
</script>

<Ventana titulo="Hay cambios sin guardar" onCerrar={quedarse} ariaCerrar="Seguir editando" tamano="max-w-132" capa="encima" testid="modal-sin-guardar">
  <p class="m-0 text-control">
    {#if detalle === null || partes.length === 0}
      Si salís ahora se pierde lo que cambiaste.
    {:else}
      Cambiaste {#each partes as p, i (i)}{p.antes}{p.articulo} <b>{p.nombre}</b>{/each} de {detalle.nombre} y todavía no {partes.length > 1 || partes[0].articulo === 'los' ? 'los' : partes[0].articulo === 'la' ? 'la' : 'lo'} guardaste.
    {/if}
  </p>
  {#if detalle !== null && detalle.cambios.length > 0}
    <dl class="m-0 rounded-control border border-linea text-control" data-testid="sin-guardar-cambios">
      {#each detalle.cambios as c (c.rotulo)}
        <div class="flex justify-between gap-3 border-b border-linea-renglon px-2.5 py-1.5 last:border-b-0">
          <dt>{c.rotulo}</dt>
          <dd class="m-0 min-w-0 truncate">{c.antes} → <b>{c.despues}</b></dd>
        </div>
      {/each}
    </dl>
  {/if}
  {#snippet pie()}
    <Boton variante="peligro" class="mr-auto" data-testid="sin-guardar-salir" onclick={salir}>Descartar los cambios</Boton>
    <Boton data-testid="sin-guardar-quedarse" data-foco-inicial onclick={quedarse}>Seguir editando</Boton>
    {#if detalle !== null}
      <Boton variante="principal" icono="listo" data-testid="sin-guardar-guardar" disabled={guardando} onclick={() => void guardarYSalir()}>Guardar y salir</Boton>
    {/if}
  {/snippet}
</Ventana>
