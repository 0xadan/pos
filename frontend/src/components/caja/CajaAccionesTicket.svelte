<script lang="ts">
  // Barra de acciones del ticket (T-DIS-02, tanda 2; T-DIS-05: solo texto, sin íconos): Cliente, Factura, En espera y Más. Seña, Envase,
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
        { id: 'recargo', texto: 'Recargo', tecla: 'E', deshabilitado: enviando, onElegir: () => onAjuste('RECARGO') },
        { id: 'descuento', texto: 'Descuento', nota: 'pide PIN', tecla: 'D', deshabilitado: enviando, onElegir: () => onAjuste('DESCUENTO') },
        { id: 'sena', texto: 'Seña', deshabilitado: enviando, onElegir: () => onSenaEnvase('agregar_sena') },
        { id: 'envase', texto: 'Envase', deshabilitado: enviando, onElegir: () => onSenaEnvase('agregar_envase') },
        { id: 'devolver-sena-envase', texto: 'Devolver seña/envase', deshabilitado: enviando, onElegir: () => onSenaEnvase('devolver') },
        { id: 'cancelar-ticket', texto: 'Cancelar ticket', tecla: 'F11', peligro: true, deshabilitado: enviando, onElegir: onCancelarTicket },
      ],
    },
  ])

  const sinFoco = (ev: Event): void => ev.preventDefault()
  const clase =
    'flex h-full min-h-[44px] w-full min-w-0 items-center justify-center gap-[0.5em] rounded-[12px] border px-[0.75em] text-[0.9375em] font-semibold disabled:cursor-not-allowed disabled:opacity-50'
  const claseNeutra = 'border-borde bg-superficie text-tinta hover:bg-superficie-2'
  const facturaActiva = $derived(venta?.facturarManual === true)
</script>

<!-- Lienzo Main: 4 columnas iguales (relevamiento completo, M1). -->
<div class="mt-[0.65em] grid h-[3.5em] shrink-0 grid-cols-4 gap-[0.5em]" data-testid="barra-acciones">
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
    data-testid="boton-factura"
    tabindex="-1"
    aria-pressed={facturaActiva}
    class="{clase} {facturaActiva ? 'border-factura bg-factura text-white hover:brightness-110' : claseNeutra}"
    disabled={venta === null || enviando}
    onmousedown={sinFoco}
    onclick={onAlternarFactura}
  >
    <span>Factura</span>
    <kbd>{teclaFactura}</kbd>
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
