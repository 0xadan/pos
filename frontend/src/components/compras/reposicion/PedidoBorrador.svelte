<script lang="ts">
  // Borrador de pedido a un proveedor (RF-90, HU-14; T-PC6-02, dibujos PedidoBorrador y PedidoBorradorCostos).
  // Se edita en pantalla y se guarda solo (400 ms después del último cambio, un guardado a la vez; lib/guardadoBorrador).
  // Cantidades con enteros: lo tecleado pasa a milésimas sin float y lo inválido no se guarda. El backend calcula el
  // texto, el enlace y los costos; acá solo se muestran.
  import { onDestroy, untrack } from 'svelte'
  import { crearAudioWeb } from '../../../lib/audio'
  import { ErrorApi } from '../../../lib/api'
  import { formatearPantalla } from '../../../lib/dinero'
  import { hrefGestion } from '../../../lib/gestion'
  import type { ClienteProductos, Producto } from '../../../lib/productosApi'
  import type { ClienteReposicion, CuerpoPedido, ItemPedido, Pedido } from '../../../lib/reposicionApi'
  import { crearGuardado, type EstadoGuardado } from '../../../lib/guardadoBorrador'
  import {
    accionError,
    cuerpoDesdePedido,
    milesimasDeTexto,
    packDeTexto,
    puedeRestar,
    puedeSumar,
    restarPack,
    sumarPack,
    textoBultos,
    textoCantidad,
    textoCantidadCampo,
    textoPack,
  } from '../../../lib/reposicionVista'
  import { irA } from '../../../stores/ruta.svelte'
  import MenuMas from '../../gestion/MenuMas.svelte'
  import AvisoGestion from '../../gestion/AvisoGestion.svelte'
  import Buscador from '../../gestion/Buscador.svelte'
  import CabeceraGestion from '../../gestion/CabeceraGestion.svelte'
  import Insignia from '../../gestion/Insignia.svelte'
  import TablaGestion from '../../gestion/TablaGestion.svelte'
  import { mensajeError } from '../errores'
  import ModalDescartarPedido from './ModalDescartarPedido.svelte'
  import ModalEnviarPedido from './ModalEnviarPedido.svelte'

  interface Props {
    pedido: Pedido
    reposicionApi: ClienteReposicion
    productosApi: ClienteProductos
    /** El pedido pasó a enviado (envío propio o 409 de otra pestaña): recibe el pedido recargado o enviado. */
    alEnviado: (p: Pedido) => void
    /** 409 `pedido_ya_enviado` / `pedido_no_editable`: la pantalla recarga y muestra el enviado con este aviso. */
    alYaEnviado: (mensaje: string) => void
  }
  let { pedido: inicial, reposicionApi, productosApi, alEnviado, alYaEnviado }: Props = $props()

  const audio = crearAudioWeb()
  let p = $state<Pedido>(untrack(() => structuredClone($state.snapshot(inicial))))
  let estadoGuardado = $state<EstadoGuardado>('guardado')
  let error = $state<string | null>(null)
  let modal = $state<'enviar' | 'descartar' | null>(null)
  let ocupado = $state(false)
  let texto = $state('')
  let campoBusqueda = $state<HTMLInputElement>()
  let errorBusqueda = $state(false)
  let aviso = $state<string | null>(null)
  let resultados = $state<Producto[]>([])
  let resaltado = $state<number | null>(null)
  let textos = $state<Record<string, string>>({})
  let invalidos = $state<Record<string, boolean>>({})
  let timerResalte: ReturnType<typeof setTimeout> | null = null
  let busquedaN = 0

  const costos = $derived(p.incluyeCostos)
  const COLUMNAS = $derived(
    costos ? 'grid-cols-[minmax(0,1fr)_5.625em_13.875em_10.625em_7.5em_2.75em]' : 'grid-cols-[minmax(0,1fr)_5.625em_13.875em_10.625em_2.75em]',
  )

  function manejarError(e: unknown): void {
    if (e instanceof ErrorApi && accionError(e.codigo) === 'recargar_enviado') {
      alYaEnviado(e.message)
      return
    }
    error = mensajeError(e)
  }

  const guardado = crearGuardado<CuerpoPedido, Pedido>((cuerpo) => reposicionApi.guardar(p.id, cuerpo), {
    alEstado: (e) => (estadoGuardado = e),
    alGuardar: (r) => {
      // Solo campos del servidor: lo que se está escribiendo no se toca.
      error = null
      p.textoVistaPrevia = r.textoVistaPrevia
      p.urlWhatsapp = r.urlWhatsapp
      p.totalCostoEstimadoCentavos = r.totalCostoEstimadoCentavos
      p.updatedAt = r.updatedAt
      for (const i of p.items) {
        const s = r.items.find((x) => x.productoId === i.productoId)
        if (s) {
          i.id = s.id
          i.ultimoCostoCentavos = s.ultimoCostoCentavos
        }
      }
    },
    alError: manejarError,
  })

  function cambiar(): void {
    guardado.cambiar(cuerpoDesdePedido($state.snapshot(p)))
  }

  const clave = (i: ItemPedido, campo: 'c' | 'p'): string => `${i.productoId}:${campo}`
  function limpiar(i: ItemPedido): void {
    for (const c of ['c', 'p'] as const) {
      delete textos[clave(i, c)]
      delete invalidos[clave(i, c)]
    }
  }

  function sumar(i: ItemPedido): void {
    limpiar(i)
    i.cantidadMilesimas = sumarPack(i.cantidadMilesimas, i.unidadesPorPack, i.tipo)
    cambiar()
  }
  function restar(i: ItemPedido): void {
    limpiar(i)
    i.cantidadMilesimas = restarPack(i.cantidadMilesimas, i.unidadesPorPack, i.tipo)
    cambiar()
  }
  function quitar(i: ItemPedido): void {
    if (p.items.length <= 1) return
    limpiar(i)
    p.items = p.items.filter((x) => x.productoId !== i.productoId)
    cambiar()
  }
  function alCambiarCosto(): void {
    cambiar()
  }

  function escribirCantidad(i: ItemPedido, v: string): void {
    const k = clave(i, 'c')
    textos[k] = v
    const mil = milesimasDeTexto(v, i.tipo)
    if (mil === null) {
      invalidos[k] = true
      return
    }
    delete invalidos[k]
    if (error === 'Cantidad no válida.') error = null
    i.cantidadMilesimas = mil
    cambiar()
  }
  function escribirPack(i: ItemPedido, v: string): void {
    const k = clave(i, 'p')
    textos[k] = v
    const n = packDeTexto(v)
    if (n === null) {
      invalidos[k] = true
      return
    }
    delete invalidos[k]
    if (error === 'Unidades por pack no válidas.') error = null
    i.unidadesPorPack = n
    cambiar()
  }
  function soltar(i: ItemPedido, campo: 'c' | 'p'): void {
    // Un valor que no sirve vuelve al anterior: se avisa en vez de revertir en silencio.
    if (invalidos[clave(i, campo)]) error = campo === 'c' ? 'Cantidad no válida.' : 'Unidades por pack no válidas.'
    delete textos[clave(i, campo)]
    delete invalidos[clave(i, campo)]
  }

  function resaltar(id: number): void {
    resaltado = id
    if (timerResalte !== null) clearTimeout(timerResalte)
    timerResalte = setTimeout(() => (resaltado = null), 2500)
  }

  function sumarProducto(prod: Producto): void {
    texto = ''
    resultados = []
    errorBusqueda = false
    const ya = p.items.find((x) => x.productoId === prod.id)
    if (ya) {
      aviso = 'Ese producto ya está en el pedido.'
      resaltar(prod.id)
      return
    }
    aviso = null
    p.items.push({
      id: 0,
      productoId: prod.id,
      tipo: prod.tipo === 'PESABLE' ? 'PESABLE' : 'NORMAL',
      descripcion: prod.nombre,
      cantidadMilesimas: 1000,
      unidadesPorPack: 1,
      cantidadSugeridaMilesimas: null,
      ultimoCostoCentavos: null,
    })
    resaltar(prod.id)
    cambiar()
  }

  async function buscar(t: string): Promise<void> {
    const q = t.trim()
    if (q === '') return
    const mia = ++busquedaN
    aviso = null
    try {
      const lista = (await productosApi.listar({ texto: q })).filter((x) => x.activo && x.tipo !== 'PRECIO_LIBRE')
      if (mia !== busquedaN) return
      if (lista.length === 0) {
        errorBusqueda = true
        resultados = []
        audio.error()
      } else if (lista.length === 1) {
        sumarProducto(lista[0]!)
      } else {
        errorBusqueda = false
        resultados = lista.slice(0, 8)
      }
    } catch (e) {
      if (mia === busquedaN) error = mensajeError(e)
    }
  }

  /** La lectura del lector llena el buscador y busca (RN-15). */
  export function recibirLectura(codigo: string): void {
    texto = codigo
    void buscar(codigo)
  }
  export function modalAbierto(): boolean {
    // Mientras se envía o se descarta (`ocupado`) la lectura se ignora (RN-15), aunque el modal todavía no haya abierto.
    return modal !== null || ocupado
  }
  export function borradorAbierto(): boolean {
    return true
  }

  async function pedirEnvio(): Promise<void> {
    if (ocupado) return
    ocupado = true
    try {
      if (await guardado.vaciar()) modal = 'enviar'
    } finally {
      ocupado = false
    }
  }

  async function volver(ev: MouseEvent): Promise<void> {
    ev.preventDefault()
    if (ocupado) return
    ocupado = true
    try {
      if (await guardado.vaciar()) irA(hrefGestion('compras', 'reposicion'))
    } finally {
      ocupado = false
    }
  }

  async function descartar(): Promise<void> {
    if (ocupado) return
    ocupado = true
    // Lo que esté en vuelo termina antes; el descarte no necesita lo pendiente.
    await guardado.vaciar()
    guardado.cancelar()
    try {
      await reposicionApi.descartar(p.id)
      irA(hrefGestion('compras', 'reposicion'))
    } catch (e) {
      modal = null
      manejarError(e)
    } finally {
      ocupado = false
    }
  }

  function alErrorEnvio(e: unknown): void {
    modal = null
    manejarError(e)
  }

  onDestroy(() => {
    if (timerResalte !== null) clearTimeout(timerResalte)
    void guardado.vaciar()
  })
