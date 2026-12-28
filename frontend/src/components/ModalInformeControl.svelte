<script lang="ts">
  // Informes › Movimientos de caja (I-Movimientos-de-caja; RF-76, HU-19, T-PC4-05): aperturas de cajón sin venta,
  // anulaciones y descuentos manuales del período, con el resumen por usuario al costado. Solo Dueño (la ruta la veda el
  // backend al Cajero: el 403 cae en el error único). Sin Imprimir, sin PIN y sin sonido de error.
  import { onMount } from 'svelte'
  import type { Snippet } from 'svelte'
  import { hoyLocal, periodoCompleto } from '../lib/fecha'
  import { crearCargaControl, urlCsvControl, type EstadoControl } from '../lib/informeControl'
  import { crearClienteInformes } from '../lib/informesApi'
  import { rangoDe } from '../lib/periodo'
  import { MENSAJE_RANGO_INVERTIDO } from '../lib/rangoFechas'
  import { periodoInformes } from '../stores/periodoInformes.svelte'
  import { api } from '../stores/sesion.svelte'
  import EncabezadoPantalla from './base/EncabezadoPantalla.svelte'
  import BotonCsvControl from './control/BotonCsvControl.svelte'
  import BotonesInforme from './control/BotonesInforme.svelte'
  import CuerpoControl from './control/CuerpoControl.svelte'
  import SelectorPeriodo from './control/SelectorPeriodo.svelte'

  let { pestanas }: { pestanas?: Snippet } = $props()

  const informes = crearClienteInformes(api)
  const hoy = hoyLocal()
  const mes = rangoDe('mes', hoy)

  // Si en otra pestaña de Informes ya se eligió un período, sigue ese.
  let desde = $state(periodoInformes.periodo?.desde ?? mes.desde)
  let hasta = $state(periodoInformes.periodo?.hasta ?? mes.hasta)
  let estado = $state<EstadoControl>({ tipo: 'cargando' })

  const carga = crearCargaControl({
    pedir: (p) => informes.control(p),
    alCambiar: (e) => (estado = e),
    completo: (p) => periodoCompleto(p.desde, p.hasta),
  })

  // El CSV sale con el período en pantalla; apagado sin eventos, con error o cargando.
  const urlCsv = $derived(urlCsvControl(estado, (p) => informes.urlCsvControl(p)))

  function cargar(): void {
    periodoInformes.guardar(desde, hasta)
    void carga.cargar({ desde, hasta })
  }

  onMount(cargar)
</script>

<section class="flex min-h-0 flex-1 flex-col gap-3" aria-label="Informe de control" data-testid="informe-control">
  <EncabezadoPantalla titulo="Informes" {pestanas} class="-mx-3 -mt-3">
    {#snippet acciones()}
      <SelectorPeriodo id="control" bind:desde bind:hasta {hoy} error={estado.tipo === 'invertido' ? MENSAJE_RANGO_INVERTIDO : ''} onCambio={cargar} />
      <BotonCsvControl url={urlCsv} />
      <BotonesInforme imprimir="/api/informes/control/imprimir" periodo={{ desde, hasta }} apagado={urlCsv === null} />
    {/snippet}
  </EncabezadoPantalla>
  <CuerpoControl {estado} onReintentar={() => void carga.reintentar()} />
</section>
