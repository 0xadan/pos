<script lang="ts">
  // Mermas y consumo interno (RF-51, CP-15, T-PC5-07): listado de bajas del período (por baja o por producto) con
  // el costo total, el de mermas y el de consumo interno. Solo Dueño (la ruta la veda el backend al Cajero: el 403
  // cae en el error único). Lo abre el menú «Caja y cierres»; sin tecla. «+ Dar de baja» abre el formulario
  // (ModalMermaBaja) por encima; al volver con la baja hecha llega `destacadoId`: se recarga, la fila nueva va
  // destacada y el pie dice «✓ Baja registrada» un momento. Modo MODAL 'ignorar' (lo maneja la caja): una lectura
  // acá suena error (RN-15). Diseño: docs/tareas/T-PC5-07/diseno.md.
  import { onMount, untrack } from 'svelte'
  import { hoyLocal } from '../../lib/fecha'
  import { crearClienteMermas } from '../../lib/mermasApi'
  import { crearCargaMermas, MENSAJE_BAJA_REGISTRADA, MS_BAJA_REGISTRADA, VISTAS_MERMAS, type EstadoMermas, type VistaMermas } from '../../lib/mermasVista'
  import { rangoMes } from '../../lib/periodo'
  import { MENSAJE_RANGO_INVERTIDO } from '../../lib/rangoFechas'
  import { periodoInformes } from '../../stores/periodoInformes.svelte'
  import { api } from '../../stores/sesion.svelte'
  import Insignia from '../gestion/Insignia.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import MarcoPagina from '../marco/MarcoPagina.svelte'
  import PildorasPeriodo from '../marco/PildorasPeriodo.svelte'
  import Segmentado from '../marco/Segmentado.svelte'
  import CuerpoMermas from './CuerpoMermas.svelte'

  interface Props {
    /** En una pantalla de Gestión (T-DIS-09): sin velo ni ✕, como tarjeta de página. */
    enPagina?: boolean
    onCerrar: () => void
    /** «+ Dar de baja»: la caja abre el formulario por encima y deja este listado montado. */
    onDarDeBaja: () => void
    /** Id de la baja recién registrada: recarga, destaca su fila y muestra «✓ Baja registrada». */
    destacadoId?: number | null
    /** Pasó el momento de «✓ Baja registrada»: la caja suelta el destacado. */
    onHecha?: () => void
    /** Cliente de la API; solo se inyecta en pruebas. */
    cliente?: ReturnType<typeof crearClienteMermas>
  }
  let { onCerrar, onDarDeBaja, destacadoId = null, onHecha, cliente = crearClienteMermas(api), enPagina = false }: Props = $props()

  let dialogo: HTMLDivElement | undefined = $state()
  let botonBaja: HTMLButtonElement | undefined = $state()
  const hoy = hoyLocal()

  const inicial = rangoMes('mes', hoy)
  // Si en otra pestaña de Informes ya se eligió un período, sigue ese.
  let desde = $state(periodoInformes.periodo?.desde ?? inicial.desde)
  let hasta = $state(periodoInformes.periodo?.hasta ?? inicial.hasta)
  let vista = $state<VistaMermas>('bajas')
  let estado = $state<EstadoMermas>({ tipo: 'cargando' })
  let hecha = $state(false)
  let marcaDe = $state<number | null>(null)
  let temporizador: ReturnType<typeof setTimeout> | null = null

  const carga = crearCargaMermas({ pedir: (p) => cliente.listar(p), alCambiar: (e) => (estado = e) })

  function cargar(): void {
    periodoInformes.guardar(desde, hasta)
    void carga.cargar({ desde, hasta })
  }

  function soltarMarca(): void {
    if (temporizador !== null) clearTimeout(temporizador)
    temporizador = null
    hecha = false
    marcaDe = null
  }

  // Una baja nueva: se recarga el período en pantalla, su fila va destacada y el pie la confirma un momento.
  $effect(() => {
    const id = destacadoId
    if (id === null) return
    untrack(() => {
      soltarMarca()
      marcaDe = id
      hecha = true
      cargar()
      botonBaja?.focus()
      // La fila queda destacada hasta cerrar; solo la marca del pie es momentánea.
      temporizador = setTimeout(() => {
        temporizador = null
        hecha = false
        onHecha?.()
      }, MS_BAJA_REGISTRADA)
    })
  })

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key !== 'ArrowLeft' && ev.key !== 'ArrowRight') return
    // En las fechas las flechas son del campo.
    if (ev.target instanceof HTMLInputElement || ev.altKey || ev.ctrlKey || ev.metaKey) return
    ev.preventDefault()
    vista = vista === 'bajas' ? 'producto' : 'bajas'
  }

  /** Enter (lo reparte la caja): sobre «+ Dar de baja» abre el formulario; si no, vuelve a cargar (un solo pedido). */
  export async function confirmar(): Promise<void> {
    if (botonBaja && document.activeElement === botonBaja) {
      onDarDeBaja()
      return
    }
    await carga.cargar({ desde, hasta })
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    dialogo?.focus()
    cargar()
    return () => {
      soltarMarca()
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  const Marco = $derived(enPagina ? MarcoPagina : MarcoModal)
</script>

{#snippet acciones(clase: string)}
  {#if hecha}<span role="status"><Insignia tono="exito" texto={MENSAJE_BAJA_REGISTRADA} testid="mermas-baja-hecha" /></span>{/if}
  {#if !enPagina}<span class="flex-1"></span>{/if}
  <button type="button" tabindex="-1" class={clase} data-testid="mermas-dar-de-baja" bind:this={botonBaja} onmousedown={(ev) => ev.preventDefault()} onclick={onDarDeBaja}>+ Dar de baja</button>
{/snippet}
{#snippet pieModal()}{@render acciones('boton-primario')}{/snippet}

<Marco
  titulo="Mermas y consumo"
  idTitulo="titulo-mermas"
  testid="mermas-modal"
  tamano="h-[43.75em] max-w-[72.5em]"
  bind:dialogo
  {onCerrar}
  onkeydown={alTeclear}
  alinearPie="libre"
  pie={enPagina ? undefined : pieModal}
  claseCuerpo="flex flex-col gap-[0.875em] px-[1.5em] py-[1.25em]"
>
  <!-- En la página de Informes: vista, período y «+ Dar de baja» en una sola barra, sin pie (auditoría de densidad). -->
  <div class={enPagina ? 'flex shrink-0 flex-wrap items-center gap-x-[1em] gap-y-[0.5em]' : 'contents'}>
    <Segmentado angosto opciones={VISTAS_MERMAS} elegido={vista} onElegir={(v) => (vista = v)} etiqueta="Vistas de mermas y consumo" testid="mermas-vista-tab" />
    <PildorasPeriodo id="mermas" variante="meses" bind:desde bind:hasta {hoy} error={estado.tipo === 'invertido' ? MENSAJE_RANGO_INVERTIDO : ''} onCambio={cargar} />
    {#if enPagina}<span class="ml-auto flex shrink-0 items-center gap-[0.75em]">{@render acciones('boton-gestion-primario')}</span>{/if}
  </div>
  <CuerpoMermas {estado} {vista} destacadoId={marcaDe} onReintentar={() => void carga.reintentar()} />

</Marco>
