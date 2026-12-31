<script lang="ts">
  // Lámina 04f §6 «Carteles de ofertas activas»: el Encargado (y el Dueño en la vista simple). El modelo es el de
  // siempre de cada oferta; acá no se elige.
  import { onMount, tick } from 'svelte'
  import { SvelteSet } from 'svelte/reactivity'
  import VistaMolde from '../../components/carteles/VistaMolde.svelte'
  import type { Api } from '../../lib/api'
  import { crearClienteCarteles, type Partes } from '../../lib/cartelesApi'
  import { medidasDeSvg, svgAPng } from '../../lib/cartelesImprimir'
  import { instalarLetrasPagina } from '../../lib/cartelesLetras'
  import { MENSAJE_EN_COLA } from '../../lib/cartelesModal'
  import { tamanoDestino, type Medio } from '../../lib/cartelesModelos'
  import Confirmar from '../componentes/Confirmar.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Fallo from '../componentes/Fallo.svelte'
  import Icono from '../componentes/Icono.svelte'
  import Listo from '../componentes/Listo.svelte'
  import PantallaSimple from '../componentes/PantallaSimple.svelte'
  import { salvoOcupado } from '../lib/atras'
  import { textoFallo } from '../lib/avisos'
  import { crearImpresionCarteles, medioDe, modeloPara, SOLO_A4, textoImprimir, vigenciaDe } from '../lib/cartelesCelular'
  import { falloSimple, type FalloSimple } from '../lib/falloSimple'
  import { atrasDe } from '../lib/pasos.svelte'
  import { MAXIMO_OFERTAS } from '../lib/publicarCelular'

  let { api, pedirCrudo, franja, publica = false }: { api: Api; pedirCrudo: typeof fetch; franja: 'conectado' | 'sin_red'; /** Solo el Dueño (RF-57). */ publica?: boolean } = $props()

  const PLAZO_IMPRIMIR_MS = 15_000
  // svelte-ignore state_referenced_locally
  const carteles = crearClienteCarteles(api, (url, init) => pedirCrudo(url, { ...init, signal: AbortSignal.timeout(PLAZO_IMPRIMIR_MS) }))
  const impresion = crearImpresionCarteles(carteles)

  let lista = $state.raw<Partes[] | null>(null)
  let error = $state<string | null>(null)
  let paso = $state<'lista' | 'confirmar'>('lista')
  let ocupado = $state(false)
  let salieron = $state(0)
  let listo = $state<{ aviso?: string } | null>(null)
  let fallo = $state<FalloSimple | null>(null)
  const elegidas = new SvelteSet<number>()
  const tildadas = $derived((lista ?? []).filter((p) => elegidas.has(p.oferta_id)))
  const imprimibles = $derived(tildadas.filter((p) => medioDe(p) !== null))

  let oculto = $state<HTMLDivElement>()
  let dibujando = $state.raw<{ partes: Partes; medio: Medio; modelo: string } | null>(null)

  async function imagenDe(p: Partes): Promise<Blob> {
    await instalarLetrasPagina().catch(() => undefined)
    dibujando = { partes: p, medio: medioDe(p)!, modelo: modeloPara(p, null, [])! }
    await tick()
    const svg = oculto?.querySelector('svg')
    if (!svg) throw new Error('No se dibujó el cartel.')
    const t = tamanoDestino({ tipo: 'epson', ...medidasDeSvg(svg) })
    if (t.error !== null) throw new Error(t.error)
    return svgAPng(svg, t)
  }

  async function cargar(): Promise<void> {
    error = null
    try {
      lista = (await carteles.vigentes()).carteles
      for (const id of elegidas) if (!lista.some((p) => p.oferta_id === id)) elegidas.delete(id)
    } catch (e) {
      error = textoFallo(e)
    }
  }
  onMount(() => void cargar())

  atrasDe(
    () => ocupado || (paso === 'confirmar' && listo === null),
    salvoOcupado(
      () => ocupado,
      () => {
        if (fallo !== null) volverALista()
        else paso = 'lista'
      },
    ),
  )

  async function imprimir(): Promise<void> {
    if (ocupado) return
    ocupado = true
    fallo = null
    let enCola = false
    try {
      for (const p of imprimibles) {
        const c = await impresion.imprimir(await imagenDe(p), { copias: 1, ofertaId: p.oferta_id, version: p.version })
        // Lo que ya salió no se vuelve a mandar al reintentar.
        elegidas.delete(p.oferta_id)
        salieron++
        if (c.estado !== 'IMPRESA') enCola = true
      }
      listo = enCola ? { aviso: MENSAJE_EN_COLA } : {}
    } catch (e) {
      fallo = falloSimple(e, 'imprimir')
    } finally {
      ocupado = false
    }
  }

  function volverALista(): void {
    paso = 'lista'
    listo = null
    fallo = null
    salieron = 0
    void cargar()
  }
