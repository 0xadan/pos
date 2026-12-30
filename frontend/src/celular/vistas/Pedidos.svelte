<script lang="ts">
  import { onMount } from 'svelte'
  import { textoFallo } from '../lib/avisos'
  import type { ClientePedidos, Resumen } from '../lib/pedidosCelular'
  import ListaPedidos from './ListaPedidos.svelte'

  let { pedidos, yo, comun, franja }: { pedidos: ClientePedidos; yo: string; comun: boolean; franja: 'conectado' | 'sin_red' } = $props()

  let lista = $state.raw<Resumen[] | null>(null)
  let error = $state<string | null>(null)

  async function cargar(): Promise<void> {
    error = null
    try {
      lista = await pedidos.listar()
    } catch (e) {
      error = textoFallo(e)
    }
  }
  onMount(() => void cargar())
</script>

<ListaPedidos pedidos={lista} {yo} {comun} {franja} {error} reintentar={() => void cargar()} />
