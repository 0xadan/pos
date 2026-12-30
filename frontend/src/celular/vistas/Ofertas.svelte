<script lang="ts">
  import { onMount } from 'svelte'
  import { textoFallo } from '../lib/avisos'
  import type { ClienteOfertas, OfertaCelular } from '../lib/ofertasCelular'
  import ListaOfertas from './ListaOfertas.svelte'

  let { ofertas, yo, comun, franja }: { ofertas: ClienteOfertas; yo: string; comun: boolean; franja: 'conectado' | 'sin_red' } = $props()

  let lista = $state.raw<OfertaCelular[] | null>(null)
  let error = $state<string | null>(null)

  async function cargar(): Promise<void> {
    error = null
    try {
      lista = await ofertas.listar()
    } catch (e) {
      error = textoFallo(e)
    }
  }
  onMount(() => void cargar())
</script>

<ListaOfertas ofertas={lista} {yo} {comun} {franja} {error} reintentar={() => void cargar()} />
