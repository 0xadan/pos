<script lang="ts">
  // Clientes y cuenta corriente (RF-21, RF-44, RF-71, RN-22, Sección 11, RNF-12, RNF-15; T-PC1-15; diseño L-). La lista y la
  // ficha (#/clientes, #/clientes/<id>) y los deudores (#/clientes/deudores); alta, edición, envío del saldo y cobro en
  // ventanas.
  // El lector se ignora con sonido de error (RN-15): la ráfaga no queda en los campos y su Enter no envía nada.
  import { onMount } from 'svelte'
  import AvisoLector from '../components/AvisoLector.svelte'
  import ClientesPantalla from '../components/clientes/ClientesPantalla.svelte'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteClientesApi } from '../lib/clientesApi'
  import { crearClienteConfiguracion } from '../lib/configuracionApi'
  import { clienteIdDeRuta } from '../lib/clientesVista'
  import { ruta } from '../stores/ruta.svelte'
  import { api } from '../stores/sesion.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'

  const clientesApi = crearClienteClientesApi(api)
  const audio = crearAudioWeb()

  let fiadoHabilitado = $state(true)
  let avisoLector = $state<{ texto: string; marca: number } | null>(null)
  let marcaAviso = 0
  const clienteId = $derived(clienteIdDeRuta(ruta.partes))
  const enDeudores = $derived(ruta.partes[0] === 'deudores')
  let comercio = $state('')

  onMount(() => {
    if (teclado.estado.config === null) void teclado.cargar()
    void crearClienteConfiguracion(api)
      .obtener()
      .then((c) => (comercio = String(c.comercio.valores.nombre_fantasia ?? '').trim()))
      .catch(() => {})
    void clientesApi
      .obtenerFeatures()
      .then((f) => (fiadoHabilitado = f.fiadoEnabled))
      .catch(() => {})
    return instalarLector<null>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      contexto: () => null,
      alLeer: () => {
        audio.error()
        avisoLector = { texto: 'En esta pantalla no se puede escanear.', marca: ++marcaAviso }
      },
    })
  })
</script>

<ClientesPantalla {clientesApi} {fiadoHabilitado} {clienteId} {enDeudores} {comercio} />

{#if avisoLector}
  {#key avisoLector.marca}
    <AvisoLector texto={avisoLector.texto} marca={avisoLector.marca} onCerrar={() => (avisoLector = null)} />
  {/key}
{/if}
