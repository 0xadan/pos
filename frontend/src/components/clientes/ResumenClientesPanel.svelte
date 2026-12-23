<script lang="ts">
  // Panel de la derecha de Clientes sin ningún cliente abierto (lienzo 00f4, CliCuentaPanel «resumen» y «deuda»). «Resumen»:
  // «Tocá un cliente para ver su cuenta», las tarjetas Te deben en total / Con deuda / Clientes y «Para hacer hoy». «Deuda» (con el
  // chip «Con deuda»): Te deben / Vencido / Pasó el límite, «Cuánto hace que deben» por tramos y «Enviar el saldo a los N por
  // WhatsApp». Todo se suma en pantalla sobre lo que ya trae la API (RF-86).
  import type { Cliente, Deudor } from '../../lib/clientesApi'
  import { celdaTramo, paraHacerHoy, resumenClientes, resumenDeuda } from '../../lib/clientesVista'
  import { formatearPantalla } from '../../lib/dinero'
  import { hrefGestion } from '../../lib/gestion'
  import { urlWhatsAppRecordatorio } from '../../lib/whatsapp'
  import PanelFicha from '../gestion/PanelFicha.svelte'
  import TarjetaResumen from '../gestion/TarjetaResumen.svelte'

  interface Props {
    modo: 'resumen' | 'deuda'
    /** Todos los clientes activos (para las tarjetas). */
    activos: Cliente[]
    deudores: Deudor[]
    /** Falló la carga de los deudores (modo deuda). */
    errorDeudores?: boolean
    /** Todavía llega la lista del chip: no se dice «Nadie debe nada.» antes de saberlo. */
    cargando?: boolean
  }
  let { modo, activos, deudores, errorDeudores = false, cargando = false }: Props = $props()

  const resumen = $derived(resumenClientes(activos))
  const deuda = $derived(resumenDeuda(deudores.map((d) => d.cliente)))
  // El plazo general es el que rige a los clientes sin plazo propio; si no hay ninguno a la vista no se sabe y no se nombra un número.
  const plazoGeneral = $derived(
    [...deudores.map((d) => d.cliente), ...activos].find((c) => c.plazoDias === null && c.plazoEfectivoDias !== null)?.plazoEfectivoDias ?? null,
  )
  const hacer = $derived(paraHacerHoy(activos))
  const cifra = (v: string): string => (errorDeudores && modo === 'deuda' ? '—' : v)
  const conWhatsApp = $derived(
    deudores
      .map((d) => urlWhatsAppRecordatorio(d.cliente.telefono, d.cliente.nombre, d.cliente.saldoCentavos, d.cliente.antiguedad?.vencidoCentavos))
      .filter((u): u is string => u !== null),
  )
  let avisoWhatsApp = $state<string | null>(null)

  /** Abre la conversación de cada deudor con teléfono (una pestaña por cliente) y avisa de los que no tienen. */
  function enviarATodos(): void {
    for (const u of conWhatsApp) window.open(u, '_blank', 'noopener,noreferrer')
    const sin = deudores.length - conWhatsApp.length
    avisoWhatsApp = sin > 0 ? (sin === 1 ? '1 cliente no tiene teléfono cargado.' : `${sin} clientes no tienen teléfono cargado.`) : null
  }

  function urlDe(id: number): string | null {
    const c = activos.find((x) => x.id === id)
    return c ? urlWhatsAppRecordatorio(c.telefono, c.nombre, c.saldoCentavos, c.antiguedad?.vencidoCentavos) : null
  }
  const plural = (n: number, uno: string, varios: string): string => `${n} ${n === 1 ? uno : varios}`
</script>

<PanelFicha
  etiqueta="Resumen de clientes"
  sinCabecera
  testid="resumen-clientes-panel"
