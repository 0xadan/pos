<script lang="ts">
  // Informe de control (RF-76, HU-19, T-PC4-05): aperturas de cajón sin venta, anulaciones y descuentos manuales
  // del período, por evento (del más nuevo al más viejo) o por usuario. Mismo marco que el informe de ventas
  // (960×680, segmentado con ←/→, píldoras de período); solo Dueño (la ruta la veda el backend al Cajero: el 403
  // cae en el error único). Sin Imprimir, sin PIN y sin sonido de error (diseño aprobado, decisiones 8 y 10).
  // Modo MODAL 'ignorar' (lo maneja la caja). Diseño: docs/tareas/T-PC4-05/diseno.md.
  import { onMount } from 'svelte'
  import { hoyLocal, periodoCompleto } from '../lib/fecha'
  import { crearCargaControl, crearMarcaDescarga, urlCsvControl, VISTAS_CONTROL, type EstadoControl, type VistaControl } from '../lib/informeControl'
  import { crearClienteInformes } from '../lib/informesApi'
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
  let enlaceCsv: HTMLAnchorElement | undefined = $state()
  const hoy = hoyLocal()

  let desde = $state(hoy)
  let hasta = $state(hoy)
  let vista = $state<VistaControl>('eventos')
  let estado = $state<EstadoControl>({ tipo: 'cargando' })
  let descargado = $state(false)

  const carga = crearCargaControl({
    pedir: (p) => informes.control(p),
    alCambiar: (e) => (estado = e),
    completo: (p) => periodoCompleto(p.desde, p.hasta),
  })
  const marca = crearMarcaDescarga((d) => (descargado = d))

  // El CSV sale con el período en pantalla; apagado sin eventos, con error o cargando.
  const urlCsv = $derived(urlCsvControl(estado, (p) => informes.urlCsvControl(p)))

  function cargar(): void {
    marca.limpiar()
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
    if (enlaceCsv && document.activeElement === enlaceCsv) {
      enlaceCsv.click()
      return
    }
    marca.limpiar()
    await carga.cargar({ desde, hasta })
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    dialogo?.focus()
    cargar()
    return () => {
      marca.limpiar()
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  const Marco = $derived(enPagina ? MarcoPagina : MarcoModal)
</script>

<Marco
  titulo="Informe de control"
  idTitulo="titulo-informe-control"
  testid="informe-control"
  tamano="h-[42.5em] max-w-[60em]"
  bind:dialogo
  {onCerrar}
  onkeydown={alTeclear}
  claseCuerpo="flex flex-col gap-[0.875em] px-[1.5em] py-[1.25em]"
>
  <Segmentado
    opciones={VISTAS_CONTROL}
    elegido={vista}
    onElegir={(v) => (vista = v)}
    etiqueta="Vistas del informe de control"
    testid="control-vista"
  />
  <PildorasPeriodo id="control" bind:desde bind:hasta {hoy} onCambio={cargar} />
  <CuerpoControl {estado} {vista} onReintentar={() => void carga.reintentar()} />

  {#snippet pie()}
    <BotonCsvControl url={urlCsv} {descargado} onDescargar={() => marca.marcar()} bind:enlace={enlaceCsv} />
  {/snippet}
</Marco>
