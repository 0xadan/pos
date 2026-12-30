<script lang="ts">
  // Asistente (RF-82, RF-83, RN-24, HU-23 @AND-1; láminas 04b y 04j). Solo el Dueño. El mismo de la PC: toda regla la
  // valida el backend y acá se dibuja lo que informa `crearAsistente`. Salir de la pantalla no cancela la consulta.
  import { onMount, tick, untrack } from 'svelte'
  import { crearClienteAsistente } from '../../lib/asistenteApi'
  import { crearAsistente, type ControladorAsistente, type EstadoVista } from '../../lib/asistenteVista'
  import type { PasoAsistente } from '../../lib/asistente'
  import { estadoUsoIA } from '../../lib/usoIA'
  import Barra from '../componentes/Barra.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Franja from '../componentes/Franja.svelte'
  import GloboAsistente from '../componentes/GloboAsistente.svelte'
  import HojaConversaciones from '../componentes/HojaConversaciones.svelte'
  import HojaDatosUsados from '../componentes/HojaDatosUsados.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { SIN_CONEXION_LOCAL, type ApiCelular } from '../lib/apiCelular'
  import { SUGERIDAS, apiAsistente, sinRespuesta, textoCupo } from '../lib/asistenteCelular'
  import type { Proveedor } from '../lib/pedidosCelular'

  let { api, franja, simple = false, alVencer }: { api: Pick<ApiCelular, 'pedir'>; franja: 'conectado' | 'sin_red'; simple?: boolean; alVencer: () => void } = $props()

  const CARGALA = 'Cargala'
  const pedidos = $derived(apiAsistente(api, () => alVencer()))
  const cliente = $derived(crearClienteAsistente(pedidos))
  let ctl: ControladorAsistente | undefined
  let e = $state.raw<EstadoVista | null>(null)
  let anteriores = $state(false)
  let verPasos = $state.raw<PasoAsistente[] | null>(null)
  let buscando = $state<string | null>(null)
  let proveedores = $state.raw<Proveedor[] | null>(null)
  let falloProveedores = $state(false)
  let lecturas = $state<number | null>(null)
  let cuerpo = $state<HTMLElement>()
  let archivo = $state<HTMLInputElement>()

  const sinRed = $derived(franja === 'sin_red')
  const cargando = $derived(e === null || e.fase === 'cargando' || e.cargandoConversacion)
  const responde = $derived(e?.fase === 'respondiendo')
  const agotado = $derived(e !== null && (e.cupoCerrado || (e.cupo !== null && e.cupo.usados >= e.cupo.total)))
  const apagado = $derived(sinRed || cargando || agotado || !e || e.noDisponible !== null || e.cupo === null)
  const hayCharla = $derived(e !== null && (e.mensajes.length > 0 || e.pendiente !== null || responde))
  const puedeEnviar = $derived(!apagado && !responde && e !== null && e.texto.trim() !== '' && e.adjunto?.error !== 'foto')

  function arrancar(): void {
    ctl?.destruir()
    ctl = crearAsistente({ cliente, alCambiar: (n) => (e = n), textoSinConexion: SIN_CONEXION_LOCAL })
    void ctl.iniciar()
  }
  onMount(() => {
    arrancar()
    return () => ctl?.destruir()
  })
  // Al volver la conexión se lee lo que no se pudo leer.
  $effect(() => {
    if (!sinRed) untrack(() => e !== null && e.fase !== 'cargando' && e.cupo === null && e.noDisponible === null && arrancar())
  })

  // Sobre qué está buscando, mientras contesta.
  $effect(() => {
    if (!responde) return
    buscando = null
    const t = setInterval(() => void cliente.estado().then((s) => (buscando = s.buscando ?? null), () => {}), 2000)
    return () => clearInterval(t)
  })

  // Con cada pregunta nueva, esa pregunta queda arriba y la respuesta se lee desde el principio.
  const cuantos = $derived((e?.mensajes.length ?? 0) + (responde ? 1 : 0))
  $effect(() => {
    if (cuantos === 0) return
    void tick().then(() => [...(cuerpo?.querySelectorAll('.globo.yo') ?? [])].at(-1)?.scrollIntoView({ block: 'start' }))
  })

  const boletasLeidas = $derived((e?.mensajes ?? []).filter((m) => m.pasos.some((p) => p.herramienta === 'cargar_boleta')).length)
  $effect(() => {
    if (boletasLeidas === 0) return
    void estadoUsoIA(pedidos).then(
      (u) => (lecturas = u.boletas ? Math.max(0, u.boletas.tope - u.boletas.usadas) : null),
      () => (lecturas = null),
    )
  })

  async function cargarProveedores(): Promise<void> {
    falloProveedores = false
    try {
      proveedores = (await api.pedir<{ proveedores: Proveedor[] }>('GET', '/api/celular/proveedores')).proveedores
    } catch {
      falloProveedores = true
    }
  }
  function elegirFoto(ev: Event & { currentTarget: HTMLInputElement }): void {
    const f = ev.currentTarget.files?.[0]
    ev.currentTarget.value = '' // para poder elegir la misma otra vez
    if (!f) return
    ctl?.adjuntar(f)
    if (e?.texto.trim() === '') ctl?.escribir(CARGALA)
    if (proveedores === null) void cargarProveedores()
  }

  function quitarFoto(): void {
    ctl?.quitarAdjunto()
    if (e?.texto === CARGALA) ctl?.escribir('')
  }

  function preguntar(texto: string): void {
    ctl?.usarEjemplo(texto)
    void ctl?.enviar()
  }
  function enviar(ev: SubmitEvent): void {
    ev.preventDefault()
    if (puedeEnviar) void ctl?.enviar()
  }
  function reintentar(): void {
    if (e?.cupo === null) arrancar()
    else void ctl?.enviar()
  }
