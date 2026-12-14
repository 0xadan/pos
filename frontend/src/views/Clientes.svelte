<script lang="ts">
  // Clientes y cuenta corriente (RF-21, RF-44, RF-71, RN-22, Sección 11, RNF-12, RNF-15; T-PC1-15). T-DIS-06 carril B:
  // la lista (#/clientes) y la cuenta del cliente (#/clientes/<id>) como el lienzo; alta, edición y cobro en modales.
  import { onMount } from 'svelte'
  import ClienteFicha from '../components/clientes/ClienteFicha.svelte'
  import ListaClientes from '../components/clientes/ListaClientes.svelte'
  import { crearClienteClientesApi } from '../lib/clientesApi'
  import { clienteIdDeRuta } from '../lib/clientesVista'
  import { ruta } from '../stores/ruta.svelte'
  import { api } from '../stores/sesion.svelte'

  const clientesApi = crearClienteClientesApi(api)

  let fiadoHabilitado = $state(true)
  const clienteId = $derived(clienteIdDeRuta(ruta.partes))

  onMount(() => {
    void clientesApi
      .obtenerFeatures()
      .then((f) => (fiadoHabilitado = f.fiadoEnabled))
      .catch(() => {})
  })
</script>

{#if clienteId !== null}
  {#key clienteId}
    <ClienteFicha id={clienteId} {clientesApi} />
  {/key}
{:else}
  <ListaClientes {clientesApi} {fiadoHabilitado} />
{/if}
