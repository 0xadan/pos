<script lang="ts">
  // Láminas 04d y 04m §5 «Compras»: los faltantes anotados. Sin costos ni importes.
  import { getContext } from 'svelte'
  import type { NivelFaltante } from '../../lib/faltantesApi'
  import Barra from '../componentes/Barra.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Fab from '../componentes/Fab.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import PestanasCompras from '../componentes/PestanasCompras.svelte'
  import SelloMotivo from '../componentes/SelloMotivo.svelte'

  let {
    faltantes,
    franja,
    error = null,
    reintentar = undefined,
    conPestanas = false,
  }: {
    /** Pedidos y Ofertas al lado (Dueño y Encargado). */
    conPestanas?: boolean
    /** null mientras carga. */
    faltantes: { productoId: number; nombre: string; detalle: string; nivel: NivelFaltante }[] | null
    franja: 'conectado' | 'sin_red'
    error?: string | null
    reintentar?: () => void
  } = $props()

  // En la vista simple no es «Compras» y no hay botón flotante: abajo están «Volver» e «Inicio».
  const enSimple = getContext<(() => boolean) | undefined>('celular-simple')
  const simple = $derived(enSimple?.() ?? false)

  let ver = $state<NivelFaltante | null>(null)
  const deNivel = (n: NivelFaltante | null) => (faltantes ?? []).filter((f) => n === null || f.nivel === n)

  const anotar = () => (location.hash = '#/productos')
</script>

<Barra titulo={simple ? 'Faltantes' : 'Compras'} />
<Franja estado={franja} />
<main class="cuerpo" class:con-fab={!simple}>
  {#if conPestanas}<PestanasCompras actual="Faltantes" cuantos={faltantes?.length} />{/if}
  {#if error}
    <p class="fallo" role="alert"><Icono nombre="error" />{error}</p>
    <button type="button" class="btn borde ancho" onclick={reintentar}>Probar de nuevo</button>
  {:else if faltantes === null}
    <Esqueleto />
  {:else if faltantes.length === 0}
    <div class="vacio">
      <Icono nombre="falta" /><b>No hay faltantes anotados</b>
      <button type="button" class="btn borde" onclick={anotar}><Icono nombre="sumar" />Anotar un faltante</button>
    </div>
  {:else}
    <div class="chips fila" role="group" aria-label="Qué mirar">
      {#each [[null, 'Todos'], ['ACABADO', 'Se acabó'], ['POCO', 'Queda poco']] as const as [n, texto] (texto)}
        <button type="button" class="chip" aria-pressed={ver === n} onclick={() => (ver = n)}>{#if ver === n}<Icono nombre="tilde" />{/if}{texto} · {deNivel(n).length}</button>
      {/each}
    </div>
    {#if deNivel(ver).length === 0}
      <div class="vacio"><Icono nombre="falta" /><b>No hay ninguno.</b></div>
    {:else}
      <div class="panel">
        {#each deNivel(ver) as f (f.productoId)}
          <a class="renglon largo" href="#/productos/{f.productoId}"><span class="t"><b>{f.nombre}</b><small>{f.detalle}</small><SelloMotivo motivo={f.nivel === 'POCO' ? 'QUEDA_POCO' : 'SE_ACABO'} /></span><Icono nombre="ir" clase="ir" /></a>
        {/each}
      </div>
    {/if}
    <button type="button" class="btn borde ancho" onclick={anotar}><Icono nombre="sumar" />Anotar un faltante</button>
  {/if}
</main>
{#if !simple}<Fab ruta={conPestanas ? '#/escanear/mayorista' : undefined} />{/if}
