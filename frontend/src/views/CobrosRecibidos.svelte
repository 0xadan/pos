<script lang="ts">
  // Pantalla completa de cobros recibidos sin venta (#/cobros-recibidos; RF-80,
  // RN-23, RN-15, RNF-03, RNF-04). El lector se ignora con sonido de error.
  // T-DIS-06 carril D: lienzo CobrosRecibidos y bocetos CobrosRecibidos{Filtro,Vacia,SinRed}. Filtro de estado con
  // chips; el detalle es el tipo de cobro y la operación, nunca el nombre de quien paga (RNF-03, RNF-04, CP-51).
  // «Pausar la facturación · PIN» (relevamiento 8.3, ADR 0047): el mismo PUT por cuenta que Configuración.
  import { onMount, tick } from 'svelte'
  import { ruta } from '../stores/ruta.svelte'
  import AvisoLector from '../components/AvisoLector.svelte'
  import ModalPIN from '../components/configuracion/ModalPIN.svelte'
  import AvisoGestion from '../components/gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../components/gestion/CabeceraGestion.svelte'
  import Chips from '../components/gestion/Chips.svelte'
  import EstadoVacio from '../components/gestion/EstadoVacio.svelte'
  import FilaGestion from '../components/gestion/FilaGestion.svelte'
  import Insignia from '../components/gestion/Insignia.svelte'
  import TablaGestion from '../components/gestion/TablaGestion.svelte'
  import { ErrorApi, MENSAJE_GENERICO } from '../lib/api'
  import {
    accionesCobro,
    crearClienteCobrosFacturacion,
    etiquetaFiscalCobro,
    etiquetaMotivoARevisar,
    leerTopeConsumidorFinal,
    type CobroConFactura,
  } from '../lib/cobrosFacturacion'
  import { crearAudioWeb } from '../lib/audio'
  import { esErrorDePin } from '../lib/ventanaPin'
  import {
    etiquetaTipoCobro,
    etiquetaVinculoCobro,
    hayCuentaSinConexion,
    ultimaConsultaVisible,
    type CobroRecibido,
  } from '../lib/cobrosRecibidos'
  import {
    accionFacturacionGlobal,
    cobroPedido,
    contarARevisar,
    fechaCortaBA,
    filtrarCobrosVista,
    insigniaCobro,
    lineaOperacion,
    opcionesFiltroEstado,
    textoCambioParcial,
    type AccionFacturacionGlobal,
    type FiltroEstadoVista,
  } from '../lib/cobrosRecibidosVista'
  import { crearClienteCuentas, type CuentaCobro } from '../lib/cuentasApi'
  import { formatearPantalla } from '../lib/dinero'
  import { cobrosRecibidos } from '../stores/cobrosRecibidos.svelte'
  import { avisos, conexion } from '../stores/conexion.svelte'
  import { api } from '../stores/sesion.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'

  const AVISO_LECTOR = 'En esta pantalla no se puede escanear.'
  // Lienzo: 108 / 160 / 1fr / 100 / 120 / 290 px (en em de 16).
  const COLUMNAS = 'grid-cols-[6.75em_10em_minmax(0,1fr)_6.25em_7.5em_18.125em]'
  const ENCABEZADOS = [
    { texto: 'Fecha' },
    { texto: 'Cuenta' },
    { texto: 'Tipo y operación' },
    { texto: 'Monto', alinear: 'derecha' as const },
    { texto: 'Estado' },
    { texto: 'Facturación' },
  ]

  const audio = crearAudioWeb()

  const formatoHoraBA = new Intl.DateTimeFormat('es-AR', {
    timeZone: 'America/Argentina/Buenos_Aires',
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  })

  function horaBA(iso: string | null): string {
    if (!iso) return ''
    const d = new Date(iso)
    if (Number.isNaN(d.getTime())) return ''
    return formatoHoraBA.format(d)
  }

  const facturacion = crearClienteCobrosFacturacion(api)
  let ncPara = $state<number | null>(null)
  let topeCentavos = $state<number | null>(null)
  onMount(() => {
    void leerTopeConsumidorFinal(api).then((t) => (topeCentavos = t))
  })
  let errorAccion = $state('')
  let ocupado = $state(false)

  function comoFactura(c: CobroRecibido): CobroConFactura {
    return {
      id: c.id,
      estado: c.estado,
      pagoId: c.pagoId,
      comprobante: c.comprobante ?? null,
      motivoARevisar: c.motivoARevisar ?? null,
      montoCentavos: c.montoCentavos,
    }
  }

  function rubroDeCuenta(id: number): number | null {
    return cobrosRecibidos.estado.cuentas.find((x) => x.cuentaCobroId === id)?.rubroId ?? null
  }

  async function ejecutar(accion: () => Promise<void>): Promise<void> {
    if (ocupado) return
    ocupado = true
    errorAccion = ''
    try {
      await accion()
      await cobrosRecibidos.cargar()
    } catch (e) {
      audio.error()
      errorAccion = e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
    } finally {
      ocupado = false
    }
  }

  let filtroCuentaTexto = $state('')
  let filtroEstado = $state<FiltroEstadoVista>('todos')
  // `#/cobros-recibidos/<id>` (HU-12): todos los estados y todas las cuentas, y la fila del cobro resaltada.
  // Solo marca y desplaza; no ejecuta ninguna acción. Si el cobro no está entre los cargados, no marca nada.
  const pedido = $derived(cobroPedido(ruta.partes))
  $effect(() => {
    if (pedido === null) return
    filtroEstado = 'todos'
    filtroCuentaTexto = ''
  })
  $effect(() => {
    if (pedido === null || !cobrosRecibidos.estado.cobros.some((c) => c.id === pedido)) return
    void filas
    void tick().then(() => document.querySelector('[data-elegida="true"]')?.scrollIntoView({ block: 'center' }))
  })
  let ahora = $state(new Date())
  $effect(() => {
    void cobrosRecibidos.estado.cobros
    ahora = new Date()
  })
  let avisoLector = $state<{ texto: string; marca: number } | null>(null)
  let marcaAviso = 0

  const cuentasMonitoreadas = $derived(cobrosRecibidos.estado.cuentas.filter((c) => c.verCobros))
  const cuentasMonitoreadasIds = $derived(cuentasMonitoreadas.map((c) => c.cuentaCobroId))
  const filtroCuentaId = $derived.by(() => {
    if (filtroCuentaTexto === '') return null
    const id = Number(filtroCuentaTexto)
    return cuentasMonitoreadas.some((c) => c.cuentaCobroId === id) ? id : null
  })

  const filas = $derived(
    filtrarCobrosVista(cobrosRecibidos.estado.cobros, { cuentas: cuentasMonitoreadasIds, cuenta: filtroCuentaId, estado: filtroEstado }),
  )
  const aRevisar = $derived(contarARevisar(cobrosRecibidos.estado.cobros, { cuentas: cuentasMonitoreadasIds, cuenta: filtroCuentaId }))

  // «Pausar / Reanudar la facturación · PIN» (8.3): un PIN, el mismo PUT por cuenta que Configuración.
  const cuentasApi = crearClienteCuentas(api)
  let cuentasCobro = $state<CuentaCobro[]>([])
  let pausa = $state<AccionFacturacionGlobal | null>(null)
  const accionGlobal = $derived(
    accionFacturacionGlobal(
      cuentasCobro.map((c) => ({
        id: c.id,
        activo: c.activo,
        verCobros: c.verCobros,
        rubroId: c.rubroId ?? null,
        facturarAutomatico: c.facturarAutomatico ?? false,
        facturarDesde: c.facturarDesde ?? null,
        pausada: c.pausada ?? false,
        nombre: c.nombre,
      })),
    ),
  )

  async function leerCuentas(): Promise<void> {
    try {
      cuentasCobro = await cuentasApi.listar()
    } catch {
      // Sin la lista no se ofrece pausar; el resto de la pantalla sigue.
    }
  }

  /** Falló una cuenta después de cambiar otras: el aviso dice cuántas quedaron y cuáles no (revisión F4). */
  class CambioParcial extends Error {}

  async function cambiarFacturacion(a: AccionFacturacionGlobal, pin: string): Promise<void> {
    const hechas: string[] = []
    for (const [i, c] of a.cuentas.entries()) {
      try {
        await facturacion.configurarFacturacion(c.id, { activo: a.accion === 'reanudar', rubroId: c.rubroId, pin })
      } catch (e) {
        // Error de PIN o ninguna cambiada: lo maneja la ventanita o la pantalla como siempre.
        if (hechas.length === 0 || (e instanceof ErrorApi && esErrorDePin(e.codigo))) throw e
        const faltan = a.cuentas.slice(i).map((x) => x.nombre ?? `Cuenta ${x.id}`)
        throw new CambioParcial(textoCambioParcial(a.accion, hechas, faltan, e instanceof ErrorApi ? e.message : MENSAJE_GENERICO))
      }
      hechas.push(c.nombre ?? `Cuenta ${c.id}`)
    }
  }

  let avisoHecho = $state('')

  const sinConexion = $derived(hayCuentaSinConexion(cuentasMonitoreadas, filtroCuentaId))
  const tokenRechazado = $derived(
    cuentasMonitoreadas.some(
      (c) => (filtroCuentaId === null || c.cuentaCobroId === filtroCuentaId) && c.estadoConsulta === 'TOKEN_RECHAZADO',
    ),
  )
  const ultima = $derived(ultimaConsultaVisible(cuentasMonitoreadas, filtroCuentaId))

  onMount(() => {
    if (teclado.estado.config === null) void teclado.cargar()
    void cobrosRecibidos.cargar()
    void leerCuentas()
    return instalarLector<null>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      contexto: () => null,
      alLeer: () => {
        audio.error()
        avisoLector = { texto: AVISO_LECTOR, marca: ++marcaAviso }
      },
    })
  })

  let conexionPrevia = conexion.estado
  $effect(() => {
    const e = conexion.estado
    if (e === 'conectado' && conexionPrevia !== 'conectado') {
      void cobrosRecibidos.cargar()
    }
    conexionPrevia = e
  })

  let avisoPrevio = avisos.configuracion
  $effect(() => {
    if (avisos.configuracion === avisoPrevio) return
    avisoPrevio = avisos.configuracion
    void cobrosRecibidos.cargar()
    void leerCuentas()
  })
