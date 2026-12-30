<script lang="ts">
  // «Mandar la compra» (láminas 04b y 04n §2): a quién, hasta cuánto, con cuánto efectivo y desde qué aumento consultar.
  import { onMount } from 'svelte'
  import { centavosAEntrada, porcentajeSinCeros } from '../../lib/dinero'
  import { textoFallo } from '../lib/avisos'
  import { leerMonto } from '../lib/montoCampo'
  import { consultarDesdePb, rotulosMandar, type Comprador, type DatosEncargo, type EncargoInicial } from '../lib/pedidosCelular'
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
  const consultarPb = $derived(consultarDesdePb(consultar))
  const rotulos = $derived(rotulosMandar(elegido?.dueno === true))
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
      <p class="nota">Para que compre otra persona, prendele «Hacer las compras» en Usuarios, en la PC.</p>
    {/if}
    <label class="campo importe">
      <span>{rotulos.tope}</span>
      <span class="caja"><span class="u" aria-hidden="true">$</span><CampoMonto name="tope" bind:value={tope} /></span>
    </label>
    <label class="campo importe">
      <span>{rotulos.efectivo}</span>
      <span class="caja"><span class="u" aria-hidden="true">$</span><CampoMonto name="efectivo" bind:value={efectivo} /></span>
      <span class="aclara">{rotulos.aclaraEfectivo}</span>
    </label>
    <label class="campo" class:mal={consultarPb === null}>
      <span>{rotulos.consultar}</span>
      <span class="caja"><input type="text" inputmode="decimal" name="consultar" autocomplete="off" maxlength="6" bind:value={consultar} /><span class="u">% o más</span></span>
      {#if consultarPb === null}<span class="ayuda"><Icono nombre="error" />El porcentaje va de 1 a 100.</span>{/if}
    </label>
    <div>
      <Llave texto={rotulos.costos} bind:puesta={conCostos} />
      <p class="nota">{rotulos.notaCostos}</p>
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