</script>

<CabeceraGestion titulo="Pedido a {p.proveedorNombre}">
  {#snippet acciones()}
    <a class="boton-gestion" href={hrefGestion('compras', 'reposicion')} data-testid="pedido-volver" onclick={(ev) => void volver(ev)}>Volver</a>
    <MenuMas
      soloIcono
      texto="Más acciones: descartar el borrador"
      testid="pedido-mas"
      items={[{ id: 'descartar', texto: 'Descartar el borrador', peligro: true, deshabilitado: ocupado, testid: 'pedido-descartar', onElegir: () => (modal = 'descartar') }]}
    />
    <button type="button" class="boton-gestion-primario" disabled={ocupado} data-testid="pedido-enviar" onclick={() => void pedirEnvio()}>Enviar pedido</button>
  {/snippet}
</CabeceraGestion>

{#if error}
  <AvisoGestion tono="error" texto={error} onCerrar={() => (error = null)} testid="pedido-error" />
{/if}
{#if aviso}
  <AvisoGestion tono="info" texto={aviso} onCerrar={() => (aviso = null)} testid="pedido-aviso" />
{/if}

<div class="flex shrink-0 flex-col gap-[0.5em]">
  <div class="flex">
  <Buscador
    bind:valor={texto}
    bind:campo={campoBusqueda}
    indicacion="Escaneá o buscá el producto para sumarlo"
    etiqueta="Buscar producto"
    testid="pedido-buscar"
    invalido={errorBusqueda}
    oninput={() => {
      errorBusqueda = false
      resultados = []
    }}
    onkeydown={(ev) => {
      if (ev.key === 'Enter') {
        ev.preventDefault()
        void buscar(texto)
      }
    }}
  />
  </div>
  {#if errorBusqueda}<p class="m-0 text-[0.875em] font-semibold text-error" role="alert" data-testid="pedido-buscar-error">✕ Ese producto no existe.</p>{/if}
  {#if resultados.length > 0}
    <ul class="m-0 flex list-none flex-col overflow-hidden rounded-[0.75em] border border-borde bg-superficie p-0" data-testid="pedido-resultados">
      {#each resultados as r (r.id)}
        <li class="border-b border-superficie-2 last:border-b-0">
          <button type="button" class="flex min-h-[3.25em] w-full items-center gap-[0.75em] px-[1.125em] text-left hover:bg-suave" onclick={() => sumarProducto(r)}>
            <span class="min-w-0 flex-1 truncate font-semibold">{r.nombre}</span>
            {#if r.marca}<span class="text-[0.875em] text-tinta-2">{r.marca}</span>{/if}
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</div>

<TablaGestion
  columnas={COLUMNAS}
  encabezados={[
    { texto: 'Producto' },
    { texto: 'Sugerido', alinear: 'derecha' },
    { texto: 'Cantidad', alinear: 'centro' },
    { texto: 'Unidades por pack' },
    ...(costos ? [{ texto: 'Último costo', alinear: 'derecha' as const }] : []),
    { texto: '' },
  ]}
  etiqueta="Productos del pedido"
  testid="pedido-items"
>
  {#each p.items as i (i.productoId)}
    {@const kc = clave(i, 'c')}
    {@const kp = clave(i, 'p')}
    <div
      role="row"
      class="grid {COLUMNAS} min-h-[4.5em] items-center gap-[1em] border-b border-superficie-2 px-[1.125em] {resaltado === i.productoId ? 'bg-destacado' : ''}"
      data-testid="pedido-item"
    >
      <span role="cell" class="truncate text-[1.0625em] font-semibold">{i.descripcion}</span>
      <span role="cell" class="text-right text-[1.0625em] tabular-nums">{i.cantidadSugeridaMilesimas === null ? '—' : textoCantidad(i.cantidadSugeridaMilesimas, i.tipo)}</span>
      <span role="cell" class="flex items-center gap-[0.5em]">
        <button
          type="button"
          class="flex h-[2em] w-[2em] shrink-0 items-center justify-center rounded-[0.4167em] border border-borde bg-superficie text-[1.5em] font-bold disabled:opacity-40"
          aria-label="Menos"
          disabled={!puedeRestar(i.cantidadMilesimas, i.unidadesPorPack, i.tipo)}
          onclick={() => restar(i)}>−</button
        >
        <input
          class="campo-gestion h-[2.3636em] w-[5em] text-center text-[1.375em] font-extrabold tabular-nums"
          aria-label="Cantidad"
          aria-invalid={invalidos[kc] ? 'true' : undefined}
          inputmode={i.tipo === 'PESABLE' ? 'decimal' : 'numeric'}
          autocomplete="off"
          data-testid="pedido-cantidad"
          value={textos[kc] ?? textoCantidadCampo(i.cantidadMilesimas, i.tipo)}
          oninput={(ev) => escribirCantidad(i, ev.currentTarget.value)}
          onblur={() => soltar(i, 'c')}
        />
        <button
          type="button"
          class="flex h-[2em] w-[2em] shrink-0 items-center justify-center rounded-[0.4167em] border border-borde bg-superficie text-[1.5em] font-bold disabled:opacity-40"
          aria-label="Más"
          disabled={!puedeSumar(i.cantidadMilesimas, i.unidadesPorPack, i.tipo)}
          onclick={() => sumar(i)}>+</button
        >
      </span>
      <span role="cell" class="flex items-center gap-[0.625em]">
        {#if i.tipo === 'PESABLE'}
          <span class="w-[4.4706em] text-center text-tinta-2" data-testid="pedido-pack">{textoPack(i.unidadesPorPack, i.tipo)}</span>
        {:else}
          <input
            class="campo-gestion w-[4.4706em] text-center tabular-nums"
            aria-label="Unidades por pack"
            aria-invalid={invalidos[kp] ? 'true' : undefined}
            inputmode="numeric"
            autocomplete="off"
            data-testid="pedido-pack"
            value={textos[kp] ?? String(i.unidadesPorPack)}
            oninput={(ev) => escribirPack(i, ev.currentTarget.value)}
            onblur={() => soltar(i, 'p')}
          />
        {/if}
        {#if textoBultos(i.cantidadMilesimas, i.unidadesPorPack)}
          <span class="text-[0.875em] whitespace-nowrap text-tinta-2 tabular-nums" data-testid="pedido-bultos">{textoBultos(i.cantidadMilesimas, i.unidadesPorPack)}</span>
        {/if}
      </span>
      {#if costos}
        <span role="cell" class="text-right text-[1.0625em] tabular-nums" data-testid="pedido-costo">{i.ultimoCostoCentavos === null ? '—' : formatearPantalla(i.ultimoCostoCentavos)}</span>
      {/if}
      <button
        type="button"
        class="flex size-[2.4444em] items-center justify-center rounded-[0.4444em] bg-error-fondo text-[1.125em] font-bold text-error-texto disabled:opacity-40"
        aria-label="Quitar"
        disabled={p.items.length <= 1}
        onclick={() => quitar(i)}>✕</button
      >
    </div>
  {/each}
</TablaGestion>

<div class="flex h-[4.125em] shrink-0 items-center gap-[1em] rounded-[0.75em] border border-borde bg-superficie px-[1.125em]">
  <label class="flex items-center gap-[0.75em]">
    <input type="checkbox" class="size-[1.5em] accent-tinta" bind:checked={p.incluyeCostos} onchange={alCambiarCosto} data-testid="pedido-incluir-costo" />Incluir último costo
  </label>
  <span class="flex-1"></span>
  {#if estadoGuardado === 'guardado'}
    <Insignia tono="exito" texto="✓ Guardado" testid="pedido-guardado" />
  {:else if estadoGuardado === 'guardando'}
    <Insignia tono="neutra" texto="Guardando…" testid="pedido-guardado" />
  {/if}
  {#if costos}
    <span class="flex items-baseline gap-[0.75em]">
      <span class="text-[1.0625em] text-tinta-2">Total estimado</span>
      <span class="text-[1.875em] font-extrabold tabular-nums" data-testid="pedido-total">{p.totalCostoEstimadoCentavos === null ? '—' : formatearPantalla(p.totalCostoEstimadoCentavos)}</span>
    </span>
  {/if}
</div>

{#if modal === 'enviar'}
  <ModalEnviarPedido pedido={p} {reposicionApi} alEnviado={(r) => { guardado.cancelar(); alEnviado(r) }} alError={alErrorEnvio} alCerrar={() => (modal = null)} />
{:else if modal === 'descartar'}
  <ModalDescartarPedido {ocupado} alConfirmar={() => void descartar()} alCerrar={() => (modal = null)} />
{/if}
