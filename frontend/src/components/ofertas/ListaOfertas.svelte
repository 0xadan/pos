<script lang="ts">
  // Lista de ofertas del Dueño (lámina P-Ofertas; HU-11, RF-14, RN-25, CP-60; T-CERO-05): tres tarjetas que filtran,
  // buscador, filtros y tabla (vigentes, borradores y terminadas). «Cartel» y «Publicar» van en cada fila vigente. El
  // título abre la ficha; la fila se elige con un clic y se abre con otro (o con Enter). El lector no tiene destino acá
  // (RN-15).
  import { onMount, tick } from 'svelte'
  import { mensajeError } from '../../lib/api'
  import { crearClienteCarteles, type AvisoCartel } from '../../lib/cartelesApi'
  import { formatearPantalla } from '../../lib/dinero'
  import { devolverFoco } from '../../lib/foco'
  import { hrefGestion } from '../../lib/gestion'
  import type { Oferta, SalidaOferta } from '../../lib/ofertasApi'
  import { avisoSalida } from '../../lib/participantesOferta'
  import {
    detalleApagada,
    diasParaVencer,
    ESTADO_APAGADA,
    ESTADO_SIN_PRODUCTOS,
    estadoVisible,
    filtrar,
    marca,
    ordenarLista,
    textoArmadaPor,
    textoCantidadCorta,
    TEXTO_TIPO,
    textoFechas,
    textoGanaLista,
    textoPrecioKilo,
    textoVence,
    vencePronto,
    vigentes,
    yaTermino,
  } from '../../lib/ofertasVista'
  import { clienteOfertas, ofertasAlertas } from '../../stores/ofertasAlertas.svelte'
  import { operador } from '../../stores/operador.svelte'
  import { api } from '../../stores/sesion.svelte'
  import { precargarOferta } from '../../stores/ofertaPrecargada'
  import { pedirCartelesDeOfertas } from '../../stores/eleccionEtiquetas.svelte'
  import { moverEnFila } from '../../teclado/flechas'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Buscador from '../base/Buscador.svelte'
  import Cargando from '../base/Cargando.svelte'
  import ErrorCampo from '../base/ErrorCampo.svelte'
  import ErrorCarga from '../base/ErrorCarga.svelte'
  import Estado, { type TonoEstado } from '../base/Estado.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import Icono from '../base/Icono.svelte'
  import Tabla from '../base/Tabla.svelte'
  import type { ColumnaTabla } from '../base/tabla'

  interface Props {
    /** Cada vez que se lee la lista (la cabecera imprime los carteles de las vigentes). */
    alCargar?: (ofertas: Oferta[]) => void
    alWhatsApp: (id: number) => void
  }
  let { alCargar, alWhatsApp }: Props = $props()

  type Filtro = 'todas' | 'activas' | 'borradores' | 'terminadas' | 'vencen' | 'bajo-piso'

  let ofertas = $state.raw<Oferta[]>([])
  let cargado = $state(false)
  let error = $state(false)
  let ahora = $state.raw(new Date())
  let busqueda = $state('')
  let filtro = $state<Filtro>('todas')
  let elegida = $state<number | null>(null)
  let gananciaMes = $state<{ centavos: number | null; estimada: boolean }>({ centavos: null, estimada: false })
  let lectura = 0
  const carteles = crearClienteCarteles(api, globalThis.fetch.bind(globalThis))
  /** Carteles para sacar; acá salen solo los de las apagadas (las terminadas siguen en Hoy). */
  let avisos = $state.raw<AvisoCartel[]>([])
  let sacando = $state(false)
  let errorCartel = $state<{ id: number; mensaje: string } | null>(null)
  let lecturaAvisos = 0
  // Rojo solo con un cartel por sacar: las apagadas y las que se quedaron sin productos.
  const apagadas = $derived(
    avisos.flatMap((a) => {
      if (a.apagada) return [{ id: a.oferta_id, titulo: a.titulo, detalle: detalleApagada(a.apagada) }]
      return a.tipo === 'SIN_PRODUCTOS' ? [{ id: a.oferta_id, titulo: a.titulo, detalle: 'Se quedó sin productos: la caja cobra el precio normal.' }] : []
    }),
  )
  /** Los que salieron solos de una oferta por categoría (RN-31); se van al abrir su ficha. */
  let salidas = $state.raw<SalidaOferta[]>([])
  const conAvisos = $derived(apagadas.length > 0 || salidas.length > 0)

  const ids = $derived(ofertasAlertas.ids)
  const activas = $derived(vigentes(ofertas, ahora))
  const porVencer = $derived(ofertas.filter((o) => vencePronto(o, ahora)))
  const bajas = $derived(filtrar(ofertas, 'bajo-piso', ids, ahora))

  const visibles = $derived.by(() => {
    const l = ordenarLista(filtro === 'vencen' ? porVencer : filtrar(ofertas, filtro, ids, ahora), ahora)
    const q = busqueda.trim().toLowerCase()
    if (q === '') return l
    return l.filter((o) => o.titulo.toLowerCase().includes(q) || o.items.some((i) => i.nombre.toLowerCase().includes(q)))
  })
  const actual = $derived(visibles.some((o) => o.id === elegida) ? elegida : (visibles[0]?.id ?? null))

  const FILTROS = [
    { id: 'todas', nombre: 'Todas' },
    { id: 'borradores', nombre: 'Borradores' },
    { id: 'terminadas', nombre: 'Terminadas' },
  ] as const

  const TODAS: readonly ColumnaTabla[] = [
    { id: 'oferta', titulo: 'Oferta' },
    { id: 'tipo', titulo: 'Tipo', ancho: 120 },
    { id: 'estado', titulo: 'Estado', ancho: 200 },
    { id: 'fechas', titulo: 'Fechas', ancho: 120 },
    { id: 'gana', titulo: 'Ganás', ancho: 70, derecha: true },
    { id: 'ventas', titulo: 'Vendido', ancho: 80, derecha: true },
    { id: 'acciones', titulo: 'Acciones', ancho: 170, derecha: true, tituloOculto: true },
  ]
  let ancho = $state(1920)
  // En pantallas angostas se sacan Tipo y Fechas para que el título entre.
  const COLUMNAS = $derived(TODAS.filter((c) => ancho >= 1200 || (c.id !== 'tipo' && c.id !== 'fechas')))

  function estadoDe(o: Oferta): { tono: TonoEstado; texto: string } {
    const t = estadoVisible(o, ahora)
    if (t === 'Borrador') return { tono: 'info', texto: t }
    if (t === 'Terminada' || t === 'Vencida') return { tono: 'apagado', texto: t }
    if (t === ESTADO_APAGADA) return { tono: 'error', texto: t }
    if (t.startsWith('Empieza')) return { tono: 'espera', texto: t }
    if (t === ESTADO_SIN_PRODUCTOS || t.startsWith('Sali')) return { tono: 'atencion', texto: t }
    if (ids.includes(o.id)) return { tono: 'error', texto: 'Bajo tu margen' }
    if (vencePronto(o, ahora)) {
      const v = textoVence(diasParaVencer(o, ahora))
      return { tono: 'atencion', texto: v[0].toUpperCase() + v.slice(1) }
    }
    return { tono: 'listo', texto: 'Vigente' }
  }

  function vendido(o: Oferta): string {
    if (o.estado === 'BORRADOR' || o.vendidoMilesimas === undefined) return '—'
    const pesable = o.items[0]?.tipoProducto === 'PESABLE'
    return `${textoCantidadCorta(o.vendidoMilesimas, pesable)}${pesable ? '' : ' u.'}`
  }


  export async function recargar(): Promise<void> {
    await cargar()
  }

  async function cargar(): Promise<void> {
    const mia = ++lectura
    error = false
    void ofertasAlertas.cargar()
    void cargarAvisos()
    void clienteOfertas
      .salidas()
      .then((r) => {
        if (mia === lectura) salidas = r
      })
      .catch(() => {
        // sin franja: la fila igual dice cuántos salieron
      })
    try {
      const r = await clienteOfertas.listarConGanancia()
      if (mia !== lectura) return
      const l = r.ofertas
      gananciaMes = { centavos: r.gananciaMesCentavos, estimada: r.gananciaMesEstimada }
      ofertas = l
      ahora = new Date()
      cargado = true
      alCargar?.(l)
    } catch {
      if (mia !== lectura) return
      error = true
    }
  }

  async function cargarAvisos(): Promise<void> {
    const mia = ++lecturaAvisos
    try {
      const r = await carteles.colgados()
      if (mia === lecturaAvisos) avisos = r
    } catch {
      // sin avisos: la fila igual dice que está apagada, y Hoy muestra la falla
    }
  }

  const botonesDeCartel = (): HTMLElement[] => [...document.querySelectorAll<HTMLElement>('[data-testid="ofertas-cartel-sacado"]')]

  /** «Ya lo saqué»: sin PIN; la respuesta trae los avisos que quedan. */
  async function sacarCartel(ofertaId: number, boton: HTMLElement): Promise<void> {
    if (sacando) return
    const lugar = botonesDeCartel().findIndex((b) => b.contains(boton))
    const conFoco = document.activeElement === boton
    const mia = ++lecturaAvisos
    sacando = true
    errorCartel = null
    try {
      const r = await carteles.sacados([ofertaId])
      if (mia === lecturaAvisos) avisos = r
    } catch (e) {
      errorCartel = { id: ofertaId, mensaje: mensajeError(e) }
    }
    sacando = false
    // El botón se apaga al guardar y pierde el foco: vuelve a ese lugar (el mismo si falló, el que sigue si se fue).
    await tick()
    if (!conFoco || document.activeElement !== document.body) return
    const quedan = botonesDeCartel()
    await devolverFoco(quedan[Math.min(lugar, quedan.length - 1)] ?? document.querySelector<HTMLElement>('[data-testid="buscar-ofertas"]'))
  }

  onMount(() => {
    void cargar()
    return () => {
      lectura++
      lecturaAvisos++
    }
  })

  function abrir(id: number): void {
    location.hash = hrefGestion('ofertas', id)
  }

  function repetir(id: number): void {
    precargarOferta({ repetirId: id })
    location.hash = hrefGestion('ofertas', 'nueva')
  }

  function elegir(o: Oferta): void {
    if (actual === o.id) abrir(o.id)
    else elegida = o.id
  }

  /** Enter sobre una fila la abre de una (las flechas solo mueven el foco). */
  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key !== 'Enter' || !(ev.target instanceof HTMLTableRowElement)) return
    const id = Number(ev.target.querySelector<HTMLElement>('[data-id]')?.dataset.id)
    if (!Number.isInteger(id)) return
    ev.preventDefault()
    ev.stopPropagation()
    abrir(id)
  }
