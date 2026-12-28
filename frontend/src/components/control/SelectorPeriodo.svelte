<script lang="ts">
  // «Este mes ▾» del encabezado de Informes (I-Ventas, I-Ganancia, I-Mermas, I-Movimientos): una lista con los períodos
  // rápidos y «Otro rango», que abre Desde / Hasta. Los campos llevan los ids `{id}-desde` / `{id}-hasta`.
  import { periodoElegido, periodoElegidoMes, rangoDe, rangoMes, restarDias } from '../../lib/periodo'
  import { hoyLocal } from '../../lib/fecha'
  import ListaElegir from '../base/ListaElegir.svelte'
  import { diaMesDeFecha } from '../../lib/fechaAR'
  import CampoFecha from '../base/CampoFecha.svelte'
  import ErrorCampo from '../base/ErrorCampo.svelte'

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
  const corta = (f: string): string => (f.length === 10 ? diaMesDeFecha(f) : '—')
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

  let aLaIzquierda = $state(false)

</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div
  class="relative flex items-center gap-2"
  onfocusin={(ev) => {
    // El panel es más ancho que la lista: con el selector a la izquierda se alinea por la izquierda para no salirse.
    aLaIzquierda = ev.currentTarget.getBoundingClientRect().left < window.innerWidth / 2
    abierto = true
  }}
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
    <div class="absolute top-full {aLaIzquierda ? 'left-0' : 'right-0'} z-10 mt-1 flex flex-col gap-2 rounded-control border border-borde-control bg-superficie p-2.5">
      {#each [{ sufijo: 'desde', nombre: 'Desde' }, { sufijo: 'hasta', nombre: 'Hasta' }] as c (c.sufijo)}
        <CampoFecha
          id="{id}-{c.sufijo}"
          rotulo={c.nombre}
          value={c.sufijo === 'desde' ? desde : hasta}
          invalido={Boolean(error)}
          alCambiar={(f) => {
            if (f === '') return // a medio escribir: queda el período de antes
            if (c.sufijo === 'desde') desde = f
            else hasta = f
            onCambio?.()
          }}
        />
      {/each}
      {#if error}
        <ErrorCampo data-testid="{id}-error">{error}</ErrorCampo>
      {/if}
    </div>
  {:else if error}
    <ErrorCampo data-testid="{id}-error">{error}</ErrorCampo>
  {/if}
</div>
