<script lang="ts">
  // Pago a proveedor (Y) en un paso, como el lienzo Proveedor (T-DIS-04 carril B; RF-50, @PC-1 HU-20). Modo MODAL
  // (el lector se ignora). Bajo «Proveedor»: sin proveedor elegido, el buscador con la lista (↑/↓ y Enter eligen) o
  // el alta rápida («+ Nuevo», solo el nombre); elegido, el botón azul con «Cambiar», que vuelve a la lista sin
  // perder el importe. Importe grande con teclado en pantalla y «Factura del proveedor (opcional)», que viaja en el
  // concepto del movimiento (sin columna propia). Esc / Alt+V / ✕ cierran.
  // Al Dueño le ofrece los pagos pendientes de la agenda de ese proveedor (propuesta 0067): elegir uno trae el importe y,
  // registrado el egreso por ese mismo importe, lo marca pagado.
  // El backend valida, abre el cajón e imprime el ticket interno.
  import EstadoVacio from './gestion/EstadoVacio.svelte'
  import { onMount, tick } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteCaja, type MovimientoCaja } from '../lib/cajaApi'
  import { centavosAEntrada, formatearPantalla, parsearCentavos } from '../lib/dinero'
  import { conceptoProveedor, MAX_FACTURA_PROVEEDOR, rotuloConImporte } from '../lib/modalesDinero'
  import { entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../lib/montoEntrada'
  import { crearClienteProveedores, type Proveedor } from '../lib/proveedores'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import { aplicarTeclaNumerica, type TeclaNumerica } from '../lib/tecladoNumerico'
  import type { PagoPendiente } from '../lib/agendaApi'
  import { fechaDiaMes } from '../lib/agendaVista'
  import { operador } from '../stores/operador.svelte'
  import { clienteAgenda, pagosAvisos } from '../stores/pagosAvisos.svelte'
  import { api } from '../stores/sesion.svelte'
  import { esDeRafaga } from '../teclado/lectorDom'
  import CampoGrande from './marco/CampoGrande.svelte'
  import MarcoModal from './marco/MarcoModal.svelte'
  import TecladoNumerico from './marco/TecladoNumerico.svelte'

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
  let lista: HTMLUListElement | undefined = $state()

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
  let pagoElegido = $state<number | null>(null)
  /** El egreso ya se registró pero la agenda no se pudo actualizar: solo queda cerrar, nunca volver a pagar. */
  let registrado = $state<MovimientoCaja | null>(null)
  const pagoAgenda = $derived(pendientes.find((p) => p.id === pagoElegido) ?? null)

  async function cargarPendientes(proveedorId: number): Promise<void> {
    pendientes = []
    pagoElegido = null
    if (operador.estado.rol !== 'DUENO') return
    try {
      const r = await clienteAgenda.pagos({ estado: 'PENDIENTE', proveedorId, limite: 50 })
      if (elegido?.id === proveedorId) pendientes = r
    } catch {
      // Sin la agenda se paga igual.
    }
  }

  function elegirPago(p: PagoPendiente): void {
    if (enviando || registrado !== null) return
    error = null
    if (pagoElegido === p.id) {
      pagoElegido = null
      return
    }
    pagoElegido = p.id
    monto = centavosAEntrada(p.montoCentavos)
  }

  const centavos = $derived(parsearCentavos(sinComaFinal(monto)))
  const rotulo = $derived.by(() => {
    if (enviando) return 'Enviando…'
    if (registrado !== null) return 'Cerrar'
    if (paso === 'buscar') return errorCarga && proveedores.length === 0 && !cargando ? 'Reintentar' : 'Elegir'
    if (paso === 'alta') return 'Crear'
    return rotuloConImporte('Pagar', centavos !== null && centavos > 0 ? centavos : null)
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

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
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
      error = mensajeError(e)
      errorCarga = true
    } finally {
      cargando = false
    }
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    campoBuscar?.focus()
    carga = cargar()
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
    elegido = p
    error = null
    void cargarPendientes(p.id)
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
    c.value = formatearEntrada(monto)
  }

  function alEscribirFactura(ev: Event): void {
    const v = (ev.currentTarget as HTMLInputElement).value
    if (guarda.restaurarSi(ev, (p) => v === p.factura)) return
    factura = v
    error = null
  }

  function alTecla(t: TeclaNumerica): void {
    if (enviando || paso !== 'datos') return
    monto = aplicarTeclaNumerica(monto, t)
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
      error = mensajeError(e)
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
    try {
      const m = await caja.registrarMovimiento({
        tipo: 'PAGO_PROVEEDOR',
        montoCentavos: centavos,
        concepto: conceptoProveedor(factura),
        proveedorId: elegido.id,
      })
      if (pagoAgenda !== null && pagoAgenda.montoCentavos === centavos) {
        try {
          await clienteAgenda.pagado(pagoAgenda.id)
          void pagosAvisos.cargar()
        } catch {
          audio.error()
          registrado = m
          error = 'El pago se registró, pero no se pudo marcar en la agenda. Marcalo «Pagado» desde Compras › Agenda de pagos.'
          return
        }
      }
      onHecho(m)
    } catch (e) {
      audio.error()
      error = mensajeError(e)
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
        error = proveedores.length === 0 ? 'No hay proveedores. Creá uno con «+ Nuevo».' : 'No hay proveedores que coincidan.'
        return
      }
      elegir(p)
      return
    }
    await registrar()
  }
