<script lang="ts">
  // Lámina 04j «Conversaciones anteriores»: las mismas de la PC.
  import { fechaHistorial } from '../../lib/asistente'
  import type { EstadoVista } from '../../lib/asistenteVista'
  import ErrorReintento from './ErrorReintento.svelte'
  import Hoja from './Hoja.svelte'
  import Icono from './Icono.svelte'

  let {
    e,
    ocupado,
    elegir,
    mas,
    releer,
    otra,
    cerrar,
  }: { e: EstadoVista; ocupado: boolean; elegir: (id: number) => void; mas: () => void; releer: () => void; otra: () => void; cerrar: () => void } = $props()
</script>

<Hoja titulo="Conversaciones" {cerrar}>
  {#if e.errorHistorial}
    <ErrorReintento mensaje="No se pudieron leer las conversaciones." probar={releer} />
  {:else if e.historial.length === 0}
    <p class="nota">Todavía no hay conversaciones.</p>
  {:else}
    <div class="panel">
      {#each e.historial as c (c.id)}
        <button type="button" class="renglon charla" class:elegido={c.id === e.elegida} aria-current={c.id === e.elegida ? 'true' : undefined} disabled={ocupado} onclick={() => elegir(c.id)}>
          <span class="t"><b>{c.primeraPregunta}</b><small>{fechaHistorial(c.creadoEn)}</small></span>{#if c.id === e.elegida}<Icono nombre="tilde" />{:else}<Icono nombre="ir" clase="ir" />{/if}
        </button>
      {/each}
    </div>
    {#if e.siguienteAntesDeId !== null}<button type="button" class="btn borde ancho" disabled={e.cargandoMas} onclick={mas}>Ver más</button>{/if}
  {/if}
  {#snippet pie()}
    <button type="button" class="btn lleno principal" disabled={ocupado} onclick={otra}>Empezar otra</button>
  {/snippet}
</Hoja>
