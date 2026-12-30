<script lang="ts">
  // Lámina 04h «¿Quién vende?»: sin conexión no hay cómo comprobar el PIN. El Encargado no está en la lista.
  import Barra from '../componentes/Barra.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { rotuloRol } from '../lib/accesoCelular'
  import type { VendedorCopia } from '../lib/copia'

  let { vendedores, franja, elegir, volver }: { vendedores: VendedorCopia[]; franja: 'conectado' | 'sin_red'; elegir: (v: VendedorCopia) => void; volver: () => void } =
    $props()
</script>

<Barra titulo="¿Quién vende?" atras={volver} />
<Franja estado={franja} />
<main class="cuerpo">
  {#if vendedores.length === 0}
    <div class="vacio"><Icono nombre="persona" /><b>No hay nombres guardados en este celular</b><p>Se guardan cuando se conecta con el local.</p></div>
  {:else}
    <p class="nota">Se elige sin PIN y la venta queda anotada así.</p>
    <div class="panel">
      {#each vendedores as v (v.id)}
        <button type="button" class="renglon" onclick={() => elegir(v)}>
          <Icono nombre="persona" /><span class="t"><b>{v.nombre}</b><small>{rotuloRol(v.rol)}</small></span><Icono nombre="ir" clase="ir" />
        </button>
      {/each}
    </div>
  {/if}
</main>
