<script lang="ts">
  import { onMount } from 'svelte'
  import Barra from '../componentes/Barra.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { rotuloRol } from '../lib/accesoCelular'
  import type { Persona } from '../lib/apiCelular'
  import { textoPin } from '../lib/textoPin'
  import CampoDelPin from './CampoDelPin.svelte'

  let {
    personas,
    errorPersonas,
    sinRed,
    cargar,
    entrar,
    consultar = undefined,
  }: {
    personas: Persona[] | null
    errorPersonas: string | null
    sinRed: boolean
    cargar: () => Promise<void>
    entrar: (usuarioId: number, pin: string) => Promise<void>
    /** Sin conexión y con datos guardados: ver precios sin entrar (lámina 04g §2). */
    consultar?: () => void
  } = $props()

  let elegida = $state<number | null>(null)
  let pin = $state('')
  let error = $state<string | null>(null)
  let entrando = $state(false)
  const persona = $derived(personas?.find((p) => p.id === elegida))

  onMount(() => void cargar())

  function elegir(id: number) {
    if (id === elegida) return
    elegida = id
    pin = ''
    error = null
  }

  async function enviar(e: SubmitEvent) {
    e.preventDefault()
    if (entrando || !persona || pin === '') return
    entrando = true
    error = null
    try {
      await entrar(persona.id, pin)
    } catch (x) {
      error = textoPin(x)
    }
    entrando = false
  }
</script>

<Barra titulo="¿Quién sos?" />
<!-- Si la lista no cargó, el error de abajo ya lo dice; con datos guardados hace falta decir de cuándo son. -->
{#if sinRed && (consultar || personas !== null || errorPersonas === null)}<Franja estado="sin_red" />{/if}
<form class="pantalla" onsubmit={enviar}>
  <main class="cuerpo" class:amplio={personas === null && errorPersonas !== null}>
    {#if personas !== null}
      <div class="panel" role="radiogroup" aria-label="¿Quién sos?">
        {#each personas as p (p.id)}
          <button type="button" class="renglon" class:elegido={p.id === elegida} role="radio" aria-checked={p.id === elegida} onclick={() => elegir(p.id)}>
            <Icono nombre="persona" /><span class="t"><b>{p.nombre}</b><small>{rotuloRol(p.rol)}</small></span>
            {#if p.id === elegida}<Icono nombre="tilde" />{/if}
          </button>
        {/each}
      </div>
      {#if persona}
        {#key persona.id}<CampoDelPin de={persona.nombre} bind:value={pin} {error} />{/key}
      {/if}
    {:else if errorPersonas !== null}
      <p class="fallo" role="alert"><Icono nombre="error" />{errorPersonas}</p>
      <button type="button" class="btn borde ancho" onclick={() => void cargar()}><Icono nombre="subir" />Probar de nuevo</button>
    {:else}
      <Esqueleto />
    {/if}
    {#if sinRed && consultar}<button type="button" class="btn borde ancho" onclick={consultar}><Icono nombre="buscar" />Consultar precios</button>{/if}
  </main>
  {#if personas !== null || errorPersonas === null}
    <div class="pie-fijo-app">
      <button type="submit" class="btn lleno principal crece" disabled={entrando || !persona || pin === ''}>Entrar</button>
    </div>
  {/if}
</form>
