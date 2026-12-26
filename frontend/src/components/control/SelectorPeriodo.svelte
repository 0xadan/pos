<script lang="ts">
  // «Este mes ▾» del encabezado de Informes (I-Ventas, I-Ganancia, I-Mermas, I-Movimientos): una lista con los períodos
  // rápidos y «Otro rango», que abre Desde / Hasta. Los campos llevan los ids `{id}-desde` / `{id}-hasta`.
  import { periodoElegido, periodoElegidoMes, rangoDe, rangoMes, restarDias } from '../../lib/periodo'
  import { hoyLocal } from '../../lib/fecha'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Icono from '../base/Icono.svelte'

  interface Props {
    id: string
    desde: string
    hasta: string
    onCambio?: () => void
    hoy?: string
    /** Error del rango (400 del backend o fechas invertidas). */
    error?: string
  }
  let { id, desde = $bindable(), hasta = $bindable(), onCambio, hoy = hoyLocal(), error = '' }: Props = $props()

  type Opcion = 'hoy' | 'ayer' | 'semana' | 'ultimos7' | 'mes' | 'mes_pasado' | 'otro'
  const OPCIONES: readonly { id: Opcion; nombre: string }[] = [
    { id: 'hoy', nombre: 'Hoy' },
    { id: 'ayer', nombre: 'Ayer' },
    { id: 'semana', nombre: 'Esta semana' },
    { id: 'ultimos7', nombre: 'Últimos 7 días' },
    { id: 'mes', nombre: 'Este mes' },
    { id: 'mes_pasado', nombre: 'Mes pasado' },
  ]

  function rango(o: Opcion): { desde: string; hasta: string } | null {
    if (o === 'otro') return null
    if (o === 'ultimos7') return { desde: restarDias(hoy, 6), hasta: hoy }
    if (o === 'mes_pasado') return rangoMes(o, hoy)
    return rangoDe(o, hoy)
  }
  function opcionDe(d: string, h: string): Opcion {
    const p = periodoElegido(d, h, hoy)
    if (p !== 'otro') return p
    if (d === restarDias(hoy, 6) && h === hoy) return 'ultimos7'
    const m = periodoElegidoMes(d, h, hoy)
    return m
  }

  let manual = $state(false)
  // Desde / Hasta van en un panel bajo la lista, para no correr el encabezado; se cierra al salir o con Esc.
  let abierto = $state(false)
  const elegido = $derived<Opcion>(manual ? 'otro' : opcionDe(desde, hasta))
  const corta = (f: string): string => (f.length === 10 ? `${f.slice(8, 10)}/${f.slice(5, 7)}` : '—')
  const opciones = $derived([...OPCIONES, { id: 'otro' as Opcion, nombre: elegido === 'otro' ? `Del ${corta(desde)} al ${corta(hasta)}` : 'Otro rango' }])

  function elegir(o: Opcion): void {
    const r = rango(o)
    manual = r === null
    abierto = r === null
    if (r === null) return
    desde = r.desde
    hasta = r.hasta
    onCambio?.()
  }

  const FECHA = 'h-8.5 rounded-control border bg-superficie px-2 text-control'
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div
  class="relative flex items-center gap-2"
  onfocusin={() => (abierto = true)}
  onfocusout={(ev) => {
    if (!ev.currentTarget.contains(ev.relatedTarget as Node | null)) abierto = false
  }}
  onkeydown={(ev) => {
    if (ev.key !== 'Escape' || !abierto || elegido !== 'otro') return
    ev.stopPropagation()
    abierto = false
  }}
>
  <ListaElegir etiqueta="Período" value={elegido} {opciones} onchange={elegir} data-testid="{id}-periodo" class="w-42.5" />
  {#if elegido === 'otro' && (abierto || error)}
    <div class="absolute top-full right-0 z-10 mt-1 flex flex-col gap-2 rounded-control border border-borde-control bg-superficie p-2.5">
      {#each [{ sufijo: 'desde', nombre: 'Desde' }, { sufijo: 'hasta', nombre: 'Hasta' }] as c (c.sufijo)}
        <label class="flex items-center justify-between gap-2 text-minimo font-semibold text-tinta-suave">
          {c.nombre}
          <input
            id="{id}-{c.sufijo}"
            type="date"
            value={c.sufijo === 'desde' ? desde : hasta}
            aria-invalid={error ? 'true' : undefined}
            class="{FECHA} {error ? 'border-error' : 'border-borde-control'}"
            onchange={(ev) => {
              if (c.sufijo === 'desde') desde = ev.currentTarget.value
              else hasta = ev.currentTarget.value
              onCambio?.()
            }}
          />
        </label>
      {/each}
      {#if error}
        <span role="alert" data-testid="{id}-error" class="flex items-center gap-1 text-minimo font-semibold text-error"><Icono nombre="atencion" tamano={13} />{error}</span>
      {/if}
    </div>
  {:else if error}
    <span role="alert" data-testid="{id}-error" class="flex items-center gap-1 text-minimo font-semibold text-error"><Icono nombre="atencion" tamano={13} />{error}</span>
  {/if}
</div>
