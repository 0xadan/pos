<script lang="ts">
  // Por dónde empezar el control de góndola (RF-96, láminas 04r): primero lo que hace más tiempo no se mira.
  import { onMount, untrack } from 'svelte'
  import type { Api } from '../../lib/api'
  import type { Rubro } from '../../lib/productosApi'
  import ErrorReintento from '../componentes/ErrorReintento.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import HojaControl from '../componentes/HojaControl.svelte'
  import Icono from '../componentes/Icono.svelte'
  import PantallaSimple from '../componentes/PantallaSimple.svelte'
  import { alVolver } from '../lib/alVolver'
  import { textoFallo, type Avisar } from '../lib/avisos'
  import { llevaCartel, pedirPorMirar, type Control, type PorMirar } from '../lib/controlGondola'
  import type { Catalogo, Ficha } from '../lib/fichaCelular'

  let { api, catalogo, control, franja, avisar }: { api: Api; catalogo: Catalogo; control: Control; franja: 'conectado' | 'sin_red'; avisar: Avisar } = $props()

  let rubros = $state.raw<Rubro[]>([])
  let rubro = $state<number | null>(null)
  let lista = $state.raw<PorMirar[] | null>(null)
  let error = $state<string | null>(null)
  let mirando = $state.raw<Ficha | null>(null)
  let abriendo = false
  let pedido = 0
  // Lo recién contestado puede no haber subido todavía.
  const faltan = $derived((lista ?? []).filter((p) => !control.contestado(p.id)))

  async function cargar(): Promise<void> {
    const mio = ++pedido
    error = null
    try {
      const r = await pedirPorMirar(api, rubro)
      if (mio === pedido) lista = r
    } catch (e) {
      if (mio === pedido) error = textoFallo(e)
    }
  }
  async function abrir(id: number): Promise<void> {
    if (abriendo) return
    abriendo = true
    try {
      const f = await catalogo.ficha(id)
      if (llevaCartel(f)) mirando = f
      else avisar('Ese producto no tiene precio fijo: no lleva etiqueta.')
    } catch (e) {
      avisar(textoFallo(e))
    } finally {
      abriendo = false
    }
  }
  function elegir(id: number | null): void {
    if (id === rubro) return
    rubro = id
    lista = null
  }

  onMount(() => alVolver(document, () => void (franja === 'conectado' && cargar())))
  // Al abrir, al elegir otro rubro y al volver la conexión.
  $effect(() => {
    void rubro
    void franja
    untrack(() => {
      // Al cortarse queda a la vista lo que ya se había leído.
      if (franja === 'conectado' || lista === null) void cargar()
      if (rubros.length === 0) void catalogo.rubros().then((r) => (rubros = r.rubros), () => {})
    })
  })
</script>

<PantallaSimple titulo="Control de góndola" {franja} volver={() => (location.hash = '#/imprimir')}>
  {#if rubros.length > 1}
    <div class="chips fila" role="group" aria-label="Rubro">
      <button type="button" class="chip" aria-pressed={rubro === null} onclick={() => elegir(null)}>Todos</button>
      {#each rubros as r (r.id)}
        <button type="button" class="chip" aria-pressed={rubro === r.id} onclick={() => elegir(r.id)}>{r.nombre}</button>
      {/each}
    </div>
  {/if}
  {#if error && lista === null}
    <ErrorReintento mensaje={error} probar={() => void cargar()} />
  {:else if lista === null}
    <Esqueleto />
  {:else if faltan.length === 0}
    <div class="vacio"><Icono nombre="ok" /><b>No queda nada por mirar acá</b></div>
  {:else}
    <h2 class="rotulo">Hace más que no se miran</h2>
    <div class="panel">
      {#each faltan as p (p.id)}
        <button type="button" class="renglon" onclick={() => void abrir(p.id)}>
          <span class="t"><b>{p.nombre}</b><small>{p.cuando}</small></span><span class="n">{p.precio}</span><Icono nombre="ir" clase="ir" />
        </button>
      {/each}
    </div>
  {/if}
  {#snippet accion()}
    <button type="button" class="btn lleno principal ancho" onclick={() => (location.hash = '#/escanear/control')}><Icono nombre="escanear" />Escanear</button>
  {/snippet}
</PantallaSimple>

{#if mirando}
  <HojaControl
    ficha={mirando}
    {control}
    sinRed={franja === 'sin_red'}
    modal
    cerrar={() => (mirando = null)}
    hecho={(texto, id) => {
      if (mirando?.id === id) mirando = null
      avisar(texto)
    }}
  />
{/if}
