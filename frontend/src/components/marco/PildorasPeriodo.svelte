<script lang="ts">
  // Período del Informe (Alt+Z) y de Ventas (Alt+T) como el lienzo (T-DIS-04 tanda 0, decisión 8): píldoras
  // Hoy / Ayer / Esta semana y un botón chico «Otro rango» que despliega Desde / Hasta (los mismos campos de
  // fecha que tenía FiltroPeriodo, con los mismos id `{id}-desde` / `{id}-hasta`). Fechas en hora de Buenos
  // Aires (lib/periodo.ts). Reemplaza a FiltroPeriodo.svelte (el integrador lo borra cuando nadie lo use).
  import { hoyLocal } from '../../lib/fecha'
  import { periodoElegido, PERIODOS_RAPIDOS, rangoDe, type PeriodoRapido } from '../../lib/periodo'
  import Pildoras from './Pildoras.svelte'

  interface Props {
    id: string
    desde: string
    hasta: string
    onCambio?: () => void
    /** Hoy en AAAA-MM-DD (Buenos Aires); se inyecta solo en pruebas. */
    hoy?: string
  }
  let { id, desde = $bindable(), hasta = $bindable(), onCambio, hoy = hoyLocal() }: Props = $props()

  const elegido = $derived(periodoElegido(desde, hasta, hoy))
  // «Otro rango» abierto a mano, o porque el rango no es ninguna píldora.
  let rangoAbierto = $state(false)
  const verRango = $derived(rangoAbierto || elegido === 'otro')

  function elegir(p: PeriodoRapido): void {
    const r = rangoDe(p, hoy)
    rangoAbierto = false
    if (r.desde === desde && r.hasta === hasta) return
    desde = r.desde
    hasta = r.hasta
    onCambio?.()
  }

  const claseFecha =
    'h-[3em] rounded-[0.625em] border border-borde-fuerte bg-white px-[0.75em] text-[1em] text-tinta'
</script>

<div class="flex flex-wrap items-end gap-[0.5em]" data-testid="{id}-periodo">
  <Pildoras
    opciones={PERIODOS_RAPIDOS}
    elegido={elegido === 'otro' || rangoAbierto ? null : elegido}
    onElegir={elegir}
    etiqueta="Período"
    testid="{id}-periodo-pildora"
  />
  <button
    type="button"
    tabindex="-1"
    aria-expanded={verRango}
    data-testid="{id}-otro-rango"
    class="h-[3.4286em] rounded-full px-[0.8571em] text-[0.875em] font-semibold underline {verRango ? 'text-info-texto' : 'text-tinta-2'} hover:text-tinta"
    onmousedown={(ev) => ev.preventDefault()}
    onclick={() => (rangoAbierto = !verRango)}>Otro rango</button
  >
  {#if verRango}
    <div class="flex items-end gap-[0.5em]">
      <div>
        <label class="etiqueta-campo" for="{id}-desde">Desde</label>
        <input id="{id}-desde" data-periodo type="date" class={claseFecha} bind:value={desde} onchange={onCambio} />
      </div>
      <div>
        <label class="etiqueta-campo" for="{id}-hasta">Hasta</label>
        <input id="{id}-hasta" data-periodo type="date" class={claseFecha} bind:value={hasta} onchange={onCambio} />
      </div>
    </div>
  {/if}
</div>
