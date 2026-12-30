<script lang="ts">
  // «Vi una oferta» (lámina 04m §4): arma el mensaje para el Dueño. No guarda nada (un costo visto es del Dueño, RN-24).
  import { onMount } from 'svelte'
  import { enlaceWhatsApp, textoOferta, type Compra } from '../lib/compra'
  import { plata, type Ficha } from '../lib/fichaCelular'
  import { calcular } from '../lib/mayorista'
  import CampoMonto from './CampoMonto.svelte'
  import Hoja from './Hoja.svelte'
  import Icono from './Icono.svelte'

  let { compra, ficha, codigo, cerrar }: { compra: Compra; ficha: Ficha; codigo: string; cerrar: () => void } = $props()

  // svelte-ignore state_referenced_locally
  let unidades = $state(String(ficha.packs[codigo] ?? 1))
  let pack = $state('')
  let campos = $state<HTMLElement>()
  const cuenta = $derived(calcular(unidades, pack, ficha.pesable))
  const sirve = $derived(cuenta !== null && cuenta.cadaUnoCentavos > 0)
  /** Solo si el producto está en este pedido y va con costos. */
  const ultimo = $derived(compra.renglones.find((r) => r.productoId === ficha.id)?.ultimoCosto ?? null)

  onMount(() => campos?.querySelector<HTMLInputElement>('input[name="precio"]')?.focus())
</script>

<Hoja titulo="Vi una oferta" {cerrar} modal={false} baja>
  <div class="cab-prod"><div><b>{ficha.nombre}</b><small>{[codigo, ficha.rubro].filter(Boolean).join(' · ')}</small></div></div>
  <div class="cuenta-pack" class:por-kilo={ficha.pesable} bind:this={campos}>
    {#if !ficha.pesable}
      <label class="campo">
        <span>Unidades</span>
        <span class="caja"><input type="text" inputmode="numeric" name="unidades" autocomplete="off" maxlength="4" bind:value={unidades} /><span class="u" aria-hidden="true">u</span></span>
      </label>
    {/if}
    <label class="campo importe">
      <span>{ficha.pesable ? 'Precio por kilo' : Number(unidades) > 1 ? 'Precio del bulto' : 'Precio'}</span>
      <span class="caja"><span class="u" aria-hidden="true">$</span><CampoMonto name="precio" bind:value={pack} /></span>
    </label>
  </div>
  {#if cuenta && sirve}
    <div class="placa">
      <small>Sale {ficha.pesable ? 'el kilo' : 'cada uno'}</small><strong>{plata(cuenta.cadaUnoCentavos)}</strong>
      {#if ultimo !== null}<em>Último costo: {plata(ultimo)}</em>{/if}
    </div>
    <a
      class="btn lleno principal ancho"
      href={enlaceWhatsApp(textoOferta(compra.proveedor, ficha.nombre, { ...cuenta, pesable: ficha.pesable }))}
      target="_blank"
      rel="noopener noreferrer"><Icono nombre="compartir" />Avisarle a {compra.mandadoPor}</a
    >
  {:else}
    <button type="button" class="btn lleno principal ancho" disabled><Icono nombre="compartir" />Avisarle a {compra.mandadoPor}</button>
  {/if}
  <p class="nota">Abre WhatsApp. No se guarda.</p>
</Hoja>
