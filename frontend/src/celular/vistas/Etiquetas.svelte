<script lang="ts">
  // Lámina 04 «Imprimir · la cola»: la misma que ve la PC; sale por la impresora de la caja.
  import { onMount } from 'svelte'
  import { SvelteSet } from 'svelte/reactivity'
  import type { Etiqueta } from '../../lib/etiquetasApi'
  import Barra from '../componentes/Barra.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { textoFallo } from '../lib/avisos'
  import { cuando, los100g, plata, type Catalogo } from '../lib/fichaCelular'
  import type { ProductosCelular } from '../lib/productosCelular'

  let {
    catalogo,
    productos,
    franja,
    ofertas = undefined,
  }: {
    catalogo: Catalogo
    productos: ProductosCelular
    franja: 'conectado' | 'sin_red'
    /** Solo el Dueño: cuántas ofertas vigentes hay para hacer cartel. */
    ofertas?: () => Promise<number>
  } = $props()

  let carteles = $state<number | null>(null)
  onMount(() => {
    void ofertas?.().then(
      (n) => (carteles = n),
      () => {},
    )
  })

  let cola = $state.raw<Etiqueta[] | null>(null)
  let error = $state<string | null>(null)
  let imprimiendo = $state(false)
  let aviso = $state<string | null>(null)
  let frenada = $state<{ salieron: number; total: number; faltan: number[] } | null>(null)
  const sacadas = new SvelteSet<number>()

  const filas = $derived(frenada ? (cola ?? []).filter((e) => frenada!.faltan.includes(e.id)) : (cola ?? []))
  const elegidas = $derived(filas.filter((e) => !sacadas.has(e.id)).map((e) => e.id))

  async function cargar(): Promise<void> {
    error = null
    try {
      cola = await catalogo.pendientes()
    } catch (e) {
      error = textoFallo(e)
    }
  }
  onMount(() => void cargar())

  function detalle(e: Etiqueta): string {
    const precio =
      e.precioCentavos == null ? 'Sin precio fijo' : e.pesable ? `${plata(e.precioCentavos)} el kilo · ${los100g(e.precioCentavos)}` : plata(e.precioCentavos)
    if (frenada) return `${precio} · sin imprimir`
    const motivo =
      e.motivo === 'PRODUCTO_NUEVO' ? 'producto nuevo' : e.motivo === 'MANUAL' ? `la agregaron ${cuando(e.createdAt)}` : `cambió de precio ${cuando(e.createdAt)}`
    return e.pesable ? precio : `${precio} · ${motivo}`
  }

  const alternar = (id: number) => (sacadas.has(id) ? sacadas.delete(id) : sacadas.add(id))

  async function imprimir(): Promise<void> {
    const ids = [...elegidas]
    if (ids.length === 0 || imprimiendo) return
    imprimiendo = true
    error = null
    aviso = null
    try {
      const r = await productos.imprimirEtiquetas(ids)
      aviso = r.aviso ?? null
      const faltan = ids.filter((id) => !r.impresas.includes(id))
      frenada = r.fallidaId === null ? null : { salieron: ids.length - faltan.length, total: ids.length, faltan }
      await cargar()
    } catch (e) {
      error = textoFallo(e, 'Sin conexión con el local. Reintentá y se imprimen solo las que faltan.')
    } finally {
      imprimiendo = false
    }
  }
  const escanear = () => (location.hash = '#/escanear/etiqueta')
</script>

