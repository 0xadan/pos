<script lang="ts">
  // «¿Cuántos hay?» (RF-97, láminas 04s): desde la cámara, el buscador o la lista.
  import { onMount } from 'svelte'
  import { salvoOcupado } from '../lib/atras'
  import { textoFallo } from '../lib/avisos'
  import { cantidadVisible, leerCantidad, type Modo, type ProductoAContar } from '../lib/conteo'
  import Hoja from './Hoja.svelte'
  import Icono from './Icono.svelte'

  let {
    producto,
    modal = true,
    guardar,
    cerrar,
  }: {
    producto: ProductoAContar
    /** Sobre la cámara, no. */
    modal?: boolean
    guardar: (modo: Modo, cantidad: number) => Promise<void>
    cerrar: () => void
  } = $props()

  let texto = $state('')
  let ocupado = $state(false)
  let error = $state<string | null>(null)
  let campo = $state<HTMLInputElement>()

  const visible = (n: number) => cantidadVisible(n, producto.pesable)
  /** Ya contado y vale: se puede sumar lo que hay en otro lugar. */
  const previo = $derived(producto.deNuevo ? null : producto.contado)
  const cantidad = $derived(leerCantidad(texto, producto.pesable))
  const mal = $derived(texto.trim() !== '' && cantidad === null)
  const salir = salvoOcupado(() => ocupado, () => cerrar())

  // Después de la hoja, que al abrirse toma el foco.
  onMount(() => campo?.focus())

  async function mandar(modo: Modo, n: number | null): Promise<void> {
    if (ocupado || n === null) return
    ocupado = true
    error = null
    try {
      await guardar(modo, n)
    } catch (e) {
      error = textoFallo(e)
    } finally {
      ocupado = false
    }
  }
</script>

<Hoja titulo={producto.nombre} cerrar={salir} {modal} baja={!modal} rotuloCerrar={modal ? 'Cerrar' : 'Cerrar y seguir escaneando'}>
  <p class="nota">
    El sistema dice {visible(producto.sistema)}.
    {#if producto.deNuevo}Le corrigieron el stock después de contarlo: contalo de nuevo.{:else if previo !== null}Ya contaste {visible(previo)}.{/if}
  </p>
  <form
    onsubmit={(e) => {
      e.preventDefault()
      // Con dos caminos se elige tocando.
      if (previo === null) void mandar('CONTAR', cantidad)
    }}
  >
    <label class="campo" class:mal>
      <span>{producto.pesable ? '¿Cuántos kilos hay?' : '¿Cuántas unidades hay?'}</span>
      <span class="caja">
        <input type="text" inputmode={producto.pesable ? 'decimal' : 'numeric'} name="cantidad" autocomplete="off" bind:this={campo} bind:value={texto} />
        {#if producto.pesable}<span class="u" aria-hidden="true">kg</span>{/if}
      </span>
      {#if mal}<span class="ayuda"><Icono nombre="error" />{producto.pesable ? 'Escribí los kilos, hasta 9.999,999.' : 'Escribí un número entero, hasta 9.999.'}</span>{/if}
    </label>
  </form>
  {#if producto.contado !== null}
    <button type="button" class="btn texto ancho" disabled={ocupado} onclick={() => void mandar('SACAR', 0)}>Sacar del conteo</button>
  {/if}
  {#if error}<p class="fallo" role="alert"><Icono nombre="error" />{error}</p>{/if}
  {#snippet pie()}
    {#if previo === null}
      <button type="button" class="btn texto" disabled={ocupado} onclick={salir}>Cancelar</button>
      <button type="button" class="btn lleno principal" disabled={ocupado || cantidad === null} onclick={() => void mandar('CONTAR', cantidad)}>Guardar</button>
    {:else}
      <button type="button" class="btn borde" disabled={ocupado || cantidad === null} onclick={() => void mandar('CONTAR', cantidad)}>Contar de nuevo</button>
      <button type="button" class="btn lleno principal" disabled={ocupado || cantidad === null || cantidad === 0} onclick={() => void mandar('SUMAR', cantidad)}>Sumar</button>
    {/if}
  {/snippet}
</Hoja>
