<script lang="ts">
  // Ofertas del Dueño (T-PC5-01 tandas 1 y 2; HU-11, RF-14, RN-25, RN-21, RN-15). Subrutas: '#/ofertas' (lista),
  // '#/ofertas/nueva' y '#/ofertas/<id>' (ficha). Vedada al Cajero (RN-21): sin el Dueño cargado no se monta nada, así que
  // no se pide la API de ofertas (AD-12); si la sesión pasa a Cajero con la ficha abierta, se desmonta. Lector (RN-15): solo
  // llena el buscador de productos de la ficha; en cualquier otro lado se ignora.
  import { onMount } from 'svelte'
  import CombosSugeridos from '../components/ofertas/CombosSugeridos.svelte'
  import FichaOferta from '../components/ofertas/FichaOferta.svelte'
  import ListaOfertas from '../components/ofertas/ListaOfertas.svelte'
  import { crearClienteCombosApi } from '../lib/combosApi'
  import { operador } from '../stores/operador.svelte'
  import { ruta } from '../stores/ruta.svelte'
  import { api } from '../stores/sesion.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'

  const combos = crearClienteCombosApi(api)
  let ficha = $state<ReturnType<typeof FichaOferta>>()
  let lista = $state<ReturnType<typeof ListaOfertas>>()

  // Dueño cargado; si el operador no se pudo leer (sin conexión), se deja pasar y el backend decide.
  const habilitada = $derived(operador.estado.rol === 'DUENO' || (operador.estado.rol === null && operador.estado.carga === 'error'))

  /** null = la lista; 'nueva' o el id de la ficha. */
  const sub = $derived.by<{ tipo: 'lista' } | { tipo: 'combos' } | { tipo: 'ficha'; id: number | null }>(() => {
    const p = ruta.partes[0]
    if (p === undefined) return { tipo: 'lista' }
    if (p === 'combos') return { tipo: 'combos' }
    if (p === 'nueva') return { tipo: 'ficha', id: null }
    return /^\d+$/.test(p) ? { tipo: 'ficha', id: Number(p) } : { tipo: 'lista' }
  })

  onMount(() => {
    if (teclado.estado.config === null) void teclado.cargar()
    return instalarLector<null>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      contexto: () => null,
      alLeer: (codigo) => {
        if (sub.tipo === 'ficha' && ficha) ficha.leer(codigo)
        else if (sub.tipo === 'lista' && lista) lista.leer(codigo) // sin modal no hace nada; con «Publicar» abierto, error
      },
    })
  })
</script>

{#if habilitada}
  {#if sub.tipo === 'lista'}
    <ListaOfertas bind:this={lista} />
  {:else if sub.tipo === 'combos'}
    <CombosSugeridos cliente={combos} />
  {:else}
    <FichaOferta bind:this={ficha} id={sub.id} />
  {/if}
{/if}
