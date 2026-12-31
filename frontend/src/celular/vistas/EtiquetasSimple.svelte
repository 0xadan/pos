<script lang="ts">
  // Vista simple «Etiquetas» (lámina 04f §5): la misma cola que ve la PC.
  import { onMount } from 'svelte'
  import { SvelteSet } from 'svelte/reactivity'
  import type { Etiqueta } from '../../lib/etiquetasApi'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Icono from '../componentes/Icono.svelte'
  import PantallaSimple from '../componentes/PantallaSimple.svelte'
  import { textoFallo, type Avisar } from '../lib/avisos'
  import { plata, type Catalogo } from '../lib/fichaCelular'
  import { atrasDe } from '../lib/pasos.svelte'
  import type { ProductosCelular } from '../lib/productosCelular'
  import Escaner from './Escaner.svelte'
  import ImprimirEtiquetas from './ImprimirEtiquetas.svelte'

  let { catalogo, productos, franja, avisar }: { catalogo: Catalogo; productos: ProductosCelular; franja: 'conectado' | 'sin_red'; avisar: Avisar } = $props()

  let cola = $state.raw<Etiqueta[] | null>(null)
  let error = $state<string | null>(null)
  let paso = $state<'lista' | 'camara' | 'imprimir'>('lista')
  const sacadas = new SvelteSet<number>()
  const elegidas = $derived((cola ?? []).filter((e) => !sacadas.has(e.id)))

  const precio = (e: Etiqueta): string => (e.precioCentavos == null ? 'Sin precio fijo' : e.pesable ? `${plata(e.precioCentavos)} el kilo` : plata(e.precioCentavos))
  const alternar = (id: number) => (sacadas.has(id) ? sacadas.delete(id) : sacadas.add(id))

  async function cargar(): Promise<void> {
    error = null
    try {
      cola = await catalogo.pendientes()
    } catch (e) {
      error = textoFallo(e)
    }
  }
  onMount(() => void cargar())

  atrasDe(
    () => paso !== 'lista',
    () => {
      paso = 'lista'
      void cargar()
    },
  )

  async function leido(codigos: string[], origen: 'lector' | 'teclado'): Promise<void> {
    const p = await catalogo.porCodigo(codigos, origen)
    if (p === null) {
      avisar(franja === 'sin_red' ? 'No está en los datos de este celular' : 'Este producto no está cargado')
      return
    }
    await productos.encolarEtiqueta(p.id)
    avisar(`${p.nombre} · agregada`)
    paso = 'lista'
    await cargar()
  }
</script>

{#if paso === 'camara'}
  <Escaner {catalogo} simple={{ titulo: 'Etiquetas', leido }} />
{:else if paso === 'imprimir'}
  <ImprimirEtiquetas {franja} {productos} renglones={elegidas.map((e) => ({ nombre: e.nombre, precio: precio(e) }))} ids={async () => elegidas.map((e) => e.id)} />
{:else}
  <PantallaSimple titulo="Etiquetas" {franja} accion={cola !== null && cola.length > 0 ? boton : undefined}>
    {#if cola === null}
      {#if error}
        <p class="fallo" role="alert"><Icono nombre="error" />{error}</p>
        <button type="button" class="btn borde ancho" onclick={() => void cargar()}>Probar de nuevo</button>
      {:else}
        <Esqueleto />
      {/if}
    {:else if cola.length === 0}
      <div class="vacio">
        <Icono nombre="etiqueta" /><b>No hay etiquetas para imprimir</b>
        <button type="button" class="btn borde" onclick={() => (paso = 'camara')}><Icono nombre="camara" />Agregar con la cámara</button>
      </div>
    {:else}
      <h2 class="rotulo primero">Para imprimir · {elegidas.length === 1 ? '1 elegida' : `${elegidas.length} elegidas`}</h2>
      <div class="panel">
        {#each cola as e (e.id)}
          <button type="button" class="renglon" role="checkbox" aria-checked={!sacadas.has(e.id)} onclick={() => alternar(e.id)}>
            <span class="casilla"><Icono nombre="tilde" /></span>
            <span class="t"><b>{e.nombre}</b><small>{precio(e)}</small></span>
          </button>
        {/each}
      </div>
      <button type="button" class="btn borde ancho" onclick={() => (paso = 'camara')}><Icono nombre="camara" />Agregar con la cámara</button>
    {/if}
    <div class="panel"><a class="renglon" href="#/imprimir/control"><Icono nombre="etiqueta" /><span class="t"><b>Control de góndola</b></span><Icono nombre="ir" clase="ir" /></a></div>
  </PantallaSimple>
{/if}

{#snippet boton()}
  <button type="button" class="btn lleno principal ancho" disabled={elegidas.length === 0} onclick={() => (paso = 'imprimir')}>
    <Icono nombre="imprimir" />{elegidas.length === 1 ? 'Imprimir 1 etiqueta' : `Imprimir ${elegidas.length} etiquetas`}
  </button>
{/snippet}