</script>

{#if listo}
  <Listo titulo="Carteles" {franja} texto="Se mandó a imprimir" detalle="{salieron === 1 ? '1 cartel' : `${salieron} carteles`}, en la impresora de la caja." aviso={listo.aviso} volver={volverALista} />
{:else if fallo}
  <Fallo titulo="Carteles" {franja} {fallo} probar={() => void imprimir()} volver={volverALista} />
{:else if paso === 'confirmar'}
  <Confirmar
    titulo="Carteles"
    {franja}
    pregunta="¿{textoImprimir(imprimibles.length)}?"
    boton={{ texto: 'Sí, imprimir', icono: 'imprimir' }}
    {ocupado}
    confirmar={() => void imprimir()}
  >
    <div class="panel">
      {#each imprimibles as p (p.oferta_id)}
        <div class="renglon"><span class="t"><b>{p.titulo}</b></span></div>
      {/each}
    </div>
    <p class="nota">Salen en la impresora de la caja.</p>
  </Confirmar>
{:else}
  <PantallaSimple titulo="Carteles" {franja} accion={lista !== null && lista.length > 0 ? boton : undefined}>
    {#if lista === null}
      {#if error}
        <p class="fallo" role="alert"><Icono nombre="error" />{error}</p>
        <button type="button" class="btn borde ancho" onclick={() => void cargar()}>Probar de nuevo</button>
      {:else}
        <Esqueleto />
      {/if}
    {:else if lista.length === 0}
      <div class="vacio"><Icono nombre="oferta" /><b>No hay ofertas activas</b></div>
    {:else}
      <h2 class="rotulo primero">Ofertas activas · {tildadas.length === 1 ? '1 elegida' : `${tildadas.length} elegidas`}</h2>
      <div class="panel">
        {#each lista as p (p.oferta_id)}
          {@const solo = medioDe(p) === null}
          <button
            type="button"
            class="renglon"
            role="checkbox"
            aria-checked={elegidas.has(p.oferta_id)}
            disabled={solo && !publica}
            onclick={() => (elegidas.has(p.oferta_id) ? elegidas.delete(p.oferta_id) : elegidas.add(p.oferta_id))}
          >
            <span class="casilla"><Icono nombre="tilde" /></span>
            <span class="t"><b>{p.titulo}</b><small>{solo ? SOLO_A4 : vigenciaDe(p)}</small></span>
          </button>
        {/each}
      </div>
    {/if}
  </PantallaSimple>
{/if}

{#snippet boton()}
  {#if publica}
    <button type="button" class="btn borde ancho" disabled={tildadas.length === 0 || tildadas.length > MAXIMO_OFERTAS} onclick={() => (location.hash = `#/publicar/${tildadas.map((p) => p.oferta_id).join()}`)}>
      <Icono nombre="compartir" />{tildadas.length > MAXIMO_OFERTAS ? `Se publican hasta ${MAXIMO_OFERTAS} juntas` : 'Publicar'}
    </button>
  {/if}
  <button type="button" class="btn lleno principal ancho" disabled={imprimibles.length === 0} onclick={() => (paso = 'confirmar')}>
    <Icono nombre="imprimir" />{imprimibles.length === 0 ? 'Imprimir carteles' : textoImprimir(imprimibles.length)}
  </button>
{/snippet}

<div class="fuera-de-pantalla" aria-hidden="true" bind:this={oculto}>
  {#if dibujando}
    <VistaMolde partes={dibujando.partes} medio={dibujando.medio} modelo={dibujando.modelo} />
  {/if}
</div>
