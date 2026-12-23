<script lang="ts">
  // Buscador de productos de Ofertas (T-PC5-01; T-CERO-05, lámina P-Oferta): código o nombre, a la vista. Busca mientras se
  // escribe (y al dar Enter). La lectura del lector llena el campo (RN-15) y, con un solo producto, lo elige. No filtra tipos:
  // lo que no va en la oferta lo rechaza el backend con su mensaje. Esc borra lo escrito.
  import { onDestroy } from 'svelte'
  import { mensajeError } from '../compras/errores'
  import type { ClienteProductos, Producto } from '../../lib/productosApi'
  import { esTeclaVolver, usarTecla } from '../../lib/volver'
  import Aviso from '../base/Aviso.svelte'
  import Buscador from '../base/Buscador.svelte'

  interface Props {
    productosApi: Pick<ClienteProductos, 'listar'>
    onElegir: (p: Producto) => void
    etiqueta?: string
    testid?: string
    deshabilitado?: boolean
  }
  let { productosApi, onElegir, etiqueta = 'Escaneá o buscá un producto para sumarlo', testid = 'buscar-producto-oferta', deshabilitado = false }: Props = $props()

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
        elegir(r[0])
        return
      }
      resultados = r.slice(0, 20)
      sinResultados = r.length === 0
    } catch (e) {
      if (mia === consulta) error = mensajeError(e)
    }
  }

  function elegir(p: Producto): void {
    limpiar()
    onElegir(p)
  }

  function limpiar(): void {
    if (timer !== null) clearTimeout(timer)
    consulta++
    texto = ''
    resultados = []
    sinResultados = false
    error = null
  }

  function alEscribir(ev: Event & { currentTarget: HTMLInputElement }): void {
    texto = ev.currentTarget.value
    if (timer !== null) clearTimeout(timer)
    timer = setTimeout(() => void buscar(false), ESPERA_MS)
  }

  /** La lectura del lector llena el campo y busca ya (con un solo producto lo elige). */
  export function recibirLectura(codigo: string): void {
    campo?.focus()
    if (timer !== null) clearTimeout(timer)
    texto = codigo
    void buscar(true)
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key === 'Enter') {
      ev.preventDefault()
      if (timer !== null) clearTimeout(timer)
      void buscar(true)
    } else if (esTeclaVolver(ev) && texto !== '') {
      usarTecla(ev)
      limpiar()
    }
  }

  onDestroy(() => {
    if (timer !== null) clearTimeout(timer)
  })
</script>

<div class="flex min-w-0 flex-col gap-1.5" data-testid="buscador-oferta">
  <Buscador value={texto} bind:elemento={campo} {etiqueta} data-testid={testid} disabled={deshabilitado} oninput={alEscribir} onkeydown={alTeclear} />
  {#if error}<Aviso tipo="error" titulo={error} rol="alert" />{/if}
  {#if resultados.length > 0}
    <ul class="m-0 flex max-h-40 shrink-0 list-none flex-col overflow-y-auto rounded-control border border-linea bg-superficie p-0" aria-label="Productos encontrados">
      {#each resultados as p (p.id)}
        <li class="border-b border-linea-renglon last:border-b-0">
          <button type="button" class="flex min-h-8.5 w-full cursor-pointer items-center border-0 bg-transparent px-2.5 text-left text-control hover:bg-azul-muy-claro" data-testid="oferta-resultado-busqueda" onclick={() => elegir(p)}>{p.nombre}</button>
        </li>
      {/each}
    </ul>
  {/if}
  {#if sinResultados}<Aviso tipo="atencion" texto="No encontramos ese producto." />{/if}
</div>
