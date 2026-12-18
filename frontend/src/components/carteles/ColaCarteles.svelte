<script lang="ts">
  // Cola de carteles (RF-16, ADR 0068; plan de pantalla T-PC6-18, artboards EtiquetasCarteles*; T-DIS-18: va arriba de
  // las ofertas en «Carteles de oferta», solo con pendientes o con error): la cola de
  // carteles del Dueño con chips Pendientes / Impresos / Descartados y una fila por cartel con «Reintentar» y
  // «Descartar» (una ruta por cartel, sin casillas ni pie). Sin plata: copias, textos y estados vienen del backend.
  // No toma teclas ni lector (RN-15).
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import type { Cartel, ClienteCarteles, EstadoCartel } from '../../lib/cartelesApi'
  import {
    AVISO_PUDO_SALIR,
    MENSAJE_COLA_ERROR,
    MENSAJE_COLA_VACIA,
    accionesFila,
    etiquetaChip,
    textoDetalleFila,
    textoErrorFila,
  } from '../../lib/colaCarteles'
  import Chips from '../gestion/Chips.svelte'

  interface Props {
    cartelesApi: ClienteCarteles
    /** Avisa la cantidad de pendientes después de cada carga. */
    alCambiar?: (pendientes: number) => void
    /** Avisa si la última carga falló (la pestaña muestra la cola con su error aunque no haya pendientes). */
    alError?: (hay: boolean) => void
  }
  let { cartelesApi, alCambiar, alError }: Props = $props()

  let estado = $state<EstadoCartel>('PENDIENTE')
  let carteles = $state<Cartel[]>([])
  let pendientes = $state(0)
  let cargando = $state(true)
  let errorCarga = $state(false)
  let trabajando = $state<number | null>(null)
  /** Error de la última acción por cartel (409 de versión o estado): queda en la fila. */
  let errores = $state<Record<number, { codigo: string; mensaje: string }>>({})
  /** Aviso de arriba de la lista (la impresora no respondió al reintentar). */
  let aviso = $state<string | null>(null)

  const opciones = $derived(
    (['PENDIENTE', 'IMPRESA', 'DESCARTADA'] as const).map((e) => ({ id: e, texto: etiquetaChip(e, pendientes) })),
  )

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  export async function recargar(): Promise<void> {
    try {
      const [lista, pend] = await Promise.all([
        cartelesApi.cola(estado),
        estado === 'PENDIENTE' ? Promise.resolve(null) : cartelesApi.cola('PENDIENTE'),
      ])
      carteles = lista
      pendientes = (pend ?? lista).length
      errorCarga = false
      alError?.(false)
      alCambiar?.(pendientes)
    } catch {
      errorCarga = true
      alError?.(true)
      carteles = []
    } finally {
      cargando = false
    }
  }

  async function elegir(e: EstadoCartel): Promise<void> {
    if (e === estado) return
    estado = e
    aviso = null
    carteles = []
    cargando = true
    await recargar()
  }

  async function reintentar(c: Cartel): Promise<void> {
    if (trabajando !== null) return
    trabajando = c.id
    aviso = null
    delete errores[c.id]
    try {
      const r = await cartelesApi.reintentar(c.id)
      if (r.estado === 'PENDIENTE' && r.mensaje) aviso = r.mensaje
      await recargar()
    } catch (e) {
      await alFallar(c, e)
    } finally {
      trabajando = null
    }
  }

  async function descartar(c: Cartel): Promise<void> {
    if (trabajando !== null) return
    trabajando = c.id
    aviso = null
    delete errores[c.id]
    try {
      await cartelesApi.descartar(c.id)
      await recargar()
    } catch (e) {
      await alFallar(c, e)
    } finally {
      trabajando = null
    }
  }

  async function alFallar(c: Cartel, e: unknown): Promise<void> {
    const codigo = e instanceof ErrorApi ? e.codigo : ''
    errores[c.id] = { codigo, mensaje: textoErrorFila(e) || mensajeError(e) }
    // Otro puesto ya lo resolvió: se muestra el aviso y se recarga la lista.
    if (codigo === 'cartel_no_pendiente') await recargar()
  }

  onMount(() => {
    void recargar()
  })
</script>

