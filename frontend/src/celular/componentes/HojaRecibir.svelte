<script lang="ts">
  // «¿Cuánto llegó?» (RF-98, lámina 04t §2): packs, unidades sueltas o kilos.
  import { onMount, untrack } from 'svelte'
  import { cuanto, leerLlegada, type RenglonRecepcion } from '../lib/recepcion'
  import Hoja from './Hoja.svelte'
  import Icono from './Icono.svelte'

  let { renglon, guardar, cerrar }: { renglon: RenglonRecepcion; guardar: (recibida: number) => void; cerrar: () => void } = $props()

  const porPack = $derived(!renglon.pesable && renglon.pack > 1)
  // Lo anotado que no entra justo en packs se abre en unidades.
  let enPacks = $state(untrack(() => porPack && (renglon.recibida ?? renglon.esperada) % (renglon.pack * 1000) === 0))
  let texto = $state('')
  let campo = $state<HTMLInputElement>()
  const llegada = $derived(leerLlegada(texto, renglon, enPacks))
  const mal = $derived(texto.trim() !== '' && llegada === null)

  onMount(() => campo?.focus())
</script>

<Hoja titulo={renglon.nombre} {cerrar}>
  <p class="nota">Pediste {cuanto(renglon)}.</p>
  {#if porPack}
    <div class="opciones" role="group" aria-label="Cómo se cuenta">
      {#each [true, false] as m (m)}
        <button
          type="button"
          class="btn {enPacks === m ? 'tonal' : 'borde'}"
          aria-pressed={enPacks === m}
          onclick={() => {
            enPacks = m
            campo?.focus()
          }}>{#if enPacks === m}<Icono nombre="tilde" />{/if}{m ? 'Packs' : 'Unidades'}</button
        >
      {/each}
    </div>
  {/if}
  <form
    onsubmit={(e) => {
      e.preventDefault()
      if (llegada !== null) guardar(llegada)
    }}
  >
    <label class="campo" class:mal>
      <span>{renglon.pesable ? '¿Cuántos kilos llegaron?' : enPacks ? '¿Cuántos packs llegaron?' : '¿Cuántas unidades llegaron?'}</span>
      <span class="caja">
        <input type="text" inputmode={renglon.pesable ? 'decimal' : 'numeric'} name="llego" autocomplete="off" bind:this={campo} bind:value={texto} />
        {#if renglon.pesable}<span class="u" aria-hidden="true">kg</span>{/if}
      </span>
      {#if mal}<span class="ayuda"><Icono nombre="error" />{renglon.pesable ? 'Escribí los kilos.' : 'Escribí un número entero, hasta 9.999.'}</span>{/if}
    </label>
  </form>
  {#snippet pie()}
    <button type="button" class="btn borde" onclick={() => guardar(0)}>No llegó</button>
    <button type="button" class="btn lleno principal" disabled={llegada === null} onclick={() => llegada !== null && guardar(llegada)}>Guardar</button>
  {/snippet}
</Hoja>
