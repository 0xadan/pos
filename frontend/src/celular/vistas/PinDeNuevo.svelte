<script lang="ts">
  import Barra from '../componentes/Barra.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import type { Operador } from '../lib/apiCelular'
  import { textoPin } from '../lib/textoPin'
  import CampoDelPin from './CampoDelPin.svelte'

  let {
    persona,
    vencido,
    sinRed,
    entrar,
    cambiar,
    consultar = undefined,
  }: {
    persona: Operador
    /** Pasaron los 15 minutos (no si la app se cerró y se volvió a abrir). */
    vencido: boolean
    sinRed: boolean
    entrar: (usuarioId: number, pin: string) => Promise<void>
    cambiar: () => void
    /** Sin conexión y con datos guardados: ver precios sin entrar (lámina 04g §2). */
    consultar?: () => void
  } = $props()

  let pin = $state('')
  let error = $state<string | null>(null)
  let entrando = $state(false)

  async function enviar(e: SubmitEvent) {
    e.preventDefault()
    if (entrando || pin === '') return
    entrando = true
    error = null
    try {
      await entrar(persona.usuarioId, pin)
    } catch (x) {
      error = textoPin(x)
    }
    entrando = false
  }
</script>

<Barra titulo="Poné tu PIN de nuevo" />
{#if sinRed}<Franja estado="sin_red" />{/if}
<form class="pantalla" onsubmit={enviar}>
  <main class="cuerpo amplio">
    <div class="panel">
      <div class="renglon"><Icono nombre="persona" /><span class="t"><b>{persona.nombre}</b><small>Dueño</small></span></div>
    </div>
    {#if vencido}<p class="nota">Pasaron 15 minutos sin usar la app.</p>{/if}
    <CampoDelPin de={persona.nombre} bind:value={pin} {error} />
    {#if sinRed && consultar}<button type="button" class="btn borde ancho" onclick={consultar}><Icono nombre="buscar" />Consultar precios</button>{/if}
  </main>
  <div class="pie-fijo-app">
    <button type="button" class="btn texto" onclick={cambiar}>Cambiar de persona</button>
    <button type="submit" class="btn lleno principal crece" disabled={entrando || pin === ''}>Seguir</button>
  </div>
</form>
