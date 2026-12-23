<script lang="ts">
  // Acciones del ticket (C-Venta, C-Menus): Cliente, En espera, Descuento o recargo y Más. Ningún control toma el
  // foco (RN-15): el lector sigue escribiendo en Código. Las teclas se ven con Alt. Solo presentación: cada botón
  // llama a lo mismo que su atajo.
  import { formatearPantalla } from '../../lib/dinero'
  import type { TipoAjuste, VentaTicket } from '../../lib/ticket'
  import type { ModoModalSenaEnvase } from '../ModalSenaEnvase.svelte'
  import Boton from '../base/Boton.svelte'
  import Icono from '../base/Icono.svelte'
  import MenuCaja, { type GrupoMenuCaja } from './MenuCaja.svelte'

  let {
    venta,
    enviando,
    apagadas = false,
    fiadoHabilitado,
    cantidadEspera,
    vencidoCliente = null,
    teclaCliente,
    teclaEspera,
    teclaVerEspera,
    teclaDescuento = 'D',
    teclaRecargo = 'E',
    onAsignarCliente,
    onEspera,
    onVerEspera,
    onAjuste,
    onCancelarTicket,
    onSenaEnvase,
    onNota,
    onVerVentas,
    onReimprimirUltimo,
    onCobrarCuenta,
    onMenuCerrado,
  }: {
    venta: VentaTicket | null
    enviando: boolean
    /** Caja cerrada: las acciones se ven, apagadas. */
    apagadas?: boolean
    fiadoHabilitado: boolean
    /** Tickets en espera (0: sin contador). */
    cantidadEspera: number
    /** Saldo vencido del cliente (T-PC4-07), ya filtrado: null = sin aviso. */
    vencidoCliente?: number | null
    teclaCliente: string
    teclaEspera: string
    teclaVerEspera: string
    teclaDescuento?: string
    teclaRecargo?: string
    onAsignarCliente: () => void
    /** El botón «En espera»: con ítems deja el ticket en espera; sin ítems abre la lista. */
    onEspera: () => void
    /** El contador abre la lista de tickets en espera. */
    onVerEspera: () => void
    onAjuste: (tipo: TipoAjuste) => void
    onCancelarTicket: () => void
    onSenaEnvase: (modo: ModoModalSenaEnvase) => void
    onNota: () => void
    onVerVentas: () => void
    onReimprimirUltimo: () => void
    onCobrarCuenta: () => void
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

  const cliente = $derived(venta?.cliente ?? null)
  const nombreCorto = $derived.by(() => {
    const [primero = '', ...resto] = (cliente?.nombre ?? '').trim().split(/\s+/)
    return resto.length === 0 ? primero : `${primero} ${resto[resto.length - 1][0]}.`
  })
  const debe = $derived(cliente !== null && cliente.saldoCentavos > 0)
  const vencido = $derived(cliente !== null && vencidoCliente !== null && vencidoCliente > 0 ? vencidoCliente : null)
  const pasado = $derived(cliente?.estadoDeuda === 'limite_superado')

  const gruposMas = $derived<GrupoMenuCaja[]>([
    {
      titulo: 'Este ticket',
      items: [
        { id: 'sena-envase', texto: 'Seña o envase', icono: 'precio', deshabilitado: enviando || apagadas, onElegir: () => onSenaEnvase('agregar_sena') },
        { id: 'nota-ticket', texto: 'Nota en el ticket', icono: 'nota', deshabilitado: enviando || apagadas || (venta?.items.length ?? 0) === 0, onElegir: onNota },
      ],
    },
    {
      titulo: 'Ventas hechas',
      items: [
        { id: 'consultar-ventas', texto: 'Ver ventas', icono: 'buscar', onElegir: onVerVentas },
        { id: 'devolver-venta', texto: 'Devolver una venta', icono: 'transferencia', onElegir: onVerVentas },
        { id: 'reimprimir-ultimo', texto: 'Reimprimir el último ticket', icono: 'impresora', onElegir: onReimprimirUltimo },
      ],
    },
    ...(fiadoHabilitado ? [{ titulo: '', items: [{ id: 'cobro-cuenta', texto: 'Cobrar una cuenta', icono: 'fiado' as const, deshabilitado: apagadas, onElegir: onCobrarCuenta }] }] : []),
    {
      titulo: '',
      items: [{ id: 'cancelar-ticket', texto: 'Cancelar el ticket', icono: 'cerrar', peligro: true, deshabilitado: enviando || apagadas, onElegir: onCancelarTicket }],
    },
  ])
</script>

<div class="flex shrink-0 flex-wrap items-center gap-2 px-3 pb-2.5" data-testid="barra-acciones">
  <Boton
    tamano="normal"
    sinFoco
    icono="usuario"
    atajo={teclaCliente}
    class="max-w-90 min-w-0 shrink! {cliente ? 'border-azul! bg-azul-claro!' : ''}"
    data-testid={cliente ? 'boton-cliente' : 'boton-asignar-cliente'}
    disabled={apagadas || !fiadoHabilitado || enviando}
    onclick={onAsignarCliente}
  >
    {#if cliente}
      <span class="flex min-w-0 items-center gap-1" data-testid="cliente-ticket">
        <span class="truncate max-[68.75rem]:sr-only" title={cliente.nombre}>{cliente.nombre}</span>
        <!-- A 1024 el nombre va corto («Marta G.») para que las acciones entren en una fila (C-Venta-1024). -->
        <span class="hidden truncate max-[68.75rem]:inline" aria-hidden="true">{nombreCorto}</span>
        {#if debe}
          <span aria-hidden="true">·</span>
          {#if vencido !== null || pasado}<Icono nombre="atencion" tamano={13} class="text-atencion" />{/if}
          <span class="flex shrink-0 items-center gap-1 tabular-nums {pasado ? 'font-extrabold text-error' : ''}" data-testid="aviso-deuda-cliente" data-estado-deuda={cliente.estadoDeuda}>
            <span><span class="max-xl:sr-only">debe&nbsp;</span>{formatearPantalla(cliente.saldoCentavos)}</span>
            {#if vencido !== null}
              <span class="max-xl:sr-only" data-testid="aviso-vencido-cliente">· {formatearPantalla(vencido)} vencido</span>
            {/if}
            {#if pasado}<span class="max-xl:sr-only">· pasó el límite</span>{/if}
          </span>
        {:else if vencido !== null}
          <span class="flex shrink-0 items-center gap-1 text-atencion tabular-nums" data-testid="aviso-vencido-cliente">
            <Icono nombre="atencion" tamano={13} />{formatearPantalla(vencido)} vencido
          </span>
        {/if}
      </span>
    {:else}
      Cliente
    {/if}
  </Boton>

  <Boton tamano="normal" sinFoco icono="reloj" atajo={[teclaVerEspera]} data-testid="boton-espera" disabled={apagadas || enviando} onclick={onEspera}>
    <span class="whitespace-pre">En espera{cantidadEspera > 0 ? ' ' : ''}</span>
    {#if cantidadEspera > 0}
      <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
      <span
        class="-ml-1.5 tabular-nums"
        title="Ver tickets en espera ({teclaVerEspera}); {teclaEspera} manda este a espera"
        data-testid="indicador-espera"
        onclick={(ev) => {
          ev.stopPropagation()
          onVerEspera()
        }}>· {cantidadEspera}</span
      >
    {/if}
  </Boton>

  <Boton tamano="normal" sinFoco icono="porcentaje" atajo={[teclaDescuento, teclaRecargo]} data-testid="boton-ajuste" aria-label="Descuento o recargo" disabled={apagadas || enviando} onclick={() => onAjuste('DESCUENTO')}>
    <span>Descuento<span class="max-xl:hidden">&nbsp;o recargo</span></span>
  </Boton>

  <MenuCaja etiqueta="Más" testid="menu-mas" variante="barra" rolItem="menuitem" grupos={gruposMas} abierto={masAbierto} onAlternar={alternarMas} onCerrar={cerrarMas}>
    {#snippet disparador({ abierto, alternar })}
      <Boton tamano="normal" sinFoco icono="puntos" data-testid="boton-mas" aria-haspopup="menu" aria-expanded={abierto} onclick={alternar}>Más</Boton>
    {/snippet}
  </MenuCaja>
</div>