</script>

<CabeceraGestion titulo="Cobros recibidos">
  {#snippet acciones()}
    <button
      type="button"
      class="boton-gestion"
      disabled={cobrosRecibidos.estado.actualizando}
      onclick={() => void cobrosRecibidos.actualizar()}
    >
      {cobrosRecibidos.estado.actualizando ? 'Actualizando…' : 'Actualizar'}
    </button>
    {#if accionGlobal}
      {@const a = accionGlobal}
      <button type="button" class="boton-gestion" data-testid="boton-pausar-facturacion" onclick={() => (pausa = a)}>
        {a.accion === 'pausar' ? 'Pausar la facturación · PIN' : 'Reanudar la facturación · PIN'}
      </button>
    {/if}
  {/snippet}
</CabeceraGestion>
<p class="nota-gestion m-0 shrink-0">Plata que entró a las cuentas sin pasar por la caja. Decidí si es una venta para facturarla.</p>

{#if sinConexion}
  <div
    class="flex min-h-[3.25em] shrink-0 items-center gap-[0.75em] rounded-[0.75em] border border-aviso-borde bg-aviso-fondo pr-[0.5em] pl-[0.75em] leading-[normal] text-aviso-texto"
    role="status"
    data-testid="aviso-cobros-offline"
  >
    <span aria-hidden="true" class="flex size-[1.75em] shrink-0 items-center justify-center rounded-full bg-aviso font-black text-white">!</span>
    <span class="flex-1 text-[0.9375em] tabular-nums">
      <b>Sin conexión con Mercado Pago · {ultima ? `Última consulta: ${horaBA(ultima)}.` : 'Sin consultas previas.'}</b>
      Lo que ya llegó se puede revisar igual.
    </span>
  </div>
{/if}

{#if tokenRechazado}
  <AvisoGestion tono="error" texto="Mercado Pago rechazó la conexión de una cuenta. Revisala en Configuración." />
{/if}

{#if errorAccion}
  <AvisoGestion tono="error" texto={errorAccion} testid="error-accion-cobro" onCerrar={() => (errorAccion = '')} />
{/if}
{#if avisoHecho}
  <AvisoGestion tono="exito" texto={avisoHecho} testid="aviso-cobros" onCerrar={() => (avisoHecho = '')} />
{/if}

{#if cobrosRecibidos.estado.error}
  <AvisoGestion tono="error" texto={cobrosRecibidos.estado.error} />
{/if}

<div class="flex shrink-0 items-center gap-[0.5em]">
  <div class="min-w-0 flex-1">
    <Chips
      opciones={opcionesFiltroEstado(aRevisar)}
      elegido={filtroEstado}
      onElegir={(id) => (filtroEstado = id)}
      etiqueta="Estado"
      testid="filtro-estado-cobros"
    />
  </div>
  <label
    class="buscador-gestion relative inline-flex h-[3.2em] shrink-0 items-center gap-[0.6667em] rounded-[0.6667em] border border-borde-fuerte bg-superficie pl-[1.0667em] text-[0.9375em] leading-[normal] font-semibold"
  >
    <span class="font-normal text-tinta-2">Cuenta:</span>
    <select
      class="sin-aro h-full max-w-[16em] cursor-pointer appearance-none truncate bg-transparent pr-[2.4em] font-semibold outline-none"
      data-testid="filtro-cuenta-cobros"
      aria-label="Cuenta"
      bind:value={filtroCuentaTexto}
    >
      <option value="">Todas las cuentas</option>
      {#each cuentasMonitoreadas as cta (cta.cuentaCobroId)}
        <option value={String(cta.cuentaCobroId)}>{cta.cuentaNombre}</option>
      {/each}
    </select>
    <svg
      class="pointer-events-none absolute top-1/2 right-[0.9333em] size-[1.3333em] -translate-y-1/2 text-tinta-2"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      stroke-width="2.5"
      stroke-linecap="round"
      stroke-linejoin="round"
      aria-hidden="true"><path d="m6 9 6 6 6-6"></path></svg
    >
  </label>
</div>

<TablaGestion
  columnas={COLUMNAS}
  encabezados={ENCABEZADOS}
  etiqueta="Cobros recibidos"
  vacia={filas.length === 0}
  testid="tabla-cobros-recibidos"
>
  {#snippet vacio()}
    {#if cobrosRecibidos.estado.cargando}
      <EstadoVacio texto="Cargando cobros recibidos…" />
    {:else}
      <EstadoVacio
        icono="tarjeta"
        texto="No hay cobros recibidos para mostrar."
        ayuda="Cuando entre plata a una cuenta sin pasar por la caja, aparece acá."
        testid="cobros-vacio"
      />
    {/if}
  {/snippet}
  {#each filas as c (c.id)}
    {@const f = comoFactura(c)}
    {@const a = accionesCobro(f, { rubroId: rubroDeCuenta(c.cuentaCobroId) }, topeCentavos)}
    {@const fiscal = etiquetaFiscalCobro(f)}
    {@const fecha = fechaCortaBA(c.fechaPago, ahora)}
    {@const ins = insigniaCobro(c)}
    {@const vinculo = etiquetaVinculoCobro(c, c.ventaNumeroTicket)}
    <FilaGestion columnas={COLUMNAS} resaltada={cobrosRecibidos.estado.resaltados.includes(c.id) || c.id === pedido} datos={c.id === pedido ? { 'data-elegida': 'true' } : undefined} testid="fila-cobro-recibido">
      <span role="cell" class="celda-gestion">{fecha.dia} <span class="text-tinta-2">{fecha.hora}</span></span>
      <span role="cell" class="celda-gestion">{c.cuentaNombre}</span>
      <span role="cell" class="min-w-0 py-[0.75em] leading-[normal]">
        <span class="celda-gestion block">{etiquetaTipoCobro(c.tipo)}</span>
        <!-- «Op. … · COELSA ···1234» entero: pasa a un segundo renglón en vez de cortarse (relevamiento completo 53). -->
        <span class="block min-w-0 text-[0.875em] break-words text-tinta-2 tabular-nums" data-testid="cobro-operacion">{lineaOperacion(c)}</span>
      </span>
      <span role="cell" class="celda-gestion text-right font-bold">{formatearPantalla(c.montoCentavos)}</span>
      <span role="cell" class="flex min-w-0 flex-col items-start gap-[0.25em] leading-[normal]">
        <Insignia tono={ins.tono} texto={ins.texto} />
        {#if vinculo}<span class="text-[0.875em] font-semibold text-tinta-2" data-testid="cobro-vinculo">{vinculo}</span>{/if}
      </span>
      <span role="cell" class="flex min-w-0 flex-col items-start gap-[0.375em] py-[0.75em]">
        {#if c.estado === 'ARevisar' && c.motivoARevisar}
          <span class="text-[0.875em] leading-[1.3] text-aviso-texto" data-testid="cobro-motivo-revisar">! {etiquetaMotivoARevisar(c.motivoARevisar)}</span>
        {/if}
        {#if fiscal}
          <span class="text-[0.875em] leading-[1.3] text-tinta tabular-nums" data-testid="cobro-factura-estado">{fiscal}</span>
        {/if}
        {#if a.aviso}
          <span class="text-[0.875em] leading-[1.3] text-tinta-2" data-testid={a.aviso.includes('rubro') ? 'cobro-aviso-rubro' : 'cobro-aviso'}>{a.aviso}</span>
        {/if}
        {#if a.facturar || a.noEsVenta || a.volverARevisar || a.notaCredito}
          <span class="flex flex-wrap gap-[0.5em]">
            {#if a.facturar}
              <button type="button" class="boton-fila" data-testid="boton-facturar-cobro" disabled={ocupado} onclick={() => void ejecutar(() => facturacion.facturar(c.id))}>
                Facturar
              </button>
            {/if}
            {#if a.noEsVenta}
              <button type="button" class="boton-fila" data-testid="boton-no-es-venta" disabled={ocupado} onclick={() => void ejecutar(() => facturacion.noEsVenta(c.id))}>
                No es venta
              </button>
            {/if}
            {#if a.volverARevisar}
              <button type="button" class="boton-fila" data-testid="boton-volver-a-revisar" disabled={ocupado} onclick={() => void ejecutar(() => facturacion.volverARevisar(c.id))}>
                Volver a revisar
              </button>
            {/if}
            {#if a.notaCredito}
              <button type="button" class="boton-fila" data-testid="boton-nc-cobro" disabled={ocupado} onclick={() => (ncPara = c.id)}>
                Nota de crédito · PIN
              </button>
            {/if}
          </span>
        {/if}
      </span>
    </FilaGestion>
  {/each}
</TablaGestion>

{#if avisoLector}
  {#key avisoLector.marca}
    <AvisoLector texto={avisoLector.texto} marca={avisoLector.marca} onCerrar={() => (avisoLector = null)} />
  {/key}
{/if}

{#if ncPara !== null}
  {@const id = ncPara}
  {@const cbte = cobrosRecibidos.estado.cobros.find((x) => x.id === id)?.comprobante ?? null}
  <ModalPIN
    accion={(pin) => facturacion.notaCredito(id, { pin })}
    motivo={{ para: 'Para hacer', que: 'la nota de crédito' }}
    alTerminar={(r) => {
      ncPara = null
      if (r.hecho) void cobrosRecibidos.cargar()
      else if (r.error) errorAccion = r.error instanceof ErrorApi ? r.error.message : MENSAJE_GENERICO
    }}
    aviso={cbte
      ? `Nota de crédito por ${formatearPantalla(cbte.montoCentavos)} de la factura${cbte.numero === null ? '' : ` N° ${cbte.numero}`}.`
      : 'Se emite la nota de crédito por el total de la factura.'}
  />
{/if}

{#if pausa !== null}
  {@const p = pausa}
  {@const n = p.cuentas.length}
  <ModalPIN
    accion={(pin) => cambiarFacturacion(p, pin)}
    motivo={{ para: p.accion === 'pausar' ? 'Para pausar' : 'Para reanudar', que: 'la facturación' }}
    aviso={p.accion === 'pausar'
      ? `Se pausa la facturación de ${n === 1 ? 'una cuenta' : `${n} cuentas`}. Mientras tanto no se factura nada solo.`
      : `Se reanuda la facturación de ${n === 1 ? 'una cuenta' : `${n} cuentas`}.`}
    alTerminar={(r) => {
      // {@const} es derivado: se lee antes de cerrar la ventanita.
      const hecha = p.accion
      pausa = null
      if (r.hecho) avisoHecho = hecha === 'pausar' ? 'Facturación pausada.' : 'Facturación reanudada.'
      else if (r.error) {
        audio.error()
        errorAccion = r.error instanceof ErrorApi || r.error instanceof CambioParcial ? r.error.message : MENSAJE_GENERICO
      }
      if (r.hecho || r.error) {
        void leerCuentas()
        void cobrosRecibidos.cargar()
      }
    }}
  />
{/if}
