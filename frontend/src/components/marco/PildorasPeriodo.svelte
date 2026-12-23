<script lang="ts">
  // Período del Informe (Alt+Z) y de Ventas (Alt+T) como el lienzo (T-DIS-04 tanda 0, decisión 8): píldoras
  // Hoy / Ayer / Esta semana y un botón chico «Otro rango» que despliega Desde / Hasta (los mismos campos de
  // fecha que tenía FiltroPeriodo, con los mismos id `{id}-desde` / `{id}-hasta`). Fechas en hora de Buenos
  // Aires (lib/periodo.ts). Reemplazó a FiltroPeriodo.svelte (borrado al integrar T-DIS-04).
  import { crearTabDeZona } from '../../lib/focoZona.svelte'
  import { hoyLocal } from '../../lib/fecha'
  import {
    periodoElegido,
    periodoElegidoMes,
    PERIODOS_CON_MES,
    PERIODOS_MES,
    PERIODOS_RAPIDOS,
    rangoDe,
    rangoMes,
    type PeriodoMes,
    type PeriodoRapido,
  } from '../../lib/periodo'
  import Pildoras from './Pildoras.svelte'

  interface Props {
    id: string
    desde: string
    hasta: string
    onCambio?: () => void
    /** Hoy en AAAA-MM-DD (Buenos Aires); se inyecta solo en pruebas. */
    hoy?: string
    /** 'dias' (Hoy / Ayer / Esta semana, por defecto) o 'meses' (Este mes / Mes pasado, Mermas y consumo). */
    variante?: 'dias' | 'meses'
    /** Suma «Este mes» (solo Rentabilidad, T-PC5-06). */
    conMes?: boolean
    /** Error del rango (400 del backend): «✕ …» bajo los campos, que quedan con borde de error. */
    error?: string
    /** Ancho de los campos Desde/Hasta (clase literal de Tailwind); sin esto, el de siempre (Rentabilidad: 158 px). */
    anchoFecha?: string
  }
  let {
    id,
    desde = $bindable(),
    hasta = $bindable(),
    onCambio,
    hoy = hoyLocal(),
    variante = 'dias',
    conMes = false,
    error = '',
    anchoFecha = '',
  }: Props = $props()

  const opciones = $derived<readonly { id: string; nombre: string }[]>(
    variante === 'meses' ? PERIODOS_MES : conMes ? PERIODOS_CON_MES : PERIODOS_RAPIDOS,
  )
  const elegido = $derived<string>(
    variante === 'meses' ? periodoElegidoMes(desde, hasta, hoy) : periodoElegido(desde, hasta, hoy, conMes ? PERIODOS_CON_MES : PERIODOS_RAPIDOS),
  )
  // «Otro rango» abierto a mano, o porque el rango no es ninguna píldora.
  let rangoAbierto = $state(false)
  const verRango = $derived(rangoAbierto || elegido === 'otro')

  function elegir(p: string): void {
    const r = variante === 'meses' ? rangoMes(p as PeriodoMes, hoy) : rangoDe(p as PeriodoRapido, hoy)
    rangoAbierto = false
    if (r.desde === desde && r.hasta === hasta) return
    desde = r.desde
    hasta = r.hasta
    onCambio?.()
  }

  const claseFecha = $derived(
    `h-[3em] ${anchoFecha} rounded-[0.625em] border bg-white px-[0.75em] text-[1em] text-tinta ${error ? 'border-2 border-error' : 'border-borde-fuerte'}`,
  )

  const tab = crearTabDeZona()
</script>

<div class="flex flex-col gap-[0.375em]">
<div class="flex flex-wrap items-end gap-[0.5em]" data-testid="{id}-periodo">
  <Pildoras
    {opciones}
    elegido={elegido === 'otro' || rangoAbierto ? null : elegido}
    onElegir={elegir}
    etiqueta="Período"
    testid="{id}-periodo-pildora"
    tono="marca"
  />
  <button
    type="button"
    tabindex={tab.valor}
    aria-expanded={verRango}
    data-testid="{id}-otro-rango"
    class="g-pildora h-[3.4286em] rounded-full px-[0.8571em] text-[0.875em] font-semibold underline {verRango ? 'text-marca' : 'text-tinta-2'} hover:text-tinta"
    onmousedown={(ev) => ev.preventDefault()}
    onclick={() => (rangoAbierto = !verRango)}>Otro rango</button
  >
  {#if verRango}
    <div class="flex items-end gap-[0.5em]">
      <div>
        <label class="etiqueta-campo" for="{id}-desde">Desde</label>
        <input id="{id}-desde" data-periodo type="date" class={claseFecha} aria-invalid={error ? 'true' : undefined} aria-describedby={error ? `${id}-error` : undefined} bind:value={desde} onchange={onCambio} />
      </div>
      <div>
        <label class="etiqueta-campo" for="{id}-hasta">Hasta</label>
        <input id="{id}-hasta" data-periodo type="date" class={claseFecha} aria-invalid={error ? 'true' : undefined} aria-describedby={error ? `${id}-error` : undefined} bind:value={hasta} onchange={onCambio} />
      </div>
    </div>
  {/if}
</div>
  {#if error}
    <div id="{id}-error" role="alert" class="text-[0.875em] font-semibold text-error" data-testid="{id}-error">✕ {error}</div>
  {/if}
</div>
