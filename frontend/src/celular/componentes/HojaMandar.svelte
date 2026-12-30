<script lang="ts">
  // «Mandar la compra» (láminas 04b y 04n §2): a quién, hasta cuánto, con cuánto efectivo y desde qué aumento consultar.
  import { onMount } from 'svelte'
  import { centavosAEntrada, parsearPuntosBasicos, porcentajeSinCeros } from '../../lib/dinero'
  import { textoFallo } from '../lib/avisos'
  import { leerMonto } from '../lib/montoCampo'
  import type { Comprador, DatosEncargo, EncargoInicial } from '../lib/pedidosCelular'
  import CampoMonto from './CampoMonto.svelte'
  import Esqueleto from './Esqueleto.svelte'
  import Hoja from './Hoja.svelte'
  import Icono from './Icono.svelte'
  import Llave from './Llave.svelte'

  let {
    opciones,
    mandar,
    cerrar,
  }: {
    opciones: () => Promise<{ compradores: Comprador[]; elegido: EncargoInicial }>
    mandar: (d: DatosEncargo, a: Comprador) => Promise<void>
    cerrar: () => void
  } = $props()

  let compradores = $state.raw<Comprador[] | null>(null)
  let quien = $state<number | null>(null)
  let tope = $state('')
  let efectivo = $state('')
  let consultar = $state('')
  let conCostos = $state(true)
  let ocupado = $state(false)
  let error = $state<string | null>(null)

  const elegido = $derived(compradores?.find((c) => c.id === quien) ?? null)
  const topeCentavos = $derived(leerMonto(tope))
  const efectivoCentavos = $derived(efectivo.trim() === '' ? 0 : leerMonto(efectivo))
  const consultarPb = $derived(parsearPuntosBasicos(consultar))
  const listo = $derived(elegido !== null && topeCentavos !== null && topeCentavos > 0 && efectivoCentavos !== null && efectivoCentavos >= 0 && consultarPb !== null)

  async function cargar(): Promise<void> {
    error = null
    try {
      const o = await opciones()
      quien = o.elegido.compradorId
      tope = o.elegido.tope === null ? '' : centavosAEntrada(o.elegido.tope)
      efectivo = o.elegido.efectivo === null ? '' : centavosAEntrada(o.elegido.efectivo)
      consultar = porcentajeSinCeros(o.elegido.consultarDesde)
      conCostos = o.elegido.conCostos
      compradores = o.compradores
    } catch (e) {
      error = textoFallo(e)
    }
  }
  onMount(() => void cargar())

  async function alMandar(): Promise<void> {
    if (!listo || ocupado) return
    ocupado = true
    error = null
    try {
      await mandar({ compradorId: elegido!.id, tope: topeCentavos!, efectivo: efectivoCentavos!, consultarDesde: consultarPb!, conCostos }, elegido!)
    } catch (e) {
      error = textoFallo(e)
    } finally {
      ocupado = false
    }
  }
</script>

<Hoja titulo="Mandar la compra" cerrar={() => ocupado || cerrar()}>
  {#if compradores === null}
    {#if !error}<Esqueleto />{/if}
  {:else}
    <h3 class="rotulo primero" id="r-quien">¿Quién va a comprar?</h3>
    <div class="chips" role="group" aria-labelledby="r-quien">
      {#each compradores.toSorted((a, b) => Number(a.dueno) - Number(b.dueno)) as c (c.id)}
        <button type="button" class="chip" aria-pressed={quien === c.id} onclick={() => (quien = c.id)}>{#if quien === c.id}<Icono nombre="tilde" />{/if}{c.dueno ? 'Voy yo' : c.nombre}</button>
      {/each}
    </div>
    {#if compradores.every((c) => c.dueno)}
      <p class="nota">Para que compre otra persona, prendele «Hace las compras» en Usuarios, en la PC.</p>
    {/if}
    <label class="campo importe">
      <span>Que no gaste más de</span>
      <span class="caja"><span class="u" aria-hidden="true">$</span><CampoMonto name="tope" bind:value={tope} /></span>
    </label>
    <label class="campo importe">
      <span>Efectivo que le das</span>
      <span class="caja"><span class="u" aria-hidden="true">$</span><CampoMonto name="efectivo" bind:value={efectivo} /></span>
      <span class="aclara">Para decirle cuánto vuelto devolver. El retiro de la caja se anota en la PC.</span>
    </label>
    <label class="campo">
      <span>Que te consulte si algo sube</span>
      <span class="caja"><input type="text" inputmode="decimal" name="consultar" autocomplete="off" maxlength="6" bind:value={consultar} /><span class="u">% o más</span></span>
    </label>
    <div>
      <Llave texto="Que vea el último costo" bind:puesta={conCostos} />
      <p class="nota">Nunca ve precios de venta ni ganancias.</p>
    </div>
  {/if}
  {#if error}
    <p class="fallo" role="alert"><Icono nombre="error" />{error}</p>
    {#if compradores === null}<button type="button" class="btn borde ancho" onclick={() => void cargar()}>Probar de nuevo</button>{/if}
  {/if}
  {#snippet pie()}
    <button type="button" class="btn texto" disabled={ocupado} onclick={cerrar}>Cancelar</button>
    <button type="button" class="btn lleno principal" disabled={!listo || ocupado} onclick={() => void alMandar()}
      >{elegido === null ? 'Mandar' : elegido.dueno ? 'Mandármela' : `Mandar a ${elegido.nombre}`}</button
    >
  {/snippet}
</Hoja>
