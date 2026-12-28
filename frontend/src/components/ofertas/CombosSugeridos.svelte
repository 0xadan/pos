<script lang="ts">
  // «Ideas: se llevan juntos» (lámina P-Ideas; HU-11, RF-85, RN-25, RN-17; T-PC5-12, T-CERO-05). Solo Dueño; sin atajos
  // ni lector (RN-15). Al aceptar solo viajan ids (el servidor recalcula) y se abre el borrador. El período es el que dice
  // el backend (hoy, 90 días).
  import { untrack } from 'svelte'
  import {
    MENSAJE_ERROR_COMBOS,
    accionSugerencia,
    claveSugerencia,
    cuerpoAceptar,
    errorAceptar,
    insignias,
    pideRefrescar,
    textoBorradorCreado,
    textoMaximo,
    textoTickets,
  } from '../../lib/combos'
  import { type ClienteCombosApi, type Sugerencia, type Sugerencias } from '../../lib/combosApi'
  import { ErrorApi } from '../../lib/api'
  import { hrefGestion } from '../../lib/gestion'
  import { irA } from '../../stores/ruta.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import Panel from '../base/Panel.svelte'
  import Tabla from '../base/Tabla.svelte'
  import type { ColumnaTabla } from '../base/tabla'
  import Cargando from '../base/Cargando.svelte'

  export interface AvisoCombos {
    tono: 'exito' | 'error'
    texto: string
    resto?: string
    /** «Actualizar» (sugerencia vencida). */
    actualizar?: boolean
    /** «Ver oferta» de la oferta recién creada; con esto el aviso se puede cerrar. */
    verId?: number
  }
  export interface InicialCombos {
    estado: 'cargando' | 'listo' | 'error'
    lista?: Sugerencias | null
    aviso?: AvisoCombos | null
    creadas?: Record<string, number>
  }

  interface Props {
    cliente: ClienteCombosApi
    /** Estado de partida (pruebas y capturas); con él no se pide la lista al montar. */
    inicial?: InicialCombos
    /** Período a mirar; lo elige la cabecera. Sin él, el de la configuración. */
    dias?: number
  }
  let { cliente, inicial, dias }: Props = $props()

  /** Tope del POST: pasado el plazo se corta y se muestra «Sin conexión» (condición 6). */
  const PLAZO_POST_MS = 15000

  // svelte-ignore state_referenced_locally
  let estado = $state<'cargando' | 'listo' | 'error'>(inicial?.estado ?? 'cargando')
  // svelte-ignore state_referenced_locally
  let lista = $state<Sugerencias | null>(inicial?.lista ?? null)
  // svelte-ignore state_referenced_locally
  let aviso = $state<AvisoCombos | null>(inicial?.aviso ?? null)
  // svelte-ignore state_referenced_locally
  let creadas = $state<Record<string, number>>({ ...(inicial?.creadas ?? {}) })
  let enVuelo = $state(false)
  let guardia = false
  let seq = 0

  const mapaCreadas = $derived(new Map(Object.entries(creadas)))

  /** `silencioso` = sin «Cargando…» y, si falla, queda la lista actual (condición 5). */
  async function cargar(silencioso: boolean): Promise<void> {
    const mia = ++seq
    if (!silencioso) {
      estado = 'cargando'
      lista = null
    }
    try {
      const l = await cliente.sugerencias(dias)
      if (mia !== seq) return
      lista = l
      estado = 'listo'
    } catch {
      if (mia !== seq) return
      if (!silencioso) estado = 'error'
    }
  }

  // Se pide al montar y cada vez que cambia el período.
  $effect(() => {
    void dias
    untrack(() => {
      if (inicial === undefined) void cargar(false)
    })
  })

  function actualizar(): void {
    aviso = null
    void cargar(false)
  }

  async function crear(s: Sugerencia): Promise<void> {
    if (guardia) return
    guardia = true
    enVuelo = true
    aviso = null
    const ctl = new AbortController()
    const t = setTimeout(() => ctl.abort(), PLAZO_POST_MS)
    try {
      const c = cuerpoAceptar(s)
      const oferta = await cliente.aceptar({ disparadores: c.disparadores, complementoId: c.complemento_id, tipo: 'COMBO', dias: lista?.dias }, { signal: ctl.signal })
      creadas = { ...creadas, [claveSugerencia(s)]: oferta.id }
      const msg = textoBorradorCreado(s, oferta)
      aviso = { tono: 'exito', texto: msg.texto, resto: msg.resto, verId: oferta.id }
      irA(hrefGestion('ofertas', oferta.id)) // «Armar oferta»: crea el borrador y abre su ficha
    } catch (e) {
      const er = errorAceptar(e)
      aviso = { tono: 'error', texto: er.texto, actualizar: er.actualizar }
      if (pideRefrescar(er.codigo, e instanceof ErrorApi ? e.estado : undefined)) await cargar(true)
    } finally {
      clearTimeout(t)
      guardia = false
      enVuelo = false
    }
  }

  const nombres = (s: Sugerencia): string => [...s.disparadores, s.complemento].map((p) => p.nombre).join(' + ')

  let ancho = $state(1920)
  // En pantallas angostas las columnas fijas se achican para que los nombres entren.
  const COLUMNAS = $derived<readonly ColumnaTabla[]>([
    { id: 'juntos', titulo: 'Se llevan juntos' },
    { id: 'veces', titulo: 'Cuántas veces', ancho: ancho < 1280 ? 110 : 210 },
    { id: 'rebaja', titulo: 'Cuánto podés rebajar', ancho: ancho < 1280 ? 190 : 340 },
    { id: 'accion', titulo: 'Armar la oferta', ancho: ancho < 1280 ? 130 : 190, derecha: true, tituloOculto: true },
  ])
