<script lang="ts">
  // Barra de acciones del ticket (T-DIS-02, tanda 2; T-DIS-05: solo texto, sin íconos): Cliente, En espera y Más (la factura en efectivo va en «Más»). Seña, Envase,
  // Devolver seña/envase, Recargo, Descuento y Cancelar ticket viven en «Más». Ningún control toma el
  // foco (RN-15): el lector sigue escribiendo en Código. Los atajos se ven con Alt o «Teclas». Solo
  // presentación: cada botón llama a lo mismo que su atajo.
  import type { TipoAjuste, VentaTicket } from '../../lib/ticket'
  import type { ModoModalSenaEnvase } from '../ModalSenaEnvase.svelte'
  import MenuCaja, { type GrupoMenuCaja } from './MenuCaja.svelte'

  let {
    venta,
    enviando,
    fiadoHabilitado,
    cantidadEspera,
    teclaCliente,
    teclaFactura,
    teclaEspera,
    teclaVerEspera,
    onAlternarFactura,
    onAsignarCliente,
    onEspera,
    onVerEspera,
    onAjuste,
    onCancelarTicket,
    onSenaEnvase,
    onMenuCerrado,
  }: {
    venta: VentaTicket | null
    enviando: boolean
    fiadoHabilitado: boolean
    /** Tickets en espera (0: sin contador). */
    cantidadEspera: number
    teclaCliente: string
    teclaFactura: string
    teclaEspera: string
    teclaVerEspera: string
    onAlternarFactura: () => void
    onAsignarCliente: () => void
    /** El botón «En espera»: con ítems deja el ticket en espera; sin ítems abre la lista. */
    onEspera: () => void
    /** El contador abre la lista de tickets en espera. */
    onVerEspera: () => void
    onAjuste: (tipo: TipoAjuste) => void
    onCancelarTicket: () => void
    onSenaEnvase: (modo: ModoModalSenaEnvase) => void
    /** Se cerró «Más» por Esc o por tocar afuera: devolver el foco a Código. */
    onMenuCerrado: () => void
  } = $props()

  let masAbierto = $state(false)

  function alternarMas(): void {
    masAbierto = !masAbierto
    if (!masAbierto) onMenuCerrado()
  }
  function cerrarMas(devolverFoco: boolean): void {
    masAbierto = false
    if (devolverFoco) onMenuCerrado()
  }

  const gruposMas = $derived<GrupoMenuCaja[]>([
    {
      titulo: '',
      items: [
        // Lienzo 00f4: una sola entrada para descuento y recargo (el modal tiene las dos solapas) y otra para seña y envase.
        { id: 'ajuste', texto: 'Descuento o recargo', tecla: 'E', deshabilitado: enviando, onElegir: () => onAjuste('RECARGO') },
        // Lienzo 64be: «Factura» salió de la barra; en efectivo se pide con la tecla C o desde acá.
        { id: 'factura-efectivo', texto: 'Factura en efectivo', tecla: teclaFactura, deshabilitado: venta === null || enviando, onElegir: onAlternarFactura },
        { id: 'sena-envase', texto: 'Seña o envase', deshabilitado: enviando, onElegir: () => onSenaEnvase('agregar_sena') },
        { id: 'cancelar-ticket', texto: 'Cancelar ticket', tecla: 'F11', peligro: true, deshabilitado: enviando, onElegir: onCancelarTicket },
      ],
    },
  ])

  const sinFoco = (ev: Event): void => ev.preventDefault()
  const clase =
    'flex h-full min-h-[44px] w-full min-w-0 items-center justify-center gap-[0.5em] rounded-[12px] border px-[0.5em] text-[0.9375em] whitespace-nowrap font-semibold disabled:cursor-not-allowed disabled:opacity-50'
  const claseNeutra = 'border-borde bg-superficie text-tinta hover:bg-superficie-2'
</script>

<!-- Lienzo Main: 3 columnas iguales (lienzo 64be) (relevamiento completo, M1). -->
<div class="mt-[0.65em] grid h-[3.5em] shrink-0 grid-cols-3 gap-[0.5em]" data-testid="barra-acciones">
  <button
    type="button"
    data-testid={venta?.cliente ? 'boton-cliente' : 'boton-asignar-cliente'}
    tabindex="-1"
    class="{clase} {claseNeutra}"
    disabled={!fiadoHabilitado || enviando}
    onmousedown={sinFoco}
    onclick={onAsignarCliente}
  >
    <span>Cliente</span>
    <kbd>{teclaCliente}</kbd>
  </button>

  <button
    type="button"
    data-testid="boton-espera"
    tabindex="-1"
    class="{clase} {claseNeutra}"
    disabled={enviando}
    onmousedown={sinFoco}
    onclick={onEspera}
  >
    <span>En espera</span>
    <!-- Lienzo Main: primero el contador (píldora; 1,4 em de contenido más el relleno) y después la tecla. -->
    {#if cantidadEspera > 0}
      <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
      <span
        data-testid="indicador-espera"
        title="Ver tickets en espera ({teclaVerEspera})"
        class="inline-block min-w-[2em] rounded-full bg-marca px-[0.3em] text-center text-[0.85em] leading-[normal] text-white tabular-nums"
        onmousedown={sinFoco}
        onclick={(ev) => {
          ev.stopPropagation()
          onVerEspera()
        }}>{cantidadEspera}</span
      >
    {/if}
    <kbd>{teclaEspera}</kbd>
  </button>

  <MenuCaja
    etiqueta="Más"
    testid="menu-mas"
    variante="barra"
    rolItem="menuitem"
    grupos={gruposMas}
    abierto={masAbierto}
    onAlternar={alternarMas}
    onCerrar={cerrarMas}
  >
    {#snippet disparador({ abierto, alternar, sinFoco: noFoco })}
      <button
        type="button"
        data-testid="boton-mas"
        tabindex="-1"
        aria-haspopup="menu"
        aria-expanded={abierto}
        class="{clase} {claseNeutra}"
        onmousedown={noFoco}
        onclick={alternar}
      >
        <span>Más</span>
      </button>
    {/snippet}
  </MenuCaja>
</div>
