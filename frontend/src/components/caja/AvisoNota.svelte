<script lang="ts">
  // Banda de la nota para el turno (T-PC4-08; RF-91, CP-72; dibujos CajaNota, CajaNotasVarias, CajaNotaLarga y
  // CajaNotaMarcada). Va en el lugar del aviso de una línea, familia azul: la nota más vieja cortada con «…», quién
  // y cuándo, «Hecha», «Ver las N» (si hay más de una) y ✕. Si «Hecha» falla, la misma banda muestra el aviso rojo
  // «No se pudo marcar la nota.» con ✕ (decisión 6 del Dueño, sin dibujo). Ningún botón toma el foco (RN-15): el
  // lector sigue escribiendo en Código. Solo presentación.
  import { pieNota, verLasN, type NotaTurno } from '../../lib/notasTurno'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'

  let {
    notas,
    error,
    onHecha,
    onVerTodas,
    onCerrar,
    onCerrarError,
  }: {
    /** Notas de la banda (anteriores a la apertura), de la más vieja a la más nueva; se muestra la primera. */
    notas: NotaTurno[]
    error: string | null
    onHecha: (id: number) => void
    onVerTodas: () => void
    onCerrar: () => void
    onCerrarError: () => void
  } = $props()

  const primera = $derived(notas[0] ?? null)
</script>

{#if primera}
  <div role="region" aria-label="Nota para el turno" data-testid="aviso-nota">
    {#if error}
      <Aviso tipo="error" titulo={error} rol="alert">
        {#snippet acciones()}<Boton variante="fantasma" tamano="renglon" sinFoco soloIcono icono="cerrar" nombre="Cerrar aviso" onclick={onCerrarError} />{/snippet}
      </Aviso>
    {:else}
      <Aviso tipo="info">
        <span class="flex min-w-0 items-baseline gap-2">
          <b class="truncate" title={primera.texto}>{primera.texto}</b>
          <span class="shrink-0 text-detalle text-tinta-suave tabular-nums">{pieNota(primera, new Date())}</span>
        </span>
        {#snippet acciones()}
          <Boton tamano="renglon" sinFoco icono="listo" onclick={() => onHecha(primera.id)}>Hecha</Boton>
          {#if notas.length > 1}
            <Boton tamano="renglon" sinFoco onclick={onVerTodas}>{verLasN(notas.length)}</Boton>
          {/if}
          <Boton variante="fantasma" tamano="renglon" sinFoco soloIcono icono="cerrar" nombre="Cerrar aviso" onclick={onCerrar} />
        {/snippet}
      </Aviso>
    {/if}
  </div>
{/if}
