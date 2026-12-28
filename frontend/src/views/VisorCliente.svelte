<script lang="ts">
  // Visor del cliente, `#/visor-cliente` (RF-52, HU-13, CP-16, RF-55), como los lienzos C-Visor y C-Visor-factura:
  // segunda pantalla de solo lectura con los ítems y el total en vivo, el aviso de cómo pagar (QR, transferencia o tarjeta), el «¡Gracias!» y,
  // cuando la caja lo pide, el QR de la factura. Sin menú, sin teclas, sin botones y sin sonidos.
  import { onMount } from 'svelte'
  import Icono from '../components/base/Icono.svelte'
  import FilaVisor from '../components/visor/FilaVisor.svelte'
  import QrCodigo from '../components/visor/QrCodigo.svelte'
  import { crearClienteConfiguracion } from '../lib/configuracionApi'
  import { formatearPantalla } from '../lib/dinero'
  import {
    avisoQR,
    capacidadFilas,
    contarArticulos,
    filasVisibles,
    hayTicketVisible,
    textoArticulos,
    textoDescuento,
    textoPagaste,
    textoRecargo,
  } from '../lib/visor'
  import { escucharFacturas } from '../lib/visorFactura'
  import { conexion } from '../stores/conexion.svelte'
  import { api } from '../stores/sesion.svelte'
  import { visor } from '../stores/visor.svelte'

  const est = visor.estado
  // Alto de una fila y del renglón «y N productos más», en rem (50 y 34 px de lámina).
  const FILA_REM = 3.125
  const MAS_REM = 2.125

  let comercio = $state('')
  let anchoVentana = $state(0)
  let altoVentana = $state(0)
  let altoLista = $state(0)

  onMount(() => {
    visor.iniciar(conexion.estado)
    void crearClienteConfiguracion(api)
      .obtener()
      .then((c) => (comercio = String(c.comercio.valores.nombre_fantasia ?? '').trim()))
      .catch(() => {})
    const dejar = escucharFacturas(
      () => !est.apagado && !est.sinConexion,
      (f) => visor.mostrarFactura(f),
    )
    return () => {
      dejar()
      visor.detener()
    }
  })

  // La raíz de la app escala la letra con la ventana: las filas que entran se cuentan con ese tamaño.
  const raiz = $derived(anchoVentana > 0 && altoVentana > 0 ? parseFloat(getComputedStyle(document.documentElement).fontSize) || 16 : 16)
  const items = $derived(est.ticket.items)
  const capacidad = $derived.by(() => {
    if (altoLista <= 0) return Number.POSITIVE_INFINITY
    const todas = capacidadFilas(altoLista, raiz, FILA_REM)
    return items.length <= todas ? todas : capacidadFilas(altoLista - MAS_REM * raiz, raiz, FILA_REM)
  })
  const filas = $derived(filasVisibles(items, capacidad))
  const ocultas = $derived(items.length - filas.length)
  const aviso = $derived(avisoQR(est.ticket))
  // Una venta abierta sin ítems (por ejemplo, después de quitarlos todos) se ve como el visor vacío.
  const hayTicket = $derived(hayTicketVisible(est.ticket))
  const enCompra = $derived(!est.sinConexion && !est.apagado && est.factura === null && est.pagadoCentavos === null && hayTicket)
</script>

<svelte:window bind:innerWidth={anchoVentana} bind:innerHeight={altoVentana} />