>
  <div class="flex min-h-0 flex-1 flex-col gap-[1em] overflow-y-auto p-[1.375em]">
    <div class="flex items-center gap-[0.875em]">
      <span class="flex size-[3.5em] flex-none items-center justify-center rounded-[0.875em] bg-marca-tinte text-marca">
        <svg class="size-[1.75em]" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8zM4 21a8 8 0 0 1 16 0" /></svg>
      </span>
      <div>
        <h2 class="m-0 text-[1.25em] leading-[1.3] font-extrabold">
          {modo === 'deuda' ? `${plural(deuda.conDeuda, 'cliente', 'clientes')} con deuda` : 'Tocá un cliente para ver su cuenta'}
        </h2>
        <p class="num m-0 mt-[0.125em] text-[0.9375em] text-tinta-2" data-testid="resumen-sub">
          {#if modo === 'deuda'}
            Te deben {formatearPantalla(deuda.deudaCentavos)} · {formatearPantalla(deuda.vencidoCentavos)} ya vencido
          {:else}
            {plural(resumen.clientes, 'cliente', 'clientes')} · {resumen.conDeuda} con deuda
          {/if}
        </p>
      </div>
    </div>

    {#if modo === 'deuda'}
      <div class="grid grid-cols-3 gap-[0.625em]">
        <TarjetaResumen chica rotulo="Te deben" cifra={cifra(formatearPantalla(deuda.deudaCentavos))} tono="aviso" testid="resumen-deuda" />
        <TarjetaResumen chica rotulo="Vencido" cifra={cifra(formatearPantalla(deuda.vencidoCentavos))} tono="aviso" testid="resumen-vencido" />
        <TarjetaResumen chica rotulo="Pasó el límite" cifra={cifra(String(deuda.pasaron))} testid="resumen-pasaron" />
      </div>
      <div>
        <h3 class="m-0 mb-[0.5em] text-[0.8125em] font-bold tracking-[0.06em] text-tinta-2 uppercase">Cuánto hace que deben</h3>
        <div role="table" aria-label="Cuánto hace que deben" class="overflow-hidden rounded-[0.75em] border border-borde" data-testid="tabla-deudores">
          <div role="row" class="grid h-[2.25em] grid-cols-[minmax(0,1fr)_5.75em_5.75em_5.75em] items-center gap-[0.5em] border-b border-borde bg-suave px-[0.875em] [&>*]:text-[0.75em] font-bold tracking-[0.05em] text-tinta-2 uppercase">
            <span role="columnheader">Cliente</span>
            <span role="columnheader" class="text-right">Hasta 30 días</span>
            <span role="columnheader" class="text-right">31 a 60</span>
            <span role="columnheader" class="text-right">Más de 60</span>
          </div>
          {#each deudores as d (d.cliente.id)}
            {@const a = d.cliente.antiguedad}
            <a role="row" href={hrefGestion('clientes', d.cliente.id)} class="num grid min-h-[3em] grid-cols-[minmax(0,1fr)_5.75em_5.75em_5.75em] items-center gap-[0.5em] border-b border-superficie-2 px-[0.875em] text-tinta no-underline hover:bg-suave" data-testid="deudor-fila">
              <b role="cell" class="truncate">{d.cliente.nombre}</b>
              <span role="cell" class="text-right" data-testid="deudor-tramo-0-30">{celdaTramo(a?.tramo0a30Centavos ?? null)}</span>
              <span role="cell" class="text-right {(a?.tramo31a60Centavos ?? 0) > 0 ? 'font-bold text-aviso-texto' : 'text-tinta-3'}" data-testid="deudor-tramo-31-60">{celdaTramo(a?.tramo31a60Centavos ?? null)}</span>
              <span role="cell" class="text-right {(a?.tramoMas60Centavos ?? 0) > 0 ? 'font-bold text-aviso-texto' : 'text-tinta-3'}" data-testid="deudor-tramo-mas-60">{celdaTramo(a?.tramoMas60Centavos ?? null)}</span>
            </a>
          {:else}
            <p class="m-0 px-[0.875em] py-[0.875em] text-tinta-2" data-testid="clientes-vacio">{errorDeudores ? 'No se pudieron cargar los deudores.' : cargando ? 'Cargando…' : 'Nadie debe nada.'}</p>
          {/each}
        </div>
        <p class="m-0 mt-[0.5em] text-[0.875em] text-tinta-2">{plazoGeneral !== null ? `Pasados los ${plazoGeneral} días (el plazo general)` : 'Pasado el plazo general'} la deuda cuenta como vencida.</p>
      </div>
      {#if avisoWhatsApp}
        <p class="m-0 rounded-[0.75em] border border-aviso-borde bg-aviso-fondo px-[0.875em] py-[0.5em] text-[0.9375em] font-semibold text-aviso-texto" role="status">{avisoWhatsApp}</p>
      {/if}
      {#if deudores.length > 0}
        <button type="button" class="boton-gestion self-start" data-testid="enviar-saldo-todos" onclick={enviarATodos}>
          Enviar el saldo a {deudores.length === 1 ? 'el' : `los ${deudores.length}`} por WhatsApp
        </button>
      {/if}
    {:else}
      <div class="grid grid-cols-3 gap-[0.625em]">
        <TarjetaResumen chica rotulo="Te deben en total" cifra={formatearPantalla(resumen.deudaCentavos)} tono={resumen.deudaCentavos > 0 ? 'aviso' : 'neutro'} testid="resumen-deuda" />
        <TarjetaResumen chica rotulo="Con deuda" cifra={String(resumen.conDeuda)} testid="resumen-con-deuda" />
        <TarjetaResumen chica rotulo="Clientes" cifra={String(resumen.clientes)} testid="resumen-clientes" />
      </div>
      {#if hacer.length > 0}
        <div>
          <h3 class="m-0 mb-[0.5em] text-[0.8125em] font-bold tracking-[0.06em] text-tinta-2 uppercase">Para hacer hoy</h3>
          <div class="overflow-hidden rounded-[0.75em] border border-borde" data-testid="para-hacer-hoy">
            {#each hacer as h (h.clienteId)}
              {@const url = h.boton === 'saldo' ? urlDe(h.clienteId) : null}
              <div class="flex min-h-[3.75em] items-center gap-[0.75em] border-b border-superficie-2 px-[0.875em] py-[0.5em]" data-testid="hacer-fila">
                <span class="num min-w-0 flex-1 leading-[1.3125]">{h.texto}</span>
                {#if h.boton === 'saldo' && url !== null}
                  <a class="boton-gestion !h-[2.75em]" href={url} target="_blank" rel="noopener noreferrer">Enviar saldo</a>
                {:else}
                  <a class="boton-gestion !h-[2.75em]" href={hrefGestion('clientes', h.clienteId)}>Ver cuenta</a>
                {/if}
              </div>
            {/each}
          </div>
        </div>
      {/if}
    {/if}
  </div>
</PanelFicha>
