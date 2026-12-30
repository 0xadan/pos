<script lang="ts">
  // Elegir un producto en la vista simple (lámina 04f): la cámara o el nombre. La usan «Ver un precio», Etiquetas y,
  // después, ofertas y pedidos.
  import type { Snippet } from 'svelte'
  import { textoFallo } from '../lib/avisos'
  import type { Catalogo, Renglon } from '../lib/fichaCelular'
  import Escaner from '../vistas/Escaner.svelte'
  import BotonGrande from './BotonGrande.svelte'
  import Esqueleto from './Esqueleto.svelte'
  import Icono from './Icono.svelte'
  import PantallaSimple from './PantallaSimple.svelte'

  let {
    titulo,
    franja,
    catalogo,
    paso,
    ir,
    elegido,
    noEsta,
    antes = undefined,
  }: {
    titulo: string
    franja: 'conectado' | 'sin_red'
    catalogo: Catalogo
    paso: 'elegir' | 'camara' | 'buscar'
    ir: (paso: 'camara' | 'buscar') => void
    elegido: (id: number) => void
    /** Un código leído o escrito que no está cargado. */
    noEsta: (codigo: string) => void
    /** Arriba de los dos caminos (la pregunta del paso). */
    antes?: Snippet
  } = $props()

  let texto = $state('')
  let lista = $state.raw<Renglon[] | null>(null)
  let buscado = $state('')
  let error = $state<string | null>(null)
  let pedido = 0

  const consulta = $derived(texto.trim().length >= 2 ? texto.trim() : '')

  async function buscar(q: string): Promise<void> {
    const mio = ++pedido
    error = null
    try {
      const r = await catalogo.listar(q)
      if (mio !== pedido) return
      lista = r
      buscado = q
    } catch (e) {
      if (mio === pedido) error = textoFallo(e)
    }
  }

  $effect(() => {
    const q = consulta
    if (paso !== 'buscar') return
    if (q === '') {
      pedido++
      lista = null
      error = null
      return
    }
    const espera = setTimeout(() => void buscar(q), 250)
    return () => clearTimeout(espera)
  })

  async function leido(codigos: string[], origen: 'lector' | 'teclado'): Promise<void> {
    const p = await catalogo.porCodigo(codigos, origen)
    if (p === null) noEsta(codigos[0])
    else elegido(p.id)
  }

  const enfocar = (nodo: HTMLInputElement) => nodo.focus()
</script>

{#snippet buscador()}
  <div class="buscador">
    <div class="caja">
      <Icono nombre="buscar" />
      <input type="search" name="buscar" aria-label="Buscar por nombre o código" autocomplete="off" enterkeyhint="search" placeholder="Nombre o código" bind:value={texto} use:enfocar />
      {#if texto !== ''}<button type="button" class="btn-icono" aria-label="Borrar lo escrito" onclick={() => (texto = '')}><Icono nombre="cerrar" /></button>{/if}
    </div>
  </div>
{/snippet}

{#if paso === 'camara'}
  <Escaner {catalogo} simple={{ titulo, leido }} />
{:else if paso === 'buscar'}
  <PantallaSimple {titulo} {franja} antes={buscador}>
    {#if error}
      <p class="fallo" role="alert"><Icono nombre="error" />{error}</p>
      <button type="button" class="btn borde ancho" onclick={() => void buscar(consulta)}>Probar de nuevo</button>
    {:else if consulta === ''}
      <!-- Nada escrito todavía. -->
    {:else if lista === null}
      <Esqueleto />
    {:else if lista.length === 0}
      <div class="vacio"><Icono nombre="buscar" /><b>No encontramos nada con «{buscado}»</b></div>
    {:else}
      <div class="panel">
        {#each lista.slice(0, 50) as p (p.id)}
          <button type="button" class="renglon" onclick={() => elegido(p.id)}>
            <span class="t"><b>{p.nombre}</b></span><span class="n">{p.precio}</span><Icono nombre="ir" clase="ir" />
          </button>
        {/each}
      </div>
    {/if}
  </PantallaSimple>
{:else}
  <PantallaSimple {titulo} {franja}>
    {@render antes?.()}
    <div class="botones-grandes">
      <BotonGrande icono="camara" texto="Leer con la cámara" onclick={() => ir('camara')} />
      <BotonGrande icono="buscar" texto="Buscar por nombre" onclick={() => ir('buscar')} />
    </div>
  </PantallaSimple>
{/if}