<main class="sobre-azul flex h-screen w-screen cursor-default flex-col overflow-hidden bg-azul px-10 py-7 text-white tabular-nums" data-testid="visor-cliente">
  <div class="flex shrink-0 items-baseline gap-4">
    <h1 class="m-0 min-w-0 truncate text-cifra font-bold">{comercio}</h1>
    <span class="flex-1"></span>
    {#if est.factura !== null}
      <span class="text-panel text-menu-texto">¡Gracias por tu compra!</span>
    {:else if enCompra}
      <span class="text-panel text-menu-texto">Tu compra · <span data-testid="visor-articulos">{textoArticulos(contarArticulos(items))}</span></span>
    {/if}
  </div>

  {#if est.sinConexion}
    <section class="flex flex-1 flex-col items-center justify-center gap-4 text-center" data-testid="visor-sin-conexion">
      <Icono nombre="sin-internet" tamano={54} />
      <div class="text-n54 leading-tight font-black">Reconectando…</div>
      <div class="text-pantalla text-menu-texto">Sin conexión</div>
    </section>
  {:else if est.apagado}
    <section class="flex flex-1 flex-col items-center justify-center gap-4 text-center" data-testid="visor-apagado">
      <Icono nombre="prohibido" tamano={54} />
      <div class="text-n40 leading-tight font-black text-balance">El visor del cliente está apagado.</div>
    </section>
  {:else if est.factura !== null}
    <section class="flex flex-1 items-center justify-center gap-14" data-testid="visor-factura">
      <QrCodigo texto={est.factura.urlQr} etiqueta="Código QR de la factura" class="size-82.5 shrink-0" />
      <div class="max-w-130">
        <div class="text-n40 leading-tight font-black">Escaneá para llevarte tu factura</div>
        <div class="mt-3.5 text-pantalla text-menu-texto">{est.factura.titulo} · {formatearPantalla(est.factura.montoCentavos)}</div>
        <div class="mt-1.5 text-panel text-menu-texto">Abrí la cámara del celular y apuntá al código.</div>
      </div>
    </section>
  {:else if est.pagadoCentavos !== null}
    <section class="flex flex-1 flex-col items-center justify-center gap-4 text-center" data-testid="visor-gracias">
      <Icono nombre="listo" tamano={54} />
      <div class="text-n54 leading-tight font-black text-balance">Pago recibido. ¡Gracias por tu compra!</div>
      <div class="text-precio font-bold" data-testid="visor-pagaste">{textoPagaste(est.pagadoCentavos)}</div>
    </section>
  {:else if !hayTicket}
    <section class="flex flex-1 items-center justify-center text-center" data-testid="visor-vacio">
      <div class="text-n76 leading-none font-black tracking-[-0.03em]">¡Bienvenido!</div>
    </section>
  {:else}
    <section aria-label="Ticket" class="mt-4.5 flex min-h-0 flex-1 flex-col overflow-hidden" bind:clientHeight={altoLista} data-testid="visor-lista">
      {#if ocultas > 0}
        <div class="h-8.5 shrink-0 border-b border-menu-linea text-panel text-menu-texto">… y {ocultas} {ocultas === 1 ? 'producto' : 'productos'} más arriba</div>
      {/if}
      {#each filas as it, i (ocultas + i)}
        <FilaVisor item={it} ultimo={i === filas.length - 1} />
      {/each}
    </section>
    {#if aviso !== null}
      <div role="status" class="mt-3 flex shrink-0 items-center gap-4 rounded-ventana border-2 border-white px-6 py-3" data-testid="visor-aviso-qr">
        <Icono nombre={aviso.icono} tamano={34} />
        <span class="shrink-0 text-cifra font-extrabold">{aviso.texto}</span>
        {#if aviso.destino !== null}
          <span class="min-w-0 text-n40 font-black break-all" data-testid="visor-aviso-destino">{aviso.destino}</span>
        {/if}
        {#if aviso.monto !== null}
          <span class="flex-1"></span>
          <span class="text-precio font-black" data-testid="visor-aviso-monto">{aviso.monto}</span>
        {/if}
      </div>
    {/if}
    {#if est.ticket.descuentoCentavos !== 0 || est.ticket.recargoCentavos !== 0}
      <div class="mt-3 flex shrink-0 justify-end gap-6 text-pantalla text-menu-texto">
        {#if est.ticket.descuentoCentavos !== 0}<span data-testid="visor-descuento">{textoDescuento(est.ticket.descuentoCentavos)}</span>{/if}
        {#if est.ticket.recargoCentavos !== 0}<span data-testid="visor-recargo">{textoRecargo(est.ticket.recargoCentavos)}</span>{/if}
      </div>
    {/if}
    <aside aria-label="Total" class="mt-3 flex shrink-0 items-center rounded-ventana bg-amarillo px-6 py-4 text-azul-oscuro">
      <span class="text-cifra font-extrabold">Total</span>
      <span class="flex-1"></span>
      <span class="text-n76 leading-none font-black tracking-[-0.03em]" data-testid="visor-total">{formatearPantalla(est.ticket.totalCentavos)}</span>
    </aside>
  {/if}
</main>
