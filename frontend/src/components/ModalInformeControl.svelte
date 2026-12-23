<script lang="ts">
  // Informe de control (RF-76, HU-19, T-PC4-05): aperturas de cajón sin venta, anulaciones y descuentos manuales
  // del período, por evento (del más nuevo al más viejo) o por usuario. Mismo marco que el informe de ventas
  // (960×680, segmentado con ←/→, píldoras de período); solo Dueño (la ruta la veda el backend al Cajero: el 403
  // cae en el error único). Sin Imprimir, sin PIN y sin sonido de error (diseño aprobado, decisiones 8 y 10).
  // Modo MODAL 'ignorar' (lo maneja la caja). Diseño: docs/tareas/T-PC4-05/diseno.md.
  import { onMount } from 'svelte'
  import { hoyLocal, periodoCompleto } from '../lib/fecha'
  import { crearCargaControl, urlCsvControl, VISTAS_CONTROL, type EstadoControl, type VistaControl } from '../lib/informeControl'
  import { crearClienteInformes } from '../lib/informesApi'
  import { MENSAJE_RANGO_INVERTIDO } from '../lib/rangoFechas'
  import { periodoInformes } from '../stores/periodoInformes.svelte'
  import { api } from '../stores/sesion.svelte'
  import BotonCsvControl from './control/BotonCsvControl.svelte'
  import CuerpoControl from './control/CuerpoControl.svelte'
  import MarcoModal from './marco/MarcoModal.svelte'
  import MarcoPagina from './marco/MarcoPagina.svelte'
  import PildorasPeriodo from './marco/PildorasPeriodo.svelte'
  import Segmentado from './marco/Segmentado.svelte'

  let { onCerrar, enPagina = false }: { onCerrar: () => void; enPagina?: boolean } = $props()

  const informes = crearClienteInformes(api)

  let dialogo: HTMLDivElement | undefined = $state()
  let botonCsv: HTMLButtonElement | undefined = $state()
  const hoy = hoyLocal()

  // Si en otra pestaña de Informes ya se eligió un período, sigue ese.
  let desde = $state(periodoInformes.periodo?.desde ?? hoy)
  let hasta = $state(periodoInformes.periodo?.hasta ?? hoy)
  let vista = $state<VistaControl>('eventos')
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

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key !== 'ArrowLeft' && ev.key !== 'ArrowRight') return
    // En las fechas las flechas son del campo.
    if (ev.target instanceof HTMLInputElement || ev.altKey || ev.ctrlKey || ev.metaKey) return
    ev.preventDefault()
    vista = vista === 'eventos' ? 'usuarios' : 'eventos'
  }

  /** Enter (lo reparte la caja, que no deja pasar el click nativo): sobre «Descargar CSV» descarga; si no, vuelve a
   *  cargar (también con error y con el foco en «Reintentar»: un solo pedido, lo prueba el e2e). */
  export async function confirmar(): Promise<void> {
    if (botonCsv && document.activeElement === botonCsv) {
      botonCsv.click()
      return
    }
    await carga.cargar({ desde, hasta })
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    dialogo?.focus()
    cargar()
    return () => {
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  const Marco = $derived(enPagina ? MarcoPagina : MarcoModal)
</script>

{#snippet csv()}
  <BotonCsvControl url={urlCsv} bind:boton={botonCsv} />
{/snippet}

<Marco
  titulo="Informe de control"
  idTitulo="titulo-informe-control"
  testid="informe-control"
  tamano="h-[42.5em] max-w-[60em]"
  bind:dialogo
  {onCerrar}
  onkeydown={alTeclear}
  pie={enPagina ? undefined : csv}
  claseCuerpo="flex flex-col gap-[0.875em] px-[1.5em] py-[1.25em]"
>
  <!-- En la página de Informes: vista, período y «Descargar planilla» en una sola barra, sin pie (guía §8). -->
  <div class={enPagina ? 'flex shrink-0 flex-wrap items-center gap-x-[1em] gap-y-[0.5em]' : 'contents'}>
    <Segmentado
      angosto
      opciones={VISTAS_CONTROL}
      elegido={vista}
      onElegir={(v) => (vista = v)}
      etiqueta="Vistas del informe de control"
      testid="control-vista"
    />
    <PildorasPeriodo id="control" bind:desde bind:hasta {hoy} error={estado.tipo === 'invertido' ? MENSAJE_RANGO_INVERTIDO : ''} onCambio={cargar} />
    {#if enPagina}<span class="ml-auto flex shrink-0 items-center gap-[0.75em]">{@render csv()}</span>{/if}
  </div>
  <CuerpoControl {estado} {vista} onReintentar={() => void carga.reintentar()} />
</Marco>
