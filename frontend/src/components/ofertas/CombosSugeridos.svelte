<script lang="ts">
  // Combos sugeridos (T-PC5-12 tanda 1; lienzos CombosSugeridos, CombosCargando, CombosVacio, CombosError,
  // CombosBorradorCreado, CombosSolapada, CombosVencida; HU-11, RF-85, RN-25, RN-17). Solo Dueño; sin atajos ni lector
  // (RN-15: acá el lector no hace nada). Al aceptar solo viajan ids (el servidor recalcula). Se queda en la lista.
  import { onMount } from 'svelte'
  import {
    MENSAJE_ERROR_COMBOS,
    MENSAJE_VACIO_COMBOS,
    accionSugerencia,
    claveSugerencia,
    cuerpoAceptar,
    encabezadoTickets,
    errorAceptar,
    insignias,
    pideRefrescar,
    textoBorradorCreado,
    textoFrecuenciaSugerencia,
    textoMaximo,
    textoPropuesto,
    textoTickets,
  } from '../../lib/combos'
  import { type ClienteCombosApi, type Sugerencia, type Sugerencias } from '../../lib/combosApi'
  import { ErrorApi } from '../../lib/api'
  import { hrefGestion } from '../../lib/gestion'
  import AvisoGestion, { type TonoAviso } from '../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import FilaGestion from '../gestion/FilaGestion.svelte'
  import Insignia from '../gestion/Insignia.svelte'
  import TablaGestion from '../gestion/TablaGestion.svelte'

  export interface AvisoCombos {
    tono: TonoAviso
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
  }
  let { cliente, inicial }: Props = $props()

  const COLUMNAS = 'grid-cols-[minmax(0,1fr)_10em_7.875em_6.25em_9.375em]'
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
      const l = await cliente.sugerencias()
      if (mia !== seq) return
      lista = l
      estado = 'listo'
    } catch {
      if (mia !== seq) return
      if (!silencioso) estado = 'error'
    }
  }

  onMount(() => {
    if (inicial === undefined) void cargar(false)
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
      const oferta = await cliente.aceptar({ disparadores: c.disparadores, complementoId: c.complemento_id }, { signal: ctl.signal })
      creadas = { ...creadas, [claveSugerencia(s)]: oferta.id }
      const msg = textoBorradorCreado(s, oferta)
      aviso = { tono: 'exito', texto: msg.texto, resto: msg.resto, verId: oferta.id }
      await cargar(true)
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
</script>

<div class="flex min-h-0 flex-1 flex-col gap-[1em]" data-testid="combos">
  <CabeceraGestion
    titulo="Combos sugeridos"
    miga={[{ texto: 'Ofertas', href: hrefGestion('ofertas') }, { texto: 'Combos sugeridos' }]}
  >
    {#snippet acciones()}
      <a class="boton-gestion" href={hrefGestion('ofertas')} data-testid="combos-volver">Volver a la lista</a>
    {/snippet}
  </CabeceraGestion>

  {#if aviso}
    <AvisoGestion
      tono={aviso.tono}
      texto={aviso.texto}
      resto={aviso.resto}
      testid="combos-aviso"
      testidTexto="combos-aviso-texto"
      onCerrar={aviso.verId !== undefined ? () => (aviso = null) : undefined}
    >
      {#snippet accion()}
        {#if aviso?.verId !== undefined}
          <a class="boton-fila border-current bg-superficie font-bold text-current" href={hrefGestion('ofertas', aviso.verId)} data-testid="combos-ver-creada">Ver oferta</a>
        {:else if aviso?.actualizar}
          <button type="button" class="boton-fila border-current bg-superficie font-bold text-current" data-testid="combos-actualizar" onclick={actualizar}>Actualizar</button>
        {/if}
      {/snippet}
    </AvisoGestion>
  {/if}

  {#if estado === 'error'}
    <AvisoGestion tono="error" texto={MENSAJE_ERROR_COMBOS} testid="combos-error">
      {#snippet accion()}
        <button type="button" class="boton-fila border-current bg-superficie font-bold text-current" data-testid="combos-reintentar" onclick={() => void cargar(false)}>Reintentar</button>
      {/snippet}
    </AvisoGestion>
  {:else}
    <TablaGestion
      columnas={COLUMNAS}
      encabezados={[{ texto: 'Combo' }, { texto: encabezadoTickets(lista?.dias) }, { texto: 'Máximo seguro', alinear: 'derecha' }, { texto: 'Propuesto', alinear: 'derecha' }, { texto: '' }]}
      etiqueta="Combos sugeridos"
      testid="tabla-combos"
      vacia={estado === 'cargando' || (lista?.sugerencias.length ?? 0) === 0}
    >
      {#if lista}
        {#each lista.sugerencias as s (claveSugerencia(s))}
          {@const clave = claveSugerencia(s)}
          {@const accion = accionSugerencia(s, mapaCreadas)}
          {@const chapas = insignias(s, mapaCreadas)}
          <FilaGestion columnas={COLUMNAS} testid="combo-fila" etiqueta={s.titulo} datos={{ 'data-clave': clave }}>
            <span role="cell" class="celda-gestion flex min-h-[3.9375em] min-w-0 flex-col items-start justify-center gap-[0.125em] py-[0.5em] leading-[1.3]">
              <span class="whitespace-normal font-semibold" data-testid="combo-titulo">{s.titulo}</span>
              {#if chapas.length > 0}
                <span class="mt-[0.125em] flex flex-wrap gap-[0.375em]">
                  {#each chapas as c (c.texto)}<Insignia tono={c.tono} texto={c.texto} testid="combo-insignia" />{/each}
                </span>
              {/if}
            </span>
            <span role="cell" class="celda-gestion whitespace-nowrap tabular-nums" data-testid="combo-tickets"
              ><b>{textoTickets(s.ticketsGrupo, s.ticketsDisparadores)}</b> <span class="text-[0.875em] text-tinta-2">· {textoFrecuenciaSugerencia(s)}</span></span
            >
            <span role="cell" class="celda-gestion text-right font-bold tabular-nums" data-testid="combo-maximo">{textoMaximo(s)}</span>
            <span role="cell" class="celda-gestion text-right font-bold tabular-nums" data-testid="combo-propuesto">{textoPropuesto(s)}</span>
            <span role="cell" class="celda-gestion flex justify-end">
              {#if accion.tipo === 'ver'}
                <a class="boton-fila" href={hrefGestion('ofertas', accion.id)} data-testid="combo-ver">Ver oferta</a>
              {:else if accion.tipo === 'sin-margen'}
                <button type="button" class="boton-fila disabled:border-0 disabled:bg-superficie-2 disabled:text-tinta-3" disabled data-testid="combo-sin-margen">Sin margen</button>
              {:else}
                <button type="button" class="boton-fila" disabled={enVuelo} data-testid="combo-crear" onclick={() => void crear(s)}>Crear borrador</button>
              {/if}
            </span>
          </FilaGestion>
        {/each}
      {/if}
      {#snippet vacio()}
        {#if estado === 'cargando'}
          <EstadoVacio texto="Cargando…" icono="etiqueta" testid="combos-cargando" />
        {:else}
          <EstadoVacio texto={MENSAJE_VACIO_COMBOS} icono="etiqueta" testid="combos-vacio" />
        {/if}
      {/snippet}
    </TablaGestion>
  {/if}
</div>