</script>

<svelte:window bind:innerWidth={ancho} />

<!-- La pestaña ya dice qué es: sin título repetido. La franja, solo cuando hay ideas que armar. -->
<Panel etiqueta="Ideas: se llevan juntos" class="min-h-0 flex-1" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3" testid="combos">
  {#if estado !== 'error' && estado !== 'cargando' && (lista?.sugerencias.length ?? 0) > 0}
    <Aviso tipo="info" titulo="«Armar la oferta» deja un borrador: no activa nada." />
  {/if}

  {#if aviso}
    <Aviso tipo={aviso.tono === 'exito' ? 'listo' : 'error'} rol={aviso.tono === 'error' ? 'alert' : 'status'} testid="combos-aviso" onCerrar={aviso.verId !== undefined ? () => (aviso = null) : undefined}>
      <span data-testid="combos-aviso-texto"><b>{aviso.texto}</b>{#if aviso.resto} {aviso.resto}{/if}</span>
      {#snippet acciones()}
        {#if aviso?.verId !== undefined}
          <Boton tamano="chico" href={hrefGestion('ofertas', aviso.verId)} data-testid="combos-ver-creada">Ver oferta</Boton>
        {:else if aviso?.actualizar}
          <Boton tamano="chico" data-testid="combos-actualizar" onclick={actualizar}>Actualizar</Boton>
        {/if}
      {/snippet}
    </Aviso>
  {/if}

  {#if estado === 'error'}
    <Aviso tipo="error" titulo={MENSAJE_ERROR_COMBOS} rol="alert" testid="combos-error" accion={{ texto: 'Reintentar', onclick: () => void cargar(false), testid: 'combos-reintentar' }} />
  {:else if estado === 'cargando'}
    <Cargando class="text-control" data-testid="combos-cargando" />
  {:else if (lista?.sugerencias.length ?? 0) === 0}
    <EstadoVacio titulo="Todavía no hay ventas suficientes para sugerir ideas." texto="Volvé en unos días." testid="combos-vacio" />
  {:else if lista}
    <Tabla altoFila={50} columnas={COLUMNAS} filas={lista.sugerencias} clave={claveSugerencia} etiqueta="Ideas: se llevan juntos" testid="tabla-combos" testidFila={() => 'combo-fila'} class="shrink-0">
      {#snippet celda(s, col)}
        {#if col.id === 'juntos'}
          {@const chapas = insignias(s, mapaCreadas)}
          <span class="flex min-w-0 flex-col py-1" data-clave={claveSugerencia(s)}>
            <span class="truncate font-bold" title={nombres(s)} data-testid="combo-titulo">{nombres(s)}</span>
            {#if s.frase}<span class="truncate text-detalle text-tinta-suave" data-testid="combo-frase">«{s.frase}»</span>{/if}
            {#if chapas.length > 0}
              <span class="flex min-w-0 gap-2 text-detalle">
                {#each chapas as c (c.texto)}<span class={c.tono === 'aviso' ? 'text-atencion' : 'text-tinta-suave'} data-testid="combo-insignia">{c.texto}</span>{/each}
              </span>
            {/if}
          </span>
        {:else if col.id === 'veces'}
          <span class="num" data-testid="combo-tickets">{textoTickets(s.ticketsGrupo, s.ticketsDisparadores)} ventas</span>
        {:else if col.id === 'rebaja'}
          <span class="num">Aguanta hasta <b data-testid="combo-maximo">{textoMaximo(s)}</b> de descuento</span>
        {:else}
          {@const accion = accionSugerencia(s, mapaCreadas)}
          {#if accion.tipo === 'ver'}
            <Boton tamano="renglon" href={hrefGestion('ofertas', accion.id)} data-testid="combo-ver">Ver oferta</Boton>
          {:else if accion.tipo === 'sin-margen'}
            <Boton tamano="renglon" disabled data-testid="combo-sin-margen">No da para rebajar</Boton>
          {:else}
            <Boton tamano="renglon" disabled={enVuelo} data-testid="combo-crear" onclick={() => void crear(s)}>Armar la oferta</Boton>
          {/if}
        {/if}
      {/snippet}
    </Tabla>
  {/if}
</Panel>