</script>

<MarcoModal
  titulo="Pago a proveedor"
  onCerrar={onCerrar}
  tamano="h-[41.5em] max-w-[53.75em]"
  idTitulo="titulo-pago-proveedor"
  testid="modal-pago-proveedor"
  cerrarDeshabilitado={enviando}
  onkeydown={(ev) => guarda.alTeclear(ev)}
>
  <div class="flex min-h-0 flex-1 gap-[1em]">
    <div class="flex min-w-0 flex-1 flex-col gap-[0.75em]">
      {#if paso === 'datos'}
        <span class="etiqueta-campo mb-0">Proveedor</span>
        <div class="flex gap-[0.5em]">
          <button
            type="button"
            tabindex="-1"
            class="flex h-[3.2941em] min-w-0 flex-1 items-center justify-between gap-[0.5em] rounded-[0.7059em] border-2 border-foco bg-seleccion px-[0.9412em] text-[1.0625em] font-bold text-info-texto disabled:opacity-60"
            disabled={enviando}
            onmousedown={(ev) => ev.preventDefault()}
            onclick={cambiar}
          >
            <span class="truncate" data-testid="proveedor-elegido">{elegido?.nombre ?? ''}</span>
            <span class="shrink-0 text-[0.8235em] font-semibold">Cambiar</span>
          </button>
          <button type="button" tabindex="-1" class="boton-secundario" disabled={enviando} onmousedown={(ev) => ev.preventDefault()} onclick={abrirAlta}>+ Nuevo</button>
        </div>
        {#if pendientes.length > 0}
          <div class="flex shrink-0 flex-col gap-[0.375em]" role="group" aria-label="Pagos pendientes de la agenda">
            <span class="etiqueta-campo mb-0">¿Es por uno de estos pagos?</span>
            <div class="flex max-h-[5.875em] flex-col gap-[0.375em] overflow-y-auto">
              {#each pendientes as p (p.id)}
                <button
                  type="button"
                  tabindex="-1"
                  aria-pressed={pagoElegido === p.id}
                  data-testid="pago-de-agenda"
                  class="flex min-h-[2.75em] shrink-0 items-center gap-[0.75em] rounded-[0.7059em] px-[0.9412em] text-left {pagoElegido === p.id ? 'border-2 border-foco bg-seleccion font-bold text-info-texto' : 'border border-borde bg-superficie hover:bg-fondo'}"
                  disabled={enviando || registrado !== null}
                  onmousedown={(ev) => ev.preventDefault()}
                  onclick={() => elegirPago(p)}
                >
                  <span class="min-w-0 flex-1 truncate">{pagoElegido === p.id ? '✓ ' : ''}{p.concepto}</span>
                  <span class="flex-none text-[0.875em] tabular-nums">vence {fechaDiaMes(p.vence)}</span>
                  <b class="flex-none tabular-nums">{formatearPantalla(p.montoCentavos)}</b>
                </button>
              {/each}
            </div>
          </div>
        {/if}
        <CampoGrande id="pago-monto" etiqueta="Importe" valor={formatearEntrada(monto)} onInput={alEscribirMonto} bind:campo={campoMonto} />
        <div class="flex flex-col">
          <label class="etiqueta-campo" for="pago-factura">Factura del proveedor (opcional)</label>
          <input
            id="pago-factura"
            value={factura}
            oninput={alEscribirFactura}
            class="campo-chico px-[0.9em] tabular-nums"
            type="text"
            maxlength={MAX_FACTURA_PROVEEDOR}
            autocomplete="off"
            spellcheck="false"
          />
        </div>
      {:else if paso === 'buscar'}
        <label class="etiqueta-campo mb-0" for="campo-buscar-proveedor">Buscar proveedor</label>
        <div class="flex gap-[0.5em]">
          <input
            id="campo-buscar-proveedor"
            bind:this={campoBuscar}
            value={filtro}
            oninput={alFiltrar}
            class="campo-chico min-w-0 flex-1"
            type="text"
            autocomplete="off"
            spellcheck="false"
            placeholder="Nombre del proveedor"
          />
          <button type="button" tabindex="-1" class="boton-secundario" disabled={enviando} onmousedown={(ev) => ev.preventDefault()} onclick={abrirAlta}>+ Nuevo</button>
        </div>
        <div class="min-h-0 flex-1 overflow-y-auto rounded-[0.75em] border border-borde">
          {#if cargando}
            <p class="px-[1em] py-[1.5em] text-center text-tinta-2">Cargando proveedores…</p>
          {:else if errorCarga && proveedores.length === 0}
            <p class="px-[1em] py-[1.5em] text-center text-tinta-2">No se pudieron cargar los proveedores.</p>
          {:else if proveedores.length === 0}
            <EstadoVacio icono="persona" texto="Todavía no hay proveedores." ayuda="Creá el primero con «+ Nuevo»." />
          {:else if filtrados.length === 0}
            <EstadoVacio icono="lupa" texto="No hay proveedores que coincidan." ayuda="Probá con otro nombre." />
          {:else}
            <ul bind:this={lista} role="listbox" aria-label="Proveedores">
              {#each filtrados as p, i (p.id)}
                {@const resaltada = i === seleccion}
                <li
                  data-testid="proveedor-fila"
                  role="option"
                  aria-selected={resaltada}
                  tabindex="-1"
                  class="flex h-[3.2941em] cursor-pointer items-center border-b border-superficie-2 px-[0.9412em] text-[1.0625em] last:border-b-0 {resaltada
                    ? 'bg-seleccion font-bold text-info-texto'
                    : 'hover:bg-fondo'}"
                  onmousedown={(ev) => ev.preventDefault()}
                  onclick={() => elegir(p)}
                  onkeydown={() => {}}
                >
                  {p.nombre}
                </li>
              {/each}
            </ul>
          {/if}
        </div>
      {:else}
        <label class="etiqueta-campo mb-0" for="campo-nombre-proveedor">Nombre del proveedor</label>
        <input
          id="campo-nombre-proveedor"
          bind:this={campoNombre}
          value={textoNombre}
          oninput={alEscribirNombre}
          class="campo-chico"
          type="text"
          maxlength="100"
          autocomplete="off"
          spellcheck="false"
        />
      {/if}
      {#if paso !== 'buscar'}<div class="flex-1"></div>{/if}
      {#if error}
        <p class="text-[0.9375em] font-semibold text-error" role="alert">{error}</p>
      {/if}
      {#if paso === 'datos'}
        <p class="nota-modal">
          Se abre el cajón al registrarlo.{#if pagoAgenda !== null}{centavos === pagoAgenda.montoCentavos ? ' El pago queda «Pagado» en la agenda.' : ' El importe no es el del pago elegido: en la agenda sigue pendiente.'}{/if}
        </p>
      {/if}
    </div>
    <TecladoNumerico onTecla={alTecla} deshabilitado={enviando || paso !== 'datos'} />
  </div>

  {#snippet pie()}
    {#if paso === 'alta'}
      <button
        type="button"
        tabindex="-1"
        class="boton-secundario"
        data-testid="proveedor-volver"
        disabled={enviando}
        onmousedown={(ev) => ev.preventDefault()}
        onclick={() => void volver()}>Volver a la lista</button
      >
    {/if}
    <button
      type="button"
      tabindex="-1"
      class="boton-primario"
      data-testid="proveedor-confirmar"
      disabled={enviando}
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => void confirmar()}>{rotulo}</button
    >
  {/snippet}
</MarcoModal>
