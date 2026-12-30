<script lang="ts">
  // Lámina 04f §1: solo botones grandes, según lo que la persona puede. Quién está, abajo. Sin plata.
  import AvisoAMedias from '../componentes/AvisoAMedias.svelte'
  import AvisoDuda from '../componentes/AvisoDuda.svelte'
  import ComprasEnInicio from '../componentes/ComprasEnInicio.svelte'
  import BotonGrande from '../componentes/BotonGrande.svelte'
  import Icono from '../componentes/Icono.svelte'
  import PantallaSimple from '../componentes/PantallaSimple.svelte'
  import { botonesDe, conMas, rotuloRol } from '../lib/accesoCelular'
  import type { Operador } from '../lib/apiCelular'
  import type { Compra } from '../lib/compra'
  import type { Avisar } from '../lib/avisos'
  import { plata } from '../lib/fichaCelular'
  import { SIN_SISTEMA } from '../lib/rutaSinSistema'
  import { cuantasPorError, cuantasVentas } from '../lib/textoSinSistema'

  let {
    operador,
    franja,
    cambiar,
    avisar,
    sinPasar = { cantidad: 0, totalCentavos: 0 },
    vendeSinRed = false,
    hayPendiente = false,
    volverAlTicket = undefined,
    compras = [],
  }: {
    operador: Operador
    /** Las que le encargaron (RF-78). */
    compras?: readonly Compra[]
    franja: 'conectado' | 'sin_red'
    cambiar: () => void
    avisar: Avisar
    /** Ventas hechas sin sistema. */
    sinPasar?: { cantidad: number; totalCentavos: number; porError?: number }
    /** Hay datos guardados para vender. */
    vendeSinRed?: boolean
    /** Un cobro en línea del que no se sabe: no se ofrece vender sin sistema. */
    hayPendiente?: boolean
    /** Hay un ticket sin sistema sin cobrar. */
    volverAlTicket?: () => void
  } = $props()

  // Andan con los datos guardados.
  const SIN_RED = ['#/precio', '#/mas']

  function ir(ruta: string): void {
    if (franja === 'sin_red' && !SIN_RED.includes(ruta)) avisar('No hay conexión con el local')
    else location.hash = ruta
  }
</script>

<PantallaSimple titulo="El Molino" {franja}>
  {#if conMas(operador.rol) && volverAlTicket}<AvisoAMedias volver={volverAlTicket} />{/if}
  {#if conMas(operador.rol) && franja === 'sin_red' && hayPendiente}<AvisoDuda />{/if}
  <div class="botones-grandes llena">
    <ComprasEnInicio {compras} simple />
    {#if conMas(operador.rol) && franja === 'conectado' && sinPasar.cantidad > 0}
      <BotonGrande texto={`Pasar ${cuantasVentas(sinPasar.cantidad)} a la caja`} detalle={plata(sinPasar.totalCentavos)} icono="alerta" onclick={() => (location.hash = '#/mas/pasar')} />
    {:else if conMas(operador.rol) && franja === 'conectado' && (sinPasar.porError ?? 0) > 0}
      <BotonGrande texto={`Informar ${cuantasPorError(sinPasar.porError ?? 0)} a la caja`} icono="alerta" onclick={() => (location.hash = '#/mas/pasar')} />
    {/if}
    {#each botonesDe(operador.rol) as b, n (b.ruta)}
      <BotonGrande texto={b.texto} icono={b.icono} onclick={() => ir(b.ruta)} />
      {#if n === 0 && conMas(operador.rol) && franja === 'sin_red' && vendeSinRed && !hayPendiente}
        <BotonGrande texto="Vender" detalle="Se guarda en el celular" icono="cobro" onclick={() => (location.hash = SIN_SISTEMA)} />
      {/if}
    {/each}
  </div>
  {#if conMas(operador.rol)}
    <button type="button" class="btn texto ancho" onclick={() => ir('#/mas')}><Icono nombre="mas" />Más</button>
  {/if}
  {#snippet pie()}
    <div class="pie-simple persona">
      <span class="quien"><Icono nombre="persona" /><span>{operador.nombre}<small>{rotuloRol(operador.rol)}</small></span></span>
      <button type="button" class="btn borde" onclick={cambiar}>Cambiar de persona</button>
    </div>
  {/snippet}
</PantallaSimple>
