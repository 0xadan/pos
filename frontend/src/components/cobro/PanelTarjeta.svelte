<script lang="ts">
  // Tarjeta (lienzo K-Tarjeta-Point y -a-mano): «Con el Point / A mano», la terminal o cuenta, los datos del cupón a
  // mano (RF-77), cuotas y recargo (RF-53). Solo presentación: los handlers y los importes (recargo y total, con
  // aritmética entera) llegan de ModalCobro.
  import type { Snippet } from 'svelte'
  import type { CampoTramo } from '../../lib/tramosCobro'
  import Aviso from '../base/Aviso.svelte'
  import Campo from '../base/Campo.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'

  interface Props {
    tramoId: number
    integrada: boolean
    enviando: boolean
    manual: { aviso: string } | null
    valores: { marca: string; cuotas: string; recargoPct: string; lote: string; cupon: string; ultimos4: string }
    /** Textos ya formateados: «—» si el recargo todavía no es válido. */
    recargoTexto: string
    totalTexto: string
    /** La terminal elegida puede cobrar con Point: se elige «Con el Point» o «A mano». */
    hayPoint: boolean
    onModo: (aMano: boolean) => void
    onCampo: (campo: CampoTramo, ev: Event) => void
    /** Mensaje del backend si el lote y cupón ya se usaron (va en el campo). */
    errorCupon?: string | null
    cuenta: Snippet
    /** Monto de la parte (cobro en partes): va debajo de «Con el Point / A mano» (lámina K-Mixto-falta). */
    monto?: Snippet
  }
  const { tramoId, integrada, enviando, manual, valores, recargoTexto, totalTexto, hayPoint, onModo, onCampo, errorCupon = null, cuenta, monto }: Props = $props()

  const MARCAS_SUGERIDAS = ['Visa', 'Mastercard', 'Naranja', 'Cabal', 'Amex', 'Prex', 'Visa Débito', 'Mastercard Débito']
  const CUOTAS = [{ id: '1', nombre: '1' }, { id: '3', nombre: '3' }, { id: '6', nombre: '6' }]

  function ponerCuotas(n: string): void {
    const campo = document.getElementById(`cobro-tarjeta-cuotas-${tramoId}`) as HTMLInputElement | null
    if (campo === null) return
    campo.value = n
    campo.dispatchEvent(new Event('input', { bubbles: true }))
  }
</script>

<div class="flex flex-col gap-3" data-testid="cobro-tarjeta">
  {#if manual}
    <Aviso tipo="atencion" testid="aviso-point-manual" texto={manual.aviso} />
  {/if}
  {#if hayPoint}
    <FilaBotones
      etiqueta="Cómo se cobra la tarjeta"
      opciones={[{ id: 'point', nombre: 'Con el Point' }, { id: 'mano', nombre: 'A mano' }]}
      elegido={integrada ? 'point' : 'mano'}
      onElegir={(id) => onModo(id === 'mano')}
      deshabilitado={enviando}
      estirar
      sinFoco
      class="[&>button]:h-8"
    />
  {/if}

  {@render monto?.()}

  {#if integrada}
    {@render cuenta()}
  {:else}
    <div class="flex items-end gap-3">
      <div class="min-w-0 flex-[2] [&_[data-testid=cobro-cuenta]>div]:min-h-10.5">{@render cuenta()}</div>
      <Campo
        id="cobro-tarjeta-marca-{tramoId}"
        rotulo="Marca"
        class="min-w-0 flex-1 [&>span:nth-of-type(2)]:h-10.5"
        data-campo="marca"
        data-texto-libre="true"
        list="marcas-tarjeta-sugeridas-{tramoId}"
        placeholder="Visa, Mastercard…"
        value={valores.marca}
        oninput={(ev) => onCampo('marca', ev)}
      />
      <datalist id="marcas-tarjeta-sugeridas-{tramoId}">
        {#each MARCAS_SUGERIDAS as m (m)}
          <option value={m}></option>
        {/each}
      </datalist>
    </div>
    <div class="flex items-start gap-3">
      <Campo id="cobro-tarjeta-lote-{tramoId}" rotulo="Lote" class="min-w-0 flex-1" data-texto-libre="true" inputmode="numeric" value={valores.lote} oninput={(ev) => onCampo('lote', ev)} />
      <Campo id="cobro-tarjeta-cupon-{tramoId}" rotulo="Cupón" error={errorCupon} class="min-w-0 flex-1" data-texto-libre="true" inputmode="numeric" value={valores.cupon} oninput={(ev) => onCampo('cupon', ev)} />
      <Campo id="cobro-tarjeta-ultimos4-{tramoId}" rotulo="Últimos 4 (opcional)" class="min-w-0 flex-1" inputmode="numeric" maxlength={4} value={valores.ultimos4} oninput={(ev) => onCampo('ultimos4', ev)} />
    </div>
  {/if}

  <div class="flex flex-wrap items-end gap-3">
    <Campo
      id="cobro-tarjeta-cuotas-{tramoId}"
      rotulo="Cuotas"
      class="w-16"
      derecha
      data-campo="cuotas"
      inputmode="numeric"
      value={valores.cuotas}
      oninput={(ev) => {
        const el = ev.currentTarget as HTMLInputElement
        el.value = el.value.replace(/\D/g, '')
        onCampo('cuotas', ev)
      }}
    />
    <FilaBotones etiqueta="Cuotas habituales" opciones={CUOTAS} elegido={valores.cuotas} onElegir={ponerCuotas} deshabilitado={enviando} sinFoco class="[&>button]:h-8.5 [&>button]:w-10.5" />
    <Campo
      id="cobro-tarjeta-recargo-pct-{tramoId}"
      rotulo="Recargo (%)"
      class="w-24"
      derecha
      inputmode="decimal"
      value={valores.recargoPct}
      oninput={(ev) => onCampo('recargoPct', ev)}
    />
    <span class="flex h-8.5 min-w-max flex-1 items-center justify-end gap-3 text-control whitespace-nowrap text-tinta-suave">
      <span>Recargo <b class="text-tinta" data-testid="cobro-tarjeta-recargo">{recargoTexto}</b></span>
      <span>Total tarjeta <b class="text-panel text-tinta" data-testid="cobro-tarjeta-total">{totalTexto}</b></span>
    </span>
  </div>
  {#if !integrada}
    <p class="m-0 text-detalle text-tinta-suave [@media(max-height:900px)]:hidden">
      Para cuando se cobra con un posnet que el sistema no maneja. Funciona sin internet. Lote y cupón no se pueden repetir.
    </p>
  {/if}
</div>