</script>

<svelte:window bind:innerWidth={ancho} />

{#snippet tarjeta(id: Filtro, rotulo: string, cantidad: number, detalle: string, tono: 'normal' | 'atencion' | 'error')}
  <button
    type="button"
    class="flex min-w-0 cursor-pointer flex-col items-start rounded-bloque border bg-superficie px-3.5 py-2.5 text-left {filtro === id ? 'border-azul shadow-[inset_0_0_0_1px_var(--color-azul)]' : 'border-linea'}"
    aria-pressed={filtro === id}
    data-testid="resumen-{id}"
    onclick={() => (filtro = filtro === id ? 'todas' : id)}
  >
    <span class="text-detalle font-bold text-tinta-suave">{rotulo}</span>
    <span class="flex min-w-0 max-w-full items-baseline gap-2">
      <span class="num text-cifra font-black">{cantidad}</span>
      {#if detalle}<span class="flex min-w-0 items-center gap-1 text-detalle font-semibold {tono === 'atencion' ? 'text-atencion' : tono === 'error' ? 'text-error' : 'text-tinta-suave'}">
          {#if tono !== 'normal'}<Icono nombre="atencion" tamano={13} />{/if}<span class="truncate">{detalle}</span>
        </span>{/if}
    </span>
  </button>
{/snippet}

{#if error}
  <ErrorCarga mensaje="No se pudieron leer las ofertas." testid="ofertas-error" onReintentar={() => void cargar()} />
{:else if !cargado}
  <Cargando class="p-4 text-center text-control" />
{:else}
  <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
  <div class="grid shrink-0 grid-cols-2 gap-3 min-[64rem]:grid-cols-4" role="group" aria-label="Resumen de ofertas" onkeydown={(ev) => moverEnFila(ev, 'button[aria-pressed]')}>
    {@render tarjeta('activas', 'Vigentes', activas.length, '', 'normal')}
    {@render tarjeta('vencen', 'Vencen pronto', porVencer.length, porVencer.length > 0 ? textoVence(diasParaVencer(porVencer[0], ahora)).replace('vence ', '') : '', 'atencion')}
    {@render tarjeta('bajo-piso', 'Bajo tu margen', bajas.length, bajas.length > 0 ? 'revisala' : '', 'error')}
    <div class="flex min-w-0 flex-col items-start rounded-bloque border border-linea bg-superficie px-3.5 py-2.5" data-testid="resumen-ganancia-mes">
      <span class="text-detalle font-bold text-tinta-suave">Ganaste con ofertas este mes</span>
      <span class="num max-w-full truncate text-cifra font-black">{gananciaMes.centavos === null ? '—' : `${gananciaMes.estimada ? '≈ ' : ''}${formatearPantalla(gananciaMes.centavos)}`}</span>
    </div>
  </div>

  {#if ofertas.length === 0}
    <EstadoVacio titulo="Todavía no armaste ninguna oferta." icono="precio" testid="ofertas-vacia">
      {#snippet accion()}
        <Boton variante="principal" icono="mas" href={hrefGestion('ofertas', 'nueva')}>Oferta nueva</Boton>
      {/snippet}
    </EstadoVacio>
  {:else}
    <section class="flex min-h-64 flex-1 flex-col gap-2.5 rounded-bloque border border-linea bg-superficie p-3" aria-label="Ofertas">
      <div class="flex flex-wrap items-center gap-2.5">
        <Buscador bind:value={busqueda} etiqueta="Buscar una oferta" class="min-w-60 flex-1" data-testid="buscar-ofertas" />
        <FilaBotones
          variante="pildoras"
          opciones={FILTROS}
          elegido={filtro === 'vencen' || filtro === 'bajo-piso' || filtro === 'activas' ? null : filtro}
          onElegir={(id) => (filtro = id)}
          etiqueta="Filtrar ofertas"
          testid="filtro-ofertas"
        />
      </div>
      {#if conAvisos}
        <div class="flex max-h-72 shrink-0 flex-col gap-2.5 overflow-y-auto">
          {#each apagadas as a (a.id)}
            <Aviso tipo="error" titulo="Sacá el cartel de {a.titulo}." texto={a.detalle} testid="ofertas-aviso-cartel" class="shrink-0">
              {#if errorCartel?.id === a.id}<ErrorCampo class="mt-0.5">{errorCartel.mensaje}</ErrorCampo>{/if}
              {#snippet acciones()}
                <Boton tamano="chico" disabled={sacando} data-testid="ofertas-cartel-sacado" onclick={(ev: MouseEvent) => void sacarCartel(a.id, ev.currentTarget as HTMLElement)}>Ya lo saqué</Boton>
              {/snippet}
            </Aviso>
          {/each}
          {#each salidas as s (s.ofertaId)}
            {@const a = avisoSalida(s)}
            <Aviso tipo="atencion" titulo={a.titulo} texto={a.detalle} accion={{ texto: a.boton, href: hrefGestion('ofertas', s.ofertaId) }} testid="ofertas-salidas" class="shrink-0" />
          {/each}
        </div>
      {/if}
      <div class="flex flex-1 flex-col {conAvisos ? 'min-h-48' : 'min-h-0'}" onkeydowncapture={alTeclear}>
        <Tabla altoFila={42} columnas={COLUMNAS} filas={visibles} clave={(o) => o.id} etiqueta="Ofertas" elegida={actual} onElegir={elegir} testid="tabla-ofertas" testidFila={() => 'oferta-fila'}>
          {#snippet celda(o, col)}
            {@const m = marca(o, ids)}
            {@const kilo = textoPrecioKilo(o)}
            {@const armo = textoArmadaPor(o, operador.operador?.nombre)}
            {#if col.id === 'oferta'}
              <span class="flex min-w-0 items-baseline gap-2" data-id={o.id} data-estado={o.estado}>
                <a class="min-w-0 truncate text-tinta no-underline hover:underline" href={hrefGestion('ofertas', o.id)} tabindex="-1" data-testid="oferta-abrir" title={o.titulo} onclick={(ev) => ev.stopPropagation()}>{o.titulo}</a>
                {#if kilo !== null}<span class="num shrink-0 text-minimo font-normal text-tinta-suave" data-testid="oferta-precio-kilo">{kilo}</span>{/if}
                {#if m === 'costo-estimado'}<span class="shrink-0 text-minimo font-normal text-tinta-suave" data-testid="oferta-marca" data-marca={m}>costo estimado</span>{/if}
                {#if o.origen === 'ASISTENTE'}<span class="shrink-0 text-minimo font-normal text-tinta-suave" data-testid="oferta-armada-asistente">La armó el asistente</span>{/if}
                {#if armo !== null}<span class="shrink-0 text-minimo font-normal text-tinta-suave" data-testid="oferta-armada-por">{armo}</span>{/if}
              </span>
            {:else if col.id === 'tipo'}
              <span class="font-normal">{TEXTO_TIPO[o.tipo]}</span>
            {:else if col.id === 'estado'}
              {@const e = estadoDe(o)}
              <Estado tono={e.tono} texto={e.texto} testid="oferta-estado" />
            {:else if col.id === 'fechas'}
              <span class="num font-normal">{textoFechas(o)}</span>
            {:else if col.id === 'gana'}
              <span class="num {m === 'bajo-piso' ? 'font-bold text-error' : ''}" data-testid={m === 'bajo-piso' ? 'oferta-marca' : undefined} data-marca={m === 'bajo-piso' ? m : undefined}
                ><span data-testid="oferta-margen">{textoGanaLista(o)}</span></span
              >
            {:else if col.id === 'ventas'}
              <span class="num font-normal" data-testid="oferta-vendido">{vendido(o)}</span>
            {:else if activas.some((a) => a.id === o.id)}
              <!-- En todos los renglones vigentes: con mouse no hay que elegir primero. -->
              <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
              <span class="flex justify-end gap-1.5" onclick={(ev) => ev.stopPropagation()}>
                <Boton tamano="renglon" data-testid="oferta-fila-cartel" onclick={() => pedirCartelesDeOfertas([o.id])}>Cartel</Boton>
                <Boton tamano="renglon" data-testid="oferta-fila-whatsapp" onclick={() => alWhatsApp(o.id)}>Publicar</Boton>
              </span>
            {:else if yaTermino(o, ahora)}
              <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
              <span class="flex justify-end" onclick={(ev) => ev.stopPropagation()}>
                <Boton tamano="renglon" data-testid="oferta-fila-repetir" onclick={() => repetir(o.id)}>Repetir</Boton>
              </span>
            {/if}
          {/snippet}
          {#snippet vacio()}
            <EstadoVacio titulo="Ninguna oferta en este filtro." testid="ofertas-filtro-vacio" />
          {/snippet}
        </Tabla>
      </div>
    </section>
  {/if}
{/if}
