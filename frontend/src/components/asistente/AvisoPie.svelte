<script lang="ts">
  // Aviso de una línea del Asistente (guía Almacén §3.8; dibujos AsistenteSinConexion, Cupo, Ocupado, ClaveRechazada,
  // Cancelado): ámbar para lo que se arregla solo, azul informativo, rojo para la clave o un error, y una nota
  // neutra sin ícono («Cancelaste la consulta.»). El ícono nunca va solo: el texto lo dice.
  import type { Aviso } from '../../lib/asistente'

  interface Props {
    aviso: Aviso
  }
  let { aviso }: Props = $props()

  const FORMAS = {
    ambar: { caja: 'border-aviso-borde bg-aviso-fondo text-aviso-texto', icono: 'bg-aviso', simbolo: '!' },
    azul: { caja: 'border-info-borde bg-info-fondo text-info-texto', icono: 'bg-foco', simbolo: 'i' },
    rojo: { caja: 'border-error-borde bg-error-fondo text-error-texto', icono: 'bg-error', simbolo: '✕' },
  } as const
</script>

{#if aviso.tono === 'neutro'}
  <div role="status" class="shrink-0 self-start rounded-[0.75em] bg-fondo px-[1em] py-[0.75em] text-[0.9375em] text-tinta-suave" data-testid="asistente-aviso" data-tono="neutro">
    {aviso.texto}
  </div>
{:else}
  {@const f = FORMAS[aviso.tono === 'ambar' ? 'ambar' : aviso.tono === 'azul' ? 'azul' : 'rojo']}
  <div
    role="status"
    class="flex min-h-[3.25em] shrink-0 items-center gap-[0.75em] rounded-[0.75em] border py-[0.25em] pr-[0.5em] pl-[0.75em] {f.caja}"
    data-testid="asistente-aviso"
    data-tono={aviso.tono}
  >
    <span aria-hidden="true" class="flex h-[1.75em] w-[1.75em] shrink-0 items-center justify-center rounded-full font-black text-white {f.icono}">{f.simbolo}</span>
    <span class="flex-1 text-[0.9375em] tabular-nums">{aviso.texto}</span>
  </div>
{/if}
