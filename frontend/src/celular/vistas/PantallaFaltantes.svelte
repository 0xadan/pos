<script lang="ts">
  import { onMount } from 'svelte'
  import type { Api } from '../../lib/api'
  import { crearClienteFaltantes, type NivelFaltante } from '../../lib/faltantesApi'
  import { cuandoVisible } from '../../lib/fechaAR'
  import { crearClienteProductos } from '../../lib/productosApi'
  import { textoFallo } from '../lib/avisos'
  import Faltantes from './Faltantes.svelte'

  let { api, franja, conPestanas = false }: { api: Api; franja: 'conectado' | 'sin_red'; conPestanas?: boolean } = $props()

  let lista = $state.raw<{ productoId: number; nombre: string; detalle: string; nivel: NivelFaltante }[] | null>(null)
  let error = $state<string | null>(null)

  async function cargar(): Promise<void> {
    error = null
    try {
      const anotados = await crearClienteFaltantes(api).listar()
      // La lista de faltantes no trae el nombre.
      const productos = crearClienteProductos(api)
      const nombres = await Promise.all(anotados.map((f) => productos.ver(f.productoId)))
      lista = anotados
        .map((f, i) => ({ ...f, nombre: nombres[i].nombre }))
        .sort((a, b) => b.anotadoEn.localeCompare(a.anotadoEn))
        .map((f) => ({
          productoId: f.productoId,
          nombre: f.nombre,
          nivel: f.nivel,
          detalle: `${f.usuarioNombre} · ${cuandoVisible(new Date(f.anotadoEn)).replace(/^(Hoy|Ayer)/, (d) => d.toLowerCase())}`,
        }))
    } catch (e) {
      error = textoFallo(e)
    }
  }
  onMount(() => void cargar())
</script>

<Faltantes faltantes={lista} {franja} {error} {conPestanas} reintentar={() => void cargar()} />
