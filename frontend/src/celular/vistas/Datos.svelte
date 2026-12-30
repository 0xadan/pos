<script lang="ts">
  // «Datos en el celular» (lámina 04g §3): qué hay guardado, de cuándo es y si hay conexión con el local.
  import { cuandoVisible } from '../../lib/fechaAR'
  import Barra from '../componentes/Barra.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import type { CopiaCelular } from '../stores/copia.svelte'

  let {
    copia,
    franja,
    probando,
    probar,
  }: {
    copia: Pick<CopiaCelular, 'cuando' | 'productos' | 'actualizando' | 'fallo' | 'actualizar'>
    franja: 'conectado' | 'sin_red'
    probando: boolean
    probar: () => void
  } = $props()

  const sinRed = $derived(franja === 'sin_red')
  const ocupado = $derived(sinRed ? probando : copia.actualizando)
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
</main>