<Barra titulo="Imprimir">
  {#snippet acciones()}
    <button type="button" class="btn-icono" aria-label="Escanear para agregar etiquetas" onclick={escanear}><Icono nombre="escanear" /></button>
  {/snippet}
</Barra>
<Franja estado={franja} />
<main class="cuerpo">
  {#if ofertas && !frenada}
    <div class="chips" role="group" aria-label="Qué imprimir">
      <button type="button" class="chip" aria-pressed="true"><Icono nombre="tilde" />Etiquetas{cola === null ? '' : ` · ${filas.length}`}</button>
      <button type="button" class="chip" aria-pressed="false" onclick={() => (location.hash = '#/imprimir/carteles')}>
        Carteles de oferta{carteles === null ? '' : ` · ${carteles}`}
      </button>
    </div>
  {/if}
  {#if cola === null}
    {#if error}
      <p class="fallo" role="alert"><Icono nombre="error" />No se pudo cargar. Probá de nuevo.</p>
      <button type="button" class="btn borde ancho" onclick={() => void cargar()}>Probar de nuevo</button>
    {:else}
      <Esqueleto />
    {/if}
  {:else if filas.length === 0}
    <div class="vacio">
      <Icono nombre="imprimir" /><b>No hay etiquetas para imprimir</b>
      <p>Aparecen solas cuando cambia un precio. También podés escanear un producto de la góndola.</p>
      <button type="button" class="btn lleno principal" onclick={escanear}><Icono nombre="escanear" />Escanear para agregar</button>
    </div>
  {:else}
    {#if frenada}
      <div class="panel frenada" role="status">
        <b>La impresora se frenó</b>
        <p class="nota">Salieron {frenada.salieron} de {frenada.total} etiquetas. Revisá que tenga papel y que la tapa esté cerrada.</p>
        <progress class="avance" max={frenada.total} value={frenada.salieron} aria-hidden="true"></progress>
        <span class="estado error"><Icono nombre="error" />Faltan {frenada.faltan.length} etiquetas</span>
      </div>
    {:else if !ofertas}
      <div class="chips" role="group" aria-label="Qué imprimir">
        <button type="button" class="chip" aria-pressed="true"><Icono nombre="tilde" />Etiquetas · {filas.length}</button>
      </div>
    {/if}
    <div class="panel">
      {#each filas as e (e.id)}
        <button type="button" class="renglon" role="checkbox" aria-checked={!sacadas.has(e.id)} onclick={() => alternar(e.id)}>
          <span class="casilla"><Icono nombre="tilde" /></span>
          <span class="t"><b>{e.nombre}</b><small>{detalle(e)}</small></span>
        </button>
      {/each}
    </div>
    {#if !frenada}<button type="button" class="btn texto" onclick={escanear}><Icono nombre="escanear" />Escanear para agregar</button>{/if}
    {#if error}<p class="fallo" role="alert"><Icono nombre="error" />{error}</p>{/if}
  {/if}
  {#if !frenada}<div class="panel"><a class="renglon" href="#/imprimir/control"><Icono nombre="etiqueta" /><span class="t"><b>Control de góndola</b></span><Icono nombre="ir" clase="ir" /></a></div>{/if}
  {#if aviso}<p class="nota" role="status"><Icono nombre="alerta" />{aviso}</p>{/if}
</main>
{#if filas.length > 0}
  <div class="pie-fijo-app">
    {#if frenada}
      <span class="t">Las {frenada.salieron} que salieron ya no están en la lista<b>{elegidas.length} por imprimir</b></span>
      <button type="button" class="btn lleno principal" disabled={imprimiendo || elegidas.length === 0} onclick={() => void imprimir()}>Reintentar</button>
    {:else}
      <span class="t">Salen en la impresora de la caja<b>{elegidas.length === 1 ? '1 elegida' : `${elegidas.length} elegidas`}</b></span>
      <button
        type="button"
        class="btn lleno principal"
        aria-label={elegidas.length === 1 ? 'Imprimir 1 etiqueta' : `Imprimir ${elegidas.length} etiquetas`}
        disabled={imprimiendo || elegidas.length === 0}
        onclick={() => void imprimir()}
      >
        {#if imprimiendo}<span class="gira"></span>{:else}<Icono nombre="imprimir" />{/if}Imprimir {elegidas.length}
      </button>
    {/if}
  </div>
{/if}
