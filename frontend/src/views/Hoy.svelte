<script lang="ts">
  // «Hoy» (#/hoy; lienzo 64be, GestInicio): lo primero que ve el Dueño al entrar a Gestión (el Cajero no la ve, RN-21).
  // Arriba, el día: vendido contra el mismo día de la semana pasada, ganancia estimada y cobrado digital (que se
  // factura solo). Abajo, lo que hay que resolver (cada aviso lleva a su pantalla), lo más vendido, qué reponer y
  // los pagos de la semana. Solo lee: usa los informes, los avisos de salud, la reposición y la agenda de pagos que
  // ya existen. Cada bloque carga por su cuenta: si uno falla avisa en ámbar y los demás siguen.
  import { onMount } from 'svelte'
  import { conexion } from '../stores/conexion.svelte'
  import AvisoGestion from '../components/gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../components/gestion/CabeceraGestion.svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import type { AvisoPago } from '../lib/agendaApi'
  import { formatearPantalla } from '../lib/dinero'
  import { hoyLocal } from '../lib/fecha'
  import { hrefGestion } from '../lib/gestion'
  import {
    accionDeAviso,
    cobradoDigitalCentavos,
    fechaLarga,
    masVendidos,
    pagosDeLaSemana,
    paraReponer,
    productosSinCosto,
    textoTurno,
    type FilaPago,
    type FilaReponer,
    type FilaVendida,
  } from '../lib/hoyVista'
  import { periodoSemanaAnterior, textoComparacion, variacionPorcentual } from '../lib/informeVentasVista'
  import { crearClienteInformes, type InformeVentas } from '../lib/informesApi'
  import { crearClientePrecios } from '../lib/preciosDesactualizadosApi'
  import { crearClienteRentabilidad } from '../lib/rentabilidadApi'
  import { crearClienteReposicion } from '../lib/reposicionApi'
  import { crearClienteSalud, type Aviso } from '../lib/saludApi'
  import { partirAviso } from '../lib/saludVista'
  import { clienteAgenda, pagosAvisos } from '../stores/pagosAvisos.svelte'
  import { facturacionPendiente } from '../stores/facturacionPendiente.svelte'
  import { api } from '../stores/sesion.svelte'
  import { turno } from '../stores/turno.svelte'

  const hoy = hoyLocal()
  const informes = crearClienteInformes(api)

  function mensaje(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  // --- Arriba: el día ---
  let hoyInforme = $state<InformeVentas | null>(null)
  let semanaPasada = $state<InformeVentas | null>(null)
  let sinCosto = $state<number | null>(null)
  let gananciaCentavos = $state<number | null>(null)
  let errorDia = $state<string | null>(null)
  let errorGanancia = $state<string | null>(null)
  let errorComparacion = $state(false)

  const comparacion = $derived(
    hoyInforme !== null && semanaPasada !== null
      ? textoComparacion(variacionPorcentual(hoyInforme.ventasCentavos, semanaPasada.ventasCentavos), { desde: hoy, hasta: hoy })
      : null,
  )
  const alertasFacturas = $derived(facturacionPendiente.alertas)

  // --- Abajo ---
  let avisos = $state<Aviso[] | null>(null)
  let avisosPago = $state<AvisoPago[]>([])
  let viejos = $state(0)
  let errorViejos = $state(false)
  let errorAvisos = $state<string | null>(null)
  let reponer = $state<{ total: number; filas: FilaReponer[] } | null>(null)
  let errorReponer = $state<string | null>(null)
  let pagos = $state<FilaPago[] | null>(null)
  let errorPagos = $state<string | null>(null)
  const vendidos = $derived<FilaVendida[]>(hoyInforme === null ? [] : masVendidos(hoyInforme))

  const resolver = $derived([
    ...(avisos ?? []).map(partirAviso).filter((p) => p.grupo === 'resolver').map((p) => ({ codigo: p.aviso.codigo, titulo: p.titulo, grave: p.aviso.nivel === 'grave' })),
    ...avisosPago.filter((a) => a.codigo === 'PAGO_PROVEEDOR_VENCIDO').map((a) => ({ codigo: a.codigo, titulo: partirAviso({ ...a, datos: {} }).titulo, grave: true })),
  ])
  const enCuenta = $derived(
    (avisos ?? []).map(partirAviso).filter((p) => p.grupo === 'tener-en-cuenta').map((p) => ({ codigo: p.aviso.codigo, titulo: p.titulo })),
  )

  // Cada carga lleva su número: la respuesta de una carga vieja (antes de reconectar o de «Actualizar») se descarta.
  let tanda = 0
  let cargando = $state(false)

  function cargar(): void {
    const mia = ++tanda
    cargando = true
    let faltan = 0
    const pedir = <T,>(promesa: Promise<T>, alOk: (r: T) => void, alError: (m: string) => void): void => {
      faltan++
      const fin = (): void => {
        if (--faltan === 0 && mia === tanda) cargando = false
      }
      promesa.then(
        (r) => {
          if (mia === tanda) alOk(r)
          fin()
        },
        (e) => {
          if (mia === tanda) alError(mensaje(e))
          fin()
        },
      )
    }
    errorDia = errorGanancia = errorAvisos = errorReponer = errorPagos = null
    errorComparacion = errorViejos = false
    void turno.cargar()
    const unDia = { desde: hoy, hasta: hoy }
    pedir(informes.ventas(unDia), (r) => (hoyInforme = r), (m) => (errorDia = m))
    pedir(informes.ventas(periodoSemanaAnterior(unDia)), (r) => (semanaPasada = r), () => (errorComparacion = true))
    pedir(
      crearClienteRentabilidad(api).rentabilidad(unDia),
      (r) => {
        gananciaCentavos = r.totales.netaCentavos
        sinCosto = productosSinCosto(r.productos)
      },
      (m) => (errorGanancia = m),
    )
    pedir(crearClienteSalud(api).avisos(), (r) => (avisos = r), (m) => (errorAvisos = m))
    pedir(pagosAvisos.cargar().then(() => [...pagosAvisos.avisos]), (r) => (avisosPago = r), () => {})
    pedir(crearClientePrecios(api).obtener(0, 1), (r) => (viejos = r.total), () => (errorViejos = true))
    pedir(crearClienteReposicion(api).reposicion({ dias: 7 }), (r) => (reponer = paraReponer(r)), (m) => (errorReponer = m))
    pedir(clienteAgenda.pagos({ estado: 'PENDIENTE' }), (r) => (pagos = pagosDeLaSemana(r)), (m) => (errorPagos = m))
  }

  onMount(() => {
    cargar()
    const dejar = facturacionPendiente.observar()
    return () => {
      tanda++
      dejar()
    }
  })

  // Al volver la conexión se lee todo de nuevo (como Cobros recibidos).
  let conexionPrevia = conexion.estado
  $effect(() => {
    const e = conexion.estado
    if (e === 'conectado' && conexionPrevia !== 'conectado') cargar()
    conexionPrevia = e
  })

  const TARJETA = 'flex flex-col gap-[0.1875em] rounded-[0.875em] border border-borde bg-superficie px-[1.125em] py-[0.875em] leading-[normal]'
  const CIFRA = 'text-[2em] leading-[1.1] font-extrabold tracking-[-0.02em] tabular-nums'
  const SECCION = 'flex min-h-0 flex-col rounded-[0.875em] border border-borde bg-superficie px-[1.125em] py-[0.875em] leading-[normal]'
  const ROTULO = 'm-0 text-[0.8125em] font-bold tracking-[0.05em] text-tinta-2 uppercase'
  const BOTON_FILA =
    'inline-flex h-[2.5em] flex-none items-center rounded-[0.625em] border border-borde-fuerte bg-white px-[0.875em] text-[0.875em] font-bold whitespace-nowrap text-tinta no-underline'
  const FILA_CORTA = 'flex min-h-[2.75em] items-center gap-[0.75em] border-b border-superficie-2'
</script>

<CabeceraGestion titulo="Hoy" subtitulo="{fechaLarga(hoy)} · {textoTurno(turno.estado.turno)}">
  {#snippet acciones()}
    <button type="button" class="boton-gestion" disabled={cargando} data-testid="hoy-actualizar" onclick={cargar}>
      {cargando ? 'Actualizando…' : 'Actualizar'}
    </button>
  {/snippet}
</CabeceraGestion>

<div class="grid shrink-0 grid-cols-3 gap-[0.875em]" data-testid="hoy-dia">
  <div class={TARJETA} data-testid="hoy-vendido">
    <span class="text-[0.875em] text-tinta-2">Vendido hoy</span>
    <span class={CIFRA} data-testid="hoy-vendido-cifra">{hoyInforme ? formatearPantalla(hoyInforme.ventasCentavos) : '—'}</span>
    {#if comparacion}
      <span class="text-[0.875em] font-bold tabular-nums {comparacion.startsWith('▼') ? 'text-aviso-texto' : 'text-exito-texto'}" data-testid="hoy-comparacion">{comparacion}</span>
    {:else if errorComparacion}
      <span class="text-[0.875em] font-semibold text-aviso-texto" data-testid="hoy-comparacion-error">No se pudo cargar la comparación.</span>
    {/if}
    {#if hoyInforme}
      <span class="text-[0.875em] text-tinta-2 tabular-nums">
        {hoyInforme.tickets} ventas{hoyInforme.ticketPromedioPesos !== undefined ? ` · ticket promedio ${formatearPantalla(hoyInforme.ticketPromedioPesos * 100)}` : ''}
      </span>
    {:else if errorDia}
      <span class="text-[0.875em] font-semibold text-aviso-texto" role="alert">{errorDia}</span>
    {/if}
  </div>
  <div class={TARJETA} data-testid="hoy-ganancia">
    <span class="text-[0.875em] text-tinta-2">Ganancia de hoy</span>
    <span class={CIFRA} data-testid="hoy-ganancia-cifra">{gananciaCentavos === null ? '—' : `${sinCosto ? '≈ ' : ''}${formatearPantalla(gananciaCentavos)}`}</span>
    {#if sinCosto !== null}
      <span class="text-[0.875em] font-bold text-tinta-2 tabular-nums">
        {sinCosto > 0 ? `Estimada: ${sinCosto} ${sinCosto === 1 ? 'producto sin costo' : 'productos sin costo'}` : 'Con el costo de cada producto'}
      </span>
    {:else if errorGanancia}
      <span class="text-[0.875em] font-semibold text-aviso-texto" role="alert">{errorGanancia}</span>
    {/if}
  </div>
  <div class={TARJETA} data-testid="hoy-digital">
    <span class="text-[0.875em] text-tinta-2">Cobrado digital</span>
    <span class={CIFRA} data-testid="hoy-digital-cifra">{hoyInforme ? formatearPantalla(cobradoDigitalCentavos(hoyInforme)) : '—'}</span>
    {#if facturacionPendiente.estado.datos === null}
      <span class="text-[0.875em] font-bold text-tinta-2" data-testid="hoy-facturado">
        —
      </span>
      {#if facturacionPendiente.estado.error}
        <span class="text-[0.875em] font-semibold text-aviso-texto" role="alert" data-testid="hoy-facturado-error">No se pudo cargar.</span>
      {/if}
    {:else if alertasFacturas > 0}
      <a class="text-[0.875em] font-bold text-aviso-texto" href={hrefGestion('facturacion-pendiente')} data-testid="hoy-facturado">
        ! {alertasFacturas} {alertasFacturas === 1 ? 'factura sin emitir' : 'facturas sin emitir'}
      </a>
    {:else}
      <span class="text-[0.875em] font-bold text-exito-texto" data-testid="hoy-facturado">✓ Todo facturado</span>
    {/if}
    <span class="text-[0.875em] text-tinta-2">Transferencia, QR y tarjeta</span>
  </div>
</div>

<div class="grid min-h-0 flex-1 grid-cols-[minmax(0,1.15fr)_minmax(0,1fr)] gap-[0.875em]">
  <section aria-label="Avisos" class="{SECCION} gap-[0.5em] overflow-y-auto" data-testid="hoy-avisos">
    <h2 class={ROTULO}>Hay que resolver{resolver.length > 0 ? ` · ${resolver.length}` : ''}</h2>
    {#if errorAvisos}
      <AvisoGestion tono="aviso" texto={errorAvisos} testid="hoy-avisos-error" />
    {:else if avisos !== null && resolver.length === 0}
      <p class="m-0 rounded-[0.75em] bg-exito-fondo px-[0.75em] py-[0.5em] text-[0.9375em] font-bold text-exito-texto" data-testid="hoy-nada-que-resolver">✓ No hay nada para resolver.</p>
    {/if}
    {#each resolver as a, i (a.codigo + a.titulo + i)}
      {@const accion = accionDeAviso(a.codigo)}
      <svelte:element
        this={accion ? 'a' : 'div'}
        href={accion?.href}
        data-testid="hoy-aviso"
        class="flex min-h-[3em] items-center gap-[0.75em] rounded-[0.75em] border py-[0.25em] pr-[0.375em] pl-[0.75em] text-tinta no-underline {a.grave
          ? 'border-error-borde bg-error-fondo'
          : 'border-aviso-borde bg-aviso-fondo'}"
      >
        <span aria-hidden="true" class="flex size-[1.625em] flex-none items-center justify-center rounded-full text-[0.875em] font-black text-white {a.grave ? 'bg-error' : 'bg-aviso'}">{a.grave ? '✕' : '!'}</span>
        <b class="min-w-0 flex-1 text-[0.9375em]">{a.titulo}</b>
        {#if accion}<span class={BOTON_FILA}>{accion.rotulo}</span>{/if}
      </svelte:element>
    {/each}

    {#if enCuenta.length > 0 || viejos > 0 || errorViejos}
      <h2 class="{ROTULO} mt-[0.5em]">Para tener en cuenta</h2>
      {#each enCuenta as a, i (a.codigo + i)}
        {@const accion = accionDeAviso(a.codigo)}
        <svelte:element
          this={accion ? 'a' : 'div'}
          href={accion?.href}
          data-testid="hoy-aviso-info"
          class="flex min-h-[3em] items-center gap-[0.75em] rounded-[0.75em] border border-borde bg-fondo py-[0.25em] pr-[0.375em] pl-[0.75em] text-tinta no-underline"
        >
          <span aria-hidden="true" class="flex size-[1.625em] flex-none items-center justify-center rounded-full bg-tinta-3 text-[0.875em] font-black text-white">i</span>
          <b class="min-w-0 flex-1 text-[0.9375em]">{a.titulo}</b>
          {#if accion}<span class={BOTON_FILA}>{accion.rotulo}</span>{/if}
        </svelte:element>
      {/each}
      {#if errorViejos}
        <p class="m-0 text-[0.9375em] font-semibold text-aviso-texto" role="alert" data-testid="hoy-precios-error">Precios sin cambiar: no se pudo cargar.</p>
      {:else if viejos > 0}
        <a
          href={hrefGestion('informes', 'control', 'precios')}
          data-testid="hoy-aviso-precios"
          class="flex min-h-[3em] items-center gap-[0.75em] rounded-[0.75em] border border-borde bg-fondo py-[0.25em] pr-[0.375em] pl-[0.75em] text-tinta no-underline"
        >
          <span aria-hidden="true" class="flex size-[1.625em] flex-none items-center justify-center rounded-full bg-tinta-3 text-[0.875em] font-black text-white">i</span>
          <b class="min-w-0 flex-1 text-[0.9375em]">{viejos} {viejos === 1 ? 'producto con el precio sin cambiar' : 'productos con el precio sin cambiar'} hace mucho</b>
          <span class={BOTON_FILA}>Ver</span>
        </a>
      {/if}
    {/if}

    {#if vendidos.length > 0}
      <h2 class="{ROTULO} mt-[0.5em]">Lo más vendido hoy</h2>
      {#each vendidos as v, i (v.nombre + i)}
        <div class="{FILA_CORTA} min-h-[2.25em]" data-testid="hoy-vendido-fila">
          <span class="min-w-0 flex-1 truncate text-[0.9375em] font-semibold">{v.nombre}</span>
          <span class="text-[0.875em] whitespace-nowrap text-tinta-2 tabular-nums">{v.cantidad}</span>
          <span class="w-[5.75em] text-right text-[0.9375em] font-bold tabular-nums">{formatearPantalla(v.montoCentavos)}</span>
        </div>
      {/each}
    {/if}
  </section>

  <div class="flex min-h-0 flex-col gap-[0.875em]">
    <section aria-label="Para reponer" class="{SECCION} shrink-0" data-testid="hoy-reponer">
      <div class="mb-[0.25em] flex items-center gap-[0.75em]">
        <h2 class="{ROTULO} flex-1">Para reponer{reponer && reponer.total > 0 ? ` · ${reponer.total}` : ''}</h2>
        <a class="{BOTON_FILA} h-[2.75em]" href={hrefGestion('compras', 'reposicion')}>Armar pedidos</a>
      </div>
      {#if errorReponer}
        <AvisoGestion tono="aviso" texto={errorReponer} testid="hoy-reponer-error" />
      {:else if reponer !== null && reponer.filas.length === 0}
        <p class="m-0 py-[0.5em] text-[0.9375em] text-tinta-2" data-testid="hoy-reponer-vacio">No hay nada para reponer.</p>
      {/if}
      {#each reponer?.filas ?? [] as f (f.productoId)}
        <div class="{FILA_CORTA}" data-testid="hoy-reponer-fila">
          <span class="min-w-0 flex-1 truncate text-[0.9375em] font-semibold">{f.nombre}</span>
          <span class="text-[0.875em] font-bold whitespace-nowrap text-aviso-texto">{f.proveedor}</span>
          <span class="w-[5.75em] text-right text-[0.9375em] font-bold whitespace-nowrap tabular-nums {f.bajo ? 'text-aviso-texto' : ''}">{f.texto}</span>
        </div>
      {/each}
    </section>

    <section aria-label="Pagos de esta semana" class="{SECCION} flex-1 overflow-y-auto" data-testid="hoy-pagos">
      <div class="mb-[0.25em] flex items-center gap-[0.75em]">
        <h2 class="{ROTULO} flex-1">Pagos de esta semana</h2>
        <a class="{BOTON_FILA} h-[2.75em]" href={hrefGestion('compras', 'reposicion', 'agenda')}>Ver agenda</a>
      </div>
      {#if errorPagos}
        <AvisoGestion tono="aviso" texto={errorPagos} testid="hoy-pagos-error" />
      {:else if pagos !== null && pagos.length === 0}
        <p class="m-0 py-[0.5em] text-[0.9375em] text-tinta-2" data-testid="hoy-pagos-vacio">No hay pagos para esta semana.</p>
      {/if}
      {#each pagos ?? [] as p (p.id)}
        <div class="{FILA_CORTA}" data-testid="hoy-pago-fila">
          <span class="min-w-0 flex-1 truncate text-[0.9375em] font-semibold">{p.proveedor}</span>
          <span class="text-[0.875em] whitespace-nowrap tabular-nums {p.urgente ? 'font-bold text-aviso-texto' : 'font-medium text-tinta-2'}">{p.cuando}</span>
          <span class="w-[5.75em] text-right text-[0.9375em] font-bold whitespace-nowrap tabular-nums">{formatearPantalla(p.montoCentavos)}</span>
        </div>
      {/each}
    </section>
  </div>
</div>
