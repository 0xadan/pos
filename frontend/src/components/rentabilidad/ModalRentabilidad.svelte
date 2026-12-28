<script lang="ts">
  // Informes › Ganancia y › Mapa de productos (RF-22, RN-26, HU-12; T-PC5-06): ganancia neta por producto o por rubro del
  // período, y el mapa de productos de 30 o 60 días. Solo Dueño (el 403 cae en el error único). Sin imprimir, sin CSV y
  // sin PIN. Producto y rubro comparten un solo pedido; el mapa pide al entrar y cada vez que cambia `dias`.
  import { onMount } from 'svelte'
  import type { Snippet } from 'svelte'
  import { hoyLocal, periodoCompleto } from '../../lib/fecha'
  import { rangoDe } from '../../lib/periodo'
  import { crearCargaMapa, crearCargaRentabilidad, DIAS_MAPA, type EstadoMapa, type EstadoRentabilidad, type GrupoMapa } from '../../lib/rentabilidad'
  import { crearClienteRentabilidad } from '../../lib/rentabilidadApi'
  import { periodoInformes } from '../../stores/periodoInformes.svelte'
  import { api } from '../../stores/sesion.svelte'
  import { stockGlobal } from '../../stores/stockGlobal.svelte'
  import EncabezadoPantalla from '../base/EncabezadoPantalla.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import BotonesInforme from '../control/BotonesInforme.svelte'
  import SelectorPeriodo from '../control/SelectorPeriodo.svelte'
  import CuerpoMapa from './CuerpoMapa.svelte'
  import CuerpoRentabilidad from './CuerpoRentabilidad.svelte'

  interface Props {
    pestana: 'ganancia' | 'mapa'
    pestanas?: Snippet
    /** «Cargar comisiones»: lleva a Configuración › Cuentas de cobro. */
    onCargarComisiones: () => void
  }
  let { pestana, pestanas, onCargarComisiones }: Props = $props()

  const cliente = crearClienteRentabilidad(api)
  const hoy = hoyLocal()
  const inicial = rangoDe('mes', hoy)

  // Si en otra pestaña de Informes ya se eligió un período, sigue ese.
  let desde = $state(periodoInformes.periodo?.desde ?? inicial.desde)
  let hasta = $state(periodoInformes.periodo?.hasta ?? inicial.hasta)
  let vista = $state<'producto' | 'rubro'>('producto')
  let dias = $state<'30' | '60'>('30')
  let grupo = $state<GrupoMapa | null>(null)
  let estado = $state<EstadoRentabilidad>({ tipo: 'cargando' })
  let estadoMapa = $state<EstadoMapa>({ tipo: 'cargando' })

  const carga = crearCargaRentabilidad({
    pedir: (p) => cliente.rentabilidad(p),
    alCambiar: (e) => (estado = e),
    completo: (p) => periodoCompleto(p.desde, p.hasta),
  })
  const cargaMapa = crearCargaMapa({ pedir: (d) => cliente.mapa(d), alCambiar: (e) => (estadoMapa = e) })

  function cargar(): void {
    periodoInformes.guardar(desde, hasta)
    void carga.cargar({ desde, hasta })
  }
  function cargarMapa(): void {
    void cargaMapa.cargar(dias === '60' ? 60 : 30)
  }
  function elegirDias(d: '30' | '60'): void {
    if (d === dias) return
    dias = d
    cargarMapa()
  }

  onMount(() => {
    if (pestana === 'mapa') cargarMapa()
    else cargar()
    if (!stockGlobal.cargado) void stockGlobal.cargar()
  })
</script>

<section class="flex min-h-0 flex-1 flex-col gap-3" aria-label="Rentabilidad" data-testid="rentabilidad">
  <EncabezadoPantalla titulo="Informes" {pestanas} class="-mx-3 -mt-3">
    {#snippet acciones()}
      {#if pestana === 'mapa'}
        <FilaBotones opciones={DIAS_MAPA} elegido={dias} onElegir={elegirDias} etiqueta="Días del mapa" testid="mapa-dias" />
      {:else}
        <SelectorPeriodo id="rent" bind:desde bind:hasta {hoy} error={estado.tipo === 'fecha' ? estado.mensaje : ''} onCambio={cargar} />
        <BotonesInforme csv="/api/informes/rentabilidad.csv" imprimir="/api/informes/rentabilidad/imprimir" periodo={{ desde, hasta }} />
      {/if}
    {/snippet}
  </EncabezadoPantalla>
  <div class="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto" data-testid="rent-vista-cuerpo">
    {#if pestana === 'mapa'}
      <CuerpoMapa estado={estadoMapa} {grupo} onGrupo={(g) => (grupo = g)} onReintentar={() => void cargaMapa.reintentar()} {onCargarComisiones} controlStock={stockGlobal.activo} />
    {:else}
      <CuerpoRentabilidad {estado} {vista} onVista={(v) => (vista = v)} onReintentar={() => void carga.reintentar()} {onCargarComisiones} />
    {/if}
  </div>
</section>
