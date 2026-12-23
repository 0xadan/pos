<script lang="ts">
  import FiltroCuentaCobros from '../components/FiltroCuentaCobros.svelte'
  // Pantalla completa de cobros recibidos sin venta (#/cobros-recibidos; RF-80,
  // RN-23, RN-15, RNF-03, RNF-04). El lector se ignora con sonido de error.
  // T-DIS-06 carril D: lienzo CobrosRecibidos y bocetos CobrosRecibidos{Filtro,Vacia,SinRed}. Filtro de estado con
  // chips; el detalle es el tipo de cobro y la operación, nunca el nombre de quien paga (RNF-03, RNF-04, CP-51).
  // «Pausar la facturación · PIN» (relevamiento 8.3, ADR 0047): el mismo PUT por cuenta que Configuración.
  import { onMount, tick } from 'svelte'
  import { ruta } from '../stores/ruta.svelte'
  import ModalConfirmarSimple from '../components/ModalConfirmarSimple.svelte'
  import AvisoLector from '../components/AvisoLector.svelte'
  import Candado from '../components/configuracion/Candado.svelte'
  import ModalPIN from '../components/configuracion/ModalPIN.svelte'
  import FilaCobroRecibido from '../components/cobros/FilaCobroRecibido.svelte'
  import AvisoGestion from '../components/gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../components/gestion/CabeceraGestion.svelte'
  import PestanasCobros from '../components/marco/PestanasCobros.svelte'
  import Chips from '../components/gestion/Chips.svelte'
  import EstadoVacio from '../components/gestion/EstadoVacio.svelte'
  import TablaGestion from '../components/gestion/TablaGestion.svelte'
  import { ErrorApi, MENSAJE_GENERICO } from '../lib/api'
  import {
    accionesCobro,
    confirmacionFacturar,
    crearClienteCobrosFacturacion,
    leerTopeConsumidorFinal,
  } from '../lib/cobrosFacturacion'
  import { crearAudioWeb } from '../lib/audio'
  import { esErrorDePin } from '../lib/ventanaPin'
  import {
    cobroComoFactura,
    type CobroRecibido,
    hayCuentaSinConexion,
    ultimaConsultaVisible,
  } from '../lib/cobrosRecibidos'
  import {
    accionFacturacionGlobal,
    cobroPedido,
    contarPorCategoria,
    filtrarCobrosVista,
    opcionesFiltroEstado,
    textoCambioParcial,
    type AccionFacturacionGlobal,
    type FiltroEstadoVista,
  } from '../lib/cobrosRecibidosVista'
  import { crearClienteCuentas, type CuentaCobro } from '../lib/cuentasApi'
  import { formatearPantalla } from '../lib/dinero'
  import { cobrosRecibidos } from '../stores/cobrosRecibidos.svelte'
  import { facturacionPendiente } from '../stores/facturacionPendiente.svelte'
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
    { texto: 'Qué es' },
    { texto: 'Monto', alinear: 'derecha' as const },
    { texto: 'Estado' },
    { texto: 'Qué hacer' },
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
  let facturarPara = $state<CobroRecibido | null>(null)
  let pausa = $state<AccionFacturacionGlobal | null>(null)
  let topeCentavos = $state<number | null>(null)
  onMount(() => {
    void leerTopeConsumidorFinal(api).then((t) => (topeCentavos = t))
  })
  // Un solo aviso de acción vigente (éxito o error): se reemplaza con la acción siguiente y se limpia al cambiar de filtro.
  let aviso = $state<{ tono: 'exito' | 'error'; texto: string } | null>(null)
  // `corriendo`: una acción directa en vuelo. `ocupado` suma las ventanitas de PIN abiertas (modo directo: no se ve nada).
  let corriendo = $state(false)
  const ocupado = $derived(corriendo || ncPara !== null || pausa !== null)
  // Facturar deja la factura «en trámite» hasta que llega el CAE: no hay evento, se vuelve a preguntar un rato.
  let tandaTramite = $state(0)
  const TRAMITE_CADA_MS = 3_000
  const TRAMITE_TOPE_MS = 30_000

  function avisarHecho(texto: string): void {
    aviso = { tono: 'exito', texto }
  }
  function avisarError(texto: string): void {
    audio.error()
    aviso = { tono: 'error', texto }
  }
  function refrescarTodo(): void {
    tandaTramite++
    void cobrosRecibidos.cargar()
    void facturacionPendiente.cargar()
  }

  function rubroDeCuenta(id: number): number | null {
    return cobrosRecibidos.estado.cuentas.find((x) => x.cuentaCobroId === id)?.rubroId ?? null
  }

  async function ejecutar(accion: () => Promise<void>, hecho: string): Promise<void> {
    if (ocupado) return
    corriendo = true
    aviso = null
    try {
      await accion()
      avisarHecho(hecho)
      tandaTramite++
      await Promise.all([cobrosRecibidos.cargar(), facturacionPendiente.cargar()])
    } catch (e) {
      avisarError(e instanceof ErrorApi ? e.message : MENSAJE_GENERICO)
    } finally {
      corriendo = false
    }
  }

  let filtroCuentaTexto = $state('')
  let filtroEstado = $state<FiltroEstadoVista>('todos')
  // `#/cobros-recibidos/<id>` (HU-12): todos los estados y todas las cuentas, y la fila del cobro resaltada.
  // Solo marca y desplaza; no ejecuta ninguna acción. Si no está entre los cargados se pide la lista más larga
  // que admite el backend (no hay pedido por id) y, si tampoco aparece, se avisa.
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
  const hayPedidoCargado = $derived(pedido !== null && cobrosRecibidos.estado.cobros.some((c) => c.id === pedido))
  $effect(() => {
    if (pedido === null || hayPedidoCargado) return
    const e = cobrosRecibidos.estado
    if (!e.cargado || e.cargando || e.ampliado) return
    void cobrosRecibidos.ampliar()
  })
  const pedidoAusente = $derived(
    pedido !== null &&
      !hayPedidoCargado &&
      cobrosRecibidos.estado.cargado &&
      !cobrosRecibidos.estado.cargando &&
      cobrosRecibidos.estado.ampliado,
  )
  // Mientras haya una factura en trámite se vuelve a leer la lista cada 3 s, hasta 30 s por tanda.
  const hayTramite = $derived(cobrosRecibidos.estado.cobros.some((c) => c.comprobante?.estado === 'PendienteCAE'))
  let huboTramite = false
  $effect(() => {
    void tandaTramite
    if (!hayTramite) {
      if (huboTramite) void facturacionPendiente.cargar()
      huboTramite = false
      return
    }
    huboTramite = true
    const desde = Date.now()
    const t = setInterval(() => {
      if (Date.now() - desde >= TRAMITE_TOPE_MS) {
        clearInterval(t)
        return
      }
      if (!cobrosRecibidos.estado.cargando) void cobrosRecibidos.cargar()
    }, TRAMITE_CADA_MS)
    return () => clearInterval(t)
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
  const contadores = $derived(contarPorCategoria(cobrosRecibidos.estado.cobros, { cuentas: cuentasMonitoreadasIds, cuenta: filtroCuentaId }))

  // «Pausar / Reanudar la facturación · PIN» (8.3): un PIN, el mismo PUT por cuenta que Configuración.
  const cuentasApi = crearClienteCuentas(api)
  let cuentasCobro = $state<CuentaCobro[]>([])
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

<CabeceraGestion titulo="Cobros recibidos" ayuda="Plata que entró a las cuentas sin pasar por la caja. Decidí si es una venta para facturarla.">
  {#snippet acciones()}
    <button
      type="button"
      class="boton-gestion"
      disabled={cobrosRecibidos.estado.actualizando || ocupado}
      onclick={() => void cobrosRecibidos.actualizar()}
    >
      {cobrosRecibidos.estado.actualizando ? 'Actualizando…' : 'Actualizar'}
    </button>
    {#if accionGlobal}
      {@const a = accionGlobal}
      <button type="button" class="boton-gestion inline-flex items-center gap-[0.5em]" aria-label="{a.accion === 'pausar' ? 'Pausar la facturación' : 'Reanudar la facturación'} · PIN" data-testid="boton-pausar-facturacion" disabled={ocupado} onclick={() => (pausa = a)}>
        <Candado />{a.accion === 'pausar' ? 'Pausar la facturación' : 'Reanudar la facturación'}
      </button>
    {/if}
  {/snippet}
  {#snippet centro()}<PestanasCobros elegida="cobros-recibidos" />{/snippet}
</CabeceraGestion>

{#if sinConexion}
  <AvisoGestion
    tono="aviso"
    texto="Sin conexión con Mercado Pago · {ultima ? `Última consulta: ${horaBA(ultima)}.` : 'Sin consultas previas.'}"
    resto="Lo que ya llegó se puede revisar igual."
    testid="aviso-cobros-offline"
  />
{/if}

{#if tokenRechazado}
  <AvisoGestion tono="error" texto="Mercado Pago rechazó la conexión de una cuenta. Revisala en Configuración." />
{/if}

{#if aviso}
  <AvisoGestion
    tono={aviso.tono}
    texto={aviso.texto}
    testid={aviso.tono === 'error' ? 'error-accion-cobro' : 'aviso-cobros'}
    onCerrar={() => (aviso = null)}
  />
{/if}

{#if pedidoAusente}
  <AvisoGestion tono="aviso" texto="Ese cobro es anterior a los que se muestran acá." testid="aviso-cobro-anterior" />
{/if}

{#if cobrosRecibidos.estado.error}
  <AvisoGestion tono="error" texto={cobrosRecibidos.estado.error} />
{/if}

<div class="flex shrink-0 items-center gap-[0.5em]">
  <div class="min-w-0 flex-1">
    <Chips
      opciones={opcionesFiltroEstado()}
      cuentas={{ ARevisar: contadores.ARevisar, AFacturar: contadores.AFacturar }}
      elegido={filtroEstado}
      onElegir={(id) => {
          filtroEstado = id
          aviso = null
        }}
      etiqueta="Estado"
      testid="filtro-estado-cobros"
    />
  </div>
  <div class="ml-auto max-w-full shrink-0">
    <FiltroCuentaCobros cuentas={cuentasMonitoreadas} valor={filtroCuentaTexto} onElegir={(v) => {
        filtroCuentaTexto = v
        aviso = null
      }} />
  </div>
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
      {#if cobrosRecibidos.estado.cobros.length === 0}
        <EstadoVacio
          icono="tarjeta"
          texto="Todavía no entró ningún cobro."
          ayuda="Cuando entre plata a una cuenta sin pasar por la caja, aparece acá."
          testid="cobros-vacio"
        />
      {:else}
        <EstadoVacio
          icono="lupa"
          texto="Ningún cobro coincide con el filtro."
          ayuda="Probá con otro estado u otra cuenta."
          testid="cobros-vacio"
        />
      {/if}
    {/if}
  {/snippet}
  {#each filas as c (c.id)}
    {@const a = accionesCobro(cobroComoFactura(c), { rubroId: rubroDeCuenta(c.cuentaCobroId) }, topeCentavos)}
    <FilaCobroRecibido
      variante="pantalla"
      cobro={c}
      acciones={a}
      columnas={COLUMNAS}
      {ahora}
      {ocupado}
      resaltado={cobrosRecibidos.estado.resaltados.includes(c.id)}
      elegida={c.id === pedido}
      pedida={cobrosRecibidos.estado.pedidas.includes(c.id)}
      onFacturar={() => (facturarPara = c)}
      onNoEsVenta={(id) => void ejecutar(() => facturacion.noEsVenta(id), 'Marcado como «No es venta».')}
      onVolverARevisar={(id) => void ejecutar(() => facturacion.volverARevisar(id), 'Vuelve a revisar.')}
      onNotaCredito={(id) => (ncPara = id)}
    />
  {/each}
</TablaGestion>

{#if avisoLector}
  {#key avisoLector.marca}
    <AvisoLector texto={avisoLector.texto} marca={avisoLector.marca} onCerrar={() => (avisoLector = null)} />
  {/key}
{/if}

{#if facturarPara !== null}
  {@const c = facturarPara}
  {@const t = confirmacionFacturar(c)}
  <ModalConfirmarSimple
    titulo={t.titulo}
    texto={t.texto}
    detalle={t.detalle}
    verbo={t.verbo}
    testid="modal-facturar-cobro"
    alCerrar={() => (facturarPara = null)}
    alConfirmar={() => {
      // {@const} es derivado: el id se lee antes de cerrar la pregunta.
      const id = c.id
      facturarPara = null
      void ejecutar(async () => {
        await facturacion.facturar(id)
        cobrosRecibidos.seguirFactura(id)
      }, 'Factura pedida.')
    }}
  />
{/if}

{#if ncPara !== null}
  {@const id = ncPara}
  {@const cbte = cobrosRecibidos.estado.cobros.find((x) => x.id === id)?.comprobante ?? null}
  <ModalPIN
    accion={(pin) => facturacion.notaCredito(id, { pin })}
    motivo={{ para: 'Para hacer', que: 'la nota de crédito' }}
    alTerminar={(r) => {
      ncPara = null
      if (r.hecho) {
        avisarHecho('Nota de crédito pedida.')
        refrescarTodo()
      } else if (r.error) avisarError(r.error instanceof ErrorApi ? r.error.message : MENSAJE_GENERICO)
    }}
    confirmar={{
      titulo: '¿Hacer la nota de crédito?',
      texto: cbte
        ? `Se anula la factura${cbte.numero === null ? '' : ` N° ${cbte.numero}`} por ${formatearPantalla(cbte.montoCentavos)}. No se puede deshacer.`
        : 'Se anula la factura por el total. No se puede deshacer.',
      boton: 'Hacer nota de crédito',
      peligro: true,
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
      if (r.hecho) avisarHecho(hecha === 'pausar' ? 'Facturación pausada.' : 'Facturación reanudada.')
      else if (r.error) avisarError(r.error instanceof ErrorApi || r.error instanceof CambioParcial ? r.error.message : MENSAJE_GENERICO)
      if (r.hecho || r.error) {
        void leerCuentas()
        refrescarTodo()
      }
    }}
    confirmar={{
      titulo: p.accion === 'pausar' ? '¿Pausar la facturación?' : '¿Reanudar la facturación?',
      texto:
        p.accion === 'pausar'
          ? `No se factura nada solo en ${n === 1 ? (p.cuentas[0]?.nombre ?? 'la cuenta') : `${n} cuentas`} hasta que la reanudes.`
          : `Vuelve a facturar solo en ${n === 1 ? (p.cuentas[0]?.nombre ?? 'la cuenta') : `${n} cuentas`}.`,
      boton: p.accion === 'pausar' ? 'Pausar la facturación' : 'Reanudar la facturación',
      peligro: p.accion === 'pausar',
    }}
  />
{/if}
