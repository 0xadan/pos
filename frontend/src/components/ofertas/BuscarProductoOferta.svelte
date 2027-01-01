<script lang="ts">
  // Buscador de productos de Ofertas (T-PC5-01; T-CERO-05, lámina P-Oferta): código o nombre, a la vista. Busca mientras se
  // escribe; ↑ y ↓ recorren los resultados y Enter elige el marcado (U-066). La lectura del lector llena el campo (RN-15) y, con un solo producto, lo elige. No filtra tipos:
  // lo que no va en la oferta lo rechaza el backend con su mensaje. Esc borra lo escrito.
  import { mensajeError } from '../../lib/api'
  import { onDestroy } from 'svelte'
  import { teclaEnLista } from '../../lib/listaTeclas'
  import type { ClienteProductos, Producto } from '../../lib/productosApi'
  import { esTeclaVolver, usarTecla } from '../../teclado/volver'
  import Aviso from '../base/Aviso.svelte'
  import Buscador from '../base/Buscador.svelte'

  interface Props {
    productosApi: Pick<ClienteProductos, 'listar'>
    /** Con `false` el producto no se sumó: queda escrito su nombre, con el error a la vista. */
    onElegir: (p: Producto) => void | boolean
    etiqueta?: string
    testid?: string
    deshabilitado?: boolean
    invalido?: boolean
    /** Se escribió o se leyó otra cosa: el error del campo ya no vale. */
    onBuscar?: () => void
  }
  let { productosApi, onElegir, etiqueta = 'Escaneá o buscá un producto para sumarlo', testid = 'buscar-producto-oferta', deshabilitado = false, invalido = false, onBuscar }: Props = $props()

  const ESPERA_MS = 250

  let texto = $state('')
  let campo = $state<HTMLInputElement>()
  let resultados = $state<Producto[]>([])
  let sinResultados = $state(false)
  let error = $state<string | null>(null)
  let consulta = 0
  let activo = $state(0)
  /** El texto al que responden los resultados: Enter no elige una lista vieja. */
  let buscado = ''
  let lista = $state<HTMLUListElement>()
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
      activo = 0
      buscado = t
      sinResultados = r.length === 0
    } catch (e) {
      if (mia === consulta) error = mensajeError(e)
    }
  }

  function elegir(p: Producto): void {
    limpiar()
    if (onElegir(p) === false) texto = p.nombre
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
    onBuscar?.()
    if (timer !== null) clearTimeout(timer)
    timer = setTimeout(() => void buscar(false), ESPERA_MS)
  }

  /** La lectura del lector llena el campo y busca ya (con un solo producto lo elige). */
  export function recibirLectura(codigo: string): void {
    campo?.focus()
    if (timer !== null) clearTimeout(timer)
    texto = codigo
    onBuscar?.()
    void buscar(true)
  }

  function alTeclear(ev: KeyboardEvent): void {
    const accion = buscado === texto.trim() ? teclaEnLista(ev, activo, resultados.length) : null
    if (accion !== null) {
      ev.preventDefault()
      if (accion.tipo === 'elegir') elegir(resultados[accion.indice])
      else {
        activo = accion.indice
        lista?.children[activo]?.scrollIntoView({ block: 'nearest' })
      }
    } else if (ev.key === 'Enter') {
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
  <Buscador value={texto} bind:elemento={campo} {etiqueta} data-testid={testid} disabled={deshabilitado} {invalido} oninput={alEscribir} onkeydown={alTeclear} />
  {#if error}<Aviso tipo="error" titulo={error} rol="alert" />{/if}
  {#if resultados.length > 0}
    <ul bind:this={lista} class="m-0 flex max-h-40 shrink-0 list-none flex-col overflow-y-auto rounded-control border border-linea bg-superficie p-0" aria-label="Productos encontrados">
      {#each resultados as p, i (p.id)}
        <li class="border-b border-linea-renglon last:border-b-0">
          <button type="button" class="flex min-h-8.5 w-full cursor-pointer items-center border-0 px-2.5 text-left text-control {i === activo ? 'bg-azul-claro font-bold' : 'bg-transparent hover:bg-azul-muy-claro'}" aria-current={i === activo ? 'true' : undefined} data-testid="oferta-resultado-busqueda" onclick={() => elegir(p)}>{p.nombre}</button>
        </li>
      {/each}
    </ul>
  {/if}
  {#if sinResultados}<Aviso tipo="atencion" texto="No encontramos ese producto." />{/if}
</div>
