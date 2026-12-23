<script lang="ts">
  // Lista de avisos de salud (RF-75; T-PC4-04, diseño AvisosLista / AvisosListaZ, GUIA-ALMACEN 2.3 y 3.9): 640×460, sin
  // pie, una fila por aviso, sin «Ver los» ni ✕. Se abre encima del modal que la llama (caja o previa del Z). La ✕ y Esc
  // la cierran; Esc lo resuelve quien la monta (teclado/caja.ts). Modo MODAL: el lector se ignora.
  import { onMount } from 'svelte'
  import { textoAviso } from '../../lib/agendaVista'
  import type { Aviso } from '../../lib/saludApi'
  import { operador } from '../../stores/operador.svelte'
  import { pagosAvisos } from '../../stores/pagosAvisos.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import { agruparAvisos } from '../../lib/saludVista'

  interface Props {
    avisos: readonly Aviso[]
    onCerrar: () => void
    /** Nombre accesible de la ✕: «Cerrar» en la caja, «Volver al cierre» en la previa del Z. */
    ariaCerrar?: string
  }
  const { avisos, onCerrar, ariaCerrar = 'Cerrar' }: Props = $props()

  let dialogo: HTMLDivElement | undefined = $state()
  // Los pagos a proveedores por vencer (RF-43) también van acá, solo para el Dueño (lienzo 00f4).
  const todos = $derived<Aviso[]>([
    ...avisos,
    ...(operador.estado.rol === 'DUENO'
      ? pagosAvisos.avisos.map((a) => ({ codigo: `PAGO_${a.datos.pagoPendienteId}`, nivel: a.nivel, texto: textoAviso(a), datos: {} as Record<string, unknown> }))
      : []),
  ])
  const grupos = $derived(agruparAvisos(todos))

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    dialogo?.focus()
    return () => {
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })
</script>

<MarcoModal
  titulo="Avisos"
  idTitulo="titulo-avisos"
  tamano="h-[28.75em] max-w-[40em]"
  capa="encima"
  testid="modal-avisos"
  testidCerrar="modal-avisos-cerrar"
  {ariaCerrar}
  bind:dialogo
  {onCerrar}
>
  <div class="flex flex-col gap-[0.5em]" data-testid="avisos-lista">
    {#each grupos as g (g.grupo)}
      <h3 class="m-0 mt-[0.25em] text-[0.8125em] leading-[1.3846] font-bold tracking-[0.06em] text-tinta-2 uppercase" data-testid="avisos-grupo-{g.grupo}">{g.titulo}</h3>
      {#each g.avisos as p (p.aviso.codigo + p.titulo)}
        <div
          role={g.grupo === 'resolver' ? 'alert' : 'status'}
          data-testid="linea-aviso"
          data-nivel={p.aviso.nivel}
          data-codigo={p.aviso.codigo}
          class="flex items-center gap-[0.75em] rounded-[0.75em] border px-[0.75em] py-[0.5em] leading-[normal] {g.grupo === 'resolver'
            ? 'border-aviso-borde bg-aviso-fondo text-aviso-texto'
            : 'border-borde bg-suave text-tinta-suave'}"
        >
          <span aria-hidden="true" class="flex size-[1.75em] flex-none items-center justify-center rounded-full font-black text-white {g.grupo === 'resolver' ? 'bg-aviso' : 'bg-tinta-3'}"
            >{g.grupo === 'resolver' ? '!' : 'i'}</span
          >
          <span class="flex min-w-0 flex-1 flex-col gap-[0.0625em]">
            <b class="text-[0.9375em]" data-testid="linea-aviso-texto">{p.titulo}</b>
            {#if p.detalle}<span class="text-[0.875em]">{p.detalle}</span>{/if}
          </span>
        </div>
      {/each}
    {/each}
  </div>
</MarcoModal>
