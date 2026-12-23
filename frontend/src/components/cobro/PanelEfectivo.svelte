<script lang="ts">
  // Panel de efectivo del cobro (T-DIS-03, tanda 2; «Falta» con los medios para el resto, lienzo «Todas las
  // pantallas y flujos», CobroEfectivoFalta). Solo presentación: el vuelto y los handlers
  // llegan de ModalCobro (tramosCobro). Botones con tabindex -1 y mousedown sin foco (RN-15).
  import type { AccionBillete, MedioPago } from '../../lib/cobro'
  import { formatearEntrada } from '../../lib/montoEntrada'
  import type { TeclaNumerica } from '../../lib/tecladoNumerico'
  import TecladoNumerico from '../marco/TecladoNumerico.svelte'

  interface Props {
    tramoId: number | string
    recibido: string
    /** Monto del tramo (solo en mixto). */
    monto: string
    enMixto: boolean
    enviando: boolean
    vuelto: string
    teclas: { billete1000: string; billete2000: string; billete10000: string; billete20000: string; justo: string }
    onRecibidoInput: (ev: Event) => void
    onRecibidoKeydown: (ev: KeyboardEvent) => void
    onMontoInput: (ev: Event) => void
    onBillete: (accion: AccionBillete) => void
    onTecla: (tecla: TeclaNumerica) => void
    onQuitar: () => void
    /** Un solo medio y el recibido no alcanza: lo que falta (lienzo CobroEfectivoFalta); null si alcanza. */
    falta?: string | null
    /** Botones «¿Con qué paga el resto?»: el medio y si se puede (con cuenta, fiado habilitado). */
    mediosResto?: { medio: MedioPago; etiqueta: string; habilitado: boolean }[]
    onResto?: (m: MedioPago) => void
  }
  const {
    tramoId, recibido, monto, enMixto, enviando, vuelto, teclas, onRecibidoInput, onRecibidoKeydown, onMontoInput, onBillete, onTecla, onQuitar,
    falta = null, mediosResto = [], onResto,
  }: Props = $props()
  const sinFoco = (ev: MouseEvent) => ev.preventDefault()

  // Como el lienzo: 56 px de alto (los da la grilla), 18 px, «Justo» verde claro y «Borrar» gris.
  const claseBoton =
    'flex h-full items-center justify-center gap-[0.5em] rounded-[0.5556em] border border-borde bg-white px-[0.5em] text-[1.125em] font-bold text-tinta hover:bg-fondo disabled:opacity-60'
  const billetes = $derived([
    { accion: 'billete_1000', texto: '$1.000', tecla: teclas.billete1000, clase: claseBoton },
    { accion: 'billete_2000', texto: '$2.000', tecla: teclas.billete2000, clase: claseBoton },
    { accion: 'billete_10000', texto: '$10.000', tecla: teclas.billete10000, clase: claseBoton },
    { accion: 'billete_20000', texto: '$20.000', tecla: teclas.billete20000, clase: claseBoton },
    { accion: 'justo', texto: 'Justo', tecla: teclas.justo, clase: claseBoton.replace('border-borde bg-white', 'border-exito-borde bg-exito-fondo').replace('text-tinta hover:bg-fondo', 'text-exito-texto hover:bg-exito-borde') },
    { accion: 'retroceso', texto: 'Borrar', tecla: '', clase: claseBoton.replace('text-tinta ', 'text-tinta-2 ') },
  ] as { accion: AccionBillete; texto: string; tecla: string; clase: string }[])
</script>

