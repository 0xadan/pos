<script lang="ts">
  // Pago a proveedor (Y) (lámina Z-Pago-a-proveedor; RF-50, @PC-1 HU-20). Modo MODAL (el lector se ignora). Sin
  // proveedor elegido, el buscador con la lista (↑/↓ y Enter eligen) o el alta rápida («Proveedor nuevo», solo el
  // nombre); elegido, el campo con el nombre: tocarlo vuelve a la lista sin perder el importe. El número de factura viaja en
  // el concepto del movimiento (sin columna propia). Esc / Alt+V / ✕ cierran.
  // Al Dueño le ofrece los pagos pendientes de la agenda de ese proveedor (propuesta 0067): elegir uno trae el importe y,
  // registrado el egreso por ese mismo importe, lo marca pagado. Cuánto hay en el cajón lo ve solo el Dueño
  // verificado (EfectivoCajon).
  // El backend valida, abre el cajón e imprime el ticket interno.
  import { onMount, tick } from 'svelte'
  import { mensajeError } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteCaja, type MovimientoCaja } from '../lib/cajaApi'
  import { ErrorNoGuardado } from '../lib/cobroCuentaPendiente'
  import { centavosAEntrada, formatearPantalla, parsearCentavos } from '../lib/dinero'
  import { conceptoProveedor, MAX_FACTURA_PROVEEDOR } from '../lib/modalesDinero'
  import { enviarMovimiento, ErrorMovimientoIncierto, movimientoPendiente, textoIncierto, textoInciertoDeOtro, textoYaRegistrado } from '../lib/movimientoPendiente'
  import { entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../lib/montoEntrada'
  import { crearClienteProveedores, type Proveedor } from '../lib/proveedores'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import type { PagoPendiente } from '../lib/agendaApi'
  import { fechaDiaMes } from '../lib/agendaVista'
  import { hoyLocal } from '../lib/fecha'
  import { operador } from '../stores/operador.svelte'
  import { clienteAgenda, pagosAvisos } from '../stores/pagosAvisos.svelte'
  import { api } from '../stores/sesion.svelte'
  import { esDeRafaga } from '../teclado/lectorDom'
  import Aviso from './base/Aviso.svelte'
  import ErrorCarga from './base/ErrorCarga.svelte'
  import EstadoVacio from './base/EstadoVacio.svelte'
  import Boton from './base/Boton.svelte'
  import Campo from './base/Campo.svelte'
  import EfectivoCajon from './cierre/EfectivoCajon.svelte'
  import Ventana from './base/Ventana.svelte'
  import Cargando from './base/Cargando.svelte'

  let {
    onHecho,
    onEnviandoChange,
    onCerrar,
  }: {
    onHecho: (m: MovimientoCaja) => void
    onEnviandoChange?: (enviando: boolean) => void
    onCerrar: () => void
  } = $props()

  const caja = crearClienteCaja(api)
  const proveedoresApi = crearClienteProveedores(api)
  const audio = crearAudioWeb()

  type Paso = 'buscar' | 'alta' | 'datos'
  let paso = $state<Paso>('buscar')
  let campoBuscar: HTMLInputElement | undefined = $state()
  let campoNombre: HTMLInputElement | undefined = $state()
  let campoMonto: HTMLInputElement | undefined = $state()
  let lista: HTMLDivElement | undefined = $state()

  let proveedores = $state<Proveedor[]>([])
  let cargando = $state(true)
  let filtro = $state('')
  let seleccion = $state(0)
  let elegido = $state<Proveedor | null>(null)
  let textoNombre = $state('')
  let monto = $state('')
  let factura = $state('')
  let enviando = $state(false)
  let error = $state<string | null>(null)
  let errorCarga = $state(false)
  let carga: Promise<void> = Promise.resolve()

  // Pagos pendientes del proveedor elegido (solo Dueño; si no cargan, no se ofrecen y el pago sigue igual).
  let pendientes = $state<PagoPendiente[]>([])
  type PagoDeAgenda = Pick<PagoPendiente, 'id' | 'montoCentavos'>
  /** Con su importe: tras un envío sin respuesta se marca en la agenda aunque la lista no haya cargado. */
  let pagoAgenda = $state<PagoDeAgenda | null>(null)
  interface Cargado { proveedor: Proveedor; monto: string; factura: string; pagoAgenda: PagoDeAgenda | null }
  /** Un envío anterior quedó sin respuesta (también si se cerró la ventana): se reintenta con su misma clave. */
  let sinRespuesta = $state<{ proveedor: Proveedor; montoCentavos: number } | null>(null)
  const reintenta = $derived(sinRespuesta !== null && sinRespuesta.proveedor.id === elegido?.id)
  const incierto = $derived.by(() => {
    if (sinRespuesta === null) return null
    const { proveedor, montoCentavos } = sinRespuesta
    return reintenta ? textoIncierto('PAGO_PROVEEDOR', montoCentavos) : textoInciertoDeOtro(proveedor.nombre, montoCentavos)
  })
  /** El egreso ya se registró, pero la agenda no se pudo actualizar o era de un envío anterior: solo queda cerrar, nunca volver a pagar. */
  let registrado = $state<MovimientoCaja | null>(null)

  function leerSinRespuesta(): Cargado | null {
    const p = movimientoPendiente<Cargado>('PAGO_PROVEEDOR')
    sinRespuesta = p === null ? null : { proveedor: p.formulario.proveedor, montoCentavos: p.montoCentavos }
    return p?.formulario ?? null
  }

  /** `guardado`: el pago de un envío sin respuesta; se suelta solo si la lista carga y ya no está pendiente. */
  async function cargarPendientes(proveedorId: number, guardado: PagoDeAgenda | null = null): Promise<void> {
    pendientes = []
    pagoAgenda = guardado
    if (operador.estado.rol !== 'DUENO') return
    try {
      const r = await clienteAgenda.pagos({ estado: 'PENDIENTE', proveedorId, limite: 50 })
      if (elegido?.id !== proveedorId) return
      pendientes = r
      pagoAgenda = r.find((p) => p.id === guardado?.id) ?? null
    } catch {
      // Sin la agenda se paga igual.
    }
  }

  function elegirPago(p: PagoPendiente | null): void {
    if (enviando || registrado !== null) return
    error = null
    pagoAgenda = p === null ? null : { id: p.id, montoCentavos: p.montoCentavos }
    if (p !== null) monto = centavosAEntrada(p.montoCentavos)
  }

  const centavos = $derived(parsearCentavos(sinComaFinal(monto)))
  /** «vence hoy», «vence mañana», «vence el 30/12» o «venció el 01/12». */
  function vence(fecha: string): string {
    const hoy = hoyLocal()
    if (fecha === hoy) return 'vence hoy'
    if (fecha === hoyLocal(new Date(Date.now() + 86_400_000))) return 'vence mañana'
    return `${fecha < hoy ? 'venció' : 'vence'} el ${fechaDiaMes(fecha)}`
  }

  const rotulo = $derived.by(() => {
    if (enviando) return 'Enviando…'
    if (registrado !== null) return 'Cerrar'
    if (paso === 'datos' && reintenta) return 'Reintentar'
    if (paso === 'buscar') return 'Elegir'
    if (paso === 'alta') return 'Crear'
    return 'Registrar el pago'
  })

  const guarda = crearGuardaRafaga<{ monto: string; factura: string; filtro: string; textoNombre: string }>({
    capturar: () => ({ monto, factura, filtro, textoNombre }),
    aplicar: (p) => {
      monto = p.monto
      factura = p.factura
      filtro = p.filtro
      textoNombre = p.textoNombre
    },
    esDeRafaga,
  })

  function normalizar(s: string): string {
    return s
      .normalize('NFD')
      .replace(/[̀-ͯ]/g, '')
      .toLowerCase()
      .trim()
  }

  const filtrados = $derived.by(() => {
    const f = normalizar(filtro)
    return f === '' ? proveedores : proveedores.filter((p) => normalizar(p.nombre).includes(f))
  })

  function textoDelError(e: unknown): string {
    return mensajeError(e, (x) => (x instanceof ErrorNoGuardado ? x.message : undefined))
  }

  function marcarEnviando(v: boolean): void {
    enviando = v
    onEnviandoChange?.(v)
  }

  async function cargar(): Promise<void> {
    cargando = true
    error = null
    errorCarga = false
    try {
      proveedores = await proveedoresApi.listarActivos()
      seleccion = 0
    } catch (e) {
      audio.error()
      error = textoDelError(e)
      errorCarga = true
    } finally {
      cargando = false
    }
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    campoBuscar?.focus()
    carga = cargar()
    const c = leerSinRespuesta()
    if (c !== null) recuperar(c)
    return () => {
      onEnviandoChange?.(false)
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  $effect(() => {
    if (seleccion < 0 || !lista) return
    const el = lista.children[seleccion] as HTMLElement | undefined
    el?.scrollIntoView?.({ block: 'nearest' })
  })

  async function irA(p: Paso): Promise<void> {
    paso = p
    await tick()
    if (p === 'buscar') campoBuscar?.focus()
    else if (p === 'alta') campoNombre?.focus()
    else campoMonto?.focus()
  }

  function elegir(p: Proveedor): void {
    error = null
    const c = leerSinRespuesta()
    if (c?.proveedor.id === p.id) {
      recuperar(c)
      return
    }
    elegido = p
    void cargarPendientes(p.id)
    void irA('datos')
  }

  /** Vuelve a mostrar el pago que quedó sin respuesta, con su pago de la agenda. */
  function recuperar(c: Cargado): void {
    elegido = c.proveedor
    monto = c.monto
    factura = c.factura
    void cargarPendientes(c.proveedor.id, c.pagoAgenda)
    void irA('datos')
  }

  function alFiltrar(ev: Event): void {
    const v = (ev.currentTarget as HTMLInputElement).value
    if (guarda.restaurarSi(ev, (p) => v === p.filtro)) return
    filtro = v
    seleccion = 0
    if (!errorCarga) error = null
  }

  function alEscribirNombre(ev: Event): void {
    const v = (ev.currentTarget as HTMLInputElement).value
    if (guarda.restaurarSi(ev, (p) => v === p.textoNombre)) return
    textoNombre = v
    error = null
  }

  function alEscribirMonto(ev: Event): void {
    const c = ev.currentTarget as HTMLInputElement
    const e = entradaDesdeTexto(c.value)
    if (!guarda.restaurarSi(ev, (p) => e === p.monto)) {
      monto = e
      error = null
    }
    c.value = formatearEntrada(monto).replace('$', '')
  }

  function alEscribirFactura(ev: Event): void {
    const v = (ev.currentTarget as HTMLInputElement).value
    if (guarda.restaurarSi(ev, (p) => v === p.factura)) return
    factura = v
    error = null
  }

  function abrirAlta(): void {
    if (enviando || registrado !== null) return
    error = null
    textoNombre = ''
    void irA('alta')
  }

  function cambiar(): void {
    if (enviando || registrado !== null) return
    error = null
    filtro = ''
    seleccion = Math.max(0, proveedores.findIndex((p) => p.id === elegido?.id))
    void irA('buscar')
  }

  export function moverSeleccion(delta: -1 | 1): void {
    if (paso !== 'buscar' || filtrados.length === 0) return
    seleccion = Math.max(0, Math.min(filtrados.length - 1, seleccion + delta))
  }

  /** Esc / Alt+V en el alta vuelven a la lista; el importe y la factura quedan cargados. */
  export function volver(): boolean {
    if (paso !== 'alta') return false
    if (enviando) return true
    error = null
    void irA('buscar')
    return true
  }

  async function crearProveedor(): Promise<void> {
    if (textoNombre.trim() === '') {
      audio.error()
      error = 'Escribí el nombre del proveedor.'
      campoNombre?.focus()
      return
    }
    marcarEnviando(true)
    error = null
    try {
      const p = await proveedoresApi.crear(textoNombre)
      proveedores = [...proveedores, p]
      elegir(p)
    } catch (e) {
      audio.error()
      error = textoDelError(e)
    } finally {
      marcarEnviando(false)
    }
  }

  async function registrar(): Promise<void> {
    if (elegido === null) {
      audio.error()
      error = 'Elegí un proveedor.'
      return
    }
    if (centavos === null || centavos <= 0) {
      audio.error()
      error = 'Ingresá un importe mayor a $0.'
      campoMonto?.focus()
      return
    }
    marcarEnviando(true)
    error = null
    sinRespuesta = null
    // Se fija antes de mandar: la lista puede terminar de cargar mientras tanto.
    const deAgenda = $state.snapshot(pagoAgenda)
    try {
      const m = await enviarMovimiento<Cargado>(
        caja,
        { tipo: 'PAGO_PROVEEDOR', montoCentavos: centavos, concepto: conceptoProveedor(factura), proveedorId: elegido.id },
        { proveedor: $state.snapshot(elegido), monto, factura, pagoAgenda: deAgenda },
      )
      if (deAgenda !== null && deAgenda.montoCentavos === centavos) {
        try {
          await clienteAgenda.pagado(deAgenda.id)
          void pagosAvisos.cargar()
        } catch {
          audio.error()
          registrado = m
          error = 'El pago se registró, pero no se pudo marcar en la agenda. Marcalo «Pagado» desde Compras › Agenda de pagos.'
          return
        }
      }
      if (m.yaRegistrado) registrado = m
      else onHecho(m)
    } catch (e) {
      audio.error()
      leerSinRespuesta()
      if (e instanceof ErrorMovimientoIncierto) return
      error = textoDelError(e)
    } finally {
      marcarEnviando(false)
    }
  }

  export async function confirmar(): Promise<void> {
    if (enviando) return
    if (registrado !== null) {
      onHecho(registrado)
      return
    }
    if (paso === 'alta') {
      await crearProveedor()
      return
    }
    if (paso === 'buscar') {
      if (cargando) {
        await carga
        if (paso !== 'buscar' || errorCarga) return
      } else if (proveedores.length === 0 && errorCarga) {
        carga = cargar()
        await carga
        return
      }
      const p = filtrados[seleccion]
      if (p === undefined) {
        audio.error()
        error = proveedores.length === 0 ? 'No hay proveedores. Creá uno con «Proveedor nuevo».' : 'No hay proveedores que coincidan.'
        return
      }
      elegir(p)
      return
    }
    await registrar()
  }
</script>

<Ventana
  titulo="Pago a proveedor"
  {onCerrar}
  tamano="max-w-140"
  idTitulo="titulo-pago-proveedor"
  testid="modal-pago-proveedor"
  cerrarDeshabilitado={enviando}
  onkeydown={(ev) => guarda.alTeclear(ev)}
>
  {#if error && !(errorCarga && proveedores.length === 0 && paso === 'buscar')}
    <Aviso tipo="error" texto={error} rol="alert" class="shrink-0" />
  {/if}
  {#if registrado?.yaRegistrado}
    <Aviso tipo="listo" texto={textoYaRegistrado(registrado)} class="shrink-0" testid="proveedor-ya-registrado" />
  {:else if incierto && paso === 'datos'}
    <Aviso tipo="atencion" texto={incierto} rol="alert" class="shrink-0" testid="proveedor-incierto" />
  {/if}
  {#if paso === 'datos'}
    <div class="flex shrink-0 items-end gap-2.5">
      <div class="flex min-w-0 flex-1 flex-col gap-0.75">
        <span class="text-minimo font-semibold text-tinta-suave">Proveedor</span>
        <button
          type="button"
          tabindex="-1"
          aria-label="Cambiar proveedor: {elegido?.nombre ?? ''}"
          class="flex h-8.5 min-w-0 cursor-pointer items-center justify-between gap-2 rounded-control border border-borde-control bg-superficie px-2.5 font-medium enabled:hover:bg-azul-muy-claro disabled:cursor-default disabled:opacity-45"
          disabled={enviando}
          onmousedown={(ev) => ev.preventDefault()}
          onclick={cambiar}
        >
          <span class="truncate" data-testid="proveedor-elegido">{elegido?.nombre ?? ''}</span>
        </button>
      </div>
      <Boton tamano="encabezado" icono="mas" sinFoco disabled={enviando} onclick={abrirAlta}>Proveedor nuevo</Boton>
    </div>
    <div class="flex shrink-0 gap-2.5">
      <Campo rotulo="Importe" unidad="$" inputmode="decimal" class="flex-1" importe value={formatearEntrada(monto).replace('$', '')} oninput={alEscribirMonto} bind:elemento={campoMonto} />
      <Campo rotulo="N.º de factura o remito (opcional)" class="flex-[1.4]" maxlength={MAX_FACTURA_PROVEEDOR} value={factura} oninput={alEscribirFactura} />
    </div>
    {#if pendientes.length > 0}
      <fieldset class="m-0 min-w-0 shrink-0 border-0 p-0" aria-label="Pagos pendientes de la agenda">
        <legend class="mb-1 p-0 text-minimo font-semibold text-tinta-suave">¿Es por uno de estos pagos pendientes? <span class="font-normal">· lo ve solo el Dueño</span></legend>
        <div class="max-h-30 overflow-y-auto rounded-control border border-linea text-control">
          {#each [...pendientes, null] as p (p?.id ?? 0)}
            {@const marcado = (pagoAgenda?.id ?? null) === (p?.id ?? null)}
            <label class="flex min-h-10 cursor-pointer items-center gap-2.5 border-b border-linea-renglon px-2.5 last:border-b-0 {marcado ? 'bg-azul-claro' : 'hover:bg-azul-muy-claro'}" data-testid={p ? 'pago-de-agenda' : 'pago-otro'}>
              <input
                type="radio"
                name="pago-de-agenda"
                checked={marcado}
                disabled={enviando || registrado !== null}
                onchange={() => elegirPago(p)}
                class="m-0 size-4 shrink-0 cursor-pointer appearance-none rounded-full border-[1.5px] border-borde-control bg-superficie checked:border-[5px] checked:border-azul"
              />
              {#if p}
                <span class="min-w-0 flex-1 truncate"><b>{formatearPantalla(p.montoCentavos)} · {vence(p.vence)}</b> <span class="text-detalle text-tinta-suave">{p.concepto}</span></span>
              {:else}
                <b>No, es otro pago</b>
              {/if}
            </label>
          {/each}
        </div>
      </fieldset>
    {/if}
    <EfectivoCajon importeCentavos={centavos} signo={-1} />
    {#if pagoAgenda !== null && centavos !== pagoAgenda.montoCentavos}
      <p class="m-0 text-detalle text-tinta-suave">El importe no es el del pago elegido: en la agenda sigue pendiente.</p>
    {/if}
  {:else if paso === 'buscar'}
    <div class="flex shrink-0 items-end gap-2.5">
      <Campo rotulo="Proveedor" aria-label="Buscar proveedor" class="flex-1" placeholder="Nombre del proveedor" data-foco-inicial value={filtro} oninput={alFiltrar} bind:elemento={campoBuscar} />
      <Boton tamano="encabezado" icono="mas" sinFoco disabled={enviando} onclick={abrirAlta}>Proveedor nuevo</Boton>
    </div>
    <div class="h-55 shrink-0 overflow-y-auto rounded-control border border-linea text-control">
      {#if cargando}
        <Cargando texto="Cargando proveedores…" class="px-3 py-4 text-center" role="status" />
      {:else if errorCarga && proveedores.length === 0}
        <ErrorCarga sinFoco mensaje="No se pudieron leer los proveedores." testid="proveedores-error-carga" class="m-2" onReintentar={() => void confirmar()} />
      {:else if proveedores.length === 0}
        <EstadoVacio class="m-2" titulo="Todavía no hay proveedores." texto="Creá el primero con «Proveedor nuevo»." />
      {:else if filtrados.length === 0}
        <EstadoVacio class="m-2" titulo="No hay proveedores que coincidan." texto="Probá con otro nombre." />
      {:else}
        <div bind:this={lista} role="listbox" aria-label="Proveedores">
          {#each filtrados as p, i (p.id)}
            {@const elegida = i === seleccion}
            <div
              data-testid="proveedor-fila"
              role="option"
              aria-selected={elegida}
              tabindex="-1"
              class="flex h-10 cursor-pointer items-center border-b border-linea-renglon px-3 last:border-b-0 {elegida ? 'bg-azul-claro font-bold shadow-[inset_4px_0_0_var(--color-azul)]' : 'hover:bg-azul-muy-claro'}"
              onmousedown={(ev) => ev.preventDefault()}
              onclick={() => elegir(p)}
              onkeydown={() => {}}
            >
              {p.nombre}
            </div>
          {/each}
        </div>
      {/if}
    </div>
  {:else}
    <Campo rotulo="Nombre del proveedor" maxlength={100} value={textoNombre} oninput={alEscribirNombre} bind:elemento={campoNombre} />
  {/if}

  {#snippet pie()}
    {#if paso === 'alta'}
      <Boton sinFoco data-testid="proveedor-volver" disabled={enviando} onclick={() => void volver()}>Volver a la lista</Boton>
    {:else}
      <Boton sinFoco disabled={enviando} onclick={onCerrar}>Volver</Boton>
    {/if}
    <Boton variante="principal" icono={paso === 'datos' ? 'listo' : undefined} sinFoco data-testid="proveedor-confirmar" disabled={paso === 'buscar' && errorCarga && proveedores.length === 0} ocupado={enviando} onclick={() => void confirmar()}>{rotulo}</Boton>
  {/snippet}
</Ventana>
