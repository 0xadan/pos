<script lang="ts">
  // Borrador de pedido a un proveedor (lámina Q-Pedido-borrador; RF-90, HU-14). Se edita en pantalla y se guarda solo
  // (400 ms después del último cambio, un guardado a la vez; lib/guardadoBorrador). La cantidad va en packs cuando entra
  // justo; lo tecleado pasa a milésimas sin float y lo inválido no se guarda. El backend arma el texto y el enlace; a la
  // derecha, «Así le llega», desde donde se copia o se envía. Enviado no se edita.
  import { onDestroy, untrack } from 'svelte'
  import { ErrorApi, mensajeError } from '../../../lib/api'
  import { crearAudioWeb } from '../../../lib/audio'
  import { abrirEnVentanaPOS } from '../../../lib/enlaceExterno'
  import { formatearPantalla, importeLinea } from '../../../lib/dinero'
  import type { ClienteProductos, Producto } from '../../../lib/productosApi'
  import type { ClienteReposicion, CuerpoPedido, ItemPedido, Pedido } from '../../../lib/reposicionApi'
  import { crearGuardado, type EstadoGuardado } from '../../../lib/guardadoBorrador'
  import { accionError, cuerpoDesdePedido, milesimasDeTexto, packDeTexto, puedeRestar, puedeSumar, restarPack, sumarPack, textoCantidad, TOPE_CANTIDAD_MILESIMAS } from '../../../lib/reposicionVista'
  import { hrefGestion } from '../../../lib/gestion'
  import Aviso from '../../base/Aviso.svelte'
  import Boton from '../../base/Boton.svelte'
  import Casilla from '../../base/Casilla.svelte'
  import Estado from '../../base/Estado.svelte'
  import Panel from '../../base/Panel.svelte'
  import { clienteEncargo } from '../../../stores/encargo.svelte'
  import { motivoPC } from '../../../lib/encargo'
  import BuscarProducto from './BuscarProducto.svelte'
  import ModalMandarCompra from './ModalMandarCompra.svelte'
  import ModalDescartarPedido from './ModalDescartarPedido.svelte'
  import { cantidadEnPacks } from './packs'

  interface Props {
    pedido: Pedido
    reposicionApi: ClienteReposicion
    productosApi: ClienteProductos
    /** El pedido pasó a enviado (envío propio o 409 de otra pestaña): recibe el pedido recargado o enviado. */
    alEnviado: (p: Pedido) => void
    /** 409 `pedido_ya_enviado` / `pedido_no_editable`: la pantalla recarga y muestra el enviado con este aviso. */
    alYaEnviado: (mensaje: string) => void
    /** Cambió algo que la lista muestra (productos, o se descartó: `null`). */
    alCambiar?: () => void
    alDescartado?: () => void
  }
  let { pedido: inicial, reposicionApi, productosApi, alEnviado, alYaEnviado, alCambiar, alDescartado }: Props = $props()

  const audio = crearAudioWeb()
  let p = $state<Pedido>(untrack(() => structuredClone($state.snapshot(inicial))))
  let estadoGuardado = $state<EstadoGuardado>('guardado')
  let error = $state<string | null>(null)
  let modal = $state<'descartar' | 'mandar' | null>(null)
  let ocupado = $state(false)
  let copiado = $state(false)
  let buscador = $state<ReturnType<typeof BuscarProducto>>()
  let elegidoId = $state<number | null>(null)
  let aviso = $state<string | null>(null)
  let resaltado = $state<number | null>(null)
  let textos = $state<Record<string, string>>({})
  let invalidos = $state<Record<string, boolean>>({})
  /** Si el campo se está escribiendo en packs: se decide al empezar, no cambia mientras se teclea. */
  const enPacksAlEmpezar: Record<string, boolean> = {}
  let timerResalte: ReturnType<typeof setTimeout> | null = null
  let timerCopiado: ReturnType<typeof setTimeout> | null = null

  // Con la tabla angosta (1024 y 1366) el motivo baja debajo del producto, que si no queda en «A…».
  const COLUMNAS =
    'grid-cols-[minmax(0,1fr)_6rem_6.5rem_3.5rem_5.5rem_5.5rem_1.75rem] @max-[42rem]:grid-cols-[minmax(0,1fr)_6.5rem_3.5rem_5rem_5rem_1.75rem]'
  const ALTA = '@max-[42rem]:row-span-2'
  const elegido = $derived(p.items.some((i) => i.productoId === elegidoId) ? elegidoId : (p.items[0]?.productoId ?? null))
  const packDe = (i: ItemPedido): number => (i.tipo === 'PESABLE' ? 1 : i.unidadesPorPack)
  const estimadoDe = (i: ItemPedido): number | null => (i.ultimoCostoCentavos === null || i.ultimoCostoCentavos === 0 ? null : importeLinea(i.ultimoCostoCentavos, i.cantidadMilesimas))
  /** El total del backend si el pedido lleva costos; si no, la suma de lo que se ve. */
  const total = $derived(p.totalCostoEstimadoCentavos ?? p.items.reduce((s, i) => s + (estimadoDe(i) ?? 0), 0))
  const bultos = $derived.by(() => {
    if (!p.items.every((i) => cantidadEnPacks(i.cantidadMilesimas, packDe(i), i.tipo).enPacks)) return p.items.length === 1 ? '1 producto' : `${p.items.length} productos`
    const n = p.items.reduce((s, i) => s + i.cantidadMilesimas / (packDe(i) * 1000), 0)
    return n === 1 ? '1 bulto' : `${n} bultos`
  })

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
      alCambiar?.()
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
    const enPacks = textos[k] === undefined ? cantidadEnPacks(i.cantidadMilesimas, packDe(i), i.tipo).enPacks : enPacksAlEmpezar[k] === true
    enPacksAlEmpezar[k] = enPacks
    textos[k] = v
    const leido = milesimasDeTexto(v, i.tipo)
    const mil = leido === null ? null : enPacks ? leido * packDe(i) : leido
    if (mil === null || mil > TOPE_CANTIDAD_MILESIMAS) {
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
    const ya = p.items.find((x) => x.productoId === prod.id)
    if (ya) {
      aviso = 'Ese producto ya está en el pedido.'
      elegidoId = prod.id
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
    elegidoId = prod.id
    resaltar(prod.id)
    cambiar()
  }

  /** La lectura del lector llena el buscador y busca (RN-15). */
  export function recibirLectura(codigo: string): void {
    buscador?.recibirLectura(codigo)
  }
  export function modalAbierto(): boolean {
    // Mientras se envía o se descarta (`ocupado`) la lectura se ignora (RN-15), aunque el modal todavía no haya abierto.
    return modal !== null || ocupado
  }
  export function borradorAbierto(): boolean {
    return true
  }

  /** El texto copiado es el de lo último guardado. */
  async function copiar(): Promise<void> {
    if (!(await guardado.vaciar())) return
    try {
      await navigator.clipboard.writeText(p.textoVistaPrevia)
      copiado = true
      if (timerCopiado !== null) clearTimeout(timerCopiado)
      timerCopiado = setTimeout(() => (copiado = false), 2000)
    } catch {
      audio.error()
    }
  }

  /**
   * Lo que falte guardar se guarda antes. La ventana de WhatsApp se abre en el mismo clic, antes de cualquier espera,
   * para que el navegador no la bloquee; si no hay enlace o algo falla, se cierra. La ventana de la caja no abre
   * ventanas en blanco: ahí el enlace se abre cuando ya se conoce.
   */
  async function enviar(): Promise<void> {
    if (ocupado) return
    ocupado = true
    const ventana = p.telefonoValido ? window.open('about:blank', '_blank') : null
    const cerrarVentana = (): void => {
      if (ventana !== null && !ventana.closed) ventana.close()
    }
    try {
      if (!(await guardado.vaciar())) {
        cerrarVentana()
        return
      }
      const r = await reposicionApi.enviar(p.id)
      if (ventana !== null && !ventana.closed) {
        if (r.urlWhatsapp) ventana.location.href = r.urlWhatsapp
        else ventana.close()
      } else if (r.urlWhatsapp) void abrirEnVentanaPOS(r.urlWhatsapp)
      guardado.cancelar()
      alEnviado(r)
    } catch (e) {
      cerrarVentana()
      manejarError(e)
    } finally {
      ocupado = false
    }
  }

  /** «Mandar al celular…»: antes se guarda lo pendiente, para que baje lo que se ve. */
  async function abrirMandar(): Promise<void> {
    if (ocupado) return
    ocupado = true
    try {
      if (await guardado.vaciar()) modal = 'mandar'
    } finally {
      ocupado = false
    }
  }

  async function mandado(): Promise<void> {
    guardado.cancelar()
    modal = null
    try {
      alEnviado(await reposicionApi.pedido(p.id))
    } catch (e) {
      manejarError(e)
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
      modal = null
      alDescartado?.()
    } catch (e) {
      modal = null
      manejarError(e)
    } finally {
      ocupado = false
    }
  }

  onDestroy(() => {
    if (timerResalte !== null) clearTimeout(timerResalte)
    if (timerCopiado !== null) clearTimeout(timerCopiado)
    void guardado.vaciar()
  })
</script>

<div class="flex min-h-0 min-w-0 flex-1 flex-col gap-3 xl:flex-row">
  <section class="flex min-h-64 min-w-0 flex-1 flex-col overflow-hidden rounded-bloque border border-linea bg-superficie" aria-label="Pedido a {p.proveedorNombre}">
    <header class="flex h-11 shrink-0 items-center gap-2.5 border-b border-linea px-3">
      <h2 class="m-0 min-w-0 truncate text-panel font-extrabold">{p.proveedorNombre} · borrador</h2>
      <span class="flex-1"></span>
      {#if estadoGuardado === 'guardado'}
        <!-- La lámina no lo dibuja (la nota dice que se guarda solo): queda solo para el lector de pantalla. -->
        <span class="sr-only" role="status" data-testid="pedido-guardado">Guardado</span>
      {:else if estadoGuardado === 'guardando'}
        <Estado tono="espera" texto="Guardando…" testid="pedido-guardado" />
      {/if}
      <Boton variante="peligro" tamano="encabezado" data-testid="pedido-descartar" disabled={ocupado} onclick={() => (modal = 'descartar')}>Descartar</Boton>
      <Boton tamano="encabezado" data-testid="pedido-mandar-celular" disabled={ocupado} onclick={() => void abrirMandar()}>Mandar al celular…</Boton>
    </header>
    <div class="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto p-3">
      {#if error}<Aviso tipo="error" titulo={error} rol="alert" testid="pedido-error" onCerrar={() => (error = null)} />{/if}
      {#if aviso}<Aviso tipo="info" titulo={aviso} testid="pedido-aviso" onCerrar={() => (aviso = null)} />{/if}
      <BuscarProducto bind:this={buscador} {productosApi} onProducto={sumarProducto} onError={(m) => (error = m)} onBuscar={() => (aviso = null)} />

      <div class="@container shrink-0 overflow-x-auto rounded-control border border-linea" role="table" aria-label="Productos del pedido" data-testid="pedido-items">
        <div>
          <div class="sobre-azul grid {COLUMNAS} h-7 items-center gap-2.5 bg-azul px-3 text-minimo font-bold text-white" role="row">
            <span role="columnheader">Producto</span><span role="columnheader" class="@max-[42rem]:hidden">Motivo</span><span role="columnheader">Cantidad</span><span role="columnheader" class="text-right">Son</span>
            <span role="columnheader" class="text-right">Último costo</span><span role="columnheader" class="text-right">Estimado</span><span role="columnheader"><span class="sr-only">Quitar</span></span>
          </div>
          {#each p.items as i (i.productoId)}
            {@const kc = clave(i, 'c')}
            {@const kp = clave(i, 'p')}
            {@const si = i.productoId === elegido}
            {@const est = estimadoDe(i)}
            {@const mot = motivoPC(i.motivo)}
            <!-- svelte-ignore a11y_click_events_have_key_events, a11y_interactive_supports_focus -->
            <div
              role="row"
              class="grid {COLUMNAS} min-h-10.5 items-center gap-2.5 @max-[42rem]:py-1 border-b border-linea-renglon px-3 last:border-b-0 {si ? 'bg-azul-claro font-bold shadow-[inset_4px_0_0_var(--color-azul)]' : ''} {resaltado === i.productoId ? 'bg-amarillo-claro!' : ''}"
              data-testid="pedido-item"
              onclick={() => (elegidoId = i.productoId)}
              onfocusin={() => (elegidoId = i.productoId)}
            >
              <span role="cell" class="flex min-w-0 flex-col items-start @max-[42rem]:col-start-1 @max-[42rem]:row-start-1 {mot ? '' : ALTA}">
                <span class="max-w-full truncate" title={i.descripcion}>{i.descripcion}</span>
                <!-- No está en la lámina: aparece solo al tocar el renglón. Sin esto no se puede pedir suelto lo que viene en pack. -->
                {#if i.productoId === elegidoId && i.tipo !== 'PESABLE'}
                  <label class="flex shrink-0 items-center gap-1 text-minimo font-medium text-tinta-suave"
                    >Pack de
                    <input
                      class="h-5 w-11 rounded-control border bg-superficie text-center text-detalle text-tinta {invalidos[kp] ? 'border-error' : 'border-borde-control'}"
                      aria-label="Unidades por pack"
                      aria-invalid={invalidos[kp] ? 'true' : undefined}
                      inputmode="numeric"
                      autocomplete="off"
                      data-testid="pedido-pack"
                      value={textos[kp] ?? String(i.unidadesPorPack)}
                      oninput={(ev) => escribirPack(i, ev.currentTarget.value)}
                      onblur={() => soltar(i, 'p')}
                    />
                  </label>
                {/if}
              </span>
              <span role="cell" class={mot ? '@max-[42rem]:col-start-1 @max-[42rem]:row-start-2' : '@max-[42rem]:hidden'} data-testid="pedido-motivo">
                {#if mot}<Estado tono={mot.tono} texto={mot.texto} icono={mot.icono} />{:else}<span class="text-tinta-suave">—</span>{/if}
              </span>
              <span role="cell" class="flex items-center gap-1.5 {ALTA}">
                <Boton tamano="renglon" soloIcono icono="menos" nombre="Menos" disabled={!puedeRestar(i.cantidadMilesimas, i.unidadesPorPack, i.tipo)} onclick={() => restar(i)} />
                <input
                  class="h-7 w-6 rounded-control border bg-transparent text-center font-bold {invalidos[kc] ? 'border-error bg-superficie!' : 'border-transparent hover:border-borde-control focus:border-azul focus:bg-superficie'}"
                  aria-label="Cantidad"
                  aria-invalid={invalidos[kc] ? 'true' : undefined}
                  inputmode={i.tipo === 'PESABLE' ? 'decimal' : 'numeric'}
                  autocomplete="off"
                  data-testid="pedido-cantidad"
                  value={textos[kc] ?? cantidadEnPacks(i.cantidadMilesimas, packDe(i), i.tipo).numero}
                  oninput={(ev) => escribirCantidad(i, ev.currentTarget.value)}
                  onblur={() => soltar(i, 'c')}
                />
                <Boton tamano="renglon" soloIcono icono="mas" nombre="Más" disabled={!puedeSumar(i.cantidadMilesimas, i.unidadesPorPack, i.tipo)} onclick={() => sumar(i)} />
              </span>
              <span role="cell" class="text-right {ALTA}" data-testid="pedido-son">{textoCantidad(i.cantidadMilesimas, i.tipo)}{i.tipo === 'PESABLE' ? '' : ' u.'}</span>
              <span role="cell" class="text-right {ALTA}" data-testid="pedido-costo">{i.ultimoCostoCentavos === null ? '—' : `${formatearPantalla(i.ultimoCostoCentavos)}${i.tipo === 'PESABLE' ? '/kg' : ''}`}</span>
              <span role="cell" class="text-right {ALTA}">{est === null ? '—' : formatearPantalla(est)}</span>
              <span role="cell" class={ALTA}>
                <Boton tamano="renglon" soloIcono icono="cerrar" nombre="Quitar" disabled={p.items.length <= 1} onclick={() => quitar(i)} />
              </span>
            </div>
          {/each}
        </div>
      </div>

      <div class="flex min-h-8 shrink-0 items-center justify-between gap-2.5 rounded-control border border-linea px-2.5">
        <b>{bultos} · total estimado</b>
        <b class="font-extrabold" data-testid="pedido-total">{formatearPantalla(total)}</b>
      </div>
    </div>
  </section>

  <Panel titulo="Así le llega" class="shrink-0 xl:w-62.5 2xl:w-75" claseCuerpo="flex min-h-0 flex-col gap-3 overflow-y-auto p-3">
    <div class="shrink-0 rounded-control border border-linea bg-fondo px-3 py-2.5 whitespace-pre-line" data-testid="enviar-vista-previa">{p.textoVistaPrevia}</div>
    <Casilla bind:checked={p.incluyeCostos} onchange={alCambiarCosto} data-testid="pedido-incluir-costo" class="items-start!">
      Incluir el último costo <span class="text-detalle text-tinta-suave">sin marcar, el pedido no lleva precios</span>
    </Casilla>
    <span class="flex-1"></span>
    {#if !p.telefonoValido}
      <Aviso tipo="atencion" titulo="Este proveedor no tiene WhatsApp." texto="Copiá el texto o cargale el número." testid="enviar-sin-telefono" accion={{ texto: 'Ir a su ficha', href: hrefGestion('compras', 'proveedores', p.proveedorId), testid: 'enviar-ir-ficha' }} />
    {/if}
    <Boton tamano="grande" class="h-9! text-control! font-semibold!" data-testid="enviar-copiar" onclick={() => void copiar()}>{copiado ? 'Copiado' : 'Copiar el texto'}</Boton>
    <Boton variante="principal" tamano="codigo" data-testid="enviar-confirmar" disabled={ocupado} onclick={() => void enviar()}
      >{p.telefonoValido ? 'Mandar por WhatsApp' : 'Marcar como enviado'}</Boton
    >
  </Panel>
</div>

{#if modal === 'mandar'}
  <ModalMandarCompra pedidoId={p.id} resumen={[p.proveedorNombre, p.items.length === 1 ? '1 producto' : `${p.items.length} productos`, formatearPantalla(total)].join(' · ')} encargoApi={clienteEncargo} alMandado={() => void mandado()} alYaEnviado={alYaEnviado} alCerrar={() => (modal = null)} />
{/if}
{#if modal === 'descartar'}
  <ModalDescartarPedido {ocupado} alConfirmar={() => void descartar()} alCerrar={() => (modal = null)} />
{/if}
