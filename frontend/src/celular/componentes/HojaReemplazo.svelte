<script lang="ts">
  // «Llevé otro» (lámina 04m §2): cuántos y a cuánto. No muestra el precio de venta de lo que se leyó.
  import { onMount } from 'svelte'
  import { importeDeBultos, parsearCantidadMilesimas } from '../../lib/dinero'
  import { textoFallo } from '../lib/avisos'
  import type { RenglonCompra } from '../lib/compra'
  import { plata, type Ficha } from '../lib/fichaCelular'
  import { leerMonto } from '../lib/montoCampo'
  import type { NuevaRespuesta } from '../stores/compras.svelte'
  import CampoMonto from './CampoMonto.svelte'
  import Hoja from './Hoja.svelte'
  import Icono from './Icono.svelte'

  let {
    renglon,
    ficha,
    codigo,
    responder,
    otro,
    cerrar,
  }: {
    renglon: RenglonCompra
    /** Lo que se leyó. */
    ficha: Ficha
    codigo: string
    responder: (n: NuevaRespuesta) => Promise<void>
    otro: () => void
    cerrar: () => void
  } = $props()

  // svelte-ignore state_referenced_locally
  let bultos = $state(renglon.pesable || ficha.pesable ? 1 : Math.max(1, renglon.cantidad / (renglon.porBulto * 1000)))
  let kilos = $state('')
  // svelte-ignore state_referenced_locally
  let porBultoTexto = $state(String(ficha.packs[codigo] ?? 1))
  let texto = $state('')
  let ocupado = $state(false)
  let error = $state<string | null>(null)
  let campos = $state<HTMLElement>()

  const porBulto = $derived(ficha.pesable ? 1 : /^\d{1,4}$/.test(porBultoTexto.trim()) ? Number(porBultoTexto) : 0)
  const cantidad = $derived(ficha.pesable ? (parsearCantidadMilesimas(kilos, true) ?? 0) : bultos * porBulto * 1000)
  const precio = $derived(leerMonto(texto))
  const listo = $derived(porBulto >= 1 && cantidad > 0 && precio !== null && precio > 0)

  onMount(() => campos?.querySelector<HTMLInputElement>(ficha.pesable ? 'input[name="kilos"]' : 'input[name="precio-bulto"]')?.focus())

  async function guardar(): Promise<void> {
    if (!listo || ocupado) return
    ocupado = true
    error = null
    try {
      await responder({ resultado: 'REEMPLAZO', cantidad, porBulto, precioBulto: precio, reemplazo: { id: ficha.id, nombre: ficha.nombre } })
    } catch (e) {
      error = textoFallo(e)
      ocupado = false
    }
  }
</script>

<Hoja titulo="Llevé otro" {cerrar}>
  <p class="nota">En lugar de {renglon.nombre}.</p>
  <div class="cab-prod"><div><b>{ficha.nombre}</b><small>{[codigo, ficha.rubro].filter(Boolean).join(' · ')}</small></div></div>
  {#if !ficha.pesable}
    <div class="renglon suelto">
      <span class="t"><b>{porBulto > 1 ? 'Bultos' : 'Cuántos'}</b></span>
      <span class="contador">
        <button type="button" class="btn-icono" aria-label="Uno menos" disabled={bultos <= 1} onclick={() => bultos--}><Icono nombre="restar" /></button>
        <b>{bultos}</b>
        <button type="button" class="btn-icono" aria-label="Uno más" disabled={bultos >= 999} onclick={() => bultos++}><Icono nombre="sumar" /></button>
      </span>
    </div>
  {/if}
  <div class="cuenta-pack" bind:this={campos}>
    {#if ficha.pesable}
      <label class="campo">
        <span>Kilos</span>
        <span class="caja"><input type="text" inputmode="decimal" name="kilos" autocomplete="off" bind:value={kilos} /><span class="u" aria-hidden="true">kg</span></span>
      </label>
    {:else}
      <label class="campo">
        <span>Unidades por bulto</span>
        <span class="caja"><input type="text" inputmode="numeric" name="por-bulto" autocomplete="off" maxlength="4" bind:value={porBultoTexto} /><span class="u" aria-hidden="true">u</span></span>
      </label>
    {/if}
    <label class="campo importe">
      <span>{ficha.pesable ? 'Precio por kilo' : porBulto > 1 ? 'Precio del bulto' : 'Precio de cada uno'}</span>
      <span class="caja"><span class="u" aria-hidden="true">$</span><CampoMonto name="precio-bulto" bind:value={texto} /></span>
    </label>
  </div>
  <div class="panel datos"><div class="dato"><span>Suma a la compra</span><b class="entero">{plata(listo && precio !== null ? importeDeBultos(precio, cantidad, porBulto) : 0)}</b></div></div>
  {#if error}<p class="fallo" role="alert"><Icono nombre="error" />{error}</p>{/if}
  {#snippet pie()}
    <button type="button" class="btn texto" disabled={ocupado} onclick={otro}><Icono nombre="escanear" />Escanear otro</button>
    <button type="button" class="btn lleno principal" disabled={!listo || ocupado} onclick={() => void guardar()}>Guardar</button>
  {/snippet}
</Hoja>