<div class="flex min-h-0 flex-1 flex-col gap-[0.875em]" data-testid="cola-carteles">
  <Chips {opciones} elegido={estado} onElegir={(e) => void elegir(e)} etiqueta="Estado de los carteles" testid="carteles-estado" />

  {#if aviso}
    <div class="flex items-center gap-[0.75em] rounded-[0.75em] border border-aviso-borde bg-aviso-fondo px-[0.75em] py-[0.5em] text-[0.9375em] font-bold text-aviso-texto" role="alert" data-testid="carteles-aviso">
      <span class="flex h-[1.75em] w-[1.75em] shrink-0 items-center justify-center rounded-full bg-aviso text-[0.9375em] text-white" aria-hidden="true">!</span>
      <span class="flex-1">{aviso}</span>
      <button type="button" class="flex h-[2.5em] w-[2.5em] items-center justify-center rounded-[0.5em] text-[1.25em]" aria-label="Cerrar aviso" onclick={() => (aviso = null)}>×</button>
    </div>
  {/if}
  {#if errorCarga}
    <div class="flex items-center gap-[0.75em] rounded-[0.75em] border border-error-borde bg-error-fondo px-[0.75em] py-[0.375em] text-[0.9375em] font-bold text-error-texto" role="alert" data-testid="carteles-error">
      <span class="flex h-[1.75em] w-[1.75em] shrink-0 items-center justify-center rounded-full bg-error text-[0.8125em] text-white" aria-hidden="true">✕</span>
      <span class="flex-1">{MENSAJE_COLA_ERROR}</span>
      <button type="button" class="h-[2.75rem] rounded-[0.5em] border border-error-texto bg-white px-[0.875em] text-[0.875em] font-bold text-error-texto" onclick={() => void recargar()}>Reintentar</button>
    </div>
  {/if}

  <ul class="min-h-0 flex-1 overflow-y-auto rounded-[0.75em] border border-borde bg-white" aria-label="Carteles">
    {#each carteles as c (c.id)}
      {@const acc = accionesFila(c, errores[c.id]?.codigo ?? null)}
      <li class="flex min-h-[4.75em] items-center gap-[0.75em] border-b border-superficie-2 px-[1em] py-[0.625em]" data-testid="cartel-fila" data-estado={c.estado}>
        <div class="min-w-0 flex-1">
          <p class="m-0 truncate text-[1.0625em] leading-[1.3]">{c.descripcion}</p>
          <p class="m-0 text-[0.875em] text-tinta-2">{textoDetalleFila(c)}</p>
          {#if c.estado === 'PENDIENTE' && c.puede_haber_salido}
            <p class="m-0 text-[0.875em] font-bold text-aviso-texto" data-testid="cartel-pudo-salir">! {AVISO_PUDO_SALIR}</p>
          {/if}
          {#if errores[c.id]}
            <p class="m-0 text-[0.875em] font-bold text-error" role="alert" data-testid="cartel-error">✕ {errores[c.id].mensaje}</p>
          {/if}
        </div>
        {#if c.estado === 'IMPRESA'}
          <span class="inline-flex items-center gap-[0.375em] rounded-[0.5em] bg-exito-fondo px-[0.75em] py-[0.25em] text-[0.9375em] font-bold text-exito-texto"><span aria-hidden="true">✓</span> Impreso</span>
        {:else if c.estado === 'DESCARTADA'}
          <span class="rounded-[0.5em] bg-superficie-2 px-[0.75em] py-[0.25em] text-[0.9375em] font-bold text-tinta-suave">Descartado</span>
        {:else}
          {#if acc.reintentar}
            <button type="button" class="boton-secundario font-bold" disabled={trabajando !== null} data-testid="cartel-reintentar" onclick={() => void reintentar(c)}>Reintentar</button>
          {/if}
          {#if acc.descartar}
            <button type="button" class="boton-secundario font-bold" disabled={trabajando !== null} data-testid="cartel-descartar" onclick={() => void descartar(c)}>Descartar</button>
          {/if}
        {/if}
      </li>
    {:else}
      {#if !errorCarga}
        <li class="flex h-full min-h-[8em] items-center justify-center gap-[0.5em] text-[1.0625em] text-tinta-2">
          {#if cargando}Cargando…{:else}
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="9"></circle><path d="m8 12.5 3 3 5-6"></path></svg>
            {estado === 'PENDIENTE' ? MENSAJE_COLA_VACIA : estado === 'IMPRESA' ? 'No hay carteles impresos.' : 'No hay carteles descartados.'}
          {/if}
        </li>
      {/if}
    {/each}
  </ul>
</div>
