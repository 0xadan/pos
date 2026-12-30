<script lang="ts">
  // «Datos en el celular» (lámina 04g §3): qué hay guardado, de cuándo es y si hay conexión con el local.
  import { cuandoVisible } from '../../lib/fechaAR'
  import Barra from '../componentes/Barra.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Hoja from '../componentes/Hoja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { ICONO, aQuienEspera, detalle, puedeSubir, quienLaResuelve, titulo, type Anotacion } from '../lib/anotaciones'
  import type { Rol } from '../lib/apiCelular'
  import type { Anotaciones } from '../stores/anotaciones.svelte'
  import type { CopiaCelular } from '../stores/copia.svelte'

  let {
    anotaciones,
    rol,
    copia,
    franja,
    probando,
    probar,
  }: {
    anotaciones: Pick<Anotaciones, 'porSubir' | 'rechazadas' | 'enviando' | 'reintentar' | 'descartar'>
    /** null: nadie adentro. */
    rol: Rol | null
    copia: Pick<CopiaCelular, 'cuando' | 'productos' | 'actualizando' | 'fallo' | 'actualizar'>
    franja: 'conectado' | 'sin_red'
    probando: boolean
    probar: () => void
  } = $props()

  const sinRed = $derived(franja === 'sin_red')
  const ocupado = $derived(sinRed ? probando : copia.actualizando)
  const ahora = $derived.by(() => {
    void anotaciones.porSubir
    return new Date()
  })
  let descartando = $state.raw<Anotacion | null>(null)
  /** Lo que no le toca a quien está adentro lo reintenta o lo descarta otra persona. */
  const leToca = (a: Anotacion): boolean => rol !== null && puedeSubir(a.tipo, rol)

  function descartar(): void {
    const a = descartando
    descartando = null
    if (a) void anotaciones.descartar(a.clave)
  }
</script>

<Barra titulo="Datos en el celular" atras={() => history.back()} />
<Franja estado={franja} />
<main class="cuerpo">
  <div class="panel datos">
    <div class="dato"><span>Productos guardados</span><b>{copia.productos.toLocaleString('es-AR')}</b></div>
    <div class="dato"><span>Última copia</span><b>{copia.cuando === null ? 'Todavía ninguna' : cuandoVisible(copia.cuando)}</b></div>
    <div class="dato"><span>Conexión con el local</span><b>{sinRed ? 'No' : 'Sí'}</b></div>
  </div>
  {#if copia.fallo === 'sin_lugar'}
    <p class="fallo" role="alert"><Icono nombre="error" />Este celular no puede guardar los datos. Sin conexión no se va a poder consultar.</p>
  {:else if copia.fallo === 'error' && !sinRed}
    <p class="fallo" role="alert"><Icono nombre="error" />No se pudo actualizar.{copia.cuando === null ? '' : ' Siguen los datos de antes.'}</p>
  {/if}
  <button type="button" class="btn borde ancho" disabled={ocupado} onclick={() => (sinRed ? probar() : void copia.actualizar())}>
    {#if ocupado}<span class="gira" aria-hidden="true"></span>{sinRed ? 'Probando…' : 'Actualizando…'}
    {:else}<Icono nombre="subir" />{sinRed ? 'Probar de nuevo' : 'Actualizar ahora'}{/if}
  </button>
  {#if anotaciones.rechazadas.length > 0}
    <h2 class="rotulo">No se pudo subir · {anotaciones.rechazadas.length}</h2>
    <div class="panel">
      {#each anotaciones.rechazadas as a (a.clave)}
        <div class="renglon largo">
          <Icono nombre="error" /><span class="t"
            ><b>{titulo(a, rol)}</b><small>{a.motivo}</small><small>{detalle(a, ahora)}</small>
            {#if leToca(a)}
              <span class="acciones-cola">
                <button type="button" class="btn texto" onclick={() => (descartando = a)}>Descartar</button>
                <button type="button" class="btn texto" disabled={sinRed || anotaciones.enviando > 0} onclick={() => void anotaciones.reintentar(a.clave)}>Reintentar</button>
              </span>
            {:else}<small>{quienLaResuelve(a.tipo)}</small>{/if}
          </span>
        </div>
      {/each}
    </div>
  {/if}
  {#if anotaciones.porSubir.length > 0}
    <h2 class="rotulo">Por subir · {anotaciones.porSubir.length}</h2>
    <div class="panel">
      {#each anotaciones.porSubir as a (a.clave)}
        <div class="renglon largo">
          <Icono nombre={ICONO[a.tipo]} /><span class="t"
            ><b>{titulo(a, rol)}</b><small>{detalle(a, ahora)}</small>{#if !sinRed && !leToca(a)}<small>{aQuienEspera(a.tipo)}</small>{/if}</span
          >
        </div>
      {/each}
    </div>
  {/if}
</main>
{#if descartando}
  <Hoja titulo="¿Descartar?" cerrar={() => (descartando = null)}>
    <p>{titulo(descartando, rol)}</p>
    <p>Se borra del celular y no llega a la PC.</p>
    {#snippet pie()}
      <button type="button" class="btn texto" onclick={() => (descartando = null)}>Volver</button>
      <button type="button" class="btn peligro" onclick={descartar}>Descartar</button>
    {/snippet}
  </Hoja>
{/if}