<div class="flex min-h-0 flex-1 flex-col gap-[0.875em]" data-testid="cobro-efectivo">
  {#if enMixto}
    <!-- Mixto (lienzo CobroMixto): «Quitar esta parte» como enlace. El monto de la parte en efectivo sigue a la
         vista (diferencia deliberada: sin él no hay vuelto cuando paga su parte con un billete más grande). -->
    <div class="flex shrink-0 items-center gap-[0.75em]">
      <label class="shrink-0 text-[0.8125em] font-bold uppercase leading-[normal] tracking-[0.05em] text-tinta-2" for="cobro-monto-efectivo-{tramoId}">Monto efectivo</label>
      <input
        id="cobro-monto-efectivo-{tramoId}"
        value={monto}
        data-campo="monto"
        oninput={onMontoInput}
        class="h-[2.4em] min-w-0 flex-1 rounded-[0.5em] border border-borde-fuerte bg-white px-[0.8em] text-right text-[1.25em] font-bold tabular-nums text-tinta"
        type="text"
        inputmode="decimal"
        autocomplete="off"
        spellcheck="false"
      />
      <button
        type="button"
        tabindex="-1"
        disabled={enviando}
        onmousedown={sinFoco}
        onclick={onQuitar}
        class="inline-flex min-h-[2.75em] shrink-0 items-center px-[0.75em] text-[1em] font-semibold text-marca underline hover:text-marca-oscuro disabled:opacity-60"
      >
        Quitar esta parte
      </button>
    </div>
  {/if}

  <div class="flex flex-col gap-[0.375em]">
    <label class="text-[0.8125em] font-bold uppercase leading-[normal] tracking-[0.05em] text-tinta-2" for="cobro-recibido-{tramoId}">Recibido en efectivo</label>
    <span
      class="flex h-[calc(4.5em+5px)] items-center justify-end rounded-[0.75em] border-[2.5px] border-foco px-[1.25em] shadow-[0_0_0_4px_var(--color-foco-halo)]"
    >
      <input
        id="cobro-recibido-{tramoId}"
        value={formatearEntrada(recibido)}
        data-campo="recibido"
        onkeydown={onRecibidoKeydown}
        oninput={onRecibidoInput}
        class="sin-aro w-full border-0 bg-transparent px-[2px] py-[1px] text-right text-[2.5em] font-extrabold tabular-nums text-tinta outline-0"
        type="text"
        inputmode="decimal"
        autocomplete="off"
        spellcheck="false"
        placeholder="$0"
      />
    </span>
  </div>

  <div class="flex min-h-0 flex-1 gap-[0.875em]">
    <div class="flex min-w-0 flex-1 flex-col gap-[0.875em]">
      <div class="grid grid-cols-2 auto-rows-[3.5em] gap-[0.5em]">
        {#each billetes as b (b.accion)}
          <button
            type="button"
            tabindex="-1"
            disabled={enviando}
            onmousedown={(ev) => ev.preventDefault()}
            onclick={() => onBillete(b.accion)}
            class={b.clase}
          >
            {#if b.tecla}<kbd>{b.tecla}</kbd>{/if}
            <span class="tabular-nums">{b.texto}</span>
          </button>
        {/each}
      </div>

      {#if falta !== null}
        <div role="status" class="flex flex-1 flex-col justify-center gap-[0.5em] rounded-[0.75em] border border-aviso-borde-suave bg-aviso-fondo px-[0.875em] py-[0.75em] text-aviso-texto" data-testid="cobro-falta-efectivo">
          <span class="flex items-center justify-between gap-[0.5em]">
            <span class="flex flex-col leading-[1.2]">
              <span class="font-bold">Falta</span>
              <span class="text-[0.8125em] font-semibold text-aviso-texto-2">¿Con qué paga el resto?</span>
            </span>
            <span class="text-[2.125em] font-extrabold tracking-[-0.02em] tabular-nums" data-testid="cobro-vuelto">{falta}</span>
          </span>
          <span class="grid grid-cols-2 gap-[0.375em]">
            {#each mediosResto as m (m.medio)}
              <button
                type="button"
                tabindex="-1"
                disabled={enviando || !m.habilitado}
                onmousedown={sinFoco}
                onclick={() => onResto?.(m.medio)}
                data-testid="resto-con-{m.medio.toLowerCase()}"
                class="flex h-[2.8em] min-h-[44px] items-center justify-center rounded-[0.6667em] border border-aviso-boton bg-white text-[0.9375em] font-bold text-tinta hover:bg-suave disabled:opacity-50"
              >
                {m.etiqueta}
              </button>
            {/each}
          </span>
        </div>
      {:else}
        <div class="flex flex-1 flex-col justify-center {enMixto ? 'min-h-[5.5em]' : 'min-h-[7em]'} rounded-[0.75em] bg-exito-fondo px-[1.25em]">
          <span class="text-[1em] font-semibold leading-[normal] text-exito-texto">Vuelto</span>
          <span class="text-[3em] font-extrabold leading-[1.1] tracking-[-0.02em] tabular-nums text-exito-texto" data-testid="cobro-vuelto">{vuelto}</span>
        </div>
      {/if}
    </div>

    <TecladoNumerico {onTecla} deshabilitado={enviando} />
  </div>
</div>
