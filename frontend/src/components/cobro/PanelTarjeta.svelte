<script lang="ts">
  // Tarjeta (lienzo K-Tarjeta-Point y -a-mano): «Con el Point / A mano», la terminal o cuenta, los datos del cupón a
  // mano (RF-77), cuotas y recargo (RF-53). Solo presentación: los handlers y los importes (recargo y total, con
  // aritmética entera) llegan de ModalCobro.
  import type { Snippet } from 'svelte'
  import type { CampoTramo } from '../../lib/tramosCobro'
  import { porcentajeDePb, type RecargoCuotas } from '../../lib/recargosCuotas'
  import Aviso from '../base/Aviso.svelte'
  import Campo from '../base/Campo.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import Icono from '../base/Icono.svelte'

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
    /** La cuenta elegida también cobra cargando el cupón a mano. */
    admiteAMano?: boolean
    onModo: (aMano: boolean) => void
    onCampo: (campo: CampoTramo, ev: Event) => void
    /** Mensaje del backend si el lote y cupón ya se usaron (va en el campo). */
    errorCupon?: string | null
    cuenta: Snippet
    /** Monto de la parte (cobro en partes): va debajo de «Con el Point / A mano» (lámina K-Mixto-falta). */
    monto?: Snippet
    /** Tabla del Dueño; vacía: cuotas y recargo se escriben a mano. */
    recargos?: RecargoCuotas[]
    enPartes?: boolean
    /** Hay una sola terminal o cuenta. */
    unaSola?: boolean
  }
  const { tramoId, integrada, enviando, manual, valores, recargoTexto, totalTexto, hayPoint, admiteAMano = true, onModo, onCampo, errorCupon = null, cuenta, monto, recargos = [], enPartes = false, unaSola = false }: Props = $props()

  const MARCAS_SUGERIDAS = ['Visa', 'Mastercard', 'Naranja', 'Cabal', 'Amex', 'Prex', 'Visa Débito', 'Mastercard Débito']
  const CUOTAS = [{ id: '1', nombre: '1' }, { id: '3', nombre: '3' }, { id: '6', nombre: '6' }]

  function ponerCuotas(n: string): void {
    if (conTabla) {
      // El recargo lo pone ModalCobro desde la tabla.
      onCampo('cuotas', { currentTarget: { value: n } } as unknown as Event)
      return
    }
    const campo = document.getElementById(`cobro-tarjeta-cuotas-${tramoId}`) as HTMLInputElement | null
    if (campo === null) return
    campo.value = n
    campo.dispatchEvent(new Event('input', { bubbles: true }))
  }

  const conTabla = $derived(recargos.length > 0)
  const deTabla = $derived(recargos.map((x) => ({ id: String(x.cuotas), nombre: String(x.cuotas) })))
  const fila = $derived(recargos.find((x) => String(x.cuotas) === valores.cuotas) ?? null)
  const reglaRecargo = $derived.by(() => {
    if (fila === null) return ''
    const n = fila.cuotas === 1 ? '1 cuota' : `${fila.cuotas} cuotas`
    return fila.recargoPb === 0 ? `${n}: sin recargo` : `Recargo por ${n}: ${porcentajeDePb(fila.recargoPb)} %`
  })

  /** ← → cambian las cuotas de la tabla sin Tab (RN-15: el foco queda en el grupo). */
  function alTeclearCuotas(ev: KeyboardEvent): void {
    if ((ev.key !== 'ArrowLeft' && ev.key !== 'ArrowRight') || ev.altKey || ev.ctrlKey || ev.metaKey || enviando) return
    ev.preventDefault()
    const i = recargos.findIndex((x) => String(x.cuotas) === valores.cuotas)
    const j = i + (ev.key === 'ArrowRight' ? 1 : -1)
    if (j >= 0 && j < recargos.length) ponerCuotas(String(recargos[j].cuotas))
  }
</script>

<div class="flex flex-col gap-3" data-testid="cobro-tarjeta">
  {#if manual}
    <Aviso tipo="atencion" testid="aviso-point-manual" texto={manual.aviso} />
  {/if}
  {#if hayPoint}
    <FilaBotones
      etiqueta="Cómo se cobra la tarjeta"
      opciones={[{ id: 'point', nombre: 'Con el Point' }, { id: 'mano', nombre: 'A mano', deshabilitado: !admiteAMano }]}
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
    {#if !(enPartes && unaSola)}{@render cuenta()}{/if}
  {:else}
    <div class="flex items-end gap-3">
      <div class="min-w-0 flex-[2] [&_[data-testid=cobro-cuenta]>div]:min-h-8.5 [&_[data-testid=cobro-cuenta]>div]:border-borde-control">{@render cuenta()}</div>
      <Campo
        id="cobro-tarjeta-marca-{tramoId}"
        rotulo="Marca"
        class="min-w-0 flex-1"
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
      <Campo id="cobro-tarjeta-ultimos4-{tramoId}" rotulo="Últimos 4" class="min-w-0 flex-1" inputmode="numeric" maxlength={4} value={valores.ultimos4} oninput={(ev) => onCampo('ultimos4', ev)} />
    </div>
  {/if}

  {#if conTabla}
    <div>
      <div class="mb-1 text-minimo font-semibold text-tinta-suave" aria-hidden="true">Cuotas</div>
      <div class="flex flex-wrap items-center gap-x-5 gap-y-1">
        <!-- El foco del teclado va al grupo: ← → cambian las cuotas. -->
        <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
        <div role="group" aria-label="Cuotas" tabindex="0" data-campo="cuotas" data-cuotas={valores.cuotas} class="rounded-control" onkeydown={alTeclearCuotas}>
          <FilaBotones etiqueta="Cantidad de cuotas" opciones={deTabla} elegido={valores.cuotas} onElegir={ponerCuotas} deshabilitado={enviando} sinFoco class="[&>button]:h-8 [&>button]:w-8.5" />
        </div>
        <span class="flex min-w-0 items-center gap-1.5 text-control text-tinta-suave" data-testid="cobro-recargo-fijo">
          <Icono nombre="candado" tamano={15} /><span><b class="text-tinta">{reglaRecargo}</b> · lo fija el Dueño en Configuración</span>
        </span>
      </div>
      <span class="sr-only">Recargo <span data-testid="cobro-tarjeta-recargo">{recargoTexto}</span>, total tarjeta <span data-testid="cobro-tarjeta-total">{totalTexto}</span></span>
    </div>
  {:else}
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
  {/if}
</div>
