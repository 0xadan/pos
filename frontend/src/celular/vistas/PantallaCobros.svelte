<script lang="ts">
  import { onMount } from 'svelte'
  import type { Api } from '../../lib/api'
  import { crearClienteCobrosRecibidos, type CobroRecibido } from '../../lib/cobrosRecibidos'
  import { textoFallo } from '../lib/avisos'
  import { cargarCobros, type FiltroCobros } from '../lib/cobrosCelular'
  import CobrosRecibidos from './CobrosRecibidos.svelte'

  let { api, franja }: { api: Api; franja: 'conectado' | 'sin_red' } = $props()

  let cobros = $state.raw<CobroRecibido[] | null>(null)
  let error = $state<string | null>(null)
  let filtro = $state<FiltroCobros>('revisar')

  async function cargar(): Promise<void> {
    error = null
    try {
      cobros = await cargarCobros(api)
    } catch (e) {
      error = textoFallo(e)
    }
  }
  onMount(() => {
    // Primero lo que ya se sabe; después se le pregunta a Mercado Pago.
    void cargar().then(async () => {
      try {
        await crearClienteCobrosRecibidos(api).actualizar()
        await cargar()
      } catch {
        // queda lo que había
      }
    })
  })
</script>

<CobrosRecibidos {cobros} {filtro} {franja} {error} elegir={(f) => (filtro = f)} reintentar={() => void cargar()} />
