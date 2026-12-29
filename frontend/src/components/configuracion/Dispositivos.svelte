<script lang="ts">
  // «Dispositivos» (T-AND1-01; RF-23, RN-21; láminas H-Dispositivos*): solo el Dueño. El acceso desde los celulares, qué
  // está vinculado, el código para vincular (pide el PIN siempre) y la baja. El código y el enlace viven solo acá, mientras
  // la ventana está abierta. La lista se relee con `dispositivos_cambio`, al reconectar y, con el código a la vista, cada
  // tanto: así la ventana no queda colgada si el aviso no llega.
  import { onMount, tick, untrack } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import {
    codigoAgrupado,
    conIntentos,
    crearClienteDispositivos,
    segundosQueFaltan,
    textoCuenta,
    type Celular,
    type CodigoVinculacion,
    type ListaDispositivos,
  } from '../../lib/dispositivosApi'
  import { cuandoVisible, diaVisible, esHoyAR, fechaEnAR, horaAR } from '../../lib/fechaAR'
  import { hrefSeccionConfiguracion } from '../../lib/gestion'
  import { avisos, conexion } from '../../stores/conexion.svelte'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Cargando from '../base/Cargando.svelte'
  import ErrorCampo from '../base/ErrorCampo.svelte'
  import ErrorCarga from '../base/ErrorCarga.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import Icono from '../base/Icono.svelte'
  import Panel from '../base/Panel.svelte'
  import PinEnVentana from '../base/PinEnVentana.svelte'
  import Tabla from '../base/Tabla.svelte'
  import type { ColumnaTabla } from '../base/tabla'
  import Ventana from '../base/Ventana.svelte'
  import { crearPinInline } from '../pendientes/pinInline.svelte'
  import type { PedirPin } from './comun'
  import { recuperarFoco } from './foco'
  import SeccionConfig from './SeccionConfig.svelte'

  // avisoLector: hubo una lectura con una ventana abierta (RN-15). alCambiarVentana lo limpia.
  let { pedirPin, avisoLector = '', alCambiarVentana }: { pedirPin: PedirPin; avisoLector?: string; alCambiarVentana: () => void } = $props()

  const cliente = crearClienteDispositivos(api)
  const CADA_CON_CODIGO_MS = 3000
  const CADA_SIN_ACCESO_MS = 10_000

  type Vinculando =
    | { fase: 'codigo' | 'vencido'; codigo: CodigoVinculacion; antes: Set<number> }
    | { fase: 'vinculado'; nombre: string }
    | { fase: 'problema'; mensaje: string }

  let lista = $state.raw<ListaDispositivos | null>(null)
  let error = $state(false)
  let vinculando = $state.raw<Vinculando | null>(null)
  let pidiendo = $state(false)
  let aviso = $state('')
  let ahora = $state(Date.now())
  let botonVincular: HTMLButtonElement | HTMLAnchorElement | undefined = $state()

  // Solo vale la respuesta del último pedido: una lectura vieja no pisa a una nueva.
  let pedidoLista = 0
  async function cargar(): Promise<void> {
    const n = ++pedidoLista
    try {
      const l = await cliente.listar()
      if (n !== pedidoLista) return
      lista = l
      error = false
      revisar(l)
    } catch {
      // Con la lista ya a la vista, un corte no la borra.
      if (n === pedidoLista && lista === null) error = true
    }
  }

  /** Con un código pedido: ¿alguien lo usó o se anuló? */
  function revisar(l: ListaDispositivos): void {
    const v = vinculando
    if (v === null || (v.fase !== 'codigo' && v.fase !== 'vencido')) return
    const nuevo = l.dispositivos.find((d) => !v.antes.has(d.id))
    if (nuevo) vinculando = { fase: 'vinculado', nombre: nuevo.nombre }
    else if (v.fase === 'codigo' && l.codigoAnuladoPorErrores) vinculando = { fase: 'problema', mensaje: 'Ese código se anuló: lo escribieron mal 5 veces.' }
  }

  function textoDeFalla(e: unknown): string {
    if (e instanceof ErrorApi) {
      if (e.codigo === 'sin_conexion') return 'No se pudo conectar con el local. Probá de nuevo.'
      if (e.codigo === 'acceso_sin_configurar' || e.codigo === 'acceso_con_problema') return e.message
    }
    return 'No se pudo armar el código. Probá de nuevo.'
  }

  // RN-21: el código da un acceso permanente, así que el PIN se pide aunque el Dueño esté verificado.
  async function vincular(): Promise<void> {
    if (pidiendo) return
    pidiendo = true
    aviso = ''
    const origen = document.activeElement instanceof HTMLElement ? document.activeElement : null
    let pedido: { codigo: CodigoVinculacion; antes: Set<number> } | null = null
    try {
      const hecho = await pedirPin(
        async (pin) => {
          const antes = new Set((await cliente.listar()).dispositivos.map((d) => d.id))
          try {
            pedido = { codigo: await cliente.pedirCodigo(pin), antes }
          } catch (e) {
            throw conIntentos(e)
          }
        },
        { para: 'Para', que: 'vincular un celular' },
        undefined,
        true,
      )
      const p = pedido as { codigo: CodigoVinculacion; antes: Set<number> } | null
      if (!hecho || p === null) {
        pidiendo = false // apagado, el botón no toma el foco
        await tick()
        if (origen?.isConnected) origen.focus()
        return
      }
      ahora = Date.now()
      vinculando = { fase: 'codigo', ...p }
      void cargar()
    } catch (e) {
      vinculando = { fase: 'problema', mensaje: textoDeFalla(e) }
      void cargar()
    } finally {
      pidiendo = false
    }
  }

  async function cerrarVinculacion(): Promise<void> {
    vinculando = null
    await tick()
    botonVincular?.focus()
  }

  function cancelarCodigo(): void {
    void cliente
      .anularCodigo()
      .catch(() => undefined)
      .then(cargar)
    void cerrarVinculacion()
  }

  const faltan = $derived(vinculando?.fase === 'codigo' ? segundosQueFaltan(vinculando.codigo.venceEn, ahora) : 0)

  $effect(() => {
    if (vinculando?.fase !== 'codigo') return
    const reloj = setInterval(() => (ahora = Date.now()), 500)
    return () => clearInterval(reloj)
  })

  $effect(() => {
    const v = vinculando
    if (v?.fase !== 'codigo' || faltan > 0) return
    vinculando = { ...v, fase: 'vencido' }
    // Por si alguien lo usó justo antes y el aviso no llegó.
    untrack(() => void cargar())
  })

  const esperando = $derived(vinculando?.fase === 'codigo')
  const sinAcceso = $derived(lista !== null && lista.acceso.estado !== 'listo')
  $effect(() => {
    const cada = esperando ? CADA_CON_CODIGO_MS : sinAcceso ? CADA_SIN_ACCESO_MS : 0
    if (cada === 0) return
    const reloj = setInterval(() => void cargar(), cada)
    return () => clearInterval(reloj)
  })

  // Alta, baja o código anulado (WebSocket) y vuelta de la conexión.
  let visto = avisos.dispositivos
  $effect(() => {
    if (avisos.dispositivos === visto) return
    visto = avisos.dispositivos
    untrack(() => void cargar())
  })
  let conectadoAntes = conexion.estado
  $effect(() => {
    const e = conexion.estado
    if (e === conectadoAntes) return
    conectadoAntes = e
    if (e === 'conectado') untrack(() => void cargar())
  })

  $effect(() => {
    if (aviso === '') return
    const reloj = setTimeout(() => (aviso = ''), 6000)
    return () => clearTimeout(reloj)
  })

  onMount(() => {
    void cargar()
    return () => {
      // Irse de la sección con el código a la vista también lo anula.
      if (vinculando?.fase === 'codigo') void cliente.anularCodigo().catch(() => undefined)
    }
  })

  // Baja: el PIN va en la ventana, salvo que el Dueño ya lo haya puesto (ADR 0133).
  let enBaja = $state.raw<Celular | null>(null)
  let pinBaja = $state.raw(crearPinInline())
  let errorBaja = $state('')
  let dialogoBaja: HTMLDivElement | undefined = $state()

  function abrirBaja(c: Celular): void {
    pinBaja = crearPinInline()
    errorBaja = ''
    aviso = ''
    enBaja = c
  }

  function cerrarBaja(): void {
    if (!pinBaja.enviando) enBaja = null
  }

  async function darDeBaja(): Promise<void> {
    const c = enBaja
    if (c === null) return
    errorBaja = ''
    const r = await pinBaja.enviar(async (pin) => {
      try {
        await cliente.baja(c.id, pin)
      } catch (e) {
        throw conIntentos(e)
      }
    })
    if (r === null) return void recuperarFoco(dialogoBaja)
    if (!r.hecho) {
      const yaNoEsta = r.error instanceof ErrorApi && r.error.codigo === 'no_existe'
      errorBaja = yaNoEsta ? (r.error as ErrorApi).message : 'No se pudo dar de baja. Probá de nuevo.'
      if (yaNoEsta) void cargar()
      return void recuperarFoco(dialogoBaja)
    }
    enBaja = null
    aviso = `${c.nombre} se dio de baja.`
    await cargar()
    await tick()
    botonVincular?.focus()
  }

  const ventana = $derived(enBaja ? 'baja' : (vinculando?.fase ?? ''))
  $effect(() => {
    void ventana
    untrack(alCambiarVentana)
  })

  interface Fila {
    id: number
    nombre: string
    vinculadoEn: string | null
    ultimoUso: string | null
    celular: Celular | null
  }
  const filas = $derived<Fila[]>(
    lista === null
      ? []
      : [
          { id: 0, nombre: 'Caja PC', vinculadoEn: lista.caja?.vinculadoEn ?? null, ultimoUso: null, celular: null },
          ...lista.dispositivos.map((d) => ({ id: d.id, nombre: d.nombre, vinculadoEn: d.vinculadoEn, ultimoUso: d.ultimoUso, celular: d })),
        ],
  )
  const COLUMNAS: ColumnaTabla[] = [
    { id: 'nombre', titulo: 'Dispositivo' },
    { id: 'vinculado', titulo: 'Vinculado', ancho: 86 },
    { id: 'uso', titulo: 'Último uso', ancho: 92 },
    { id: 'accion', titulo: 'Acciones', ancho: 112, derecha: true, tituloOculto: true },
  ]

  function dia(iso: string | null): string {
    if (iso === null) return '—'
    const d = new Date(iso)
    return (esHoyAR(d) ? cuandoVisible(d) : diaVisible(d)) || '—'
  }
  function ultimoUso(iso: string | null): string {
    if (iso === null) return '—'
    const d = new Date(iso)
    if (Number.isNaN(d.getTime())) return '—'
    // Argentina no cambia la hora: el día anterior es 24 horas antes.
    return fechaEnAR(d) === fechaEnAR(new Date(Date.now() - 86_400_000)) ? `Ayer ${horaAR(d)}` : cuandoVisible(d)
  }

  const direccion = $derived((lista?.acceso.direccion ?? '').replace(/^https?:\/\//, '').replace(/\/$/, ''))
  const puede = $derived(lista?.acceso.estado === 'listo' && !pidiendo)
  const sinCelulares = $derived(lista?.acceso.estado === 'listo' && lista.dispositivos.length === 0)

  const trazoQR = (qr: string[]): string => qr.map((f, y) => [...f].map((c, x) => (c === '1' ? `M${x} ${y}h1v1h-1z` : '')).join('')).join('')
</script>

{#snippet delLector()}
  {#if avisoLector}<ErrorCampo como="p" detalle icono={14}>{avisoLector}</ErrorCampo>{/if}
{/snippet}

{#snippet botonNuevo()}
  <Boton bind:elemento={botonVincular} variante="principal" tamano="encabezado" icono="mas" disabled={!puede} onclick={() => void vincular()}>Vincular un celular</Boton>
{/snippet}

<SeccionConfig titulo="Dispositivos">
  {#snippet avisos()}
    {#if aviso}<Aviso tipo="listo" titulo={aviso} class="shrink-0" onCerrar={() => (aviso = '')} />{/if}
    {#if error}<ErrorCarga mensaje="No se pudieron cargar los dispositivos." testid="dispositivos-error" onReintentar={() => void cargar()} />{/if}
  {/snippet}

  {#if lista === null}
    {#if !error}<Cargando role="status" class="text-control" />{/if}
  {:else}
    <Panel titulo="Acceso desde celulares" class="shrink-0" claseCuerpo="flex flex-col gap-2.5 p-3">
      {#if lista.acceso.estado === 'listo'}
        <Aviso tipo="listo" titulo="Los celulares pueden entrar.">
          <span class="text-tinta-suave">Dirección: <b class="text-tinta">{direccion}</b></span>
        </Aviso>
      {:else if lista.acceso.estado === 'sin_configurar'}
        <Aviso tipo="atencion" titulo="Falta configurar el acceso desde celulares." texto="Hasta entonces no se puede vincular ninguno." />
        <ol class="m-0 list-decimal pl-5 text-control leading-[1.7]">
          <li>Instalá Tailscale en esta PC y entrá con la cuenta del local.</li>
          <li>Corré el preparador que indica la guía de instalación.</li>
          <li>Volvé acá: el aviso se va solo.</li>
        </ol>
      {:else}
        <Aviso
          tipo="error"
          titulo="El acceso desde celulares no está andando."
          texto="La caja sigue vendiendo igual."
          accion={{ texto: 'Ir a Diagnóstico', href: hrefSeccionConfiguracion('diagnostico') }}
        />
      {/if}
    </Panel>

    <Panel titulo="Qué está vinculado" class="min-h-60 flex-1" claseCuerpo="flex min-h-0 flex-col gap-2.5 overflow-y-auto p-3">
      <Tabla columnas={COLUMNAS} {filas} clave={(f: Fila) => f.id} etiqueta="Dispositivos" elegida={enBaja?.id ?? null} altoFila={44} class="shrink-0">
        {#snippet celda(f: Fila, c: ColumnaTabla)}
          <span class="text-control">
            {#if c.id === 'nombre'}
              {#if f.celular}<b>{f.nombre}</b>{:else}{f.nombre} <span class="text-detalle text-tinta-suave">· esta computadora</span>{/if}
            {:else if c.id === 'vinculado'}
              <span class="num">{dia(f.vinculadoEn)}</span>
            {:else if c.id === 'uso'}
              <span class="num">{f.celular ? ultimoUso(f.ultimoUso ?? f.vinculadoEn) : 'Ahora'}</span>
            {:else if f.celular}
              {@const celular = f.celular}
              <Boton tamano="renglon" variante="peligro" onclick={() => abrirBaja(celular)}>Dar de baja</Boton>
            {:else}
              <span class="text-detalle text-tinta-suave">No se da de baja</span>
            {/if}
          </span>
        {/snippet}
      </Tabla>
      {#if sinCelulares}
        <EstadoVacio titulo="Todavía no hay celulares vinculados" icono="info" class="flex-1 justify-center" accion={botonNuevo} />
      {:else}
        <div class="flex">{@render botonNuevo()}</div>
      {/if}
    </Panel>
  {/if}
</SeccionConfig>

{#if vinculando?.fase === 'codigo'}
  {@const c = vinculando.codigo}
  {@const lado = c.qr.length}
  <Ventana titulo="Vincular un celular" onCerrar={cancelarCodigo} tamano="max-w-135" alinearPie="libre">
    <div class="flex items-center gap-5">
      <svg role="img" aria-label="Código QR para vincular" viewBox="-4 -4 {lado + 8} {lado + 8}" shape-rendering="crispEdges" class="block size-42 shrink-0 rounded-control border border-linea bg-superficie">
        <path d={trazoQR(c.qr)} class="fill-tinta" />
      </svg>
      <div class="flex flex-col gap-2.5">
        <div>
          <div class="text-minimo font-semibold text-tinta-suave">Código</div>
          <div role="group" aria-label="Código {codigoAgrupado(c.codigo)}" class="num text-n54 leading-[1.1] font-black tracking-[.04em] whitespace-nowrap">{codigoAgrupado(c.codigo)}</div>
        </div>
        <span class="num inline-flex items-center gap-1.5 text-panel font-bold whitespace-nowrap {faltan <= 60 ? 'text-atencion' : 'text-tinta-suave'}">
          <Icono nombre={faltan <= 60 ? 'atencion' : 'reloj'} tamano={18} />Vence en {textoCuenta(faltan)}
        </span>
      </div>
    </div>
    <h3 class="m-0 flex h-6 shrink-0 items-center border-b border-linea text-detalle font-bold text-azul">En el celular</h3>
    <ol class="m-0 list-decimal pl-5 text-control leading-[1.7]">
      <li>Apuntá la cámara al QR.</li>
      <li>Si no lo lee, entrá a <b>{direccion}</b> y escribí el código.</li>
      <li>Ponele un nombre y tocá «Vincular».</li>
    </ol>
    {@render delLector()}
    {#snippet pie()}
      <span class="flex items-center gap-2 text-detalle text-tinta-suave">
        <span aria-hidden="true" class="size-3.5 animate-spin rounded-full border-2 border-azul border-r-transparent motion-reduce:animate-none"></span>Esperando al celular…
      </span>
      <span class="flex-1"></span>
      <Boton onclick={cancelarCodigo}>Cancelar el código</Boton>
    {/snippet}
  </Ventana>
{:else if vinculando?.fase === 'vencido' || vinculando?.fase === 'problema'}
  {@const problema = 'mensaje' in vinculando ? vinculando.mensaje : null}
  <Ventana titulo={problema === null ? 'El código venció' : 'Vincular un celular'} onCerrar={() => void cerrarVinculacion()} tamano="max-w-105">
    <Aviso tipo="error" titulo={problema ?? 'Pasaron 10 minutos y ningún celular lo usó.'} />
    {@render delLector()}
    {#snippet pie()}
      <Boton data-foco-inicial onclick={() => void cerrarVinculacion()}>Cerrar</Boton>
      <Boton variante="principal" disabled={!puede} onclick={() => void vincular()}>Pedir otro código</Boton>
    {/snippet}
  </Ventana>
{:else if vinculando?.fase === 'vinculado'}
  <Ventana titulo="Listo, quedó vinculado" onCerrar={() => void cerrarVinculacion()} tamano="max-w-110">
    <Aviso tipo="listo" titulo="«{vinculando.nombre}» ya está en la lista." />
    {@render delLector()}
    {#snippet pie()}
      <Boton icono="mas" disabled={!puede} onclick={() => void vincular()}>Vincular otro celular</Boton>
      <Boton variante="principal" icono="listo" data-foco-inicial onclick={() => void cerrarVinculacion()}>Listo</Boton>
    {/snippet}
  </Ventana>
{/if}

{#if enBaja}
  <Ventana titulo="Dar de baja «{enBaja.nombre}»" onCerrar={cerrarBaja} bind:dialogo={dialogoBaja} cerrarDeshabilitado={pinBaja.enviando}>
    <p class="m-0 text-control">Se corta en el momento y no se reactiva: se vincula de nuevo.</p>
    {#if !pinBaja.oculto}
      <PinEnVentana bind:value={pinBaja.pin} error={pinBaja.error} disabled={pinBaja.enviando || pinBaja.bloqueado} onEnter={() => void darDeBaja()} />
    {/if}
    {#if errorBaja}<ErrorCampo como="p" detalle icono={14}>{errorBaja}</ErrorCampo>{/if}
    {@render delLector()}
    {#snippet pie()}
      <Boton data-foco-inicial={pinBaja.oculto ? '' : undefined} disabled={pinBaja.enviando} onclick={cerrarBaja}>Volver</Boton>
      <Boton variante="peligro-lleno" ocupado={pinBaja.enviando} disabled={pinBaja.bloqueado} onclick={() => void darDeBaja()}>{pinBaja.enviando ? 'Dando de baja…' : 'Dar de baja el celular'}</Boton>
    {/snippet}
  </Ventana>
{/if}