</script>

<Barra titulo="Asistente" atras={() => (location.hash = simple ? '#/mas' : '#/inicio')}>
  {#snippet acciones()}
    {#if e && e.fase !== 'cargando' && !sinRed}
      <button type="button" class="btn-icono" aria-label="Ver conversaciones anteriores" onclick={() => (anteriores = true)}><Icono nombre="reloj" /></button>
    {/if}
  {/snippet}
</Barra>
<Franja estado={franja} />
<main class="cuerpo charla" bind:this={cuerpo}>
  {#if sinRed && !hayCharla}
    <div class="vacio"><Icono nombre="sinred" /><b>Sin conexión con el local</b><p>El asistente contesta desde la PC.</p></div>
  {:else if cargando}
    <Esqueleto />
  {:else if e}
    {#if e.noDisponible}
      {@const s = sinRespuesta(e.noDisponible.motivo)}
      <div class="vacio"><Icono nombre="apagado" /><b>{s.titulo}</b><p>{s.texto}</p></div>
    {:else if !hayCharla && !e.aviso}
      <div class="vacio"><Icono nombre="asistente" /><b>¿Qué querés saber?</b></div>
    {/if}
    {#each e.mensajes as m (m.clave)}
      {#if m.rol === 'DUENO'}
        <p class="globo yo">{#if m.adjunto}<span class="mini"><Icono nombre="camara" /><span class="sr">Con la foto de una boleta. </span></span>{/if}<span>{m.texto}</span></p>
      {:else}
        <GloboAsistente mensaje={m} {simple} verDatos={() => (verPasos = m.pasos)} />
      {/if}
    {/each}
    {#if e.pendiente !== null}<p class="globo yo">{e.pendiente}</p>{/if}
    {#if responde}
      <div class="globo ia" role="status"><span class="estado"><Icono nombre="reloj" />{e.cancelando ? 'Cancelando…' : `Buscando en tus ${buscando ?? 'datos'}…`}</span></div>
    {/if}
    {#if agotado && !e.noDisponible}
      <div class="caja-aviso aten" role="status"><b><Icono nombre="alerta" />Ya usaste las {e.cupo?.total ?? ''} consultas de hoy</b>Mañana vuelve a estar disponible.</div>
    {:else if e.aviso}
      <div class="caja-aviso {e.aviso.tono === 'neutro' ? 'apagado' : e.aviso.tono === 'azul' ? 'info' : 'aten'}" role="status" data-testid="asistente-aviso">
        {#if e.aviso.sinRespuesta}<b><Icono nombre="alerta" />No pude responder</b>{e.aviso.texto}{:else}<b><Icono nombre="alerta" />{e.aviso.texto}</b>{/if}
      </div>
      {#if !responde && !e.bordeRojo && !e.adjunto?.error && (e.cupo === null || e.texto.trim() !== '')}
        <button type="button" class="btn borde ancho" disabled={sinRed} onclick={reintentar}>Probar de nuevo</button>
      {/if}
    {/if}
    {#if !apagado}
      {#if !e.adjunto && !e.aviso}
        <div class="chips fila sugeridas" role="group" aria-label="Preguntas sugeridas">
          {#each SUGERIDAS as s (s.rotulo)}<button type="button" class="chip" disabled={responde} onclick={() => preguntar(s.pregunta)}>{s.rotulo}</button>{/each}
        </div>
      {/if}
      {#if e.cupo}<p class="nota cupo">{textoCupo(e.cupo, lecturas)}</p>{/if}
    {/if}
  {/if}
</main>
{#if e?.adjunto}
  <div class="adjunto">
    <Icono nombre="camara" />
    {#if falloProveedores}
      <button type="button" class="btn texto" onclick={() => void cargarProveedores()}>No cargaron los proveedores. Probar de nuevo</button>
    {:else}
      <label class="campo" class:mal={e.adjunto.error === 'proveedor'}>
        <span>Boleta de</span>
        <span class="caja">
          <select disabled={responde || proveedores === null} value={e.adjunto.proveedorId === null ? '' : String(e.adjunto.proveedorId)} onchange={(ev) => ctl?.elegirProveedor(Number(ev.currentTarget.value) || null)}>
            <option value="">{proveedores === null ? 'Cargando…' : 'Elegí el proveedor'}</option>
            {#each proveedores ?? [] as p (p.id)}<option value={String(p.id)}>{p.nombre}</option>{/each}
          </select>
        </span>
      </label>
    {/if}
    <button type="button" class="btn-icono" aria-label="Quitar la foto" disabled={responde} onclick={quitarFoto}><Icono nombre="cerrar" /></button>
  </div>
{/if}
<form class="escribir" onsubmit={enviar}>
  <button type="button" class="btn-icono" aria-label="Adjuntar la foto de una boleta" disabled={apagado || responde} onclick={() => archivo?.click()}><Icono nombre="camara" /></button>
  <input bind:this={archivo} type="file" accept="image/jpeg,image/png" hidden onchange={elegirFoto} data-testid="asistente-foto" />
  <label class="caja" class:mal={e?.bordeRojo}>
    <span class="sr">Tu pregunta</span>
    <input
      type="text"
      name="pregunta"
      autocomplete="off"
      enterkeyhint="send"
      maxlength="1000"
      placeholder="Preguntá algo del negocio…"
      value={responde ? '' : (e?.texto ?? '')}
      disabled={apagado || responde}
      oninput={(ev) => ctl?.escribir(ev.currentTarget.value)}
    />
  </label>
  {#if responde}
    <button type="button" class="btn-icono enviar" aria-label="Cancelar la consulta" disabled={e?.cancelando} onclick={() => void ctl?.cancelar()}><Icono nombre="cerrar" /></button>
  {:else}
    <button type="submit" class="btn-icono enviar" aria-label="Enviar la pregunta" disabled={!puedeEnviar}><Icono nombre="ir" /></button>
  {/if}
</form>

{#if anteriores && e}
  <HojaConversaciones
    {e}
    ocupado={responde}
    elegir={(id) => {
      anteriores = false
      void ctl?.elegir(id)
    }}
    mas={() => void ctl?.cargarMas()}
    releer={() => void ctl?.releerHistorial()}
    otra={() => {
      anteriores = false
      ctl?.nuevaConsulta()
    }}
    cerrar={() => (anteriores = false)}
  />
{/if}
{#if verPasos}<HojaDatosUsados pasos={verPasos} cerrar={() => (verPasos = null)} />{/if}
