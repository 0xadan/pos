<script lang="ts">
  // Buscador de productos de la ficha de oferta (T-PC5-01 tanda 2; decisión 6 del Dueño: el mismo que Compras). Código o
  // nombre; busca mientras se escribe (y al dar Enter). Con la lectura del lector (RN-15: campo con código) llena el campo,
  // busca y, si hay un solo producto, lo elige. No filtra tipos: un pesable fuera de una cruzada o un precio libre los
  // rechaza el backend con su mensaje. Esc lo cierra.
  import { onDestroy, onMount, tick } from 'svelte'
  import { mensajeError } from '../compras/errores'
  import type { ClienteProductos, Producto } from '../../lib/productosApi'
  import { esTeclaVolver, usarTecla } from '../../lib/volver'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import Buscador from '../gestion/Buscador.svelte'

  interface Props {
    productosApi: Pick<ClienteProductos, 'listar'>
    onElegir: (p: Producto) => void
    onCerrar: () => void
  }
  let { productosApi, onElegir, onCerrar }: Props = $props()

  const ESPERA_MS = 250

  let texto = $state('')
  let campo = $state<HTMLInputElement>()
  let resultados = $state<Producto[]>([])
  let sinResultados = $state(false)
  let error = $state<string | null>(null)
  let consulta = 0
  let timer: ReturnType<typeof setTimeout> | null = null

  async function buscar(elegirUnico: boolean): Promise<void> {
    const t = texto.trim()
    const mia = ++consulta
    error = null
    sinResultados = false
    if (t === '') {
      resultados = []
      return
    }
    try {
      const r = await productosApi.listar({ texto: t })
      if (mia !== consulta) return
      if (elegirUnico && r.length === 1) {
        onElegir(r[0])
        return
      }
      resultados = r.slice(0, 20)
      sinResultados = r.length === 0
    } catch (e) {
      if (mia === consulta) error = mensajeError(e)
    }
  }

  function alEscribir(): void {
    if (timer !== null) clearTimeout(timer)
    timer = setTimeout(() => void buscar(false), ESPERA_MS)
  }

  /** La lectura del lector llena el campo y busca ya (con un solo producto lo elige). */
  export function recibirLectura(codigo: string): void {
    if (timer !== null) clearTimeout(timer)
    texto = codigo
    void buscar(true)
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (esTeclaVolver(ev)) {
      usarTecla(ev)
      onCerrar()
    }
  }

  onMount(() => {
    void tick().then(() => campo?.focus())
  })
  onDestroy(() => {
    if (timer !== null) clearTimeout(timer)
  })
</script>

<div class="flex flex-col gap-[0.5em]" data-testid="buscador-oferta">
  <form
    class="flex items-center gap-[0.5em]"
    onsubmit={(ev) => {
      ev.preventDefault()
      if (timer !== null) clearTimeout(timer)
      void buscar(true)
    }}
  >
    <Buscador bind:valor={texto} bind:campo etiqueta="Código o nombre" indicacion="Código o nombre" testid="buscar-producto-oferta" oninput={alEscribir} onkeydown={alTeclear} />
    <button type="button" class="boton-fila" onclick={onCerrar}>Cancelar</button>
  </form>
  {#if error}<AvisoGestion tono="error" texto={error} />{/if}
  {#if resultados.length > 0}
    <ul class="m-0 flex max-h-[15em] list-none flex-col overflow-y-auto rounded-[0.75em] border border-borde bg-superficie p-0" aria-label="Productos encontrados">
      {#each resultados as p (p.id)}
        <li class="border-b border-superficie-2">
          <button type="button" class="flex min-h-[3em] w-full items-center px-[1.125em] text-left hover:bg-suave" data-testid="oferta-resultado-busqueda" onclick={() => onElegir(p)}>{p.nombre}</button>
        </li>
      {/each}
    </ul>
  {/if}
  {#if sinResultados}<AvisoGestion tono="aviso" texto="No encontramos ese producto." />{/if}
</div>
