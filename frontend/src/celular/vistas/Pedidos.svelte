<script lang="ts">
  import { onMount } from 'svelte'
  import { textoFallo } from '../lib/avisos'
  import type { ClientePedidos, Resumen } from '../lib/pedidosCelular'
  import type { ClienteRecepcion, PedidoPorRecibir } from '../lib/recepcion'
  import ListaPedidos from './ListaPedidos.svelte'

  /** recepcion: solo para el Dueño, que además ve lo que falta recibir (RF-98). */
  let { pedidos, recepcion, yo, comun, franja }: { pedidos: ClientePedidos; recepcion?: ClienteRecepcion; yo: string; comun: boolean; franja: 'conectado' | 'sin_red' } = $props()

  let lista = $state.raw<Resumen[] | null>(null)
  let enviados = $state.raw<PedidoPorRecibir[]>([])
  let error = $state<string | null>(null)

  async function cargar(): Promise<void> {
    error = null
    try {
      const [mios, porRecibir] = await Promise.all([pedidos.listar(), recepcion?.enviados() ?? []])
      enviados = porRecibir
      lista = mios
    } catch (e) {
      error = textoFallo(e)
    }
  }
  onMount(() => void cargar())
</script>

<ListaPedidos pedidos={lista} {enviados} {yo} {comun} {franja} {error} reintentar={() => void cargar()} />
