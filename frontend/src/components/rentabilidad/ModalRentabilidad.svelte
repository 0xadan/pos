<script lang="ts">
  // Rentabilidad (RF-22, RN-26, HU-12; T-PC5-06): ganancia neta por producto o por rubro del período y el mapa de
  // productos de 30 o 60 días. Solo Dueño (el 403 cae en el error único). 960×680 sin pie, segmentado con ←/→ y
  // píldoras de período con «Este mes» (arranca en ella). Sin imprimir, sin CSV y sin PIN. Producto y rubro comparten
  // un solo pedido; el mapa pide al entrar y cada vez que cambia `dias`. Modo MODAL 'ignorar' (lo maneja la caja):
  // una ráfaga del lector no toca nada. Diseño: docs/tareas/T-PC5-06/diseno.md.
  import { onMount } from 'svelte'
  import { hoyLocal, periodoCompleto } from '../../lib/fecha'
  import { rangoDe } from '../../lib/periodo'
  import {
    crearCargaMapa,
    crearCargaRentabilidad,
    DIAS_MAPA,
    filasProductos,
    filasRubros,
    hayEstimadas,
    hayEstimadasMapa,
    VISTAS_RENTABILIDAD,
    type EstadoMapa,
    type EstadoRentabilidad,
    type GrupoMapa,
    type VistaRentabilidad,
  } from '../../lib/rentabilidad'
  import { crearClienteRentabilidad } from '../../lib/rentabilidadApi'
  import { periodoInformes } from '../../stores/periodoInformes.svelte'
  import { api } from '../../stores/sesion.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import MarcoPagina from '../marco/MarcoPagina.svelte'
  import Pildoras from '../marco/Pildoras.svelte'
  import PildorasPeriodo from '../marco/PildorasPeriodo.svelte'
  import Segmentado from '../marco/Segmentado.svelte'
  import { stockGlobal } from '../../stores/stockGlobal.svelte'
  import CuerpoMapa from './CuerpoMapa.svelte'
  import CuerpoRentabilidad from './CuerpoRentabilidad.svelte'

  interface Props {
    /** En una pantalla de Gestión (T-DIS-09): sin velo ni ✕, como tarjeta de página. */
    enPagina?: boolean
    onCerrar: () => void
    /** «Cargar comisiones»: lleva a Configuración › Cuentas de cobro. */
    onCargarComisiones: () => void
    /** Lienzo 00f4 (InformesTabs): «ganancia» muestra solo «Por producto | Por rubro» y «mapa» solo el mapa de productos,
     *  cada uno en su pestaña de Informes. Sin valor, las tres vistas como antes (el modal de la caja). */
    pestana?: 'ganancia' | 'mapa'
  }
  let { onCerrar, onCargarComisiones, enPagina = false, pestana }: Props = $props()

  const cliente = crearClienteRentabilidad(api)
  const hoy = hoyLocal()
  const inicial = rangoDe('mes', hoy)

  let dialogo: HTMLDivElement | undefined = $state()
  // Si en otra pestaña de Informes ya se eligió un período, sigue ese.
  let desde = $state(periodoInformes.periodo?.desde ?? inicial.desde)
  let hasta = $state(periodoInformes.periodo?.hasta ?? inicial.hasta)
  // svelte-ignore state_referenced_locally
  let vista = $state<VistaRentabilidad>(pestana === 'mapa' ? 'mapa' : 'producto')
  const vistas = $derived(pestana === 'ganancia' ? VISTAS_RENTABILIDAD.filter((v) => v.id !== 'mapa') : VISTAS_RENTABILIDAD)
  let dias = $state<'30' | '60'>('30')
  let grupo = $state<GrupoMapa>('ESTRELLA')
  let estado = $state<EstadoRentabilidad>({ tipo: 'cargando' })
  let estadoMapa = $state<EstadoMapa>({ tipo: 'cargando' })
  let mapaPedido = false

  const carga = crearCargaRentabilidad({
    pedir: (p) => cliente.rentabilidad(p),
    alCambiar: (e) => (estado = e),
    completo: (p) => periodoCompleto(p.desde, p.hasta),
  })
  const cargaMapa = crearCargaMapa({ pedir: (d) => cliente.mapa(d), alCambiar: (e) => (estadoMapa = e) })

  const errorFecha = $derived(vista !== 'mapa' && estado.tipo === 'fecha' ? estado.mensaje : '')

  // La leyenda «≈ Estimada» se ve solo si hay algún «≈» en pantalla.
  const hayMarca = $derived.by(() => {
    if (vista === 'mapa') return estadoMapa.tipo === 'listo' && hayEstimadasMapa(estadoMapa.mapa.productos)
    if (estado.tipo !== 'listo') return false
    return hayEstimadas(vista === 'producto' ? filasProductos(estado.informe) : filasRubros(estado.informe))
  })

  function cargar(): void {
    periodoInformes.guardar(desde, hasta)
    void carga.cargar({ desde, hasta })
  }
  function cargarMapa(): void {
    mapaPedido = true
    void cargaMapa.cargar(dias === '60' ? 60 : 30)
  }
  function elegirVista(v: VistaRentabilidad): void {
    vista = v
    if (v === 'mapa' && !mapaPedido) cargarMapa()
  }
  function elegirDias(d: '30' | '60'): void {
    if (d === dias) return
    dias = d
    cargarMapa()
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key !== 'ArrowLeft' && ev.key !== 'ArrowRight') return
    // En las fechas las flechas son del campo.
    if (ev.target instanceof HTMLInputElement || ev.altKey || ev.ctrlKey || ev.metaKey) return
    ev.preventDefault()
    if (pestana === 'mapa') return
    const i = vistas.findIndex((x) => x.id === vista)
    const j = Math.min(vistas.length - 1, Math.max(0, i + (ev.key === 'ArrowRight' ? 1 : -1)))
    elegirVista(vistas[j].id)
  }

  /** Enter (lo reparte la caja, que no deja pasar el click nativo): con el foco en un botón del modal, lo activa;
   *  si no, vuelve a cargar la vista (un solo pedido). */
  export async function confirmar(): Promise<void> {
    const activo = document.activeElement
    if (activo instanceof HTMLButtonElement && dialogo?.contains(activo)) {
      activo.click()
      return
    }
    if (vista === 'mapa') await cargaMapa.cargar(dias === '60' ? 60 : 30)
    else await carga.cargar({ desde, hasta })
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    dialogo?.focus()
    if (pestana === 'mapa') cargarMapa()
    else cargar()
    if (!stockGlobal.cargado) void stockGlobal.cargar()
    return () => {
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  const Marco = $derived(enPagina ? MarcoPagina : MarcoModal)
</script>

<Marco
  titulo="Rentabilidad"
  idTitulo="titulo-rentabilidad"
  testid="rentabilidad"
  tamano="h-[42.5em] max-w-[60em]"
  bind:dialogo
  {onCerrar}
  onkeydown={alTeclear}
  claseCuerpo="flex flex-col gap-[0.875em] px-[1.5em] py-[1.25em]"
>
  <!-- En la página de Informes la vista y el período comparten renglón (auditoría de densidad, 2026-12-20). -->
  {#if pestana !== 'mapa' && !enPagina}
  <Segmentado angosto opciones={vistas} elegido={vista} onElegir={elegirVista} etiqueta="Vistas de rentabilidad" testid="rent-vista" />
  {/if}
  <div class="flex shrink-0 flex-wrap items-center gap-x-[1em] gap-y-[0.5em]">
    {#if pestana !== 'mapa' && enPagina}
      <Segmentado angosto opciones={vistas} elegido={vista} onElegir={elegirVista} etiqueta="Vistas de rentabilidad" testid="rent-vista" />
    {/if}
    {#if vista === 'mapa'}
      <Pildoras opciones={DIAS_MAPA} elegido={dias} onElegir={elegirDias} etiqueta="Días del mapa" testid="mapa-dias" />
    {:else}
      <PildorasPeriodo id="rent" bind:desde bind:hasta {hoy} conMes anchoFecha="w-[9.875em]" error={errorFecha} onCambio={cargar} />
    {/if}
    {#if hayMarca}
      <div class="ml-auto self-center text-[0.875em] text-tinta-2" data-testid="rent-leyenda-estimada">≈ Estimada</div>
    {/if}
  </div>
  <div class="flex min-h-0 flex-1 flex-col gap-[0.875em]" data-testid="rent-vista-cuerpo">
    {#if vista === 'mapa'}
      <CuerpoMapa estado={estadoMapa} {grupo} onGrupo={(g) => (grupo = g)} onReintentar={() => void cargaMapa.reintentar()} {onCargarComisiones} controlStock={stockGlobal.activo} />
    {:else}
      <CuerpoRentabilidad {estado} {vista} onReintentar={() => void carga.reintentar()} {onCargarComisiones} />
    {/if}
  </div>
</Marco>
