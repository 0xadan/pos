<script lang="ts">
  // Informes › Mermas (I-Mermas; RF-51, CP-15, T-PC5-07): lo que se perdió en el período, al costo, el listado de bajas
  // (cada baja o por producto) y, al costado, el formulario para dar de baja (snippet `panel`). Solo Dueño (la ruta la
  // veda el backend al Cajero: el 403 cae en el error único). Con `destacadoId` recarga y resalta la baja nueva.
  import { onMount, untrack, type Snippet } from 'svelte'
  import { hoyLocal } from '../../lib/fecha'
  import { nombreMes } from '../../lib/informeVentasVista'
  import { crearClienteInformes } from '../../lib/informesApi'
  import { crearClienteMermas } from '../../lib/mermasApi'
  import { crearCargaMermas, MS_BAJA_REGISTRADA, type EstadoMermas, type VistaMermas } from '../../lib/mermasVista'
  import { rangoDe } from '../../lib/periodo'
  import { MENSAJE_RANGO_INVERTIDO } from '../../lib/rangoFechas'
  import { periodoInformes } from '../../stores/periodoInformes.svelte'
  import { api } from '../../stores/sesion.svelte'
  import EncabezadoPantalla from '../base/EncabezadoPantalla.svelte'
  import BotonesInforme from '../control/BotonesInforme.svelte'
  import SelectorPeriodo from '../control/SelectorPeriodo.svelte'
  import CuerpoMermas from './CuerpoMermas.svelte'

  interface Props {
    pestanas?: Snippet
    /** El formulario «Dar de baja mercadería», a la derecha. */
    panel?: Snippet
    /** Id de la baja recién registrada: recarga, destaca su fila y muestra «✓ Baja registrada». */
    destacadoId?: number | null
    /** Pasó el momento de «✓ Baja registrada». */
    onHecha?: () => void
    /** Cliente de la API; solo se inyecta en pruebas. */
    cliente?: ReturnType<typeof crearClienteMermas>
  }
  let { pestanas, panel, destacadoId = null, onHecha, cliente = crearClienteMermas(api) }: Props = $props()

  const informes = crearClienteInformes(api)
  const hoy = hoyLocal()
  const inicial = rangoDe('mes', hoy)

  // Si en otra pestaña de Informes ya se eligió un período, sigue ese.
  let desde = $state(periodoInformes.periodo?.desde ?? inicial.desde)
  let hasta = $state(periodoInformes.periodo?.hasta ?? inicial.hasta)
  let vista = $state<VistaMermas>('bajas')
  let estado = $state<EstadoMermas>({ tipo: 'cargando' })
  // Lo vendido en el mismo período, para «x % de lo vendido»; si no llega, no se muestra.
  let vendido = $state<number | null>(null)
  let pedidoVendido = 0
  let hecha = $state(false)
  let marcaDe = $state<number | null>(null)
  let temporizador: ReturnType<typeof setTimeout> | null = null

  const carga = crearCargaMermas({ pedir: (p) => cliente.listar(p), alCambiar: (e) => (estado = e) })

  const mes = $derived(estado.tipo === 'listo' && estado.periodo.desde.endsWith('-01') ? nombreMes(estado.periodo) : null)

  function cargar(): void {
    periodoInformes.guardar(desde, hasta)
    void carga.cargar({ desde, hasta })
    const n = ++pedidoVendido
    vendido = null
    if (desde === '' || hasta === '' || desde > hasta) return
    informes.ventas({ desde, hasta }).then(
      (r) => {
        if (n === pedidoVendido) vendido = r.ventasCentavos
      },
      () => {},
    )
  }

  function soltarMarca(): void {
    if (temporizador !== null) clearTimeout(temporizador)
    temporizador = null
    hecha = false
    marcaDe = null
  }

  // Una baja nueva: se recarga el período en pantalla, su fila va destacada y el listado la confirma un momento.
  $effect(() => {
    const id = destacadoId
    if (id === null) return
    untrack(() => {
      soltarMarca()
      marcaDe = id
      hecha = true
      cargar()
      temporizador = setTimeout(() => {
        temporizador = null
        hecha = false
        onHecha?.()
      }, MS_BAJA_REGISTRADA)
    })
  })

  onMount(() => {
    cargar()
    return soltarMarca
  })
</script>

<section class="flex min-h-0 flex-1 flex-col gap-3" aria-label="Mermas y consumo" data-testid="mermas-modal">
  <EncabezadoPantalla titulo="Informes" {pestanas} class="-mx-3 -mt-3">
    {#snippet acciones()}
      <SelectorPeriodo id="mermas" bind:desde bind:hasta {hoy} error={estado.tipo === 'invertido' ? MENSAJE_RANGO_INVERTIDO : ''} onCambio={cargar} />
      <BotonesInforme csv="/api/mermas.csv" imprimir="/api/mermas/imprimir" periodo={{ desde, hasta }} />
    {/snippet}
  </EncabezadoPantalla>
  <div class="grid min-h-0 flex-1 grid-cols-1 gap-3 overflow-y-auto lg:grid-cols-[minmax(0,1fr)_18rem] xl:grid-cols-[minmax(0,1fr)_23.75rem] lg:overflow-visible">
    <div class="flex min-h-0 min-w-0 flex-col gap-3">
      <CuerpoMermas {estado} {vista} onVista={(v) => (vista = v)} {mes} {vendido} {hecha} destacadoId={marcaDe} onReintentar={() => void carga.reintentar()} />
    </div>
    {#if panel}{@render panel()}{/if}
  </div>
</section>
