<script lang="ts">
  // Combos sugeridos (T-PC5-12 tanda 1; lienzos CombosSugeridos, CombosCargando, CombosVacio, CombosError,
  // CombosBorradorCreado, CombosSolapada, CombosVencida; HU-11, RF-85, RN-25, RN-17). Solo Dueño; sin atajos ni lector
  // (RN-15: acá el lector no hace nada). Al aceptar solo viajan ids (el servidor recalcula). Se queda en la lista.
  import { onMount } from 'svelte'
  import {
    MENSAJE_ERROR_COMBOS,
    accionSugerencia,
    claveSugerencia,
    cuerpoAceptar,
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
  import { irA } from '../../stores/ruta.svelte'
  import BotonAyuda from '../gestion/BotonAyuda.svelte'
  import AvisoGestion, { type TonoAviso } from '../gestion/AvisoGestion.svelte'
  import Insignia from '../gestion/Insignia.svelte'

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

  /** Lo que explican las columnas (lienzo 64be): va en el «?» junto al título. */
  const AYUDA_COMBOS =
    '«35 de 120»: de 120 tickets con el primer producto, en 35 también se llevaron el segundo. «Aguanta hasta» es el descuento más grande sin bajar de tu margen.'
</script>

<!-- Bloque «Ideas: se llevan juntos» dentro del panel vacío de Ofertas (misma lógica que la tabla de antes). -->
<section class="flex min-h-0 flex-1 flex-col gap-[0.625em] overflow-y-auto leading-[normal]" aria-label="Ideas: se llevan juntos" data-testid="combos">
  <div class="flex items-center gap-[0.5em]">
    <h3 class="m-0 text-[0.8125em] font-bold tracking-[0.06em] text-tinta-2 uppercase">Ideas: se llevan juntos</h3>
    <BotonAyuda texto={AYUDA_COMBOS} />
  </div>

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
  {:else if estado === 'cargando'}
    <p class="m-0 text-[0.9375em] text-tinta-2" data-testid="combos-cargando">Cargando…</p>
  {:else if (lista?.sugerencias.length ?? 0) === 0}
    <p class="m-0 text-[0.9375em] text-tinta-2" data-testid="combos-vacio">Cuando haya más ventas, acá vas a ver qué productos se llevan juntos.</p>
  {:else if lista}
    <ul class="m-0 flex list-none flex-col p-0" data-testid="tabla-combos">
      {#each lista.sugerencias as s (claveSugerencia(s))}
        {@const clave = claveSugerencia(s)}
        {@const accion = accionSugerencia(s, mapaCreadas)}
        {@const chapas = insignias(s, mapaCreadas)}
        <li class="flex items-center gap-[0.75em] border-b border-superficie-2 py-[0.625em]" data-testid="combo-fila" data-clave={clave}>
          <div class="flex min-w-0 flex-1 flex-col gap-[0.125em]">
            <span class="font-semibold" data-testid="combo-titulo">{s.titulo}</span>
            <span class="num text-[0.8125em] text-tinta-2">
              <span data-testid="combo-tickets">{textoTickets(s.ticketsGrupo, s.ticketsDisparadores)} · {textoFrecuenciaSugerencia(s)}</span>
              · Aguanta hasta <span data-testid="combo-maximo">{textoMaximo(s)}</span>
            </span>
            {#if chapas.length > 0}
              <span class="flex flex-wrap gap-[0.375em]">
                {#each chapas as c (c.texto)}<Insignia tono={c.tono} texto={c.texto} testid="combo-insignia" />{/each}
              </span>
            {/if}
          </div>
          <div class="flex flex-none flex-col items-end gap-[0.25em]">
            <span class="num text-[0.875em] text-tinta-2">Sugerido <b class="text-tinta" data-testid="combo-propuesto">{textoPropuesto(s)}</b></span>
            {#if accion.tipo === 'ver'}
              <a class="boton-fila" href={hrefGestion('ofertas', accion.id)} data-testid="combo-ver">Ver oferta</a>
            {:else if accion.tipo === 'sin-margen'}
              <button type="button" class="boton-fila disabled:border-0 disabled:bg-superficie-2 disabled:text-tinta-3" disabled data-testid="combo-sin-margen">No da para descuento</button>
            {:else}
              <button type="button" class="boton-fila" disabled={enVuelo} data-testid="combo-crear" onclick={() => void crear(s)}>Armar oferta</button>
            {/if}
          </div>
        </li>
      {/each}
    </ul>
  {/if}
</section>
